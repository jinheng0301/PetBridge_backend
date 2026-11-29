// Package pushstore keeps the push rules' Redis keys: the 5-minute merge
// window, the once-a-day check-in reminder, the daily count and the widget
// refresh window (B7a spec 6.3, 8.1). Build the client with platform/redis so
// calls fail within its timeouts; callers treat errors as "let it through".
package pushstore

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const (
	mergeTTL  = 300 * time.Second
	dayTTL    = 93600 * time.Second // 26 hours: covers one local day in any zone
	widgetTTL = 300 * time.Second
	gatedTTL  = 10 * time.Minute // as long as asynq keeps the task
)

// Store implements service.PushGate.
type Store struct {
	c      *goredis.Client
	prefix string
}

// New builds the store; prefix goes in front of every key (tests isolate their keys with it).
func New(rdb *goredis.Client, prefix string) *Store { return &Store{c: rdb, prefix: prefix} }

func (s *Store) Merge(ctx context.Context, userID, roomID string) (bool, error) {
	return s.c.SetNX(ctx, s.prefix+"push:merge:"+userID+":"+roomID, 1, mergeTTL).Result()
}

func (s *Store) NudgeOnce(ctx context.Context, userID, roomID, localDay string) (bool, error) {
	return s.c.SetNX(ctx, s.prefix+"push:nudge:"+userID+":"+roomID+":"+localDay, 1, dayTTL).Result()
}

// CountDaily increments and, in the same round trip, sets the expiry only
// when the key has none, so a lost EXPIRE can never leave a key forever.
func (s *Store) CountDaily(ctx context.Context, userID, localDay string) (int64, error) {
	k := s.prefix + "push:daily:" + userID + ":" + localDay
	var incr *goredis.IntCmd
	_, err := s.c.TxPipelined(ctx, func(p goredis.Pipeliner) error {
		incr = p.Incr(ctx, k)
		p.ExpireNX(ctx, k, dayTTL)
		return nil
	})
	if err != nil {
		return 0, err
	}
	return incr.Val(), nil
}

func (s *Store) MarkGated(ctx context.Context, taskID string) error {
	return s.c.Set(ctx, s.prefix+"push:gated:"+taskID, 1, gatedTTL).Err()
}

func (s *Store) Gated(ctx context.Context, taskID string) (bool, error) {
	n, err := s.c.Exists(ctx, s.prefix+"push:gated:"+taskID).Result()
	return n > 0, err
}

func (s *Store) WidgetWindow(ctx context.Context, userID, roomID string, now time.Time) (bool, time.Time, error) {
	k := s.prefix + "push:widget:" + userID + ":" + roomID
	first, err := s.c.SetNX(ctx, k, 1, widgetTTL).Result()
	if err != nil || first {
		return first, time.Time{}, err
	}
	pttl, err := s.c.PTTL(ctx, k).Result()
	if err != nil {
		return false, time.Time{}, err
	}
	if pttl < 0 { // expired between the two calls: the window closes now
		pttl = 0
	}
	return false, now.Add(pttl), nil
}
