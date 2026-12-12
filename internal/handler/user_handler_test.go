package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/middleware"
	"github.com/jinheng0301/petbridge/internal/platform/logger"
	"github.com/jinheng0301/petbridge/internal/platform/ratelimit"
	"github.com/jinheng0301/petbridge/internal/repository"
	"github.com/jinheng0301/petbridge/internal/server"
	"github.com/jinheng0301/petbridge/internal/service"
	"github.com/jinheng0301/petbridge/pkg/idtoken"
)

func newRouter(t *testing.T) (*gin.Engine, func(q string, args ...any)) {
	t.Helper()
	authSvc, userSvc, iss, pool := newServices(t)
	del := service.NewDeletionService(repository.NewTxManager(pool), repository.NewUserRepo(pool),
		repository.NewAccountCleanupRepo(pool), time.Now, nil)
	r := server.NewRouter(logger.New("debug", &bytes.Buffer{}), handler.NewHealthHandler(okProbe, okProbe),
		handler.NewAuthHandler(authSvc, true, idtoken.NotConfiguredVerifier{}, idtoken.NotConfiguredVerifier{}),
		handler.NewUserHandler(userSvc, middleware.Auth(iss, userSvc)).
			WithDeletion(del, middleware.AuthAllowPending(iss, userSvc)))
	exec := func(q string, args ...any) {
		if _, err := pool.Exec(bg, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	return r, exec
}

func call(r *gin.Engine, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.RemoteAddr = localAddr // dev login answers only direct local clients
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func asMap(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("body %q: %v", w.Body.String(), err)
	}
	return m
}

func devLogin(t *testing.T, r *gin.Engine, email string) (token, uid string) {
	t.Helper()
	w := call(r, "POST", "/api/v1/auth/login/dev", `{"email":"`+email+`"}`, "")
	d := asMap(t, w)["data"].(map[string]any)
	return d["access_token"].(string), d["user"].(map[string]any)["id"].(string)
}

const onboardBody = `{"native_lang":"ja","mbti":"ENFP","nickname":"Mimi","age_band":"18_plus","tz":"Asia/Tokyo"}`

func TestMe_RequiresAuth(t *testing.T) {
	r, _ := newRouter(t)
	for _, p := range [][2]string{{"GET", "/api/v1/me"}, {"POST", "/api/v1/me/onboarding"}} {
		if w := call(r, p[0], p[1], onboardBody, ""); w.Code != 401 {
			t.Errorf("%s %s: %d", p[0], p[1], w.Code)
		}
	}
}

func TestOnboarding_HTTPFlow(t *testing.T) {
	r, _ := newRouter(t)
	tok, _ := devLogin(t, r, "a@local")

	me := asMap(t, call(r, "GET", "/api/v1/me", "", tok))["data"].(map[string]any)
	if me["onboarded"] != false || me["mbti"] != nil {
		t.Fatalf("before: %v", me)
	}

	w := call(r, "POST", "/api/v1/me/onboarding", onboardBody, tok)
	if w.Code != 200 {
		t.Fatalf("onboarding: %d %s", w.Code, w.Body.String())
	}
	d := asMap(t, w)["data"].(map[string]any)
	code := d["invite_code"].(map[string]any)["code"].(string)
	if len(code) != 8 || strings.Contains(code, "-") ||
		d["pet"].(map[string]any)["type"] != "happy_shiba" ||
		d["room"].(map[string]any)["member_count"] != float64(1) ||
		d["user"].(map[string]any)["onboarded"] != true {
		t.Fatalf("data = %v", d)
	}

	me = asMap(t, call(r, "GET", "/api/v1/me", "", tok))["data"].(map[string]any)
	if me["onboarded"] != true || me["pet_type"] != "happy_shiba" || me["nickname"] != "Mimi" {
		t.Fatalf("after: %v", me)
	}
}

func TestOnboarding_ValidationErrorListsFields(t *testing.T) {
	r, _ := newRouter(t)
	tok, _ := devLogin(t, r, "a@local")
	w := call(r, "POST", "/api/v1/me/onboarding", `{"native_lang":"xx","mbti":"enfp","nickname":"","age_band":"18_plus","tz":"Local"}`, tok)
	e := asMap(t, w)["error"].(map[string]any)
	fields, _ := e["details"].(map[string]any)["fields"].([]any)
	if w.Code != 400 || e["code"] != "VALIDATION_FAILED" || len(fields) != 4 {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}

func TestOnboarding_BadBody(t *testing.T) {
	r, _ := newRouter(t)
	tok, _ := devLogin(t, r, "a@local")
	for name, body := range map[string]string{
		"not json":  "not json",
		"oversized": `{"nickname":"` + strings.Repeat("a", 70000) + `"}`,
		"wrong typ": `{"mbti":5}`,
		"empty":     "",
	} {
		w := call(r, "POST", "/api/v1/me/onboarding", body, tok)
		if w.Code != 400 {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
}

func TestDisabledUserWithValidToken(t *testing.T) {
	r, exec := newRouter(t)
	tok, uid := devLogin(t, r, "a@local")
	exec(`update users set status='banned' where id=$1`, uid)
	for _, p := range [][2]string{{"GET", "/api/v1/me"}, {"POST", "/api/v1/me/onboarding"}} {
		w := call(r, p[0], p[1], onboardBody, tok)
		e, _ := asMap(t, w)["error"].(map[string]any)
		if w.Code != 403 || e["code"] != "ACCOUNT_DISABLED" {
			t.Errorf("%s %s: %d %s", p[0], p[1], w.Code, w.Body.String())
		}
	}
}

func TestOnboarding_ContentBlocked422(t *testing.T) {
	r, _ := newRouter(t)
	tok, _ := devLogin(t, r, "a@local")
	body := strings.Replace(onboardBody, `"Mimi"`, `"bad mimi"`, 1)
	w := call(r, "POST", "/api/v1/me/onboarding", body, tok)
	if w.Code != 422 {
		t.Fatalf("onboarding: %d %s", w.Code, w.Body.String())
	}
	e := asMap(t, w)["error"].(map[string]any)
	fields, _ := e["details"].(map[string]any)["fields"].([]any)
	if e["code"] != "CONTENT_BLOCKED" || len(fields) != 1 || fields[0] != "nickname" {
		t.Fatalf("body %s", w.Body.String())
	}
}

func TestDeleteMe_Returns200(t *testing.T) {
	r, _ := newRouter(t)
	tok, _ := devLogin(t, r, "del@local")
	call(r, "POST", "/api/v1/me/onboarding", onboardBody, tok)
	w := call(r, "DELETE", "/api/v1/me", "", tok)
	if w.Code != 200 {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
	d := asMap(t, w)["data"].(map[string]any)
	until, _ := d["delete_after"].(string)
	if d["account_state"] != "pending_deletion" {
		t.Fatalf("data %v", d)
	}
	if _, err := time.Parse(time.RFC3339, until); err != nil {
		t.Fatalf("delete_after %q: %v", until, err)
	}
}

func TestMe_PendingShowsState(t *testing.T) {
	r, _ := newRouter(t)
	tok, _ := devLogin(t, r, "state@local")
	call(r, "POST", "/api/v1/me/onboarding", onboardBody, tok)
	me := asMap(t, call(r, "GET", "/api/v1/me", "", tok))["data"].(map[string]any)
	if me["account_state"] != "active" || me["delete_after"] != nil {
		t.Fatalf("active: %v", me)
	}
	call(r, "DELETE", "/api/v1/me", "", tok)
	w := call(r, "GET", "/api/v1/me", "", tok)
	me = asMap(t, w)["data"].(map[string]any)
	if w.Code != 200 || me["account_state"] != "pending_deletion" || me["delete_after"] == nil {
		t.Fatalf("pending: %d %v", w.Code, me)
	}
	w = call(r, "POST", "/api/v1/me/restore", "", tok)
	me = asMap(t, w)["data"].(map[string]any)
	if w.Code != 200 || me["account_state"] != "active" {
		t.Fatalf("restore: %d %v", w.Code, me)
	}
}

func TestOnboarding_PendingBlocked(t *testing.T) {
	r, _ := newRouter(t)
	tok, _ := devLogin(t, r, "blocked@local")
	call(r, "DELETE", "/api/v1/me", "", tok)
	w := call(r, "POST", "/api/v1/me/onboarding", onboardBody, tok)
	e, _ := asMap(t, w)["error"].(map[string]any)
	if w.Code != 403 || e["code"] != "ACCOUNT_PENDING_DELETION" {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}

// DELETE /me and POST /me/restore share one per-user limit, so a request and
// restore loop cannot keep notifying the roommates.
func TestDeletion_RequestAndRestoreShareALimit(t *testing.T) {
	authSvc, userSvc, iss, pool := newServices(t)
	del := service.NewDeletionService(repository.NewTxManager(pool), repository.NewUserRepo(pool),
		repository.NewAccountCleanupRepo(pool), time.Now, nil)
	r := server.NewRouter(logger.New("debug", &bytes.Buffer{}), handler.NewHealthHandler(okProbe, okProbe),
		handler.NewAuthHandler(authSvc, true, idtoken.NotConfiguredVerifier{}, idtoken.NotConfiguredVerifier{}),
		handler.NewUserHandler(userSvc, middleware.Auth(iss, userSvc)).
			WithDeletion(del, middleware.AuthAllowPending(iss, userSvc)).
			WithDeletionLimit(middleware.RateLimitUser(ratelimit.NewMemory(time.Now), "deletion", 3, time.Hour)))
	tok, _ := devLogin(t, r, "del-limit@local")
	call(r, "POST", "/api/v1/me/onboarding", onboardBody, tok)
	for i, p := range []string{"DELETE /api/v1/me", "POST /api/v1/me/restore", "DELETE /api/v1/me"} {
		m, path, _ := strings.Cut(p, " ")
		if w := call(r, m, path, "", tok); w.Code != 200 {
			t.Fatalf("call %d %s: %d %s", i+1, p, w.Code, w.Body.String())
		}
	}
	w := call(r, "POST", "/api/v1/me/restore", "", tok)
	e, _ := asMap(t, w)["error"].(map[string]any)
	if w.Code != 429 || e["code"] != "RATE_LIMITED" || w.Header().Get("Retry-After") == "" {
		t.Fatalf("4th call: %d %s", w.Code, w.Body.String())
	}
	// GET /me is not limited: the app still learns the account state.
	if w := call(r, "GET", "/api/v1/me", "", tok); w.Code != 200 {
		t.Fatalf("GET /me: %d", w.Code)
	}
}
