package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/logger"
)

const (
	logUser = "0190b1c2-0000-7000-8000-000000000001"
	logRoom = "0190b1c2-0000-7000-8000-00000000000a"
)

// accessLine serves one request on route and returns its access log entry.
func accessLine(t *testing.T, method, route, target string, h gin.HandlerFunc) map[string]any {
	t.Helper()
	return logOf(t, method, target, func(r *gin.Engine) { r.Handle(method, route, h) })
}

// unmatchedLine is accessLine for a request that no route matches.
func unmatchedLine(t *testing.T, method, target string) map[string]any {
	t.Helper()
	return logOf(t, method, target, func(*gin.Engine) {})
}

func logOf(t *testing.T, method, target string, routes func(*gin.Engine)) map[string]any {
	t.Helper()
	var buf bytes.Buffer
	r := gin.New()
	r.Use(RequestID(), AccessLog(logger.New("debug", &buf)))
	routes(r)
	req := httptest.NewRequest(method, target, nil)
	req.RemoteAddr = "203.0.113.7:1234"
	r.ServeHTTP(httptest.NewRecorder(), req)
	var m map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &m); err != nil {
		t.Fatalf("%v: %s", err, buf.String())
	}
	return m
}

func status(code int) gin.HandlerFunc { return func(c *gin.Context) { c.Status(code) } }

func TestAccessLog_Fields(t *testing.T) {
	m := accessLine(t, "GET", "/me", "/me?token=secret", func(c *gin.Context) {
		c.Set(model.CtxUserID, logUser)
		c.Status(http.StatusOK)
	})
	if m["ip"] != "203.0.113.7" || m["route"] != "/me" || m["user_id"] != logUser {
		t.Errorf("fields: %v", m)
	}
	for k, v := range m {
		if s, ok := v.(string); ok && strings.Contains(s, "secret") {
			t.Errorf("%s leaks the query: %s", k, s)
		}
	}
	if _, ok := accessLine(t, "GET", "/me", "/me", status(401))["user_id"]; ok {
		t.Error("anonymous request has a user_id")
	}
}

func TestAccessLog_HidesUserIDInPath(t *testing.T) {
	m := accessLine(t, "DELETE", "/api/v1/blocks/:user_id", "/api/v1/blocks/"+logUser, status(204))
	if m["path"] != "/api/v1/blocks/:user_id" {
		t.Errorf("path = %v", m["path"])
	}
	m = accessLine(t, "DELETE", "/api/v1/rooms/:id/members/:user_id",
		"/api/v1/rooms/"+logRoom+"/members/"+logUser, status(200))
	if m["path"] != "/api/v1/rooms/"+logRoom+"/members/:user_id" {
		t.Errorf("path = %v", m["path"])
	}
}

// A wrong method or a doubled slash matches no route, so there is no parameter
// to tell the user id from the rest.
func TestAccessLog_HidesIDsOnUnmatchedPaths(t *testing.T) {
	for _, target := range []string{"/api/v1/blocks/" + logUser, "/api/v1//blocks/" + strings.ToUpper(logUser), "/" + logUser + "x"} {
		m := unmatchedLine(t, "GET", target)
		if p, _ := m["path"].(string); strings.Contains(strings.ToLower(p), logUser) || !strings.Contains(p, ":uuid") {
			t.Errorf("%s logged as %q", target, p)
		}
	}
}

func TestAccessLog_Levels(t *testing.T) {
	for _, c := range []struct {
		route string
		code  int
		want  string
	}{
		{"/x", 200, "INFO"}, {"/x", 404, "INFO"}, {"/x", 429, "INFO"}, {"/x", 499, "INFO"},
		{"/x", 500, "ERROR"}, {"/x", 503, "WARN"},
		{"/healthz", 200, "DEBUG"}, {"/readyz", 200, "DEBUG"}, {"/readyz", 503, "WARN"},
	} {
		if m := accessLine(t, "GET", c.route, c.route, status(c.code)); m["level"] != c.want {
			t.Errorf("%s %d logged as %v, want %s", c.route, c.code, m["level"], c.want)
		}
	}
}
