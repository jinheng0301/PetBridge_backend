package service

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/platform/ratelimit"
)

// countingTx counts the transactions that start.
type countingTx struct {
	TxRunner
	n atomic.Int32
}

func (c *countingTx) WithTx(ctx context.Context, fn func(context.Context) error) error {
	c.n.Add(1)
	return c.TxRunner.WithTx(ctx, fn)
}

// Submitting wrong codes in parallel must not get past the cooldown check all
// at once: at most the per-minute limit reaches the database.
func TestJoin_ParallelWrongCodes(t *testing.T) {
	e := newJoinEnv(t)
	u := e.user(t, "guesser@local", "18_plus")
	e.svc.guard = ratelimit.NewJoinGuard(ratelimit.NewMemory(time.Now))
	tx := &countingTx{TxRunner: e.svc.tx}
	e.svc.tx = tx
	var limited atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := e.svc.Join(context.Background(), u, testIP, "ZZZZZZZZ")
			var rl *RateLimitedError
			if errors.As(err, &rl) {
				limited.Add(1)
			}
		}()
	}
	wg.Wait()
	if tx.n.Load() > 10 || limited.Load() < 85 {
		t.Fatalf("transactions = %d (want at most 10), rate limited = %d", tx.n.Load(), limited.Load())
	}
}

func TestJoin_CooldownDoesNotSpendLimits(t *testing.T) {
	e := newJoinEnv(t)
	u := e.user(t, "cooling@local", "18_plus")
	m := ratelimit.NewMemory(time.Now)
	g := ratelimit.NewJoinGuard(m)
	for i := 0; i < 5; i++ {
		g.RecordFailure(context.Background(), u, testIP)
	}
	e.svc.guard = g
	before := m.Len()
	for i := 0; i < 20; i++ {
		_, err := e.svc.Join(context.Background(), u, testIP, "ZZZZZZZZ")
		var cd *CooldownError
		if !errors.As(err, &cd) {
			t.Fatalf("err = %v, want CooldownError", err)
		}
	}
	if m.Len() != before {
		t.Fatalf("%d new counters while cooling down", m.Len()-before)
	}
}
