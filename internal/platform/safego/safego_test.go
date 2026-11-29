package safego

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestDo_RecoversLogsAndCounts(t *testing.T) {
	old := OnPanic
	t.Cleanup(func() { OnPanic = old })
	var counted []string
	OnPanic = func(where string) { counted = append(counted, where) }
	var buf bytes.Buffer
	l := slog.New(slog.NewJSONHandler(&buf, nil))

	Do(l, "sweep", func() { panic("boom") })
	ran := false
	Do(l, "sweep", func() { ran = true })
	Do(nil, "quiet", func() { panic("no logger") }) // must not panic itself

	out := buf.String()
	if !ran || !strings.Contains(out, `"level":"ERROR"`) || !strings.Contains(out, "boom") ||
		!strings.Contains(out, `"where":"sweep"`) || !strings.Contains(out, "safego_test.go") {
		t.Fatalf("ran=%v log=%s", ran, out)
	}
	if strings.Join(counted, ",") != "sweep,quiet" {
		t.Fatalf("counted %v", counted)
	}
}
