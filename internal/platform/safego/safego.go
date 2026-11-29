// Package safego keeps a panic in background work from ending the process.
package safego

import (
	"fmt"
	"log/slog"
	"runtime/debug"
)

// OnPanic hears where each recovered panic happened. Package metrics sets it;
// a hook keeps its callers free of the metrics library.
var OnPanic = func(where string) {}

// Do runs f. A panic is logged with its stack to l (slog.Default when nil) and
// reported to OnPanic; Do then returns normally.
func Do(l *slog.Logger, where string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			if l == nil {
				l = slog.Default()
			}
			l.Error("background work panicked", "where", where, "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
			OnPanic(where)
		}
	}()
	f()
}
