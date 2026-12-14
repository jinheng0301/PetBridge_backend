package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
)

// DeletionGrace is how long a deleted account can still be restored (B7b spec 4).
const DeletionGrace = 72 * time.Hour

// DeletionService runs account deletion: the request, the grace period and
// the restore (B7b spec 5).
type DeletionService struct {
	tx      TxRunner
	users   DeletionUserStore
	cleanup AccountCleanupStore
	now     func() time.Time
	log     *slog.Logger
	rooms   RoomLister // nil: nobody is told (tests of the bare state machine)
	pub     Publisher
	notify  Notifier
	checkin SystemCheckiner // nil: no automatic check-ins
	manage  FinalizeRooms   // nil: Finalize cannot run
	seats   OwnerSeatStore
	closer  RoomCloser
}

// WithRooms lets Finalize take the account out of its rooms (spec 9).
// WithNotify must have been called too: Finalize lists rooms through it.
func (s *DeletionService) WithRooms(m FinalizeRooms, seats OwnerSeatStore, closer RoomCloser) *DeletionService {
	s.manage, s.seats, s.closer = m, seats, closer
	return s
}

// RoomLister lists the rooms a user sits in, members included.
type RoomLister interface {
	ListForMember(ctx context.Context, userID string) ([]model.RoomDetail, error)
}

// WithNotify tells the account's roommates about a request or restore: a
// member.leaving event and a push per room (spec 7).
func (s *DeletionService) WithNotify(rooms RoomLister, pub Publisher, n Notifier) *DeletionService {
	s.rooms, s.pub, s.notify = rooms, pub, n
	return s
}

// tellRoommates runs after the commit; a failure only logs.
func (s *DeletionService) tellRoommates(ctx context.Context, userID string, leavingAt *time.Time) {
	if s.rooms == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	rooms, err := s.rooms.ListForMember(ctx, userID)
	if err != nil {
		s.log.Warn("deletion: listing rooms to notify failed", "user_id", userID, "err", err.Error())
		return
	}
	at := s.now()
	for _, r := range rooms {
		var others []string
		for _, m := range r.Members {
			if m.UserID != userID {
				others = append(others, m.UserID)
			}
		}
		if len(others) == 0 {
			continue
		}
		s.pub.Publish(ctx, memberLeavingEvent(r.ID, userID, leavingAt, others))
		if leavingAt != nil {
			s.notify.Leaving(ctx, r.ID, userID, others, at)
		} else {
			s.notify.Returned(ctx, r.ID, userID, others, at)
		}
	}
}

func NewDeletionService(tx TxRunner, users DeletionUserStore, cleanup AccountCleanupStore,
	now func() time.Time, log *slog.Logger) *DeletionService {
	if log == nil {
		log = slog.Default()
	}
	return &DeletionService{tx: tx, users: users, cleanup: cleanup, now: now, log: log}
}

// lock reads and locks the account; an unknown one is ErrUserNotFound.
func (s *DeletionService) lock(ctx context.Context, userID string) (model.AccountState, error) {
	st, err := s.users.LockAccount(ctx, userID)
	if errors.Is(err, model.ErrNotFound) {
		return model.AccountState{}, ErrUserNotFound
	}
	return st, err
}

// Request starts the grace period: every refresh token is revoked and every
// device registration removed in the same transaction. A repeat keeps the
// original deadline. Banned and deleted accounts get ErrAccountDisabled.
func (s *DeletionService) Request(ctx context.Context, userID string) (model.AccountState, error) {
	var out model.AccountState
	var started bool
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		started = false
		st, err := s.lock(ctx, userID)
		if err != nil {
			return err
		}
		switch st.Status {
		case "pending_deletion":
			out = st
			return nil
		case "active":
		default:
			return ErrAccountDisabled
		}
		now := s.now()
		until := now.Add(DeletionGrace)
		if err := s.users.MarkPendingDeletion(ctx, userID, until); err != nil {
			return err
		}
		if err := s.cleanup.RevokeAllTokens(ctx, userID, now); err != nil {
			return err
		}
		if err := s.cleanup.DeleteDevices(ctx, userID); err != nil {
			return err
		}
		out = model.AccountState{Status: "pending_deletion", DeleteAfter: &until}
		started = true
		return nil
	})
	if err != nil {
		return model.AccountState{}, err
	}
	if started {
		s.tellRoommates(ctx, userID, out.DeleteAfter)
	}
	return out, nil
}

// Restore ends the grace period and returns the profile. An active account is
// a no-op. Once the deadline has passed the account can no longer be restored
// (ErrAccountDisabled).
func (s *DeletionService) Restore(ctx context.Context, userID string) (model.Profile, error) {
	var restored bool
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		restored = false
		st, err := s.lock(ctx, userID)
		if err != nil {
			return err
		}
		switch {
		case st.Status == "active":
			return nil
		case st.Status != "pending_deletion":
			return ErrAccountDisabled
		case st.DeleteAfter == nil || !st.DeleteAfter.After(s.now()):
			return errExpired
		}
		restored = true
		return s.users.ClearPendingDeletion(ctx, userID)
	})
	if errors.Is(err, errExpired) {
		// Too late to restore: finish the deletion now instead of waiting for the scan.
		if s.manage != nil {
			if _, ferr := s.Finalize(ctx, userID); ferr != nil {
				s.log.Warn("deletion: finalizing an expired account on restore failed", "user_id", userID, "err", ferr.Error())
			}
		}
		return model.Profile{}, ErrAccountDisabled
	}
	if err != nil {
		return model.Profile{}, err
	}
	if restored {
		s.tellRoommates(ctx, userID, nil)
	}
	return profileOf(s.users.LoadProfile(ctx, userID, false))
}

