package main

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Recorder collects latencies and reports quantiles. Safe for concurrent use.
type Recorder struct {
	mu sync.Mutex
	d  []time.Duration
}

func (r *Recorder) Add(d time.Duration) {
	r.mu.Lock()
	r.d = append(r.d, d)
	r.mu.Unlock()
}

func (r *Recorder) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.d)
}

// Quantile returns the q-th quantile (nearest rank), 0 when empty.
func (r *Recorder) Quantile(q float64) time.Duration {
	r.mu.Lock()
	s := append([]time.Duration(nil), r.d...)
	r.mu.Unlock()
	if len(s) == 0 {
		return 0
	}
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	i := int(q*float64(len(s))+0.5) - 1
	if i < 0 {
		i = 0
	}
	if i >= len(s) {
		i = len(s) - 1
	}
	return s[i]
}

func (r *Recorder) String() string {
	return fmt.Sprintf("n=%d p50=%v p95=%v p99=%v", r.Count(),
		r.Quantile(0.50).Round(time.Millisecond), r.Quantile(0.95).Round(time.Millisecond), r.Quantile(0.99).Round(time.Millisecond))
}

// Tally counts outcomes by label. Safe for concurrent use.
type Tally struct {
	mu sync.Mutex
	m  map[string]int
}

func (t *Tally) Inc(label string) {
	t.mu.Lock()
	if t.m == nil {
		t.m = map[string]int{}
	}
	t.m[label]++
	t.mu.Unlock()
}

func (t *Tally) Get(label string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.m[label]
}

// String lists the labels in order as label=count.
func (t *Tally) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	keys := make([]string, 0, len(t.m))
	for k := range t.m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s=%d", k, t.m[k])
	}
	return strings.Join(parts, " ")
}
