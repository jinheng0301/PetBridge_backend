// Package fcm sends push messages through the FCM HTTP v1 API (B7a spec 7.2,
// 7.3). It never logs or returns the device token or the message text.
package fcm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	// DefaultEndpoint is FCM's API host; tests point the client at a fake server.
	DefaultEndpoint = "https://fcm.googleapis.com"
	scope           = "https://www.googleapis.com/auth/firebase.messaging"
	httpTimeout     = 5 * time.Second
	maxErrorBody    = 64 << 10
)

// Message is one push to one device. An empty Body makes it data-only: no
// notification section, ChannelID and Tag ignored.
type Message struct {
	Token        string
	Title, Body  string
	Data         map[string]string
	ChannelID    string // android.notification.channel_id
	Tag          string // android.notification.tag; empty = not set
	HighPriority bool   // android.priority HIGH, else NORMAL
}

// Outcome is what the caller should do with the device after a send.
type Outcome int

const (
	Sent       Outcome = iota
	BadToken           // the token is gone or invalid: forget it
	Retryable          // try again later
	Rejected           // FCM refused this message; retrying will not help
	AuthFailed         // our credentials were refused
)

func (o Outcome) String() string {
	return [...]string{"sent", "bad_token", "retryable", "rejected", "auth_failed"}[o]
}

// Sender delivers one message. A non-nil error accompanies every outcome but Sent.
type Sender interface {
	Send(ctx context.Context, m Message) (Outcome, error)
}

// Client is the HTTP v1 sender.
type Client struct {
	projectID string
	endpoint  string
	ts        oauth2.TokenSource
	hc        *http.Client
}

// NewFromFile reads a service-account JSON file. Token refreshes outlive ctx
// and time out after 5 seconds. An empty endpoint means DefaultEndpoint.
func NewFromFile(ctx context.Context, credentialsFile, endpoint string) (*Client, error) {
	b, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("fcm: read credentials: %w", err)
	}
	var meta struct {
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(b, &meta); err != nil {
		return nil, errors.New("fcm: credentials are not JSON")
	}
	if meta.ProjectID == "" {
		return nil, errors.New("fcm: credentials have no project_id")
	}
	tsCtx := context.WithValue(context.WithoutCancel(ctx), oauth2.HTTPClient, &http.Client{Timeout: httpTimeout})
	creds, err := google.CredentialsFromJSON(tsCtx, b, scope)
	if err != nil {
		return nil, fmt.Errorf("fcm: parse credentials: %w", err)
	}
	return NewClient(meta.ProjectID, endpoint, creds.TokenSource, nil), nil
}

// NewClient builds a sender from parts. A nil hc gets a 5-second timeout;
// an empty endpoint means DefaultEndpoint.
func NewClient(projectID, endpoint string, ts oauth2.TokenSource, hc *http.Client) *Client {
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}
	if hc == nil {
		hc = &http.Client{Timeout: httpTimeout}
	}
	return &Client{projectID: projectID, endpoint: strings.TrimRight(endpoint, "/"), ts: ts, hc: hc}
}

type wireNotification struct {
	Title string `json:"title,omitempty"`
	Body  string `json:"body"`
}

type wireAndroidNotification struct {
	ChannelID string `json:"channel_id,omitempty"`
	Tag       string `json:"tag,omitempty"`
}

type wireAndroid struct {
	Priority     string                   `json:"priority"`
	Notification *wireAndroidNotification `json:"notification,omitempty"`
}

type wireMessage struct {
	Token        string            `json:"token"`
	Notification *wireNotification `json:"notification,omitempty"`
	Data         map[string]string `json:"data,omitempty"`
	Android      wireAndroid       `json:"android"`
}

func (c *Client) Send(ctx context.Context, m Message) (Outcome, error) {
	tok, err := c.ts.Token()
	if err != nil {
		return classifyTokenErr(err), errors.New("fcm: get access token failed")
	}
	w := wireMessage{Token: m.Token, Data: m.Data, Android: wireAndroid{Priority: "NORMAL"}}
	if m.HighPriority {
		w.Android.Priority = "HIGH"
	}
	if m.Body != "" {
		w.Notification = &wireNotification{Title: m.Title, Body: m.Body}
		w.Android.Notification = &wireAndroidNotification{ChannelID: m.ChannelID, Tag: m.Tag}
	}
	body, err := json.Marshal(map[string]any{"message": w})
	if err != nil {
		return Rejected, fmt.Errorf("fcm: encode: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.endpoint+"/v1/projects/"+c.projectID+"/messages:send", bytes.NewReader(body))
	if err != nil {
		return Rejected, fmt.Errorf("fcm: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	tok.SetAuthHeader(req)
	resp, err := c.hc.Do(req)
	if err != nil {
		return Retryable, errors.New("fcm: request failed")
	}
	defer resp.Body.Close()
	errBody, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	if resp.StatusCode == http.StatusOK {
		return Sent, nil
	}
	return classify(resp.StatusCode, errBody), fmt.Errorf("fcm: status %d", resp.StatusCode)
}

// classify maps an FCM error response to an outcome (spec 6.4).
func classify(status int, body []byte) Outcome {
	var e struct {
		Error struct {
			Message string `json:"message"`
			Details []struct {
				ErrorCode string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &e)
	hasCode := func(code string) bool {
		for _, d := range e.Error.Details {
			if d.ErrorCode == code {
				return true
			}
		}
		return false
	}
	switch {
	case status == http.StatusNotFound && hasCode("UNREGISTERED"):
		return BadToken
	case status == http.StatusBadRequest && hasCode("INVALID_ARGUMENT") &&
		strings.Contains(strings.ToLower(e.Error.Message), "registration token"):
		return BadToken
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return AuthFailed
	case status == http.StatusTooManyRequests || status >= 500:
		return Retryable
	default:
		return Rejected
	}
}

// classifyTokenErr: the OAuth server refusing us (4xx) is a credentials
// problem; anything else (network, timeout, 5xx) may pass.
func classifyTokenErr(err error) Outcome {
	var re *oauth2.RetrieveError
	if errors.As(err, &re) && re.Response != nil && re.Response.StatusCode >= 400 && re.Response.StatusCode < 500 {
		return AuthFailed
	}
	return Retryable
}