// errExpired: the grace period is over (Restore finalizes, then reports ErrAccountDisabled).
var errExpired = errors.New("grace period over")

// Finalize ends an account whose grace period is over (spec 9). It returns
// false, doing nothing, when the account is not due. Each step can be re-run:
//  1. seal: status becomes deleted, so a racing Restore can no longer win;
//     delete_after stays set to mean "not finished";
//  2. leave the other rooms and dissolve the own one (events and pushes as usual);
//  3. close the own room and scrub, in one transaction that clears delete_after.
//
// Blocks stay, both ways: deleting them would bring back to a blocker the
// letters, replies, reactions and inbox items of someone they had blocked.
func (s *DeletionService) Finalize(ctx context.Context, userID string) (bool, error) {
	if s.manage == nil || s.rooms == nil {
		return false, errors.New("deletion: finalize needs WithNotify and WithRooms")
	}
	due := func(st model.AccountState, now time.Time) bool {
		switch st.Status {
		case "pending_deletion":
			return st.DeleteAfter != nil && !st.DeleteAfter.After(now)
		case "deleted":
			return st.DeleteAfter != nil // sealed by an earlier run that did not finish
		}
		return false
	}
	var sealed bool
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		sealed = false
		st, err := s.lock(ctx, userID)
		if err != nil {
			return err
		}
		now := s.now()
		if !due(st, now) {
			return nil
		}
		sealed = true
		if st.Status == "pending_deletion" {
			return s.users.SealDeletion(ctx, userID, now)
		}
		return nil
	})
	if err != nil || !sealed {
		return false, err
	}

	rooms, err := s.rooms.ListForMember(ctx, userID)
	if err != nil {
		return false, err
	}
	own := ""
	for _, r := range rooms {
		if r.IsOwner {
			own = r.ID
			if _, err := s.manage.Dissolve(ctx, userID, r.ID); err != nil {
				return false, err
			}
		} else if err := s.manage.Leave(ctx, userID, r.ID); err != nil && !errors.Is(err, ErrRoomNotFound) {
			return false, err
		}
	}

	var done bool
	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		done = false
		st, err := s.lock(ctx, userID)
		if err != nil {
			return err
		}
		if st.Status != "deleted" || st.DeleteAfter == nil {
			return nil // another run finished first
		}
		if own != "" {
			if _, err := s.seats.Leave(ctx, own, userID, "left", s.now()); err != nil {
				return err
			}
			if err := s.closer.Close(ctx, own); err != nil {
				return err
			}
		}
		for _, f := range []func(context.Context, string) error{
			s.cleanup.DeleteIdentities, s.cleanup.DeleteTokens, s.cleanup.DeleteDevices,
		} {
			if err := f(ctx, userID); err != nil {
				return err
			}
		}
		done = true
		return s.users.Scrub(ctx, userID)
	})
	if err != nil {
		return false, err
	}
	return done, nil
}

// FinalizeDue finalizes up to limit due accounts and returns how many it did.
// One failure is logged and skipped so it cannot block the others.
func (s *DeletionService) FinalizeDue(ctx context.Context, limit int) (int, error) {
	ids, err := s.users.DueDeletions(ctx, s.now(), limit)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		ok, err := s.Finalize(ctx, id)
		if err != nil {
			s.log.Warn("deletion: finalize failed", "user_id", id, "err", err.Error())
			continue
		}
		if ok {
			n++
		}
	}
	return n, nil
}

// SystemCheckiner checks in on behalf of an account in its grace period
// (CheckinService.SystemCheckin).
type SystemCheckiner interface {
	SystemCheckin(ctx context.Context, userID, roomID string) (model.CheckinResult, error)
}

// WithCheckin turns on the daily check-ins of AutoCheckins (spec 8).
func (s *DeletionService) WithCheckin(c SystemCheckiner) *DeletionService {
	s.checkin = c
	return s
}

// AutoCheckins checks every account in its grace period in to each room it
// sits in, once per local day, and returns how many new check-ins it made.
// A failure for one room is logged and skipped.
func (s *DeletionService) AutoCheckins(ctx context.Context) (int, error) {
	if s.checkin == nil || s.rooms == nil {
		return 0, nil
	}
	ids, err := s.users.InGrace(ctx, s.now())
	if err != nil {
		return 0, err
	}
	n := 0
	for _, id := range ids {
		rooms, err := s.rooms.ListForMember(ctx, id)
		if err != nil {
			s.log.Warn("deletion: listing rooms for check-in failed", "user_id", id, "err", err.Error())
			continue
		}
		for _, r := range rooms {
			res, err := s.checkin.SystemCheckin(ctx, id, r.ID)
			if errors.Is(err, ErrNotInGrace) {
				break // restored meanwhile
			}
			if err != nil {
				s.log.Warn("deletion: automatic check-in failed", "user_id", id, "room_id", r.ID, "err", err.Error())
				continue
			}
			if !res.Already {
				n++
			}
		}
	}
	return n, nil
}
