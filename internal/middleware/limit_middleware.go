package middleware

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/model"
)

// BufferBody reads the whole body (up to handler.MaxBodyBytes) before the rest
// of the chain. It runs before the in-flight limits: a client that uploads
// slowly must not hold a slot while it does.
func BufferBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body == nil || c.Request.Body == http.NoBody {
			c.Next()
			return
		}
		b, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, handler.MaxBodyBytes))
		if err != nil {
			handler.Fail(c, http.StatusBadRequest, model.CodeValidationFailed, "invalid request body")
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(b))
		c.Next()
	}
}

// InFlight serves at most max requests at once. Others wait up to wait for a
// slot, then get 503. onReject may be nil.
func InFlight(max int, wait time.Duration, onReject func()) gin.HandlerFunc {
	slots := make(chan struct{}, max)
	return func(c *gin.Context) {
		if !take(c, slots, wait) {
			if onReject != nil && c.Request.Context().Err() == nil {
				onReject()
			}
			rejectBusy(c)
			return
		}
		defer func() { <-slots }()
		c.Next()
	}
}

func take(c *gin.Context, slots chan struct{}, wait time.Duration) bool {
	select {
	case slots <- struct{}{}:
		return true
	default:
	}
	if wait <= 0 {
		return false
	}
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case slots <- struct{}{}:
		return true
	case <-t.C:
	case <-c.Request.Context().Done():
	}
	return false
}

// rejectBusy answers 503, or 499 to a caller that hung up while waiting.
func rejectBusy(c *gin.Context) {
	if err := c.Request.Context().Err(); err != nil {
		handler.FailInternal(c, err)
		return
	}
	handler.FailBusy(c)
}

// InFlightIP serves at most max requests at once from one client address (see
// handler.LimitIP), so one machine cannot take every slot. Over it the answer
// is 503, not 429: the app treats 429 on a message as the user typing too
// fast. onReject may be nil.
func InFlightIP(max int, onReject func()) gin.HandlerFunc {
	var mu sync.Mutex
	active := map[string]int{}
	return func(c *gin.Context) {
		ip := handler.LimitIP(c)
		mu.Lock()
		if active[ip] >= max {
			mu.Unlock()
			if onReject != nil {
				onReject()
			}
			handler.FailBusy(c)
			return
		}
		active[ip]++
		mu.Unlock()
		defer func() {
			mu.Lock()
			defer mu.Unlock()
			if active[ip]--; active[ip] == 0 {
				delete(active, ip)
			}
		}()
		c.Next()
	}
}

// Deadline bounds how long the rest of the chain may work on a request.
// onTimeout (may be nil) is called when it ran out.
func Deadline(d time.Duration, onTimeout func()) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), d)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
		if onTimeout != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
			onTimeout()
		}
	}
}

// WriteDeadline limits how long the response may take to send, so a client
// that stops reading cannot hold its handler. It must run on every route: the
// deadline stays on a keep-alive connection, and only the next request's call
// moves it. A WebSocket upgrade clears it.
func WriteDeadline(d time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Unsupported only by test recorders.
		_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(d))
		c.Next()
	}
}

// Except skips mw on the route registered as fullPath.
func Except(fullPath string, mw gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.FullPath() == fullPath {
			c.Next()
			return
		}
		mw(c)
	}
}

// Only runs mw on the route registered as fullPath and skips it elsewhere.
func Only(fullPath string, mw gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.FullPath() != fullPath {
			c.Next()
			return
		}
		mw(c)
	}
}

// JoinForwardedFor merges several X-Forwarded-For lines into one. Gin reads
// only the first, which is the client's own when a proxy adds its line instead
// of appending; merged, the proxy's entry is the last and counts.
func JoinForwardedFor() gin.HandlerFunc {
	return func(c *gin.Context) {
		if v := c.Request.Header.Values("X-Forwarded-For"); len(v) > 1 {
			c.Request.Header.Set("X-Forwarded-For", strings.Join(v, ", "))
		}
		c.Next()
	}
}
