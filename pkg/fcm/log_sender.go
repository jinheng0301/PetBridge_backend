package fcm

import (
	"context"
	"log/slog"
)

// logSender stands in for FCM when no credentials are configured: it only logs
// that a push would have gone out, never the token or the text.
type logSender struct{ log *slog.Logger }

// NewLogSender returns a Sender that logs and reports Sent.
func NewLogSender(log *slog.Logger) Sender { return logSender{log: log} }

func (s logSender) Send(_ context.Context, m Message) (Outcome, error) {
	s.log.Info("push not sent: fcm not configured", "type", m.Data["type"], "has_body", m.Body != "")
	return Sent, nil
}
