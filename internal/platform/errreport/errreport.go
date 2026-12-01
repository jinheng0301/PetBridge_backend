// Package errreport sends ERROR logs and recovered panics to Sentry (backend
// TRD 14, B8a spec 5.5). Reporting is a layer over the slog handler: only a
// short allowlist of log attributes leaves the process, user ids hashed the
// same way the logs hash them. With no DSN nothing is sent.
package errreport

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/getsentry/sentry-go"
)

// flushTimeout bounds how long shutdown waits for queued events.
const flushTimeout = 2 * time.Second

// allowed are the only attributes copied into an event.
var allowed = map[string]bool{
	"request_id": true, "route": true, "method": true, "status": true,
	"user_id": true, "where": true, "error": true, "panic": true, "stack": true,
}

// maxValue caps each copied value, so a long error string cannot carry much.
const maxValue = 4000

var client atomic.Pointer[sentry.Client]

// Init turns reporting on for dsn (off when "") and returns the function that
// flushes and turns it off again. transport is nil outside tests.
func Init(dsn, env, release string, transport sentry.Transport) (shutdown func(), err error) {
	if dsn == "" {
		client.Store(nil)
		return func() {}, nil
	}
	c, err := sentry.NewClient(sentry.ClientOptions{
		Dsn:            dsn,
		Environment:    env,
		Release:        release,
		SendDefaultPII: false,
		Transport:      transport,
		BeforeSend:     scrub,
	})
	if err != nil {
		return func() {}, err
	}
	client.Store(c)
	return func() {
		client.CompareAndSwap(c, nil)
		done := make(chan struct{})
		go func() {
			c.Flush(flushTimeout)
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(flushTimeout + 200*time.Millisecond):
		}
	}, nil
}

// Enabled reports whether events are being sent.
func Enabled() bool { return client.Load() != nil }

// scrub drops what the SDK may add on its own: request, user address, host name.
func scrub(e *sentry.Event, _ *sentry.EventHint) *sentry.Event {
	e.Request = nil
	e.User = sentry.User{ID: e.User.ID}
	e.ServerName = ""
	return e
}

// Handler wraps next: every record still goes to next, and records at ERROR
// or above also become events. hash is the log hash for user ids.
func Handler(next slog.Handler, hash func(string) string) slog.Handler {
	return &handler{next: next, hash: hash}
}

type handler struct {
	next  slog.Handler
	hash  func(string) string
	attrs []slog.Attr // from WithAttrs
}

func (h *handler) Enabled(ctx context.Context, l slog.Level) bool { return h.next.Enabled(ctx, l) }

func (h *handler) WithAttrs(as []slog.Attr) slog.Handler {
	return &handler{next: h.next.WithAttrs(as), hash: h.hash, attrs: append(append([]slog.Attr{}, h.attrs...), as...)}
}

func (h *handler) WithGroup(name string) slog.Handler {
	return &handler{next: h.next.WithGroup(name), hash: h.hash, attrs: h.attrs}
}

func (h *handler) Handle(ctx context.Context, r slog.Record) error {
	err := h.next.Handle(ctx, r)
	c := client.Load()
	if c == nil || r.Level < slog.LevelError {
		return err
	}
	e := sentry.NewEvent()
	e.Message = r.Message
	e.Level = sentry.LevelError
	e.Timestamp = r.Time
	extra := sentry.Context{}
	add := func(a slog.Attr) bool {
		if !allowed[a.Key] {
			return true
		}
		v := a.Value.Resolve().String()
		if a.Key == "user_id" && v != "" && h.hash != nil {
			v = h.hash(v)
		}
		if len(v) > maxValue {
			v = v[:maxValue]
		}
		extra[a.Key] = v
		return true
	}
	for _, a := range h.attrs {
		add(a)
	}
	r.Attrs(add)
	// A recovered panic carries its stack (middleware.Recovery, safego.Do).
	if _, ok := extra["stack"]; ok {
		e.Level = sentry.LevelFatal
	}
	e.Contexts = map[string]sentry.Context{"log": extra}
	c.CaptureEvent(e, nil, nil)
	return err
}

// String is for debugging.
func (h *handler) String() string { return fmt.Sprintf("errreport(%T)", h.next) }
