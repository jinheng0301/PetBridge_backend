package handler_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/platform/db"
	"github.com/jinheng0301/petbridge/internal/platform/db/dbtest"
)

func failWith(ctx context.Context, err error) (*httptest.ResponseRecorder, *gin.Context) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	handler.FailInternal(c, err)
	c.Writer.WriteHeaderNow()
	return w, c
}

func TestFailInternal(t *testing.T) {
	for _, err := range []error{
		&pgconn.PgError{Code: "57014"}, &pgconn.PgError{Code: "55P03"},
		fmt.Errorf("load: %w", context.DeadlineExceeded),
	} {
		w, c := failWith(bg, err)
		if w.Code != 503 || w.Header().Get("Retry-After") != "3" || !strings.Contains(w.Body.String(), `"NOT_READY"`) {
			t.Errorf("%v: %d %q %s", err, w.Code, w.Header().Get("Retry-After"), w.Body.String())
		}
		if len(c.Errors) != 1 {
			t.Errorf("%v: cause not logged", err)
		}
	}

	w, c := failWith(bg, errors.New("secret detail"))
	if w.Code != 500 || !strings.Contains(w.Body.String(), `"INTERNAL"`) || strings.Contains(w.Body.String(), "secret") || len(c.Errors) != 1 {
		t.Errorf("plain error: %d %s %v", w.Code, w.Body.String(), c.Errors)
	}

	gone, cancel := context.WithCancel(bg)
	cancel()
	w, c = failWith(gone, fmt.Errorf("query: %w", context.Canceled))
	if w.Code != 499 || w.Body.Len() != 0 || len(c.Errors) != 0 || !c.IsAborted() {
		t.Errorf("client gone: %d %q %v", w.Code, w.Body.String(), c.Errors)
	}

	// A cancellation that is not the client's is a bug and must be logged.
	w, c = failWith(bg, context.Canceled)
	if w.Code != 500 || len(c.Errors) != 1 {
		t.Errorf("internal cancellation: %d %v", w.Code, c.Errors)
	}
}

// resetService is dbtest.Reset with the production pool and its timeouts.
func resetService(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbtest.Reset(t)
	pool, err := db.OpenService(bg, dbtest.URL())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// newServiceApp is newApp on the production pool.
func newServiceApp(t *testing.T) *app {
	t.Helper()
	old := resetPool
	resetPool = resetService
	t.Cleanup(func() { resetPool = old })
	return newApp(t, nil)
}

func TestLockTimeout_Is503(t *testing.T) {
	a := newServiceApp(t)
	o := a.onboarded(t, "o@local", "18_plus")
	b := a.onboarded(t, "b@local", "18_plus")
	if w := a.join(b, o.code); w.Code != 200 {
		t.Fatalf("join: %d %s", w.Code, w.Body.String())
	}
	tx, err := a.pool.Begin(bg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(bg, `select 1 from rooms where id=$1 for update`, o.roomID); err != nil {
		t.Fatal(err)
	}
	leave := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/rooms/"+o.roomID+"/leave", nil)
		req.Header.Set("Authorization", "Bearer "+b.token)
		w := httptest.NewRecorder()
		a.r.ServeHTTP(w, req)
		return w
	}
	start := time.Now()
	w := leave()
	if w.Code != 503 || time.Since(start) > 5*time.Second || w.Header().Get("Retry-After") != "3" {
		t.Fatalf("while locked: %d after %v: %s", w.Code, time.Since(start), w.Body.String())
	}
	if err := tx.Rollback(bg); err != nil {
		t.Fatal(err)
	}
	if w := leave(); w.Code >= 300 {
		t.Fatalf("after release: %d %s", w.Code, w.Body.String())
	}
}
