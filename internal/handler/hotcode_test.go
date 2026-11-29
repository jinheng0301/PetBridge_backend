package handler_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/platform/ratelimit"
)

// noLimits is a Counter under which nothing is ever over a limit.
type noLimits struct{}

func (noLimits) Incr(context.Context, string, time.Duration) (ratelimit.Hit, error) {
	return ratelimit.Hit{Count: 1, Resets: time.Minute}, nil
}
func (noLimits) SetFlag(context.Context, string, time.Duration) error   { return nil }
func (noLimits) FlagTTL(context.Context, string) (time.Duration, error) { return 0, nil }
func (noLimits) Delete(context.Context, string) error                   { return nil }

// from is call with the caller's own address.
func (a *app) from(addr, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = addr
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	a.r.ServeHTTP(w, req)
	return w
}

// Many users submit one code whose row is locked. They queue for the lock, but
// must not take every database connection while they do.
func TestJoinLimit_HotCodeLeavesPoolFree(t *testing.T) {
	old := resetPool
	resetPool = resetService
	t.Cleanup(func() { resetPool = old })
	a := newApp(t, noLimits{})
	owner := a.onboarded(t, "owner@local", "18_plus")
	bystander := a.onboarded(t, "bystander@local", "18_plus")
	const n = 60
	joiners := make([]member, n)
	for i := range joiners {
		joiners[i] = a.onboarded(t, fmt.Sprintf("j%d@local", i), "18_plus")
	}

	tx, err := a.pool.Begin(bg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(bg, `select 1 from invite_codes where code=$1 for update`, owner.code); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]string{"code": owner.code})
	codes := make([]int, n)
	var wg sync.WaitGroup
	for i, j := range joiners {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = a.from(fmt.Sprintf("198.51.100.%d:1", i+1), http.MethodPost, "/api/v1/rooms/join", string(body), j.token).Code
		}()
	}
	time.Sleep(300 * time.Millisecond) // the joiners are queueing
	for end := time.Now().Add(time.Second); time.Now().Before(end); {
		start := time.Now()
		w := a.from("203.0.113.1:1", http.MethodGet, "/api/v1/me", "", bystander.token)
		if d := time.Since(start); w.Code != 200 || d > 500*time.Millisecond {
			t.Errorf("bystander: %d after %v", w.Code, d)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err := tx.Rollback(bg); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	won := 0
	for i, c := range codes {
		switch c {
		case 200:
			won++
		case 404, 409, 503:
		default:
			t.Errorf("joiner %d: %d", i, c)
		}
	}
	if won != 1 {
		t.Errorf("%d joiners used one code", won)
	}
}
