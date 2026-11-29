package ratelimit

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestMemory_SweepsExpired(t *testing.T) {
	clk := newFakeClock()
	m := NewMemory(clk.now).WithCap(1_000_000, nil)
	ctx := context.Background()
	for i := 0; i < 200_000; i++ {
		_, _ = m.Incr(ctx, fmt.Sprint("ip", i), time.Minute)
	}
	if m.Len() != 200_000 {
		t.Fatalf("Len = %d before expiry", m.Len())
	}
	clk.advance(2 * time.Minute)
	_, _ = m.Incr(ctx, "another", time.Minute)
	if m.Len() != 1 {
		t.Fatalf("Len = %d after expiry, want 1", m.Len())
	}
}

func TestMemory_SweepsAtMostEvery30Seconds(t *testing.T) {
	clk := newFakeClock()
	m := NewMemory(clk.now)
	ctx := context.Background()
	clk.advance(30 * time.Second)
	_, _ = m.Incr(ctx, "sweeps", time.Hour) // this call swept
	_, _ = m.Incr(ctx, "short", time.Second)
	clk.advance(29 * time.Second)
	_, _ = m.Incr(ctx, "x", time.Hour)
	if m.Len() != 3 {
		t.Fatalf("Len = %d, want 3: swept again too early", m.Len())
	}
	clk.advance(time.Second)
	_, _ = m.Incr(ctx, "x", time.Hour)
	if m.Len() != 2 {
		t.Fatalf("Len = %d, want 2", m.Len())
	}
}

func TestMemory_CapKeepsExistingLimits(t *testing.T) {
	clk := newFakeClock()
	full := 0
	m := NewMemory(clk.now).WithCap(3, func() { full++ })
	ctx := context.Background()
	for _, k := range []string{"a", "b", "c"} {
		_, _ = m.Incr(ctx, k, time.Minute)
	}
	for i := 0; i < 2; i++ {
		h, err := m.Incr(ctx, "new", time.Minute)
		if err != nil || h.Count != 1 || h.Resets != time.Minute {
			t.Fatalf("untracked key: %+v %v", h, err)
		}
	}
	if m.Len() != 3 || full != 2 {
		t.Fatalf("Len = %d, onFull calls = %d", m.Len(), full)
	}
	if h, _ := m.Incr(ctx, "a", time.Minute); h.Count != 2 {
		t.Fatalf("existing key stopped counting: %+v", h)
	}
	// A cooldown must hold even then.
	_ = m.SetFlag(ctx, "cd", time.Hour)
	if d, _ := m.FlagTTL(ctx, "cd"); d != time.Hour {
		t.Fatalf("flag refused while full: %v", d)
	}
	// Once the windows have passed, new keys are counted again.
	clk.advance(61 * time.Second)
	_, _ = m.Incr(ctx, "new", time.Minute)
	if h, _ := m.Incr(ctx, "new", time.Minute); h.Count != 2 {
		t.Fatalf("new key not tracked after expiry: %+v", h)
	}
}

func TestMemory_FullSweepsAtMostEvery10Seconds(t *testing.T) {
	clk := newFakeClock()
	m := NewMemory(clk.now).WithCap(1, nil)
	ctx := context.Background()
	_, _ = m.Incr(ctx, "a", 5*time.Second)
	clk.advance(9 * time.Second) // "a" has expired, but the last sweep was 9s ago
	_, _ = m.Incr(ctx, "b", time.Minute)
	if h, _ := m.Incr(ctx, "b", time.Minute); h.Count != 1 {
		t.Fatalf("swept too early: %+v", h)
	}
	clk.advance(time.Second)
	_, _ = m.Incr(ctx, "b", time.Minute)
	if h, _ := m.Incr(ctx, "b", time.Minute); h.Count != 2 {
		t.Fatalf("not swept after 10s: %+v", h)
	}
}

