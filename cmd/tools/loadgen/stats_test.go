package main

import (
	"sync"
	"testing"
	"time"
)

func TestRecorder_Quantiles(t *testing.T) {
	var r Recorder
	for i := 1; i <= 100; i++ {
		r.Add(time.Duration(i) * time.Millisecond)
	}
	near := func(got, want time.Duration) bool {
		d := got - want
		return d >= -time.Millisecond && d <= time.Millisecond
	}
	if p := r.Quantile(0.50); !near(p, 50*time.Millisecond) {
		t.Errorf("p50 = %v", p)
	}
	if p := r.Quantile(0.99); !near(p, 99*time.Millisecond) {
		t.Errorf("p99 = %v", p)
	}
	var empty Recorder
	if empty.Quantile(0.5) != 0 || empty.Count() != 0 {
		t.Error("an empty recorder reports zeros")
	}
}

func TestRecorder_Concurrent(t *testing.T) {
	var r Recorder
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				r.Add(time.Millisecond)
			}
		}()
	}
	wg.Wait()
	if r.Count() != 100000 {
		t.Fatalf("count = %d", r.Count())
	}
}

func TestTally(t *testing.T) {
	var c Tally
	c.Inc("200")
	c.Inc("200")
	c.Inc("429 RATE_LIMITED")
	if got := c.String(); got != "200=2 429 RATE_LIMITED=1" {
		t.Fatalf("tally = %q", got)
	}
}
