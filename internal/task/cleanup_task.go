package task

import (
	"context"
	"log/slog"
	"time"

	"github.com/jinheng0301/petbridge/internal/platform/metrics"
	"github.com/jinheng0301/petbridge/internal/platform/safego"
)

// CleanupStep is one job of the cleanup round (B7b spec 10).
type CleanupStep struct {
	Name string
	Run  func(ctx context.Context) (int, error)
}

// RunCleanup runs steps in order every `every` until ctx ends. Each step is
// on its own: an error or a panic is logged and the next step still runs.
func RunCleanup(ctx context.Context, every time.Duration, steps []CleanupStep, log *slog.Logger) {
	tk := time.NewTicker(every)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tk.C:
		}
		for _, st := range steps {
			if ctx.Err() != nil {
				return
			}
			result := "error" // stays so if the step panics
			safego.Do(log, "cleanup_"+st.Name, func() {
				n, err := st.Run(ctx)
				if err != nil {
					log.Warn("cleanup step failed", "step", st.Name, "error", err.Error())
					return
				}
				result = "ok"
				if n > 0 {
					log.Info("cleanup step done", "step", st.Name, "count", n)
				}
			})
			metrics.Cleanup.WithLabelValues(st.Name, result).Inc()
		}
	}
}
