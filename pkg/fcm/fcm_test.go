package fcm

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

var _ Sender = (*Client)(nil)

func fakeFCM(t *testing.T, h http.HandlerFunc) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return s
}

func testClient(url string) *Client {
	return NewClient("p1", url, oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "tok"}), nil)
}

func TestSend_RequestShape(t *testing.T) {
	var path, auth string
	var body map[string]any
	s := fakeFCM(t, func(w http.ResponseWriter, r *http.Request) {
		path, auth = r.URL.Path, r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"name":"projects/p1/messages/1"}`))
	})
	out, err := testClient(s.URL+"/").Send(context.Background(), Message{
		Token: "dev-token", Title: "PetBridge", Body: "Mika sent you a letter",
		Data: map[string]string{"type": "message", "room_id": "r1"}, ChannelID: "messages", Tag: "r1", HighPriority: true,
	})
	if err != nil || out != Sent {
		t.Fatalf("got %v %v", out, err)
	}
	if path != "/v1/projects/p1/messages:send" || auth != "Bearer tok" {
		t.Fatalf("path %q auth %q", path, auth)
	}
	m := body["message"].(map[string]any)
	if m["token"] != "dev-token" {
		t.Fatalf("token %v", m["token"])
	}
	n := m["notification"].(map[string]any)
	if n["title"] != "PetBridge" || n["body"] != "Mika sent you a letter" {
		t.Fatalf("notification %v", n)
	}
	if d := m["data"].(map[string]any); d["type"] != "message" || d["room_id"] != "r1" {
		t.Fatalf("data %v", d)
	}
	a := m["android"].(map[string]any)
	an := a["notification"].(map[string]any)
	if a["priority"] != "HIGH" || an["channel_id"] != "messages" || an["tag"] != "r1" {
		t.Fatalf("android %v", a)
	}
	if _, ok := m["apns"]; ok {
		t.Fatal("no apns section expected")
	}
}

func TestSend_DataOnly(t *testing.T) {
	var body map[string]any
	s := fakeFCM(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
	})
	out, err := testClient(s.URL).Send(context.Background(), Message{
		Token: "t", Data: map[string]string{"type": "widget.refresh"}, ChannelID: "messages", Tag: "r1",
	})
	if err != nil || out != Sent {
		t.Fatalf("got %v %v", out, err)
	}
	m := body["message"].(map[string]any)
	if _, ok := m["notification"]; ok {
		t.Fatal("data-only must not carry notification")
	}
	a := m["android"].(map[string]any)
	if _, ok := a["notification"]; ok || a["priority"] != "NORMAL" {
		t.Fatalf("android %v", a)
	}
}

func fcmErr(status int, state, code, msg string) string {
	details := "[]"
	if code != "" {
		details = fmt.Sprintf(`[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":%q}]`, code)
	}
	return fmt.Sprintf(`{"error":{"code":%d,"message":%q,"status":%q,"details":%s}}`, status, msg, state, details)
}

func TestSend_Outcomes(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   Outcome
	}{
		{"ok", 200, `{}`, Sent},
		{"unregistered", 404, fcmErr(404, "NOT_FOUND", "UNREGISTERED", "Requested entity was not found."), BadToken},
		{"bare 404", 404, fcmErr(404, "NOT_FOUND", "", "Requested entity was not found."), Rejected},
		{"bad token", 400, fcmErr(400, "INVALID_ARGUMENT", "INVALID_ARGUMENT", "The registration token is not a valid FCM registration token"), BadToken},
		{"other 400", 400, fcmErr(400, "INVALID_ARGUMENT", "INVALID_ARGUMENT", "Invalid JSON payload"), Rejected},
		{"empty 400", 400, ``, Rejected},
		{"409", 409, `{}`, Rejected},
		{"401", 401, `{}`, AuthFailed},
		{"403", 403, `{}`, AuthFailed},
		{"429", 429, `{}`, Retryable},
		{"500", 500, `{}`, Retryable},
		{"503", 503, `{}`, Retryable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := fakeFCM(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(c.status)
				_, _ = w.Write([]byte(c.body))
			})
			out, err := testClient(s.URL).Send(context.Background(), Message{Token: "secret-token", Body: "x"})
			if out != c.want {
				t.Fatalf("got %v want %v (err %v)", out, c.want, err)
			}
			if (err == nil) != (c.want == Sent) {
				t.Fatalf("err %v for %v", err, out)
			}
			if err != nil && strings.Contains(err.Error(), "secret-token") {
				t.Fatalf("error leaks the token: %v", err)
			}
		})
	}
}

