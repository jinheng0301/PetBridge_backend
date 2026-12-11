package service

import (
	"context"
	"fmt"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
)

// InboxService reads and marks the caller's inbox (notice replies spec 5.6).
type InboxService struct {
	store InboxStore
	now   func() time.Time
}

func NewInboxService(store InboxStore, now func() time.Time) *InboxService {
	return &InboxService{store: store, now: now}
}

// List returns one page, newest update first; before is the previous page's last id.
func (s *InboxService) List(ctx context.Context, userID, before string, limit int) (model.InboxPage, error) {
	switch {
	case before != "" && !isUUID(before):
		return model.InboxPage{}, &ValidationError{Fields: []string{"before"}}
	case limit < 0 || limit > model.MaxPageLimit:
		return model.InboxPage{}, &ValidationError{Fields: []string{"limit"}}
	case limit == 0:
		limit = model.DefaultPageLimit
	}
	items, more, err := s.store.List(ctx, userID, before, limit)
	if err != nil {
		return model.InboxPage{}, fmt.Errorf("list inbox: %w", err)
	}
	if items == nil {
		items = []model.InboxItem{}
	}
	return model.InboxPage{Items: items, HasMore: more}, nil
}

func (s *InboxService) HasUnread(ctx context.Context, userID string) (bool, error) {
	return s.store.HasUnread(ctx, userID)
}

// MarkRead is idempotent and silent about ids that are not the caller's.
func (s *InboxService) MarkRead(ctx context.Context, userID, id string) error {
	return s.store.MarkRead(ctx, userID, id, s.now())
}

func (s *InboxService) MarkAllRead(ctx context.Context, userID string) error {
	return s.store.MarkAllRead(ctx, userID, s.now())
}
