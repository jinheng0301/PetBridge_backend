package server

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/platform/logger"
)

// limitModule has a route that blocks until released, and friends.
type limitModule struct {
	entered chan struct{}
	release chan struct{}
}

func newLimitModule() *limitModule {
	return &limitModule{entered: make(chan struct{}, 100), release: make(chan struct{})}
}

func (m *limitModule) Routes(v1 *gin.RouterGroup) {
	v1.GET("/block", func(c *gin.Context) {
		m.entered <- struct{}{}
		select {
		case <-m.release:
			c.Status(http.StatusOK)
		case <-c.Request.Context().Done():
			handler.FailInternal(c, c.Request.Context().Err())
		}
	})
	v1.GET("/fast", func(c *gin.Context) { c.Status(http.StatusOK) })
	v1.GET("/panic", func(*gin.Context) { panic("boom") })
	v1.POST("/echo", func(c *gin.Context) {
		b, _ := io.ReadAll(c.Request.Body)
		c.String(http.StatusOK, string(b))
	})
	v1.GET("/big", func(c *gin.Context) {
		// Many writes: Windows accepts one write of any size at once.
		chunk := []byte(strings.Repeat("x", 1<<20))
		for i := 0; i < 64; i++ {
			if _, err := c.Writer.Write(chunk); err != nil {
				return
			}
		}
	})
	v1.GET("/ws", func(c *gin.Context) { c.String(http.StatusOK, "upgraded") })
}

type rejects struct {
	mu   sync.Mutex
	seen map[string]int
}

func (r *rejects) add(reason string) { r.mu.Lock(); r.seen[reason]++; r.mu.Unlock() }
func (r *rejects) count(reason string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.seen[reason]
}

func limitServer(t *testing.T, o Options, m *limitModule) (*httptest.Server, *rejects) {
	t.Helper()
	rej := &rejects{seen: map[string]int{}}
	o.OnReject = rej.add
	srv := httptest.NewServer(NewRouterWith(logger.New("error", quietLogger()), o,
		handler.NewHealthHandler(okProbe, okProbe), m))
	t.Cleanup(srv.Close)
	return srv, rej
}

func fetch(t *testing.T, url string, hdr ...string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	for i := 0; i < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

// hold starts n requests to /block and waits until they are being served.
func hold(t *testing.T, srv *httptest.Server, m *limitModule, n int, hdr ...string) *sync.WaitGroup {
	t.Helper()
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/block", nil)
			for i := 0; i < len(hdr); i += 2 {
				req.Header.Set(hdr[i], hdr[i+1])
			}
			if resp, err := http.DefaultClient.Do(req); err == nil {
				resp.Body.Close()
			}
		}()
	}
	for i := 0; i < n; i++ {
		select {
		case <-m.entered:
		case <-time.After(3 * time.Second):
			t.Fatal("request never reached the handler")
		}
	}
	return &wg
}

func wantBusy(t *testing.T, resp *http.Response, body string) {
	t.Helper()
	if resp.StatusCode != 503 || resp.Header.Get("Retry-After") != "3" || !strings.Contains(body, `"NOT_READY"`) {
		t.Fatalf("%d Retry-After=%q %s", resp.StatusCode, resp.Header.Get("Retry-After"), body)
	}
}

func TestLimit_GlobalRejectsAtOnce(t *testing.T) {
	m := newLimitModule()
	srv, rej := limitServer(t, Options{MaxInFlight: 2}, m)
	wg := hold(t, srv, m, 2)
	start := time.Now()
	resp, body := fetch(t, srv.URL+"/api/v1/fast")
	wantBusy(t, resp, body)
	if d := time.Since(start); d > 200*time.Millisecond {
		t.Errorf("rejected after %v", d)
	}
	if rej.count("global") != 1 {
		t.Errorf("rejects = %v", rej.seen)
	}
	close(m.release)
	wg.Wait()
	if resp, _ := fetch(t, srv.URL+"/api/v1/fast"); resp.StatusCode != 200 {
		t.Fatalf("after release: %d", resp.StatusCode)
	}
}

func TestLimit_PerIP(t *testing.T) {
	m := newLimitModule()
	srv, rej := limitServer(t, Options{MaxInFlightIP: 2, TrustedProxies: []string{"127.0.0.1"}}, m)
	wg := hold(t, srv, m, 2, "X-Forwarded-For", "203.0.113.7")
	resp, body := fetch(t, srv.URL+"/api/v1/fast", "X-Forwarded-For", "203.0.113.7")
	wantBusy(t, resp, body)
	if rej.count("ip") != 1 {
		t.Errorf("rejects = %v", rej.seen)
	}
	if resp, _ := fetch(t, srv.URL+"/api/v1/fast", "X-Forwarded-For", "203.0.113.8"); resp.StatusCode != 200 {
		t.Fatalf("other address: %d", resp.StatusCode)
	}
	close(m.release)
	wg.Wait()
	if resp, _ := fetch(t, srv.URL+"/api/v1/fast", "X-Forwarded-For", "203.0.113.7"); resp.StatusCode != 200 {
		t.Fatalf("after release: %d", resp.StatusCode)
	}
}

