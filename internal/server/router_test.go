package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/platform/logger"
)

type ipModule struct{}

func (ipModule) Routes(v1 *gin.RouterGroup) {
	v1.GET("/ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })
}

func TestRouter_TrustedProxy(t *testing.T) {
	ask := func(o Options, remote string) string {
		r := NewRouterWith(logger.New("error", quietLogger()), o, handler.NewHealthHandler(okProbe, okProbe), ipModule{})
		req := httptest.NewRequest(http.MethodGet, "/api/v1/ip", nil)
		req.RemoteAddr = remote
		req.Header.Set("X-Forwarded-For", "203.0.113.7")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Body.String()
	}
	proxied := Options{TrustedProxies: []string{"10.0.0.1"}}
	if got := ask(proxied, "10.0.0.1:1"); got != "203.0.113.7" {
		t.Errorf("behind the proxy: %q", got)
	}
	if got := ask(proxied, "198.51.100.9:1"); got != "198.51.100.9" {
		t.Errorf("spoofed header trusted: %q", got)
	}
	if got := ask(Options{}, "10.0.0.1:1"); got != "10.0.0.1" {
		t.Errorf("no proxies: %q", got)
	}
}

func TestRouter_ForwardedHeaderTricks(t *testing.T) {
	r := NewRouterWith(logger.New("error", quietLogger()), Options{TrustedProxies: []string{"10.0.0.1"}},
		handler.NewHealthHandler(okProbe, okProbe), ipModule{})
	ask := func(hdr http.Header) string {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/ip", nil)
		req.RemoteAddr = "10.0.0.1:1"
		req.Header = hdr
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Body.String()
	}
	// A proxy that adds its own line instead of appending to the client's.
	if got := ask(http.Header{"X-Forwarded-For": {"1.2.3.4", "203.0.113.7"}}); got != "203.0.113.7" {
		t.Errorf("two header lines: %q", got)
	}
	// Nobody vouches for X-Real-IP.
	if got := ask(http.Header{"X-Real-Ip": {"1.2.3.4"}}); got != "10.0.0.1" {
		t.Errorf("X-Real-IP: %q", got)
	}
	if got := ask(http.Header{"X-Forwarded-For": {"junk"}, "X-Real-Ip": {"1.2.3.4"}}); got != "10.0.0.1" {
		t.Errorf("unparsable header: %q", got)
	}
}

type deadlineModule struct{ got map[string]time.Duration }

func (m deadlineModule) Routes(v1 *gin.RouterGroup) {
	record := func(c *gin.Context) {
		if d, ok := c.Request.Context().Deadline(); ok {
			m.got[c.FullPath()] = time.Until(d)
		}
		c.Status(http.StatusOK)
	}
	v1.GET("/me/export", record)
	v1.GET("/me", record)
}

func TestRouter_ExportRouteGetsLongDeadline(t *testing.T) {
	m := deadlineModule{got: map[string]time.Duration{}}
	r := NewRouterWith(logger.New("error", quietLogger()), Options{}, handler.NewHealthHandler(okProbe, okProbe), m)
	for _, p := range []string{"/api/v1/me/export", "/api/v1/me"} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, p, nil))
	}
	if d := m.got[ExportRoute]; d < 30*time.Second || d > 60*time.Second {
		t.Fatalf("export deadline in %v, want about 60s", d)
	}
	if d := m.got["/api/v1/me"]; d <= 0 || d > 8*time.Second {
		t.Fatalf("ordinary deadline in %v, want at most 8s", d)
	}
}

type wsStubModule struct{}

func (wsStubModule) Routes(v1 *gin.RouterGroup) {
	v1.GET("/ws", func(c *gin.Context) { c.Status(http.StatusSwitchingProtocols) })
}

func TestRouter_AppVersionGate(t *testing.T) {
	r := NewRouterWith(logger.New("error", quietLogger()), Options{MinAppVersion: "2.0.0"},
		handler.NewHealthHandler(okProbe, okProbe), ipModule{}, wsStubModule{})
	ask := func(path, version string) int {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if version != "" {
			req.Header.Set("X-App-Version", version)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	if got := ask("/api/v1/ip", "1.0.0"); got != http.StatusUpgradeRequired {
		t.Errorf("old app on REST: %d", got)
	}
	if got := ask("/api/v1/ip", "2.0.0"); got != http.StatusOK {
		t.Errorf("current app on REST: %d", got)
	}
	if got := ask("/api/v1/ip", ""); got != http.StatusOK {
		t.Errorf("no header: %d", got)
	}
	if got := ask("/healthz", "1.0.0"); got != http.StatusOK {
		t.Errorf("healthz: %d", got)
	}
	if got := ask("/api/v1/ws", "1.0.0"); got == http.StatusUpgradeRequired {
		t.Errorf("the socket is gated by hello, not here: %d", got)
	}
}
