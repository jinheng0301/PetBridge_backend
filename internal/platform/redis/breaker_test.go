package redis

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// stubRedis speaks just enough RESP for PING and SET-like commands. While hung
// it accepts connections and never answers, like a frozen server.
type stubRedis struct {
	ln      net.Listener
	hung    atomic.Bool
	reply   atomic.Value // string: the RESP reply to ordinary commands
	served  atomic.Int32 // ordinary commands received
	mu      sync.Mutex
	conns   []net.Conn
	closing atomic.Bool
}

func newStubRedis(t *testing.T) *stubRedis {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &stubRedis{ln: ln}
	s.reply.Store("+OK\r\n")
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.conns = append(s.conns, c)
			s.mu.Unlock()
			go s.serve(c)
		}
	}()
	t.Cleanup(func() {
		ln.Close()
		s.mu.Lock()
		defer s.mu.Unlock()
		for _, c := range s.conns {
			c.Close()
		}
	})
	return s
}

func (s *stubRedis) serve(c net.Conn) {
	r := bufio.NewReader(c)
	for {
		args, err := readCommand(r)
		if err != nil {
			return
		}
		name := strings.ToUpper(args[0])
		setup := name == "HELLO" || name == "CLIENT" || name == "AUTH" || name == "SELECT"
		if !setup {
			s.served.Add(1)
		}
		if s.hung.Load() {
			continue
		}
		switch {
		case name == "HELLO":
			fmt.Fprint(c, "-ERR unknown command 'HELLO'\r\n") // RESP2 fallback
		case setup:
			fmt.Fprint(c, "+OK\r\n")
		case name == "MULTI":
			fmt.Fprint(c, "+OK\r\n")
		default:
			fmt.Fprint(c, s.reply.Load().(string))
		}
	}
}

func readCommand(r *bufio.Reader) ([]string, error) {
	var n int
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if _, err := fmt.Sscanf(line, "*%d", &n); err != nil || n == 0 {
		return nil, errors.New("bad command")
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		if _, err := r.ReadString('\n'); err != nil { // $len
			return nil, err
		}
		v, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		out = append(out, strings.TrimRight(v, "\r\n"))
	}
	return out, nil
}

// client has New's settings with short timeouts.
func (s *stubRedis) client(t *testing.T) *goredis.Client {
	t.Helper()
	c, err := New("redis://" + s.ln.Addr().String() + "/0")
	if err != nil {
		t.Fatal(err)
	}
	opt := *c.Options()
	c.Close()
	opt.ReadTimeout, opt.WriteTimeout, opt.DialTimeout = 100*time.Millisecond, 100*time.Millisecond, 100*time.Millisecond
	c = goredis.NewClient(&opt)
	t.Cleanup(func() { c.Close() })
	return c
}

type changes struct {
	mu   sync.Mutex
	seen []bool
}

func (c *changes) add(open bool) { c.mu.Lock(); c.seen = append(c.seen, open); c.mu.Unlock() }
func (c *changes) all() []bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]bool(nil), c.seen...)
}

var ctxBG = context.Background()

func get(c *goredis.Client) error { return c.Set(ctxBG, "k", "v", 0).Err() }

func fiveFailures(t *testing.T, c *goredis.Client) {
	t.Helper()
	for i := 0; i < 5; i++ {
		if err := get(c); err == nil || errors.Is(err, ErrBreakerOpen) {
			t.Fatalf("failure %d: %v", i+1, err)
		}
	}
}

func TestBreaker_OpensAfterFiveFailures(t *testing.T) {
	s := newStubRedis(t)
	c, ch := s.client(t), &changes{}
	WithBreaker(c, ch.add)
	if err := get(c); err != nil {
		t.Fatalf("healthy: %v", err)
	}
	s.hung.Store(true)
	fiveFailures(t, c)
	start := time.Now()
	err := get(c)
	if !errors.Is(err, ErrBreakerOpen) || time.Since(start) > 10*time.Millisecond {
		t.Fatalf("6th call: %v after %v", err, time.Since(start))
	}
	if got := ch.all(); len(got) != 1 || !got[0] {
		t.Fatalf("changes = %v, want [true]", got)
	}
}

func TestBreaker_OpenIsFastForManyCallers(t *testing.T) {
	s := newStubRedis(t)
	c := s.client(t)
	WithBreaker(c, nil)
	s.hung.Store(true)
	fiveFailures(t, c)
	var slow atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 300; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			if err := get(c); !errors.Is(err, ErrBreakerOpen) || time.Since(start) > 50*time.Millisecond {
				slow.Add(1)
			}
		}()
	}
	wg.Wait()
	if slow.Load() != 0 {
		t.Fatalf("%d of 300 callers waited", slow.Load())
	}
}

