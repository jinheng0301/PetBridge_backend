package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/metrics"
	"github.com/jinheng0301/petbridge/internal/platform/ratelimit"
)

// RateLimitIP allows limit requests per window from one client IP (an IPv6 /64
// counts as one, see handler.LimitIP), counted under rl:{name}:ip:{ip}. Over the limit it answers 429 RATE_LIMITED with Retry-After
// (whole seconds, rounded up). A counter error lets the request through and is
// recorded with c.Error: limiting is best effort and must not take login down.
func RateLimitIP(c ratelimit.Counter, name string, limit int, window time.Duration) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		limitKey(ctx, c, name, "rl:"+name+":ip:"+handler.LimitIP(ctx), limit, window)
	}
}

// RateLimitUser is RateLimitIP keyed by the authenticated user
// (rl:{name}:u:{id}); it must run after Auth.
func RateLimitUser(c ratelimit.Counter, name string, limit int, window time.Duration) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		limitKey(ctx, c, name, "rl:"+name+":u:"+handler.UserID(ctx), limit, window)
	}
}

// RateLimitUserReason is RateLimitUser whose 429 carries details.reason.
func RateLimitUserReason(c ratelimit.Counter, name, reason string, limit int, window time.Duration) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		limitKeyReason(ctx, c, name, reason, "rl:"+name+":u:"+handler.UserID(ctx), limit, window)
	}
}

func limitKey(ctx *gin.Context, c ratelimit.Counter, name, key string, limit int, window time.Duration) {
	limitKeyReason(ctx, c, name, "", key, limit, window)
}

func limitKeyReason(ctx *gin.Context, c ratelimit.Counter, name, reason, key string, limit int, window time.Duration) {
	hit, err := c.Incr(ctx.Request.Context(), key, window)
	if err != nil {
		_ = ctx.Error(err)
		ctx.Next()
		return
	}
	if hit.Count > int64(limit) {
		metrics.RateLimited.WithLabelValues(name).Inc()
		ctx.Header("Retry-After", strconv.Itoa(handler.RetrySeconds(hit.Resets)))
		if reason != "" {
			handler.FailDetails(ctx, http.StatusTooManyRequests, model.CodeRateLimited, "too many requests", gin.H{"reason": reason})
			return
		}
		handler.Fail(ctx, http.StatusTooManyRequests, model.CodeRateLimited, "too many requests")
		return
	}
	ctx.Next()
}
