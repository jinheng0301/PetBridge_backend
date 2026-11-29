package ratelimit

import (
	"context"
	"sync"
	"time"
)

type memEntry struct {
	count   int64
	expires time.Time
}

const (
	memCap           = 100_000
	memSweepEvery    = 30 * time.Second
	memSweepFullWait = 10 * time.Second // between sweeps while full
)

// Memory is an in-process Counter. The clock is injected for tests. Expired
// entries are swept as a side effect of Incr, and counters stop being created
// at the cap, so a flood of addresses cannot grow it without bound.
type Memory struct {
	mu        sync.Mutex
	now       func() time.Time
	data      map[string]memEntry
	cap       int
	onFull    func()
	lastSweep time.Time
}

func NewMemory(now func() time.Time) *Memory {
	return &Memory{now: now, data: make(map[string]memEntry), cap: memCap, lastSweep: now()}
}

// WithCap sets how many entries may exist before new counters are refused;
// onFull (may be nil) is called for each one refused.
func (m *Memory) WithCap(n int, onFull func()) *Memory {
	m.cap, m.onFull = n, onFull
	return m
}

// Len is the number of entries held, expired ones included.
func (m *Memory) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.data)
}

// sweep drops expired entries if the last sweep is at least every ago.
func (m *Memory) sweep(now time.Time, every time.Duration) {
	if now.Sub(m.lastSweep) < every {
		return
	}
	m.lastSweep = now
	for k, e := range m.data {
		if !e.expires.After(now) {
			delete(m.data, k)
		}
	}
}

func (m *Memory) live(key string, now time.Time) (memEntry, bool) {
	e, ok := m.data[key]
	if ok && !e.expires.After(now) {
		delete(m.data, key)
		return memEntry{}, false
	}
	return e, ok
}

func (m *Memory) Incr(_ context.Context, key string, window time.Duration) (Hit, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	m.sweep(now, memSweepEvery)
	e, ok := m.live(key, now)
	if !ok {
		if len(m.data) >= m.cap {
			m.sweep(now, memSweepFullWait)
		}
		if len(m.data) >= m.cap {
			// Refusing would lock every new user out; counters that already
			// exist keep limiting.
			if m.onFull != nil {
				m.onFull()
			}
			return Hit{Count: 1, Resets: window}, nil
		}
		e = memEntry{expires: now.Add(window)}
	}
	e.count++
	m.data[key] = e
	return Hit{Count: e.count, Resets: e.expires.Sub(now)}, nil
}

func (m *Memory) SetFlag(_ context.Context, key string, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = memEntry{count: 1, expires: m.now().Add(ttl)}
	return nil
}

func (m *Memory) FlagTTL(_ context.Context, key string) (time.Duration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	e, ok := m.live(key, now)
	if !ok {
		return 0, nil
	}
	return e.expires.Sub(now), nil
}

func (m *Memory) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}
