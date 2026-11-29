// Package ratelimit provides fixed-window counters (Redis, in-process, and a
// Redis-with-fallback combination) and the join-by-code guard built on them.
package ratelimit

import (
	"context"
	"time"
)

// Fixed values from the PRD/TRD; code constants, not configuration.
const (
	failureThreshold = 5
	failureWindow    = 10 * time.Minute
	cooldownTTL      = 30 * time.Minute
	userJoinLimit    = 10 // attempts; keeps parallel guesses from outrunning the cooldown
	userJoinWindow   = time.Minute
	ipWindow         = time.Hour
	// Wrong codes and all attempts per IP. Only wrong codes are limited
	// tightly: a school or a carrier shares one address. The degraded values
	// are used while Redis is unavailable.
	ipFailLimit            = 30
	ipFailLimitDegraded    = 15
	ipAttemptLimit         = 300
	ipAttemptLimitDegraded = 150
)

// Hit is the result of one Incr.
type Hit struct {
	Count    int64
	Resets   time.Duration // time left in the current window
	Degraded bool          // served by the in-process fallback, not Redis
}

// Counter is a fixed-window counter plus simple expiring flags.
type Counter interface {
	// Incr adds one to key. The window starts at the first hit and is not
	// extended by later ones.
	Incr(ctx context.Context, key string, window time.Duration) (Hit, error)
	SetFlag(ctx context.Context, key string, ttl time.Duration) error
	// FlagTTL returns the remaining time of a flag, 0 if it does not exist.
	FlagTTL(ctx context.Context, key string) (time.Duration, error)
	Delete(ctx context.Context, key string) error
}

// JoinGuard applies the room-join limits (design 5.3).
type JoinGuard struct{ c Counter }

func NewJoinGuard(c Counter) *JoinGuard { return &JoinGuard{c: c} }

func failKey(uid string) string       { return "rl:join:u:" + uid }
func cooldownKey(uid string) string   { return "cd:join:u:" + uid }
func userMinuteKey(uid string) string { return "rl:join:um:" + uid }
func ipKey(ip string) string          { return "rl:join:ip:" + ip }
func ipFailKey(ip string) string      { return "rl:join:ipf:" + ip }
func ipBlockedKey(ip string) string   { return "cd:join:ip:" + ip }

// Cooldown returns the time left in the user's cooldown; > 0 means cooling down.
func (g *JoinGuard) Cooldown(ctx context.Context, userID string) time.Duration {
	d, err := g.c.FlagTTL(ctx, cooldownKey(userID))
	if err != nil || d < 0 {
		return 0
	}
	return d
}

// Allow counts one attempt by userID from ip. When denied, retryAfter is the
// time until the limit that refused it lifts.
func (g *JoinGuard) Allow(ctx context.Context, userID, ip string) (ok bool, retryAfter time.Duration) {
	if d, err := g.c.FlagTTL(ctx, ipBlockedKey(ip)); err == nil && d > 0 {
		return false, d
	}
	if d := g.over(ctx, userMinuteKey(userID), userJoinWindow, userJoinLimit, userJoinLimit); d > 0 {
		return false, d
	}
	if d := g.over(ctx, ipKey(ip), ipWindow, ipAttemptLimit, ipAttemptLimitDegraded); d > 0 {
		return false, d
	}
	return true, 0
}

// over counts one hit on key and returns the time left in its window when it
// is past the limit, else 0. It fails open; Fallback never errors, so an error
// means a bare Counter.
func (g *JoinGuard) over(ctx context.Context, key string, window time.Duration, limit, degraded int64) time.Duration {
	h, err := g.c.Incr(ctx, key, window)
	if err != nil {
		return 0
	}
	if h.Degraded {
		limit = degraded
	}
	if h.Count > limit {
		return h.Resets
	}
	return 0
}

// RecordFailure counts one CODE_INVALID against the user and the IP. The
// user's fifth within the window starts the cooldown and clears the counter;
// the IP's last allowed one blocks it until its window ends.
func (g *JoinGuard) RecordFailure(ctx context.Context, userID, ip string) {
	if h, err := g.c.Incr(ctx, ipFailKey(ip), ipWindow); err == nil {
		limit := int64(ipFailLimit)
		if h.Degraded {
			limit = ipFailLimitDegraded
		}
		if h.Count >= limit {
			_ = g.c.SetFlag(ctx, ipBlockedKey(ip), h.Resets)
		}
	}
	h, err := g.c.Incr(ctx, failKey(userID), failureWindow)
	if err != nil || h.Count < failureThreshold {
		return
	}
	if err := g.c.SetFlag(ctx, cooldownKey(userID), cooldownTTL); err != nil {
		return
	}
	_ = g.c.Delete(ctx, failKey(userID))
}

// RecordSuccess clears the user's failure counter.
func (g *JoinGuard) RecordSuccess(ctx context.Context, userID string) {
	_ = g.c.Delete(ctx, failKey(userID))
}
