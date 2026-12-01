package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"
)

// client talks to the API as one simulated user.
type client struct {
	base string // http://host:port
	http *http.Client
}

func newClient(base string) *client {
	return &client{base: strings.TrimRight(base, "/"), http: &http.Client{
		Timeout:   15 * time.Second,
		Transport: &http.Transport{MaxIdleConns: 2000, MaxIdleConnsPerHost: 2000, IdleConnTimeout: 30 * time.Second},
	}}
}

// result is one HTTP call: its status and error code, and the data object.
type result struct {
	Status int
	Code   string
	Data   json.RawMessage
}

// label is the tally key: "200" or "429 RATE_LIMITED", "ERR" for transport errors.
func (r result) label() string {
	if r.Status == 0 {
		return "ERR " + r.Code
	}
	if r.Code != "" {
		return fmt.Sprintf("%d %s", r.Status, r.Code)
	}
	return fmt.Sprint(r.Status)
}

func (c *client) do(ctx context.Context, u vuser, method, path string, body any) (result, time.Duration) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, rd)
	if err != nil {
		return result{Code: err.Error()}, 0
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+u.Token)
	req.Header.Set("X-Forwarded-For", u.IP)
	start := time.Now()
	res, err := c.http.Do(req)
	took := time.Since(start)
	if err != nil {
		return result{Code: shortErr(err)}, took
	}
	defer res.Body.Close()
	var env struct {
		Data  json.RawMessage `json:"data"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	_ = json.NewDecoder(res.Body).Decode(&env)
	return result{Status: res.StatusCode, Code: env.Error.Code, Data: env.Data}, took
}

func shortErr(err error) string {
	s := err.Error()
	if i := strings.LastIndex(s, ": "); i >= 0 {
		s = s[i+2:]
	}
	if len(s) > 40 {
		s = s[:40]
	}
	return s
}

// frame is a server WebSocket frame.
type frame struct {
	T string          `json:"t"`
	D json.RawMessage `json:"d"`
}

// dial opens the user's WebSocket. Frames go to onFrame until ctx ends or the
// socket drops; dropped reports an unexpected close.
func (c *client) dial(ctx context.Context, u vuser) (*websocket.Conn, time.Duration, error) {
	h := http.Header{}
	h.Set("Authorization", "Bearer "+u.Token)
	h.Set("X-Forwarded-For", u.IP)
	start := time.Now()
	conn, _, err := websocket.Dial(ctx, strings.Replace(c.base, "http", "ws", 1)+"/api/v1/ws",
		&websocket.DialOptions{HTTPHeader: h, HTTPClient: c.http})
	if err != nil {
		return nil, 0, err
	}
	conn.SetReadLimit(1 << 20)
	return conn, time.Since(start), nil
}

func sendFrame(ctx context.Context, conn *websocket.Conn, t, id string, d any) error {
	b, _ := json.Marshal(map[string]any{"t": t, "id": id, "d": d})
	return conn.Write(ctx, websocket.MessageText, b)
}

// readFrames reads until the socket closes and returns the read error.
func readFrames(ctx context.Context, conn *websocket.Conn, onFrame func(frame)) error {
	for {
		_, b, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		var f frame
		if json.Unmarshal(b, &f) == nil {
			onFrame(f)
		}
	}
}

// metricsSnapshot returns the memory lines of a Prometheus endpoint, or "".
func metricsSnapshot(url string) string {
	if url == "" {
		return ""
	}
	res, err := http.Get(url)
	if err != nil {
		return "metrics: " + err.Error()
	}
	defer res.Body.Close()
	var out []string
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		l := sc.Text()
		for _, p := range []string{"go_memstats_heap_inuse_bytes ", "process_resident_memory_bytes ", "go_goroutines ", "petbridge_ws_connections "} {
			if strings.HasPrefix(l, p) {
				out = append(out, l)
			}
		}
	}
	return strings.Join(out, "\n")
}
