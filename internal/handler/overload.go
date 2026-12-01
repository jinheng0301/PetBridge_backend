package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/db"
)

// statusClientGone is nginx's code for a caller that hung up; nobody reads it.
const statusClientGone = 499

// FailBusy answers 503 NOT_READY: the server is overloaded, try again shortly.
func FailBusy(c *gin.Context) {
	c.Header("Retry-After", "3")
	Fail(c, http.StatusServiceUnavailable, model.CodeNotReady, "server busy")
}

// FailInternal answers an unexpected error: 503 when the database timed out or
// is unreachable (db.IsOverload), else 500. The cause goes to the access log, never to the client. A caller that
// hung up is neither.
func FailInternal(c *gin.Context, err error) {
	if errors.Is(err, context.Canceled) && errors.Is(c.Request.Context().Err(), context.Canceled) {
		c.AbortWithStatus(statusClientGone)
		return
	}
	_ = c.Error(err)
	if db.IsOverload(err) {
		FailBusy(c)
		return
	}
	Fail(c, http.StatusInternalServerError, model.CodeInternal, "internal error")
}
