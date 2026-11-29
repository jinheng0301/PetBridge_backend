package idtoken

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// While one login fetches the keys from a slow Google, the others must give up
// with their own deadline instead of queueing on the fetch.
func TestGoogle_WaitersHonourTheirDeadline(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{}, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		select {
		case <-release:
		case <-r.Context().Done():
		}
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	defer close(release)
	key := newKey(t)
	tok := signRS(t, key, "k1", validClaims())
	v := NewGoogleVerifier(testClientID, WithJWKSURL(srv.URL), WithHTTPClient(srv.Client()),
		WithClock(func() time.Time { return testNow }))
	lead, stop := context.WithCancel(context.Background())
	defer stop()
	go func() { _, _ = v.Verify(lead, tok) }()
	<-started

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := v.Verify(ctx, tok)
	if d := time.Since(start); !errors.Is(err, ErrUnavailable) || d > time.Second {
		t.Fatalf("err = %v after %v, want ErrUnavailable at the deadline", err, d)
	}
}

// A failed fetch is not repeated by everyone who was waiting for it.
func TestGoogle_FailedFetchIsShared(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		time.Sleep(50 * time.Millisecond)
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	key := newKey(t)
	tok := signRS(t, key, "k1", validClaims())
	var mu sync.Mutex
	now := testNow
	v := NewGoogleVerifier(testClientID, WithJWKSURL(srv.URL), WithHTTPClient(srv.Client()),
		WithClock(func() time.Time { mu.Lock(); defer mu.Unlock(); return now }))
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := v.Verify(context.Background(), tok); !errors.Is(err, ErrUnavailable) {
				t.Errorf("err = %v", err)
			}
		}()
	}
	wg.Wait()
	if n := hits.Load(); n != 1 {
		t.Fatalf("fetched %d times, want 1", n)
	}
	mu.Lock()
	now = now.Add(fetchRetryAfter)
	mu.Unlock()
	_, _ = v.Verify(context.Background(), tok)
	if n := hits.Load(); n != 2 {
		t.Fatalf("fetched %d times after the pause, want 2", n)
	}
}

// A caller that hangs up mid-fetch says nothing about Google.
func TestGoogle_CancelledFetchIsNotRemembered(t *testing.T) {
	key := newKey(t)
	s := newJWKSServer(t, func(int32) []jwkKey { return []jwkKey{{"k1", &key.PublicKey}} })
	v := newVerifier(s)
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	tok := signRS(t, key, "k1", validClaims())
	if _, err := v.Verify(gone, tok); err == nil {
		t.Fatal("want an error for a cancelled caller")
	}
	if _, err := v.Verify(context.Background(), tok); err != nil {
		t.Fatalf("next login: %v", err)
	}
}
