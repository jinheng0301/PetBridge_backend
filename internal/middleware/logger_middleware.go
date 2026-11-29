package middleware

import (
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
)

// AccessLog logs one line per request: no query string, no body. A user id in
// the path is replaced by its parameter name; the caller's own id goes in
// user_id, which the logger hashes.
func AccessLog(l *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		attrs := []any{
			"method", c.Request.Method,
			"path", logPath(c),
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", handler.RequestIDFrom(c),
			"ip", c.ClientIP(),
		}
		if route := c.FullPath(); route != "" {
			attrs = append(attrs, "route", route)
		}
		if uid := handler.UserID(c); uid != "" {
			attrs = append(attrs, "user_id", uid)
		}
		// Handlers attach unexpected internal errors with c.Error(err).
		if len(c.Errors) > 0 {
			attrs = append(attrs, "error", c.Errors.String())
		}
		l.Log(c.Request.Context(), logLevel(c), "request", attrs...)
	}
}

var uuidRE = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

// logPath is the request path without user ids. On a path that matches no
// route there is no telling what an id stands for, so all are hidden.
func logPath(c *gin.Context) string {
	path := c.Request.URL.Path
	if c.FullPath() == "" {
		return uuidRE.ReplaceAllString(path, ":uuid")
	}
	if uid := c.Param("user_id"); uid != "" {
		path = strings.ReplaceAll(path, "/"+uid, "/:user_id")
	}
	return path
}

// logLevel makes server errors stand out; a 503 is the server protecting
// itself, not a bug.
func logLevel(c *gin.Context) slog.Level {
	status := c.Writer.Status()
	switch {
	case status == http.StatusServiceUnavailable:
		return slog.LevelWarn
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case c.FullPath() == "/healthz" || c.FullPath() == "/readyz":
		return slog.LevelDebug
	default:
		return slog.LevelInfo
	}
}
