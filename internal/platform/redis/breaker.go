package redis

import (
	"context"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/sony/gobreaker/v2"
)

// ErrBreakerOpen is returned without contacting Redis while it keeps failing.
var ErrBreakerOpen = errors.New("redis: circuit breaker open")

const (
	breakerFailures = 5
	breakerOpenFor  = 2 * time.Second
)

// errExcluded marks a call that says nothing about Redis's health.
var errExcluded = errors.New("excluded")

// WithBreaker makes every command and pipeline on c fail at once after
// breakerFailures consecutive failures, letting one probe through every
// breakerOpenFor. Without it a hung Redis costs every caller the full read
// timeout. Pub/Sub is not affected. onChange (may be nil) hears each opening
// (true) and recovery (false). Call it once, before c is used.
func WithBreaker(c *goredis.Client, onChange func(open bool)) {
	h := &breakerHook{}
	h.cb = gobreaker.NewCircuitBreaker[struct{}](gobreaker.Settings{
		Name:        "redis",
		MaxRequests: 1,
		Timeout:     breakerOpenFor,
		ReadyToTrip: func(n gobreaker.Counts) bool { return n.ConsecutiveFailures >= breakerFailures },
		IsExcluded:  func(err error) bool { return errors.Is(err, errExcluded) },
		OnStateChange: func(_ string, from, to gobreaker.State) {
			if onChange == nil {
				return
			}
			// half-open -> open is the same outage going on.
			switch {
			case from == gobreaker.StateClosed && to == gobreaker.StateOpen:
				onChange(true)
			case to == gobreaker.StateClosed:
				onChange(false)
			}
		},
	})
	c.AddHook(h)
}

type breakerHook struct {
	cb *gobreaker.CircuitBreaker[struct{}]
}

// insideKey marks a context whose call already holds the breaker.
type insideKey struct{}

func (h *breakerHook) DialHook(next goredis.DialHook) goredis.DialHook { return next }

func (h *breakerHook) ProcessHook(next goredis.ProcessHook) goredis.ProcessHook {
	return func(ctx context.Context, cmd goredis.Cmder) error {
		err := h.run(ctx, isSetup(cmd), func(ctx context.Context) error { return next(ctx, cmd) })
		if errors.Is(err, ErrBreakerOpen) {
			cmd.SetErr(err)
		}
		return err
	}
}

func (h *breakerHook) ProcessPipelineHook(next goredis.ProcessPipelineHook) goredis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []goredis.Cmder) error {
		setup := len(cmds) > 0
		for _, c := range cmds {
			setup = setup && isSetup(c)
		}
		err := h.run(ctx, setup, func(ctx context.Context) error { return next(ctx, cmds) })
		if errors.Is(err, ErrBreakerOpen) {
			for _, c := range cmds {
				c.SetErr(err)
			}
		}
		return err
	}
}

// isSetup reports a command go-redis sends while preparing a new connection.
// Those run inside another command's call and go through the same hooks; the
// half-open probe would otherwise be refused by its own connection setup.
func isSetup(cmd goredis.Cmder) bool {
	switch cmd.Name() {
	case "hello", "auth", "client", "select", "readonly":
		return true
	}
	return false
}

func (h *breakerHook) run(ctx context.Context, setup bool, call func(context.Context) error) error {
	if setup || ctx.Value(insideKey{}) != nil {
		return call(ctx)
	}
	var result error
	_, err := h.cb.Execute(func() (struct{}, error) {
		result = call(context.WithValue(ctx, insideKey{}, true))
		return struct{}{}, health(ctx, result)
	})
	if errors.Is(err, gobreaker.ErrOpenState) || errors.Is(err, gobreaker.ErrTooManyRequests) {
		return ErrBreakerOpen
	}
	return result
}

// health turns a command's error into the breaker's view of it: nil when Redis
// answered, errExcluded when the call says nothing about Redis.
func health(ctx context.Context, err error) error {
	var reply goredis.Error
	switch {
	case err == nil, errors.As(err, &reply): // includes redis.Nil: it answered
		return nil
	case ctx.Err() != nil: // the caller gave up
		return errExcluded
	case errors.Is(err, goredis.ErrPoolTimeout): // this process is busy
		return errExcluded
	}
	return err
}
