package service

import (
	"context"
	"errors"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
)

// CodeService answers "my codes" queries.
type CodeService struct {
	codes   InviteCodeStore
	rooms   RoomStore       // set by WithShare
	members RoomMemberStore // set by WithShare
	users   UserStore       // set by WithShare
	now     func() time.Time
}

// WithShare enables ShareCard.
func (s *CodeService) WithShare(rooms RoomStore, members RoomMemberStore, users UserStore) *CodeService {
	s.rooms, s.members, s.users = rooms, members, users
	return s
}

func NewCodeService(codes InviteCodeStore, now func() time.Time) *CodeService {
	return &CodeService{codes: codes, now: now}
}

// List returns the user's codes newest first with the effective status; never nil.
func (s *CodeService) List(ctx context.Context, userID string) ([]model.CodeListItem, error) {
	items, err := s.codes.ListForUser(ctx, userID, s.now())
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []model.CodeListItem{}
	}
	return items, nil
}

// ShareCard is the poster data for one of userID's own codes (B7a spec 10).
// A code that does not exist or belongs to someone else is ErrCodeNotFound,
// so the answer never tells whether a code exists.
func (s *CodeService) ShareCard(ctx context.Context, userID, code string) (model.ShareCard, error) {
	c, err := s.codes.GetByCode(ctx, code)
	if errors.Is(err, model.ErrNotFound) || (err == nil && (c.IssuedTo == nil || *c.IssuedTo != userID)) {
		return model.ShareCard{}, ErrCodeNotFound
	}
	if err != nil {
		return model.ShareCard{}, err
	}
	status := c.Status
	if status == "unused" && !c.ExpiresAt.After(s.now()) {
		status = "expired"
	}
	room, err := s.rooms.Peek(ctx, c.RoomID)
	if err != nil {
		return model.ShareCard{}, err
	}
	members, err := s.members.ListMembers(ctx, c.RoomID)
	if err != nil {
		return model.ShareCard{}, err
	}
	prof, _, err := s.users.LoadProfile(ctx, userID, false)
	if err != nil {
		return model.ShareCard{}, err
	}
	card := model.ShareCard{Code: c.Code, Status: status, ExpiresAt: c.ExpiresAt, PetType: prof.PetType,
		MemberCount: room.MemberCount, Capacity: room.Capacity, MemberPets: []string{}}
	for _, m := range members {
		if m.PetType != nil {
			card.MemberPets = append(card.MemberPets, *m.PetType)
		}
	}
	return card, nil
}
