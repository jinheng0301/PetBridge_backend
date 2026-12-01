package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/middleware"
	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/logger"
	"github.com/jinheng0301/petbridge/internal/platform/ratelimit"
	"github.com/jinheng0301/petbridge/internal/repository"
	"github.com/jinheng0301/petbridge/internal/server"
	"github.com/jinheng0301/petbridge/internal/service"
	"github.com/jinheng0301/petbridge/pkg/idtoken"
)

// newExportRouter is newRouter plus GET /me/export served by exp (nil = the real service).
func newExportRouter(t *testing.T, exp handler.ExportWriter) (*gin.Engine, func(q string, args ...any)) {
	t.Helper()
	return newExportRouterGated(t, exp, nil)
}

// newExportRouterGated is newExportRouter with gate in front of the export's rate limit.
func newExportRouterGated(t *testing.T, exp handler.ExportWriter, gate gin.HandlerFunc) (*gin.Engine, func(q string, args ...any)) {
	t.Helper()
	authSvc, userSvc, iss, pool := newServices(t)
	del := service.NewDeletionService(repository.NewTxManager(pool), repository.NewUserRepo(pool),
		repository.NewAccountCleanupRepo(pool), time.Now, nil)
	if exp == nil {
		exp = service.NewExportService(repository.NewTxManager(pool), repository.NewExportRepo(pool), time.Now)
	}
	limit := middleware.RateLimitUserReason(ratelimit.NewMemory(time.Now), "export", "export_hourly", 3, time.Hour)
	r := server.NewRouter(logger.New("debug", &bytes.Buffer{}), handler.NewHealthHandler(okProbe, okProbe),
		handler.NewAuthHandler(authSvc, true, idtoken.NotConfiguredVerifier{}, idtoken.NotConfiguredVerifier{}),
		handler.NewUserHandler(userSvc, middleware.Auth(iss, userSvc)).
			WithDeletion(del, middleware.AuthAllowPending(iss, userSvc)).
			WithExport(exp, limit, 60*time.Second).WithExportGate(gate))
	exec := func(q string, args ...any) {
		if _, err := pool.Exec(bg, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	return r, exec
}

func TestExport_ReturnsAttachment(t *testing.T) {
	r, _ := newExportRouter(t, nil)
	tok, uid := devLogin(t, r, "exp@local")
	call(r, "POST", "/api/v1/me/onboarding", onboardBody, tok)
	w := call(r, "GET", "/api/v1/me/export", "", tok)
	if w.Code != 200 {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type %q", ct)
	}
	if cd := w.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, `attachment; filename="petbridge-export-`) {
		t.Fatalf("Content-Disposition %q", cd)
	}
	m := asMap(t, w)
	acct, _ := m["account"].(map[string]any)
	if m["schema_version"] != float64(1) || acct["user_id"] != uid || acct["nickname"] != "Mimi" {
		t.Fatalf("export %v", m)
	}
	if _, wrapped := m["data"]; wrapped {
		t.Fatal("the file must not be wrapped in data")
	}
}

func TestExport_PendingAllowed(t *testing.T) {
	r, _ := newExportRouter(t, nil)
	tok, _ := devLogin(t, r, "exp-pending@local")
	call(r, "POST", "/api/v1/me/onboarding", onboardBody, tok)
	call(r, "DELETE", "/api/v1/me", "", tok)
	if w := call(r, "GET", "/api/v1/me/export", "", tok); w.Code != 200 {
		t.Fatalf("pending: %d %s", w.Code, w.Body.String())
	}
}

func TestExport_BannedForbidden(t *testing.T) {
	r, exec := newExportRouter(t, nil)
	tok, uid := devLogin(t, r, "exp-banned@local")
	exec(`update users set status='banned' where id=$1`, uid)
	w := call(r, "GET", "/api/v1/me/export", "", tok)
	if w.Code != 403 || !strings.Contains(w.Body.String(), "ACCOUNT_DISABLED") {
		t.Fatalf("banned: %d %s", w.Code, w.Body.String())
	}
}

func TestExport_RateLimited(t *testing.T) {
	r, _ := newExportRouter(t, nil)
	tok, _ := devLogin(t, r, "exp-limit@local")
	for i := 0; i < 3; i++ {
		if w := call(r, "GET", "/api/v1/me/export", "", tok); w.Code != 200 {
			t.Fatalf("call %d: %d", i+1, w.Code)
		}
	}
	w := call(r, "GET", "/api/v1/me/export", "", tok)
	e, _ := asMap(t, w)["error"].(map[string]any)
	d, _ := e["details"].(map[string]any)
	if w.Code != 429 || e["code"] != "RATE_LIMITED" || d["reason"] != "export_hourly" {
		t.Fatalf("4th call: %d %s", w.Code, w.Body.String())
	}
}

// halfWriter writes the start of a file, then fails.
type halfWriter struct{ early bool }

func (h halfWriter) Write(_ context.Context, _ string, w io.Writer) (bool, error) {
	if h.early {
		return false, model.ErrNotFound
	}
	_, _ = w.Write([]byte(`{"schema_version":1,"messages_received":[` + strings.Repeat(`{"id":"x"},`, 20000)))
	return true, errors.New("statement timeout")
}

func TestExport_MidStreamFailureAborts(t *testing.T) {
	r, _ := newExportRouter(t, halfWriter{})
	tok, _ := devLogin(t, r, "exp-half@local")
	srv := httptest.NewServer(r)
	defer srv.Close()
	req, _ := http.NewRequest("GET", srv.URL+"/api/v1/me/export", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	// The client's rule: a transfer error or a body that is not one whole JSON
	// value means the export failed. The cut may land right after an element's
	// closing brace, so the last character proves nothing.
	body, err := io.ReadAll(res.Body)
	if err == nil && json.Valid(body) {
		t.Fatalf("a failed export arrived looking complete (%d bytes)", len(body))
	}
}

func TestExport_EarlyFailureIsAnErrorEnvelope(t *testing.T) {
	r, _ := newExportRouter(t, halfWriter{early: true})
	tok, _ := devLogin(t, r, "exp-early@local")
	w := call(r, "GET", "/api/v1/me/export", "", tok)
	if w.Code < 400 || !strings.Contains(w.Body.String(), `"error"`) || w.Header().Get("Content-Disposition") != "" {
		t.Fatalf("early failure: %d %v %s", w.Code, w.Header(), w.Body.String())
	}
}

// heldWriter blocks every export until release is closed.
type heldWriter struct {
	started chan struct{}
	release chan struct{}
}

func (h heldWriter) Write(_ context.Context, _ string, w io.Writer) (bool, error) {
	h.started <- struct{}{}
	<-h.release
	_, err := w.Write([]byte("{}\n"))
	return true, err
}

// A full gate answers 503 at once, and the refused call does not use up the
// hourly allowance.
func TestExport_GateBoundsConcurrentExports(t *testing.T) {
	hw := heldWriter{started: make(chan struct{}, 1), release: make(chan struct{})}
	r, _ := newExportRouterGated(t, hw, middleware.InFlight(1, 0, nil))
	tokA, _ := devLogin(t, r, "exp-gate-a@local")
	tokB, _ := devLogin(t, r, "exp-gate-b@local")
	done := make(chan int)
	go func() { done <- call(r, "GET", "/api/v1/me/export", "", tokA).Code }()
	<-hw.started
	for i := 0; i < 4; i++ {
		w := call(r, "GET", "/api/v1/me/export", "", tokB)
		if w.Code != 503 || w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), "NOT_READY") {
			t.Fatalf("while full, call %d: %d %s", i+1, w.Code, w.Body.String())
		}
	}
	close(hw.release)
	if code := <-done; code != 200 {
		t.Fatalf("held export: %d", code)
	}
	go func() {
		for range hw.started {
		}
	}()
	for i := 0; i < 3; i++ {
		if w := call(r, "GET", "/api/v1/me/export", "", tokB); w.Code != 200 {
			t.Fatalf("after release, call %d: %d %s", i+1, w.Code, w.Body.String())
		}
	}
	close(hw.started)
}
