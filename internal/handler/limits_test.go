package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/middleware"
	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/ratelimit"
	"github.com/jinheng0301/petbridge/pkg/idtoken"
)

func post(r http.Handler, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return w
}

// An empty token is refused before the (nil) service is reached, and still
// counts towards the limit.
func TestAuth_RefreshAndLogoutShareALimit(t *testing.T) {
	counter := ratelimit.NewMemory(time.Now)
	r := gin.New()
	handler.NewAuthHandler(nil, false, idtoken.NotConfiguredVerifier{}, idtoken.NotConfiguredVerifier{}).
		WithRefreshLimit(middleware.RateLimitIP(counter, "refresh", 60, time.Minute)).
		Routes(r.Group("/api/v1"))
	for i := 1; i <= 60; i++ {
		path := "/api/v1/auth/refresh"
		if i%2 == 0 {
			path = "/api/v1/auth/logout"
		}
		if w := post(r, path, `{"refresh_token":""}`); w.Code != http.StatusBadRequest {
			t.Fatalf("request %d = %d", i, w.Code)
		}
	}
	for _, path := range []string{"/api/v1/auth/refresh", "/api/v1/auth/logout"} {
		w := post(r, path, `{"refresh_token":""}`)
		if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
			t.Errorf("%s after 60 = %d, Retry-After %q", path, w.Code, w.Header().Get("Retry-After"))
		}
	}
	if w := post(r, "/api/v1/auth/login/google", `{}`); w.Code == http.StatusTooManyRequests {
		t.Error("login shares the refresh limit")
	}
}

// The list limit sits on GET only.
func TestChat_ListLimit(t *testing.T) {
	counter := ratelimit.NewMemory(time.Now)
	r := gin.New()
	authn := func(c *gin.Context) { c.Set(model.CtxUserID, "u1") }
	handler.NewChatHandler(nil, authn).
		WithListLimit(middleware.RateLimitUser(counter, "msglist", 120, time.Minute)).
		Routes(r.Group("/api/v1"))
	get := func() int {
		w := httptest.NewRecorder()
		// limit=x is refused before the (nil) service is reached.
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/rooms/r/messages?limit=x", nil))
		return w.Code
	}
	for i := 1; i <= 120; i++ {
		if code := get(); code != http.StatusBadRequest {
			t.Fatalf("request %d = %d", i, code)
		}
	}
	if code := get(); code != http.StatusTooManyRequests {
		t.Fatalf("121st = %d, want 429", code)
	}
	if w := post(r, "/api/v1/rooms/r/messages", "not json"); w.Code != http.StatusBadRequest {
		t.Fatalf("send = %d, must not share the list limit", w.Code)
	}
}
