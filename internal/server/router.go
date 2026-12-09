// Package server assembles the HTTP router and runs the HTTP server.
package server

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/middleware"
)

// Module is a handler that mounts its routes under /api/v1.
type Module interface {
	Routes(v1 *gin.RouterGroup)
}

// Options tunes the router; zero fields take the defaults, and no proxy is
// trusted.
type Options struct {
	TrustedProxies []string // IPs or CIDRs, validated by config
	MaxInFlight    int      // ordinary requests served at once; 200
	MaxInFlightIP  int      // the same from one address; 50
	// MaxPendingIP bounds all requests of one address, including those whose
	// body is still arriving (each holds up to handler.MaxBodyBytes); 200.
	MaxPendingIP   int
	RequestTimeout time.Duration // 8s: below the app's 10s, so it sees the 503
	WriteTimeout   time.Duration // 15s to send a response
	// LongTimeout replaces RequestTimeout on ExportRoute, which streams a
	// large file (B8a spec 5.1); the handler extends its write deadline to match. 60s.
	LongTimeout time.Duration
	// MinAppVersion: REST requests from an older app get 426 UPGRADE_REQUIRED
	// (F6); "" or "0.0.0" lets every version through. The socket checks the
	// same value through its hello frame instead.
	MinAppVersion string
	// OnReject hears why a request was refused or cut: global, ip or timeout.
	OnReject func(reason string)
}

func (o Options) withDefaults() Options {
	if o.MaxInFlight == 0 {
		o.MaxInFlight = 200
	}
	if o.MaxInFlightIP == 0 {
		o.MaxInFlightIP = 50
	}
	if o.MaxPendingIP == 0 {
		o.MaxPendingIP = 200
	}
	if o.RequestTimeout == 0 {
		o.RequestTimeout = 8 * time.Second
	}
	if o.WriteTimeout == 0 {
		o.WriteTimeout = 15 * time.Second
	}
	if o.LongTimeout == 0 {
		o.LongTimeout = 60 * time.Second
	}
	if o.OnReject == nil {
		o.OnReject = func(string) {}
	}
	return o
}

// wsRoute holds its connection for minutes: it has its own limits and takes no
// part in those of ordinary requests.
const wsRoute = "/api/v1/ws"

// ExportRoute is GET /me/export, which gets Options.LongTimeout instead of
// RequestTimeout.
const ExportRoute = "/api/v1/me/export"

// NewRouter is NewRouterWith with the zero Options.
func NewRouter(l *slog.Logger, h *handler.HealthHandler, mods ...Module) *gin.Engine {
	return NewRouterWith(l, Options{}, h, mods...)
}

// NewRouterWith wires middleware (RequestID -> AccessLog -> Metrics ->
// Recovery -> WriteDeadline), the probe routes and every module's routes under /api/v1
// (InFlightIP -> BufferBody -> InFlightIP -> InFlight -> Deadline, except the
// WebSocket).
// The probes stay outside the limits, so they answer under overload.
func NewRouterWith(l *slog.Logger, o Options, h *handler.HealthHandler, mods ...Module) *gin.Engine {
	o = o.withDefaults()
	r := gin.New()
	r.RemoteIPHeaders = []string{"X-Forwarded-For"} // not X-Real-IP, which a proxy may pass through
	// X-Forwarded-For is client-controlled: it is believed only from the listed
	// proxies, or per-IP rate limits could be bypassed. A bad list trusts none.
	if err := r.SetTrustedProxies(o.TrustedProxies); err != nil {
		l.Error("invalid trusted proxies, trusting none", "error", err.Error())
		_ = r.SetTrustedProxies(nil)
	}
	r.Use(middleware.JoinForwardedFor(), middleware.RequestID(), middleware.AccessLog(l), middleware.Metrics(wsRoute), middleware.Recovery(l),
		middleware.WriteDeadline(o.WriteTimeout))
	r.GET("/healthz", h.Healthz)
	r.GET("/readyz", h.Readyz)
	v1 := r.Group("/api/v1")
	for _, mw := range []gin.HandlerFunc{
		// First, so an outdated app costs no slot, quota or token check.
		middleware.MinAppVersion(o.MinAppVersion),
		middleware.InFlightIP(o.MaxPendingIP, func() { o.OnReject("ip") }),
		middleware.BufferBody(),
		middleware.InFlightIP(o.MaxInFlightIP, func() { o.OnReject("ip") }),
		middleware.InFlight(o.MaxInFlight, 0, func() { o.OnReject("global") }),
		middleware.Except(ExportRoute, middleware.Deadline(o.RequestTimeout, func() { o.OnReject("timeout") })),
		middleware.Only(ExportRoute, middleware.Deadline(o.LongTimeout, func() { o.OnReject("timeout") })),
	} {
		v1.Use(middleware.Except(wsRoute, mw))
	}
	for _, m := range mods {
		m.Routes(v1)
	}
	return r
}
