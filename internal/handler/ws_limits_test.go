package handler_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestWS_MaxConns(t *testing.T) {
	a := newWSApp(t, wsOpts{maxConns: 1})
	o := a.onboarded(t, "o@x.test", "18_plus")
	b := a.onboarded(t, "b@x.test", "18_plus")
	first := a.dial(t, o.token)
	_, resp, err := a.dialRaw(t, b.token)
	if err == nil || resp == nil || resp.StatusCode != http.StatusServiceUnavailable || resp.Header.Get("Retry-After") != "3" {
		t.Fatalf("second connection: %v %v", resp, err)
	}
	if n := a.ws.Conns(); n != 1 {
		t.Fatalf("Conns = %d, want 1", n)
	}
	first.c.Close(websocket.StatusNormalClosure, "")
	deadline := time.Now().Add(3 * time.Second)
	for {
		c, _, err := a.dialRaw(t, b.token)
		if err == nil {
			c.CloseNow()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("no room after the first left: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// A keep-alive connection that served an ordinary request (and so got a write
// deadline) is upgraded; the socket must outlive that deadline.
func TestWS_SurvivesWriteDeadlineOfEarlierRequest(t *testing.T) {
	a := newWSApp(t, wsOpts{writeTimeout: 300 * time.Millisecond})
	o := a.onboarded(t, "o@x.test", "18_plus")
	tr := &http.Transport{MaxIdleConnsPerHost: 1}
	hc := &http.Client{Transport: tr}
	defer tr.CloseIdleConnections()
	resp, err := hc.Get(a.srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, a.srv.URL+"/api/v1/ws", &websocket.DialOptions{
		HTTPClient: hc, HTTPHeader: http.Header{"Authorization": {"Bearer " + o.token}}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	if _, _, err := c.Read(ctx); err != nil { // hello
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	if err := c.Write(ctx, websocket.MessageText, []byte(`{"t":"nope","id":"x"}`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.Read(ctx); err != nil {
		t.Fatalf("socket died with the earlier deadline: %v", err)
	}
}
