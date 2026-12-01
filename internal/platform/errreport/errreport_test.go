package errreport

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getsentry/sentry-go"
)

// fakeTransport records events; Flush blocks when block is set.
type fakeTransport struct {
	mu     sync.Mutex
	events []*sentry.Event
	block  bool
}

func (f *fakeTransport) Configure(sentry.ClientOptions) {}
func (f *fakeTransport) SendEvent(e *sentry.Event) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, e)
}
func (f *fakeTransport) Flush(time.Duration) bool {
	if f.block {
		time.Sleep(time.Hour)
	}
	return true
}
func (f *fakeTransport) FlushWithContext(ctx context.Context) bool {
	if f.block {
		<-ctx.Done()
		return false
	}
	return true
}
func (f *fakeTransport) Close() {}

func (f *fakeTransport) all() []*sentry.Event {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*sentry.Event(nil), f.events...)
}

const testDSN = "https://key@o1.ingest.sentry.io/2"

func hashID(id string) string { return "hashed-" + id[:4] }

// setup initialises reporting with a fake transport and returns a logger that
// writes JSON to buf and reports through Handler.
func setup(t *testing.T) (*fakeTransport, *slog.Logger, *bytes.Buffer) {
	t.Helper()
	tr := &fakeTransport{}
	shutdown, err := Init(testDSN, "test", "abc123", tr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(shutdown)
	buf := &bytes.Buffer{}
	l := slog.New(Handler(slog.NewJSONHandler(buf, nil), hashID))
	return tr, l, buf
}

func TestHandler_ErrorSent(t *testing.T) {
	tr, l, buf := setup(t)
	l.With("request_id", "r1").Error("db failed", "user_id", "1234abcd-raw", "route", "/api/v1/me", "error", "timeout")
	ev := tr.all()
	if len(ev) != 1 {
		t.Fatalf("events = %d", len(ev))
	}
	e := ev[0]
	if e.Message != "db failed" || e.Level != sentry.LevelError || e.Environment != "test" || e.Release != "abc123" {
		t.Fatalf("event %+v", e)
	}
	if e.Contexts["log"]["user_id"] != "hashed-1234" || e.Contexts["log"]["request_id"] != "r1" || e.Contexts["log"]["route"] != "/api/v1/me" || e.Contexts["log"]["error"] != "timeout" {
		t.Fatalf("extra %v", e.Contexts["log"])
	}
	if strings.Contains(eventText(e), "1234abcd-raw") {
		t.Fatal("raw user id reached Sentry")
	}
	if !strings.Contains(buf.String(), `"msg":"db failed"`) {
		t.Fatal("the log line itself must still be written")
	}
}

func TestHandler_InfoWarnNotSent(t *testing.T) {
	tr, l, _ := setup(t)
	l.Info("hello")
	l.Warn("careful")
	if n := len(tr.all()); n != 0 {
		t.Fatalf("events = %d, want 0", n)
	}
}

func TestHandler_DropsUnknownAttrs(t *testing.T) {
	tr, l, _ := setup(t)
	l.Error("boom", "ip", "203.0.113.9", "nickname", "Mimi", "body", "secret letter", "email", "a@b.c")
	text := eventText(tr.all()[0])
	for _, s := range []string{"203.0.113.9", "Mimi", "secret letter", "a@b.c"} {
		if strings.Contains(text, s) {
			t.Errorf("%q reached Sentry", s)
		}
	}
}

func TestHandler_PanicHasStack(t *testing.T) {
	tr, l, _ := setup(t)
	l.Error("panic recovered", "panic", "index out of range", "stack", "goroutine 1 [running]:\nmain.f()", "request_id", "r2")
	e := tr.all()[0]
	if e.Level != sentry.LevelFatal || e.Contexts["log"]["stack"] == nil || e.Contexts["log"]["panic"] != "index out of range" {
		t.Fatalf("panic event %+v extra %v", e, e.Contexts["log"])
	}
}

func TestInit_EmptyDSNNoop(t *testing.T) {
	shutdown, err := Init("", "test", "x", &fakeTransport{})
	if err != nil {
		t.Fatal(err)
	}
	defer shutdown()
	tr := &fakeTransport{}
	l := slog.New(Handler(slog.NewJSONHandler(&bytes.Buffer{}, nil), hashID))
	l.Error("nobody listens")
	if len(tr.all()) != 0 || Enabled() {
		t.Fatal("reporting must be off without a DSN")
	}
}

func TestShutdown_BoundedWhenUnreachable(t *testing.T) {
	tr := &fakeTransport{block: true}
	shutdown, err := Init(testDSN, "test", "x", tr)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	shutdown()
	if d := time.Since(start); d > 2500*time.Millisecond {
		t.Fatalf("shutdown took %v", d)
	}
	if Enabled() {
		t.Fatal("reporting still on after shutdown")
	}
}

func eventText(e *sentry.Event) string {
	var b strings.Builder
	b.WriteString(e.Message)
	for k, v := range e.Contexts["log"] {
		b.WriteString(k)
		b.WriteString("=")
		b.WriteString(strings.TrimSpace(strings.ReplaceAll(sprint(v), "\n", " ")))
	}
	if e.User.IPAddress != "" {
		b.WriteString(e.User.IPAddress)
	}
	return b.String()
}

func sprint(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
