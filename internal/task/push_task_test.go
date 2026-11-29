package task

import (
	"context"
	"errors"
	"testing"

	"github.com/hibiken/asynq"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/service"
)

func TestPushHandler(t *testing.T) {
	var got model.PushJob
	taskID := "unset"
	h := NewPushHandler(func(_ context.Context, j model.PushJob, id string) error { got, taskID = j, id; return nil })
	if err := h.ProcessTask(context.Background(), asynq.NewTask("push:send",
		[]byte(`{"kind":"message","user_id":"u1","room_id":"r1","actor_id":"a","actor_nickname":"Mika","event_at":"2026-11-29T03:00:00Z"}`))); err != nil {
		t.Fatal(err)
	}
	if got.Kind != "message" || got.UserID != "u1" || got.RoomID != "r1" || got.ActorNickname != "Mika" || taskID != "" {
		t.Fatalf("got %+v task id %q", got, taskID)
	}
	for _, body := range []string{`{bad`, `{}`} {
		if err := h.ProcessTask(context.Background(), asynq.NewTask("push:send", []byte(body))); !errors.Is(err, asynq.SkipRetry) {
			t.Fatalf("%s: err = %v, want SkipRetry", body, err)
		}
	}
	ok := []byte(`{"kind":"kicked","user_id":"u1","room_id":"r1"}`)
	auth := NewPushHandler(func(context.Context, model.PushJob, string) error { return service.ErrPushAuth })
	if err := auth.ProcessTask(context.Background(), asynq.NewTask("push:send", ok)); !errors.Is(err, asynq.SkipRetry) {
		t.Fatalf("auth: %v", err)
	}
	boom := errors.New("boom")
	other := NewPushHandler(func(context.Context, model.PushJob, string) error { return boom })
	if err := other.ProcessTask(context.Background(), asynq.NewTask("push:send", ok)); !errors.Is(err, boom) || errors.Is(err, asynq.SkipRetry) {
		t.Fatalf("other: %v", err)
	}
}

func TestWidgetHandler(t *testing.T) {
	var got model.WidgetJob
	h := NewWidgetHandler(func(_ context.Context, j model.WidgetJob) error { got = j; return nil })
	if err := h.ProcessTask(context.Background(), asynq.NewTask("push:widget", []byte(`{"user_id":"u1","room_id":"r1"}`))); err != nil {
		t.Fatal(err)
	}
	if got.UserID != "u1" || got.RoomID != "r1" {
		t.Fatalf("got %+v", got)
	}
	if err := h.ProcessTask(context.Background(), asynq.NewTask("push:widget", []byte(`{}`))); !errors.Is(err, asynq.SkipRetry) {
		t.Fatalf("bad payload: %v", err)
	}
}