func TestBreaker_RecoversWithinThreeSeconds(t *testing.T) {
	s := newStubRedis(t)
	c, ch := s.client(t), &changes{}
	WithBreaker(c, ch.add)
	s.hung.Store(true)
	fiveFailures(t, c)
	s.hung.Store(false)
	deadline := time.Now().Add(3 * time.Second)
	for get(c) != nil {
		if time.Now().After(deadline) {
			t.Fatalf("not recovered after 3s; changes = %v", ch.all())
		}
		time.Sleep(20 * time.Millisecond)
	}
	if got := ch.all(); len(got) != 2 || !got[0] || got[1] {
		t.Fatalf("changes = %v, want [true false]", got)
	}
}

func TestBreaker_ProbesOne(t *testing.T) {
	s := newStubRedis(t)
	c := s.client(t)
	WithBreaker(c, nil)
	s.hung.Store(true)
	fiveFailures(t, c)
	time.Sleep(breakerOpenFor + 50*time.Millisecond)
	before := s.served.Load()
	var refused atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if errors.Is(get(c), ErrBreakerOpen) {
				refused.Add(1)
			}
		}()
	}
	wg.Wait()
	if n := refused.Load(); n != 49 {
		t.Fatalf("refused = %d, want 49 (one probe)", n)
	}
	if n := s.served.Load() - before; n > 1 {
		t.Fatalf("%d commands reached the server", n)
	}
}

func TestBreaker_IgnoredErrors(t *testing.T) {
	s := newStubRedis(t)
	c, ch := s.client(t), &changes{}
	WithBreaker(c, ch.add)
	s.reply.Store("$-1\r\n")
	for i := 0; i < 10; i++ {
		if err := c.Get(ctxBG, "missing").Err(); !errors.Is(err, goredis.Nil) {
			t.Fatalf("nil reply: %v", err)
		}
	}
	s.reply.Store("-WRONGTYPE wrong kind\r\n")
	for i := 0; i < 10; i++ {
		if err := get(c); err == nil || !strings.Contains(err.Error(), "WRONGTYPE") {
			t.Fatalf("error reply: %v", err)
		}
	}
	s.hung.Store(true)
	for i := 0; i < 10; i++ {
		ctx, cancel := context.WithTimeout(ctxBG, time.Millisecond)
		_ = c.Set(ctx, "k", "v", 0).Err()
		cancel()
	}
	s.hung.Store(false)
	if got := ch.all(); len(got) != 0 {
		t.Fatalf("breaker moved: %v", got)
	}
}

func TestBreaker_PoolTimeoutIsNotAFailure(t *testing.T) {
	s := newStubRedis(t)
	c, ch := s.client(t), &changes{}
	opt := *c.Options()
	opt.PoolSize, opt.PoolTimeout = 1, time.Millisecond
	small := goredis.NewClient(&opt)
	t.Cleanup(func() { small.Close() })
	WithBreaker(small, ch.add)
	hold := small.Conn() // takes the only connection
	defer hold.Close()
	if err := hold.Ping(ctxBG).Err(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		if err := get(small); !errors.Is(err, goredis.ErrPoolTimeout) {
			t.Fatalf("call %d: %v, want a pool timeout", i, err)
		}
	}
	if got := ch.all(); len(got) != 0 {
		t.Fatalf("breaker moved: %v", got)
	}
}

func TestBreaker_PipelinesCount(t *testing.T) {
	s := newStubRedis(t)
	c := s.client(t)
	WithBreaker(c, nil)
	s.hung.Store(true)
	exec := func() error {
		_, err := c.TxPipelined(ctxBG, func(p goredis.Pipeliner) error {
			p.Incr(ctxBG, "a")
			p.Expire(ctxBG, "a", time.Minute)
			return nil
		})
		return err
	}
	for i := 0; i < 5; i++ {
		if err := exec(); err == nil || errors.Is(err, ErrBreakerOpen) {
			t.Fatalf("failure %d: %v", i+1, err)
		}
	}
	if err := exec(); !errors.Is(err, ErrBreakerOpen) {
		t.Fatalf("6th pipeline: %v", err)
	}
	if err := get(c); !errors.Is(err, ErrBreakerOpen) {
		t.Fatalf("single command after it: %v", err)
	}
}

func TestNew_DialsOnce(t *testing.T) {
	c, err := New("redis://127.0.0.1:1/0")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if n := c.Options().DialerRetries; n != 1 {
		t.Fatalf("DialerRetries = %d, want 1", n)
	}
}