func TestSend_Timeout(t *testing.T) {
	if testing.Short() {
		t.Skip("takes 5 seconds")
	}
	release := make(chan struct{})
	s := fakeFCM(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-time.After(6 * time.Second):
		}
	})
	defer close(release)
	start := time.Now()
	out, err := testClient(s.URL).Send(context.Background(), Message{Token: "t", Body: "x"})
	d := time.Since(start)
	if out != Retryable || err == nil {
		t.Fatalf("got %v %v", out, err)
	}
	if d < 4500*time.Millisecond || d > 5800*time.Millisecond {
		t.Fatalf("took %v, want about 5s", d)
	}
}

func TestSend_ConnectionRefused(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	out, err := testClient("http://"+addr).Send(context.Background(), Message{Token: "t", Body: "x"})
	if out != Retryable || err == nil {
		t.Fatalf("got %v %v", out, err)
	}
}

type badSource struct{ err error }

func (b badSource) Token() (*oauth2.Token, error) { return nil, b.err }

func TestSend_TokenSourceError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want Outcome
	}{
		{"oauth 400", &oauth2.RetrieveError{Response: &http.Response{StatusCode: 400}}, AuthFailed},
		{"oauth 401", &oauth2.RetrieveError{Response: &http.Response{StatusCode: 401}}, AuthFailed},
		{"wrapped 403", fmt.Errorf("refresh: %w", &oauth2.RetrieveError{Response: &http.Response{StatusCode: 403}}), AuthFailed},
		{"oauth 503", &oauth2.RetrieveError{Response: &http.Response{StatusCode: 503}}, Retryable},
		{"network", errors.New("dial tcp: connection refused"), Retryable},
	}
	called := false
	s := fakeFCM(t, func(w http.ResponseWriter, r *http.Request) { called = true })
	for _, c := range cases {
		out, err := NewClient("p1", s.URL, badSource{c.err}, nil).Send(context.Background(), Message{Token: "t", Body: "x"})
		if out != c.want || err == nil {
			t.Errorf("%s: got %v %v", c.name, out, err)
		}
	}
	if called {
		t.Fatal("FCM must not be called without an access token")
	}
}

func writeCreds(t *testing.T, fields map[string]string) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	m := map[string]string{
		"type": "service_account", "project_id": "p1", "private_key_id": "k1",
		"private_key":  string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		"client_email": "fcm@p1.iam.gserviceaccount.com", "client_id": "1",
		"token_uri": "https://oauth2.googleapis.com/token",
	}
	for k, v := range fields {
		if v == "" {
			delete(m, k)
		} else {
			m[k] = v
		}
	}
	b, _ := json.Marshal(m)
	p := filepath.Join(t.TempDir(), "sa.json")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestNewFromFile(t *testing.T) {
	ctx := context.Background()
	if _, err := NewFromFile(ctx, filepath.Join(t.TempDir(), "missing.json"), ""); err == nil {
		t.Error("missing file should fail")
	}
	junk := filepath.Join(t.TempDir(), "junk.json")
	_ = os.WriteFile(junk, []byte("not json"), 0o600)
	if _, err := NewFromFile(ctx, junk, ""); err == nil {
		t.Error("junk should fail")
	}
	if _, err := NewFromFile(ctx, writeCreds(t, map[string]string{"project_id": ""}), ""); err == nil ||
		!strings.Contains(err.Error(), "project_id") {
		t.Errorf("missing project_id: %v", err)
	}
	c, err := NewFromFile(ctx, writeCreds(t, nil), "https://example.test/")
	if err != nil {
		t.Fatal(err)
	}
	if c.projectID != "p1" || c.endpoint != "https://example.test" {
		t.Fatalf("got %q %q", c.projectID, c.endpoint)
	}
	if d, _ := NewFromFile(ctx, writeCreds(t, nil), ""); d.endpoint != DefaultEndpoint {
		t.Fatalf("default endpoint %q", d.endpoint)
	}
}

func TestLogSender(t *testing.T) {
	var buf bytes.Buffer
	s := NewLogSender(slog.New(slog.NewTextHandler(&buf, nil)))
	out, err := s.Send(context.Background(), Message{Token: "secret-token", Body: "Mika sent you a letter",
		Data: map[string]string{"type": "message"}})
	if err != nil || out != Sent {
		t.Fatalf("got %v %v", out, err)
	}
	logged, _ := io.ReadAll(&buf)
	if strings.Contains(string(logged), "secret-token") || strings.Contains(string(logged), "Mika") {
		t.Fatalf("log leaks: %s", logged)
	}
	if !strings.Contains(string(logged), "message") {
		t.Fatalf("log should name the type: %s", logged)
	}
}
