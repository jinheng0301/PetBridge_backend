package pushstore

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"

	pbredis "github.com/jinheng0301/petbridge/internal/platform/redis"
	"github.com/jinheng0301/petbridge/internal/service"
)

var _ service.PushGate = (*Store)(nil)

var bg = context.Background()

func testURL() string {
	if v := os.Getenv("TEST_REDIS_URL"); v != "" {
		return v
	}
	return "redis://127.0.0.1:6379/0"
}

// newTestRedis returns a client and a key prefix unique to this test; the
// test's keys are deleted on cleanup.
func newTestRedis(t *testing.T) (*goredis.Client, string) {
	t.Helper()
	if testing.Short() {
		t.Skip("needs redis")
	}
	c, err := pbredis.Open(bg, testURL())
	if err != nil {
		t.Skipf("redis unavailable: %v", err)
	}
	prefix := fmt.Sprintf("test-%s-%d:", t.Name(), time.Now().UnixNano())
	t.Cleanup(func() {
		if keys, _ := c.Keys(bg, prefix+"*").Result(); len(keys) > 0 {
			c.Del(bg, keys...)
		}
		c.Close()
	})
	return c, prefix
}

func TestGate_Merge(t *testing.T) {
	c, p := newTestRedis(t)
	s := New(c, p)
	if f, err := s.Merge(bg, "u1", "r1"); err != nil || !f {
		t.Fatalf("first: %v %v", f, err)
	}
	if f, _ := s.Merge(bg, "u1", "r1"); f {
		t.Fatal("second in the window should be false")
	}
	if f, _ := s.Merge(bg, "u1", "r2"); !f {
		t.Fatal("another room should be true")
	}
	if ttl := c.TTL(bg, p+"push:merge:u1:r1").Val(); ttl <= 290*time.Second || ttl > 300*time.Second {
		t.Fatalf("ttl %v", ttl)
	}
}

func TestGate_NudgeOnce(t *testing.T) {
	c, p := newTestRedis(t)
	s := New(c, p)
	if f, _ := s.NudgeOnce(bg, "u1", "r1", "2026-11-29"); !f {
		t.Fatal("first")
	}
	if f, _ := s.NudgeOnce(bg, "u1", "r1", "2026-11-29"); f {
		t.Fatal("same day again")
	}
	if f, _ := s.NudgeOnce(bg, "u1", "r1", "2026-11-30"); !f {
		t.Fatal("next day")
	}
	if ttl := c.TTL(bg, p+"push:nudge:u1:r1:2026-11-29").Val(); ttl <= 93500*time.Second || ttl > 93600*time.Second {
		t.Fatalf("ttl %v", ttl)
	}
}

func TestGate_CountDaily(t *testing.T) {
	c, p := newTestRedis(t)
	s := New(c, p)
	for i := int64(1); i <= 11; i++ {
		if n, err := s.CountDaily(bg, "u1", "2026-11-29"); err != nil || n != i {
			t.Fatalf("call %d: %d %v", i, n, err)
		}
	}
	if ttl := c.TTL(bg, p+"push:daily:u1:2026-11-29").Val(); ttl <= 93500*time.Second || ttl > 93600*time.Second {
		t.Fatalf("ttl %v", ttl)
	}
}

func TestGate_WidgetWindow(t *testing.T) {
	c, p := newTestRedis(t)
	s := New(c, p)
	now := time.Now()
	if f, _, err := s.WidgetWindow(bg, "u1", "r1", now); err != nil || !f {
		t.Fatalf("first: %v %v", f, err)
	}
	f, end, err := s.WidgetWindow(bg, "u1", "r1", now)
	if err != nil || f {
		t.Fatalf("second: %v %v", f, err)
	}
	if d := end.Sub(now.Add(300 * time.Second)); d < -2*time.Second || d > 2*time.Second {
		t.Fatalf("endsAt off by %v", d)
	}
}

func TestGate_Gated(t *testing.T) {
	c, p := newTestRedis(t)
	s := New(c, p)
	if g, err := s.Gated(bg, "task-1"); err != nil || g {
		t.Fatalf("before: %v %v", g, err)
	}
	if err := s.MarkGated(bg, "task-1"); err != nil {
		t.Fatal(err)
	}
	if g, _ := s.Gated(bg, "task-1"); !g {
		t.Fatal("after mark")
	}
	if g, _ := s.Gated(bg, "task-2"); g {
		t.Fatal("other task")
	}
	if ttl := c.TTL(bg, p+"push:gated:task-1").Val(); ttl <= 590*time.Second || ttl > 600*time.Second {
		t.Fatalf("ttl %v", ttl)
	}
}