func TestJoinGuard_UserMinute(t *testing.T) {
	clk := newFakeClock()
	g := NewJoinGuard(NewMemory(clk.now))
	ctx := context.Background()
	for i := 1; i <= 10; i++ {
		if ok, _ := g.Allow(ctx, "u1", fmt.Sprint("ip", i)); !ok {
			t.Fatalf("attempt %d denied", i)
		}
	}
	ok, retry := g.Allow(ctx, "u1", "ip-x")
	if ok || retry <= 0 || retry > time.Minute {
		t.Fatalf("11th: ok=%v retry=%v", ok, retry)
	}
	if ok, _ := g.Allow(ctx, "u2", "ip-x"); !ok {
		t.Fatal("other user must be unaffected")
	}
	clk.advance(time.Minute + time.Second)
	if ok, _ := g.Allow(ctx, "u1", "ip-x"); !ok {
		t.Fatal("window should have reset")
	}
}

func TestJoinGuard_IPCountsOnlyFailures(t *testing.T) {
	clk := newFakeClock()
	g := NewJoinGuard(NewMemory(clk.now))
	ctx := context.Background()
	// A whole school behind one address, all with good codes.
	for i := 1; i <= 100; i++ {
		if ok, _ := g.Allow(ctx, fmt.Sprint("u", i), "1.2.3.4"); !ok {
			t.Fatalf("honest attempt %d denied", i)
		}
	}
	for i := 1; i <= 29; i++ {
		g.RecordFailure(ctx, fmt.Sprint("g", i), "1.2.3.4")
	}
	if ok, _ := g.Allow(ctx, "u-29", "1.2.3.4"); !ok {
		t.Fatal("denied after 29 failures")
	}
	clk.advance(10 * time.Minute)
	g.RecordFailure(ctx, "g30", "1.2.3.4")
	ok, retry := g.Allow(ctx, "u-30", "1.2.3.4")
	if ok || retry <= 0 || retry > 50*time.Minute {
		t.Fatalf("after 30 failures: ok=%v retry=%v, want denied until the window ends", ok, retry)
	}
	if ok, _ := g.Allow(ctx, "u-30", "5.6.7.8"); !ok {
		t.Fatal("other IP must be unaffected")
	}
	clk.advance(50*time.Minute + time.Second)
	if ok, _ := g.Allow(ctx, "u-31", "1.2.3.4"); !ok {
		t.Fatal("window should have reset")
	}
}

func TestJoinGuard_IPAttempts300(t *testing.T) {
	clk := newFakeClock()
	g := NewJoinGuard(NewMemory(clk.now))
	ctx := context.Background()
	for i := 1; i <= 300; i++ {
		if ok, _ := g.Allow(ctx, fmt.Sprint("u", i), "1.2.3.4"); !ok {
			t.Fatalf("attempt %d denied", i)
		}
	}
	if ok, retry := g.Allow(ctx, "u301", "1.2.3.4"); ok || retry <= 0 {
		t.Fatalf("301st: ok=%v retry=%v", ok, retry)
	}
}

func TestJoinGuard_DegradedLimits(t *testing.T) {
	clk := newFakeClock()
	calls := 0
	g := NewJoinGuard(NewFallback(failingCounter{}, NewMemory(clk.now), func(error) { calls++ }))
	ctx := context.Background()
	for i := 1; i <= 15; i++ {
		if ok, _ := g.Allow(ctx, fmt.Sprint("u", i), "1.2.3.4"); !ok {
			t.Fatalf("denied after %d failures", i-1)
		}
		g.RecordFailure(ctx, fmt.Sprint("g", i), "1.2.3.4")
	}
	if ok, _ := g.Allow(ctx, "u16", "1.2.3.4"); ok {
		t.Fatal("allowed after 15 failures while degraded")
	}
	for i := 1; i <= 150; i++ {
		if ok, _ := g.Allow(ctx, fmt.Sprint("v", i), "5.6.7.8"); !ok {
			t.Fatalf("attempt %d denied", i)
		}
	}
	if ok, _ := g.Allow(ctx, "v151", "5.6.7.8"); ok {
		t.Fatal("151st attempt allowed while degraded")
	}
	if calls == 0 {
		t.Fatal("onFallback was not called")
	}
}

func TestJoinGuard_CooldownSpendsNothing(t *testing.T) {
	clk := newFakeClock()
	m := NewMemory(clk.now)
	g := NewJoinGuard(m)
	before := m.Len()
	for i := 0; i < 20; i++ {
		g.Cooldown(context.Background(), "u1")
	}
	if m.Len() != before {
		t.Fatalf("Cooldown created %d keys", m.Len()-before)
	}
}
