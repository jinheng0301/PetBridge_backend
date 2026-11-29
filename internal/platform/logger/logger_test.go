package logger

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

const rawID = "0190b1c2-0000-7000-8000-000000000001"

func TestNewHashed_ReplacesUserID(t *testing.T) {
	var buf bytes.Buffer
	l := NewHashed("debug", &buf, func(id string) string {
		if id != rawID {
			t.Errorf("hash called with %q", id)
		}
		return "HASHED"
	})
	l.Warn("plain", "user_id", rawID)
	l.With("user_id", rawID).Info("with")
	l.Info("group", slog.Group("who", "user_id", rawID))
	if out := buf.String(); strings.Contains(out, rawID) || strings.Count(out, `"user_id":"HASHED"`) != 3 {
		t.Fatalf("log: %s", out)
	}
}

func TestNewHashed_LeavesOtherFieldsAlone(t *testing.T) {
	var buf bytes.Buffer
	l := NewHashed("info", &buf, func(string) string { return "HASHED" })
	l.Info("x", "room_id", rawID, "user_id", "")
	if out := buf.String(); !strings.Contains(out, `"room_id":"`+rawID+`"`) || strings.Contains(out, "HASHED") {
		t.Fatalf("log: %s", out)
	}
}
