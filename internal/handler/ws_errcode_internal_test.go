package handler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/logger"
)

// The app retries room.sub only after RATE_LIMITED, so a timeout must use it:
// any other code would leave the room without a snapshot until a reconnect.
func TestWSErrCode_TimeoutIsRetryable(t *testing.T) {
	h := &WsHandler{log: logger.New("error", &bytes.Buffer{})}
	if got := h.errCode("room.sub", fmt.Errorf("snapshot: %w", context.DeadlineExceeded)); got != model.CodeRateLimited {
		t.Errorf("timeout -> %s", got)
	}
	if got := h.errCode("room.sub", errors.New("boom")); got != model.CodeInternal {
		t.Errorf("other -> %s", got)
	}
}
