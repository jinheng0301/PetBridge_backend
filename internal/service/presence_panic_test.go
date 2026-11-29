package service

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

// panicStore is a PresenceStore whose sweep always panics.
type panicStore struct {
	PresenceStore
	n atomic.Int32
}

func (p *panicStore) Sweep(context.Context, time.Time) ([]string, error) {
	p.n.Add(1)
	panic("boom")
}

func TestPresence_SweeperSurvivesPanic(t *testing.T) {
	st := &panicStore{}
	p := NewPresenceService(st, NewHub(RealtimeConfig{}), nil, NopPublisher{}, RealtimeConfig{}, time.Now)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); p.RunSweeper(ctx, 5*time.Millisecond) }()
	deadline := time.Now().Add(2 * time.Second)
	for st.n.Load() < 3 {
		if time.Now().After(deadline) {
			t.Fatalf("sweep ran %d times", st.n.Load())
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
}
