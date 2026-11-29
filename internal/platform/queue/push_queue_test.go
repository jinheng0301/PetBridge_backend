package queue

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hibiken/asynq"

	"github.com/jinheng0301/petbridge/internal/model"
	pbredis "github.com/jinheng0301/petbridge/internal/platform/redis"
)

func TestRetryDelay_Push(t *testing.T) {
	push, widget, tr := asynq.NewTask(TypePushSend, nil), asynq.NewTask(TypePushWidget, nil), asynq.NewTask(TypeTranslate, nil)
	for _, task := range []*asynq.Task{push, widget} {
		if got := RetryDelay(0, nil, task); got != 10*time.Second {
			t.Fatalf("%s first retry = %v", task.Type(), got)
		}
		if got := RetryDelay(1, nil, task); got != 30*time.Second {
			t.Fatalf("%s second retry = %v", task.Type(), got)
		}
	}
	if RetryDelay(0, nil, tr) != 15*time.Second || RetryDelay(1, nil, tr) != 60*time.Second {
		t.Fatal("translate delays changed")
	}
}

func TestEnqueuePush(t *testing.T) {
	if testing.Short() {
		t.Skip("needs redis")
	}
	url := testRedisURL()
	opt, err := asynq.ParseRedisURI(url)
	if err != nil {
		t.Fatal(err)
	}
	insp := asynq.NewInspector(opt)
	defer insp.Close()
	rdb, err := pbredis.New(url)
	if err != nil {
		t.Fatal(err)
	}
	defer rdb.Close()
	q := New(rdb)
	ctx := context.Background()
	n := time.Now().UnixNano()
	pushID, widgetID := fmt.Sprintf("push:test:%d", n), fmt.Sprintf("push:widget:test:%d", n)
	t.Cleanup(func() {
		_ = insp.DeleteTask(QueuePush, pushID)
		_ = insp.DeleteTask(QueuePush, widgetID)
	})
	j := model.PushJob{Kind: "message", UserID: "u1", RoomID: "r1"}
	if err := q.EnqueuePush(ctx, j, pushID); err != nil {
		t.Skipf("redis unavailable: %v", err)
	}
	if err := q.EnqueuePush(ctx, j, pushID); err != nil {
		t.Fatalf("duplicate id must count as success: %v", err)
	}
	info, err := insp.GetTaskInfo(QueuePush, pushID)
	if err != nil || info.State != asynq.TaskStatePending || info.MaxRetry != 2 || info.Timeout != 10*time.Second {
		t.Fatalf("push task %+v %v", info, err)
	}
	if err := q.EnqueueWidget(ctx, model.WidgetJob{UserID: "u1", RoomID: "r1"}, widgetID, time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if info, err := insp.GetTaskInfo(QueuePush, widgetID); err != nil || info.State != asynq.TaskStateScheduled {
		t.Fatalf("widget task %+v %v", info, err)
	}
}
