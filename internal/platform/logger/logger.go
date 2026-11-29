// Package logger builds the process-wide structured logger.
package logger

import (
	"io"
	"log/slog"
)

// New returns a JSON slog logger at the given level (debug|info|warn|error).
func New(level string, w io.Writer) *slog.Logger {
	return newLogger(level, w, nil)
}

// NewHashed is New with every non-empty user_id field passed through hash, so
// no call site can put a raw user id in the logs.
func NewHashed(level string, w io.Writer, hash func(string) string) *slog.Logger {
	return newLogger(level, w, func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == "user_id" {
			if id := a.Value.String(); id != "" {
				a.Value = slog.StringValue(hash(id))
			}
		}
		return a
	})
}

func newLogger(level string, w io.Writer, replace func([]string, slog.Attr) slog.Attr) *slog.Logger {
	var lv slog.Level
	if err := lv.UnmarshalText([]byte(level)); err != nil {
		lv = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lv, ReplaceAttr: replace}))
}