func TestLimit_SlowBodiesHoldNoSlot(t *testing.T) {
	m := newLimitModule()
	srv, _ := limitServer(t, Options{MaxInFlight: 2}, m)
	for i := 0; i < 10; i++ {
		c, err := net.Dial("tcp", srv.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		fmt.Fprintf(c, "POST /api/v1/echo HTTP/1.1\r\nHost: x\r\nContent-Length: 100\r\n\r\nhalf")
	}
	time.Sleep(200 * time.Millisecond)
	if resp, body := fetch(t, srv.URL+"/api/v1/fast"); resp.StatusCode != 200 {
		t.Fatalf("slow uploads starved others: %d %s", resp.StatusCode, body)
	}
}

// Bodies are read before any other limit, so one address must not be able to
// keep many uploads (and their memory) open.
func TestLimit_UploadsPerIP(t *testing.T) {
	m := newLimitModule()
	srv, rej := limitServer(t, Options{MaxPendingIP: 3, TrustedProxies: []string{"127.0.0.1"}}, m)
	for i := 0; i < 3; i++ {
		c, err := net.Dial("tcp", srv.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		fmt.Fprintf(c, "POST /api/v1/echo HTTP/1.1\r\nHost: x\r\nX-Forwarded-For: 203.0.113.7\r\nContent-Length: 100\r\n\r\nhalf")
	}
	time.Sleep(200 * time.Millisecond)
	resp, body := fetch(t, srv.URL+"/api/v1/fast", "X-Forwarded-For", "203.0.113.7")
	wantBusy(t, resp, body)
	if rej.count("ip") != 1 {
		t.Errorf("rejects = %v", rej.seen)
	}
	if resp, _ := fetch(t, srv.URL+"/api/v1/fast", "X-Forwarded-For", "203.0.113.8"); resp.StatusCode != 200 {
		t.Fatalf("other address: %d", resp.StatusCode)
	}
}

func TestLimit_SlotReleasedOnPanicAndCancel(t *testing.T) {
	m := newLimitModule()
	srv, _ := limitServer(t, Options{MaxInFlight: 1, MaxInFlightIP: 1}, m)
	for i := 0; i < 3; i++ {
		if resp, _ := fetch(t, srv.URL+"/api/v1/panic"); resp.StatusCode != 500 {
			t.Fatalf("panic: %d", resp.StatusCode)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/api/v1/block", nil)
		if resp, err := http.DefaultClient.Do(req); err == nil {
			resp.Body.Close()
		}
	}()
	<-m.entered
	cancel()
	<-done
	deadline := time.Now().Add(2 * time.Second)
	for {
		resp, _ := fetch(t, srv.URL+"/api/v1/fast")
		if resp.StatusCode == 200 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("slot never came back: %d", resp.StatusCode)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestBufferBody(t *testing.T) {
	srv, _ := limitServer(t, Options{}, newLimitModule())
	send := func(body io.Reader) (int, string) {
		resp, err := http.Post(srv.URL+"/api/v1/echo", "application/json", body)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	full := strings.Repeat("a", handler.MaxBodyBytes)
	if code, got := send(strings.NewReader(full)); code != 200 || got != full {
		t.Fatalf("64 KiB: %d, %d bytes", code, len(got))
	}
	// No Content-Length (chunked) must not get around the cap.
	if code, got := send(io.MultiReader(strings.NewReader(full), strings.NewReader("a"))); code != 400 || !strings.Contains(got, "VALIDATION_FAILED") {
		t.Fatalf("over 64 KiB: %d %s", code, got)
	}
	if code, got := send(http.NoBody); code != 200 || got != "" {
		t.Fatalf("empty: %d %q", code, got)
	}
}

func TestDeadline_HandlerSeesTimeout(t *testing.T) {
	m := newLimitModule()
	srv, rej := limitServer(t, Options{RequestTimeout: 50 * time.Millisecond}, m)
	resp, body := fetch(t, srv.URL+"/api/v1/block")
	wantBusy(t, resp, body)
	if rej.count("timeout") != 1 {
		t.Errorf("rejects = %v", rej.seen)
	}
}

func TestLimit_ExemptRoutes(t *testing.T) {
	m := newLimitModule()
	srv, _ := limitServer(t, Options{MaxInFlight: 1, MaxInFlightIP: 1}, m)
	hold(t, srv, m, 1)
	defer close(m.release)
	for _, path := range []string{"/healthz", "/readyz", "/api/v1/ws"} {
		if resp, body := fetch(t, srv.URL+path); resp.StatusCode != 200 {
			t.Errorf("%s: %d %s", path, resp.StatusCode, body)
		}
	}
}

// A client that does not read its response must not hold the handler forever.
func TestWriteDeadline_SlowReader(t *testing.T) {
	srv, _ := limitServer(t, Options{MaxInFlight: 1, WriteTimeout: 300 * time.Millisecond}, newLimitModule())
	c, err := net.Dial("tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	fmt.Fprint(c, "GET /api/v1/big HTTP/1.1\r\nHost: x\r\n\r\n")
	deadline := time.Now().Add(3 * time.Second)
	time.Sleep(100 * time.Millisecond)
	for {
		if resp, _ := fetch(t, srv.URL+"/api/v1/fast"); resp.StatusCode == 200 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("a reader that stalls still holds the only slot")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// The deadline of one request must not break a later one on the connection.
func TestWriteDeadline_IdleConnectionStillWorks(t *testing.T) {
	srv, _ := limitServer(t, Options{WriteTimeout: 200 * time.Millisecond}, newLimitModule())
	c, err := net.Dial("tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	br := bufio.NewReader(c)
	for _, path := range []string{"/api/v1/fast", "/healthz", "/nope", "/api/v1/ws", "/api/v1/fast"} {
		fmt.Fprintf(c, "GET %s HTTP/1.1\r\nHost: x\r\n\r\n", path)
		_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
		resp, err := http.ReadResponse(br, nil)
		if err != nil {
			t.Fatalf("%s after an idle pause: %v", path, err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		time.Sleep(400 * time.Millisecond)
	}
}
