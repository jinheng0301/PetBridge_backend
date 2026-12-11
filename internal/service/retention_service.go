package service

import (
	"context"
	"time"
)

// RetentionPeriod is how long messages and reviewed moderation flags are kept (B7b spec 10).
const RetentionPeriod = 30 * 24 * time.Hour

const (
	purgeBatch      = 1000
	purgeMaxBatches = 20 // per table per round, so one round never runs long
)

// MessagePurger deletes old messages (MessageRepo.PurgeBefore).
type MessagePurger interface {
	PurgeBefore(ctx context.Context, before time.Time, batch int) (int, error)
}

// ModFlagPurger deletes old reviewed flags (ModFlagRepo.PurgeReviewedBefore).
type ModFlagPurger interface {
	PurgeReviewedBefore(ctx context.Context, before time.Time, batch int) (int, error)
}

// RetentionService purges what is past RetentionPeriod.
type RetentionService struct {
	msgs  MessagePurger
	flags ModFlagPurger
	inbox MessagePurger // nil: the inbox is not purged
	now   func() time.Time
}

// WithInbox also purges inbox items last updated over RetentionPeriod ago
// (notice replies spec 5.5); InboxRepo.PurgeBefore fits MessagePurger.
func (s *RetentionService) WithInbox(p MessagePurger) *RetentionService {
	s.inbox = p
	return s
}

// PurgeInbox deletes old inbox items in batches.
func (s *RetentionService) PurgeInbox(ctx context.Context) (int, error) {
	if s.inbox == nil {
		return 0, nil
	}
	return purge(ctx, s.now().Add(-RetentionPeriod), s.inbox.PurgeBefore)
}

func NewRetentionService(msgs MessagePurger, flags ModFlagPurger, now func() time.Time) *RetentionService {
	return &RetentionService{msgs: msgs, flags: flags, now: now}
}

// PurgeMessages deletes old messages in batches and returns how many went.
func (s *RetentionService) PurgeMessages(ctx context.Context) (int, error) {
	return purge(ctx, s.now().Add(-RetentionPeriod), s.msgs.PurgeBefore)
}

// PurgeModFlags deletes old reviewed flags in batches.
func (s *RetentionService) PurgeModFlags(ctx context.Context) (int, error) {
	return purge(ctx, s.now().Add(-RetentionPeriod), s.flags.PurgeReviewedBefore)
}

// purge runs up to purgeMaxBatches batches and stops at the first short one.
func purge(ctx context.Context, before time.Time, batch func(context.Context, time.Time, int) (int, error)) (int, error) {
	total := 0
	for i := 0; i < purgeMaxBatches; i++ {
		n, err := batch(ctx, before, purgeBatch)
		total += n
		if err != nil || n < purgeBatch {
			return total, err
		}
	}
	return total, nil
}
