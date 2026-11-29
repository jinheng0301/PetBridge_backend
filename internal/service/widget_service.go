package service

import (
	"context"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
)

// PresenceStatus answers whether a user is online (PresenceService implements it).
type PresenceStatus interface {
	Status(ctx context.Context, userID string) string
}

// WidgetService builds the desktop Widget's snapshot (B7a spec 8.2).
type WidgetService struct {
	users    UserStore
	rooms    RoomStore
	msgs     MessageStore
	presence PresenceStatus
	now      func() time.Time
}

func NewWidgetService(users UserStore, rooms RoomStore, msgs MessageStore, presence PresenceStatus,
	now func() time.Time) *WidgetService {
	return &WidgetService{users: users, rooms: rooms, msgs: msgs, presence: presence, now: now}
}

// Snapshot lists the rooms userID sits in (own room first) with the other
// members and the newest letter's sender and time; never a letter's text.
func (s *WidgetService) Snapshot(ctx context.Context, userID string) (model.WidgetSnapshot, error) {
	prof, _, err := s.users.LoadProfile(ctx, userID, false)
	if err != nil {
		return model.WidgetSnapshot{}, err
	}
	rooms, err := s.rooms.ListForMember(ctx, userID)
	if err != nil {
		return model.WidgetSnapshot{}, err
	}
	snap := model.WidgetSnapshot{GeneratedAt: s.now(), Me: model.WidgetMe{PetType: prof.PetType}, Rooms: []model.WidgetRoom{}}
	for _, r := range rooms {
		wr := model.WidgetRoom{RoomID: r.ID, IsOwn: r.IsOwner, Members: []model.WidgetMember{}}
		for _, m := range r.Members {
			if m.UserID == userID {
				continue
			}
			wr.Members = append(wr.Members, model.WidgetMember{UserID: m.UserID, Nickname: m.Nickname, PetType: m.PetType,
				Presence: s.presence.Status(ctx, m.UserID)})
		}
		if wr.LatestLetter, err = s.msgs.LatestLetter(ctx, r.ID, userID); err != nil {
			return model.WidgetSnapshot{}, err
		}
		snap.Rooms = append(snap.Rooms, wr)
	}
	return snap, nil
}
