package metrics

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/jinheng0301/petbridge/internal/platform/safego"
)

// touch gives every metric a value.
func touch() {
	HTTPRequests.WithLabelValues("GET", "/x", "200").Inc()
	HTTPDuration.WithLabelValues("GET", "/x").Observe(0.1)
	HTTPInFlight.Set(1)
	Rejected.WithLabelValues("global").Inc()
	RateLimited.WithLabelValues("login").Inc()
	Join.WithLabelValues("ok").Inc()
	RedisBreakerOpen.Set(1)
	AICalls.WithLabelValues("gemini", "translate", "ok").Inc()
	AIDuration.WithLabelValues("gemini", "translate").Observe(0.1)
	safego.OnPanic("test")
}

func scrape(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); Serve(ctx, addr, slog.New(slog.NewTextHandler(io.Discard, nil))) }()
	defer func() { cancel(); <-done }()
	for i := 0; ; i++ {
		resp, err := http.Get("http://" + addr + "/metrics")
		if err == nil {
			defer resp.Body.Close()
			b, _ := io.ReadAll(resp.Body)
			return string(b)
		}
		if i > 100 {
			t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestMetrics_AllNamesExposed(t *testing.T) {
	touch()
	RegisterGauge("petbridge_ws_connections", "test", func() float64 { return 3 })
	RegisterGauge("petbridge_ratelimit_memory_keys", "test", func() float64 { return 4 })
	RegisterGauge("petbridge_ai_cost_micros_today", "test", func() float64 { return 5 })
	RegisterQueue(func() (map[string]int, error) { return map[string]int{"translate": 7}, nil })
	out := scrape(t)
	for _, want := range []string{
		`petbridge_http_requests_total{method="GET",route="/x",status="200"}`,
		`petbridge_http_request_duration_seconds_count{method="GET",route="/x"}`,
		"petbridge_http_in_flight 1", `petbridge_rejected_total{reason="global"}`,
		`petbridge_ratelimited_total{name="login"}`, `petbridge_join_total{result="ok"}`,
		"petbridge_ws_connections 3", "petbridge_redis_breaker_open 1", "petbridge_ratelimit_memory_keys 4",
		`petbridge_ai_calls_total{op="translate",provider="gemini",result="ok"}`,
		"petbridge_ai_call_duration_seconds_count", "petbridge_ai_cost_micros_today 5",
		`petbridge_queue_size{queue="translate"} 7`, `petbridge_panics_total{where="test"}`,
		"go_goroutines", "process_",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestMetrics_NoSensitiveLabels(t *testing.T) {
	touch()
	fams, err := Registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fams {
		for _, m := range f.GetMetric() {
			for _, l := range m.GetLabel() {
				for _, bad := range []string{"user", "ip", "room"} {
					if strings.Contains(l.GetName(), bad) {
						t.Errorf("%s has label %s", f.GetName(), l.GetName())
					}
				}
			}
		}
	}
}

func TestQueue_ErrorIsOmittedNotZero(t *testing.T) {
	q := queueCollector{size: func() (map[string]int, error) { return nil, errors.New("redis down") }}
	if n := testutil.CollectAndCount(q); n != 0 {
		t.Fatalf("collected %d samples from a failing queue", n)
	}
}

func TestServe_AddrInUseOnlyLogs(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		Serve(context.Background(), ln.Addr().String(), slog.New(slog.NewJSONHandler(&buf, nil)))
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Serve blocked on an occupied port")
	}
	if !strings.Contains(buf.String(), `"level":"ERROR"`) {
		t.Fatalf("log: %s", buf.String())
	}
}

func TestServe_EmptyAddrIsOff(t *testing.T) {
	done := make(chan struct{})
	go func() { defer close(done); Serve(context.Background(), "", slog.Default()) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Serve with no address must return at once")
	}
}
