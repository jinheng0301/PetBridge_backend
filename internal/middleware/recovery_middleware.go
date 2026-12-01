package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/safego"
)

// Recovery turns a panic into a logged 500 INTERNAL envelope.
func Recovery(l *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				// A handler that already sent part of a response aborts the
				// connection on purpose (GET /me/export); let net/http do that.
				if r == http.ErrAbortHandler {
					panic(r)
				}
				l.Error("panic recovered", "panic", r, "stack", string(debug.Stack()),
					"request_id", handler.RequestIDFrom(c))
				safego.OnPanic("http")
				handler.Fail(c, http.StatusInternalServerError, model.CodeInternal, "internal error")
			}
		}()
		c.Next()
	}
}
