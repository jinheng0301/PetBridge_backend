package task

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/hibiken/asynq"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/service"
)

// NewPushHandler decodes a push:send payload and calls send with the task's
// id, so retries of one task are counted once. A broken payload or refused
// credentials can never succeed, so neither is retried.
func NewPushHandler(send func(ctx context.Context, j model.PushJob, taskID string) error) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		var j model.PushJob
		if err := json.Unmarshal(t.Payload(), &j); err != nil || j.Kind == "" || j.UserID == "" {
			return fmt.Errorf("task: bad push payload: %w", asynq.SkipRetry)
		}
		id, _ := asynq.GetTaskID(ctx)
		err := send(ctx, j, id)
		if errors.Is(err, service.ErrPushAuth) {
			return fmt.Errorf("%w: %w", err, asynq.SkipRetry)
		}
		return err
	}
}

// NewWidgetHandler decodes a push:widget payload and calls fn.
func NewWidgetHandler(fn func(ctx context.Context, j model.WidgetJob) error) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		var j model.WidgetJob
		if err := json.Unmarshal(t.Payload(), &j); err != nil || j.UserID == "" {
			return fmt.Errorf("task: bad widget payload: %w", asynq.SkipRetry)
		}
		err := fn(ctx, j)
		if errors.Is(err, service.ErrPushAuth) {
			return fmt.Errorf("%w: %w", err, asynq.SkipRetry)
		}
		return err
	}
}
