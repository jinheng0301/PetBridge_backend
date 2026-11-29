package task

import (
	"context"
	"log/slog"
	"time"

	"github.com/jinheng0301/petbridge/internal/platform/safego"
)

// RunSweeper calls sweep every `every` until ctx ends. Errors are logged only.
func RunSweeper(ctx context.Context, every time.Duration, sweep func(ctx context.Context) (int, error), log *slog.Logger) {
	tk := time.NewTicker(every)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tk.C:
			safego.Do(log, "ai_sweep", func() {
				n, err := sweep(ctx)
				if err != nil {
					log.Warn("ai sweep failed", "error", err.Error())
					return
				}
				if n > 0 {
					log.Info("ai sweep enqueued", "count", n)
				}
			})
		}
	}
}
