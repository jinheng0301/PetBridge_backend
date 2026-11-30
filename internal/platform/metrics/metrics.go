// Package metrics holds the process's Prometheus metrics and the private
// listener that exposes them. Labels take few, fixed values: never a user, an
// address or a room.
package metrics

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/jinheng0301/petbridge/internal/platform/safego"
)

// Registry holds every metric.
var Registry = prometheus.NewRegistry()

var (
	HTTPRequests = counter("petbridge_http_requests_total", "HTTP requests.", "method", "route", "status")
	HTTPDuration = histogram("petbridge_http_request_duration_seconds", "HTTP request time.",
		prometheus.DefBuckets, "method", "route")
	HTTPInFlight = gauge("petbridge_http_in_flight", "Requests being served, WebSockets excluded.")
	Rejected     = counter("petbridge_rejected_total", "Requests refused or cut by overload protection.", "reason")
	RateLimited  = counter("petbridge_ratelimited_total", "Requests over a rate limit.", "name")
	Join         = counter("petbridge_join_total", "Join-by-code attempts by outcome.", "result")
	Push         = counter("petbridge_push_total", "Push and widget-refresh jobs by outcome.", "kind", "result")
	Cleanup      = counter("petbridge_cleanup_total", "Cleanup steps (check-ins, deletions, purges) by outcome.", "step", "result")

	RedisBreakerOpen = gauge("petbridge_redis_breaker_open", "1 while Redis calls are cut off.")

	AICalls    = counter("petbridge_ai_calls_total", "AI calls by outcome.", "provider", "op", "result")
	AIDuration = histogram("petbridge_ai_call_duration_seconds", "AI provider call time.",
		[]float64{.1, .25, .5, 1, 2, 3, 5, 8, 15}, "provider", "op")

	panics = counter("petbridge_panics_total", "Recovered panics.", "where")
)

func init() {
	Registry.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	safego.OnPanic = func(where string) { panics.WithLabelValues(where).Inc() }
}

func counter(name, help string, labels ...string) *prometheus.CounterVec {
	c := prometheus.NewCounterVec(prometheus.CounterOpts{Name: name, Help: help}, labels)
	Registry.MustRegister(c)
	return c
}

func histogram(name, help string, buckets []float64, labels ...string) *prometheus.HistogramVec {
	h := prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: name, Help: help, Buckets: buckets}, labels)
	Registry.MustRegister(h)
	return h
}

func gauge(name, help string) prometheus.Gauge {
	g := prometheus.NewGauge(prometheus.GaugeOpts{Name: name, Help: help})
	Registry.MustRegister(g)
	return g
}

// ObserveAI records one AI call; provider "none" made no provider call and is
// not timed.
func ObserveAI(provider, op, result string, d time.Duration) {
	AICalls.WithLabelValues(provider, op, result).Inc()
	if provider != "none" && result != "breaker_open" {
		AIDuration.WithLabelValues(provider, op).Observe(d.Seconds())
	}
}

// RegisterGauge exposes f's value at each scrape.
func RegisterGauge(name, help string, f func() float64) {
	Registry.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: name, Help: help}, f))
}

// RegisterPool exposes the database pool.
func RegisterPool(p *pgxpool.Pool) {
	RegisterGauge("petbridge_db_pool_acquired", "Connections in use.", func() float64 { return float64(p.Stat().AcquiredConns()) })
	RegisterGauge("petbridge_db_pool_idle", "Idle connections.", func() float64 { return float64(p.Stat().IdleConns()) })
	RegisterGauge("petbridge_db_pool_max", "Connection limit.", func() float64 { return float64(p.Stat().MaxConns()) })
	registerCounter("petbridge_db_pool_waits_total", "Acquires that had to wait.", func() float64 { return float64(p.Stat().EmptyAcquireCount()) })
	registerCounter("petbridge_db_pool_wait_seconds_total", "Time spent acquiring connections.", func() float64 { return p.Stat().AcquireDuration().Seconds() })
}

func registerCounter(name, help string, f func() float64) {
	Registry.MustRegister(prometheus.NewCounterFunc(prometheus.CounterOpts{Name: name, Help: help}, f))
}

// RegisterQueue exposes the size of each task queue. While size fails the
// metric is absent: a zero would read as an empty queue.
func RegisterQueue(size func() (map[string]int, error)) {
	Registry.MustRegister(queueCollector{size: size})
}

var queueDesc = prometheus.NewDesc("petbridge_queue_size", "Tasks in a queue.", []string{"queue"}, nil)

type queueCollector struct {
	size func() (map[string]int, error)
}

func (q queueCollector) Describe(ch chan<- *prometheus.Desc) { ch <- queueDesc }

func (q queueCollector) Collect(ch chan<- prometheus.Metric) {
	sizes, err := q.size()
	if err != nil {
		return
	}
	for name, n := range sizes {
		ch <- prometheus.MustNewConstMetric(queueDesc, prometheus.GaugeValue, float64(n), name)
	}
}

// Serve exposes /metrics on addr until ctx ends; an empty addr turns it off.
// It is not on the public router. A failure to listen is logged only: metrics
// must not stop the service.
func Serve(ctx context.Context, addr string, l *slog.Logger) {
	if addr == "" {
		return
	}
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(Registry, promhttp.HandlerOpts{}))
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}
	stop := context.AfterFunc(ctx, func() { _ = srv.Close() })
	defer stop()
	l.Info("metrics listening", "addr", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		l.Error("metrics listener stopped", "addr", addr, "error", err.Error())
	}
}
