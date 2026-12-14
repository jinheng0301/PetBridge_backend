package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jinheng0301/petbridge/internal/model"
)

// maxReactionIDs bounds one counts request (notice replies spec 5.4).
const maxReactionIDs = 100

// ReactionService puts emoji reactions on room notices (notice replies spec 5.4).
type ReactionService struct {
	members RoomMemberStore
	msgs    MessageStore
	store   ReactionStore
	blocks  BlockStore
	pub     Publisher
	notify  Notifier
	log     *slog.Logger
}

func NewReactionService(members RoomMemberStore, msgs MessageStore, store ReactionStore, blocks BlockStore,
	pub Publisher, log *slog.Logger) *ReactionService {
	return &ReactionService{members: members, msgs: msgs, store: store, blocks: blocks, pub: pub, notify: NopNotifier{}, log: log}
}

// WithNotifier tells n about every new reaction (the poster's inbox).
func (s *ReactionService) WithNotifier(n Notifier) *ReactionService {
	s.notify = n
	return s
}

// React adds (on) or removes userID's emoji on a top-level notice of roomID.
// Both are idempotent; only a change is announced.
func (s *ReactionService) React(ctx context.Context, userID, roomID, messageID, emoji string, on bool) error {
	if !model.IsReaction(emoji) {
		return &ValidationError{Fields: []string{"emoji"}}
	}
	if err := s.seated(ctx, roomID, userID); err != nil {
		return err
	}
	pi, err := s.msgs.ParentOf(ctx, messageID, userID)
	if errors.Is(err, model.ErrNotFound) {
		return ErrMessageNotFound
	}
	if err != nil {
		return fmt.Errorf("reaction target: %w", err)
	}
	if pi.RoomID != roomID {
		return ErrMessageNotFound
	}
	if pi.Scope != model.ScopeRoom || pi.ParentID != nil {
		return &ValidationError{Fields: []string{"message_id"}}
	}
	if pi.ModStatus == model.ModBlock {
		return ErrMessageNotFound
	}
	op, store := "add", s.store.Add
	if !on {
		op, store = "remove", s.store.Remove
	}
	changed, err := store(ctx, messageID, userID, emoji)
	if err != nil {
		return fmt.Errorf("%s reaction: %w", op, err)
	}
	if !changed {
		return nil
	}
	s.announce(ctx, roomID, messageID, userID, emoji, op)
	if on && pi.SenderID != userID {
		// A poster who has left the room is not told: they can no longer open it.
		if here, err := s.members.IsActiveMember(ctx, roomID, pi.SenderID); err != nil {
			s.log.Warn("reaction: poster member check failed", "err", err.Error())
		} else if here {
			s.notify.Reacted(ctx, roomID, messageID, userID, pi.SenderID)
		}
	}
	return nil
}

// Counts returns the viewer's reaction counts for up to maxReactionIDs notices.
func (s *ReactionService) Counts(ctx context.Context, userID, roomID string, ids []string) (map[string][]model.ReactionCount, error) {
	if len(ids) > maxReactionIDs {
		return nil, &ValidationError{Fields: []string{"ids"}}
	}
	if err := s.seated(ctx, roomID, userID); err != nil {
		return nil, err
	}
	out, err := s.store.Counts(ctx, strings.ToLower(roomID), userID, ids)
	if err != nil {
		return nil, fmt.Errorf("reaction counts: %w", err)
	}
	return out, nil
}

func (s *ReactionService) seated(ctx context.Context, roomID, userID string) error {
	if !isUUID(roomID) {
		return ErrRoomNotFound
	}
	ok, err := s.members.IsActiveMember(ctx, roomID, userID)
	if err != nil {
		return fmt.Errorf("member check: %w", err)
	}
	if !ok {
		return ErrRoomNotFound
	}
	return nil
}

// announce sends notice.reaction to the seated members with no block either
// way with the actor. A failed lookup only costs the live update.
func (s *ReactionService) announce(ctx context.Context, roomID, messageID, actorID, emoji, op string) {
	rs, err := s.msgs.ActiveRecipients(ctx, roomID)
	if err != nil {
		s.log.Warn("reaction: recipients lookup failed", "err", err.Error())
		return
	}
	var ids []string
	for _, r := range rs {
		if r.UserID != actorID {
			ids = append(ids, r.UserID)
		}
	}
	blocked, err := s.blocks.BlockedAmong(ctx, actorID, ids)
	if err != nil {
		s.log.Warn("reaction: block lookup failed", "err", err.Error())
		return
	}
	to := []string{actorID}
	for _, id := range ids {
		if !blocked[id] {
			to = append(to, id)
		}
	}
	s.pub.Publish(ctx, Event{Type: EventNoticeReaction, Kind: KindTransient, RoomID: roomID, To: to,
		Data: map[string]any{"room_id": roomID, "message_id": messageID, "emoji": emoji, "user_id": actorID, "op": op}})
}
