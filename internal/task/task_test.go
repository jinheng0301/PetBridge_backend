package task

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hibiken/asynq"
)

func TestTranslateHandler(t *testing.T) {
	var got string
	h := NewTranslateHandler(func(_ context.Context, id string) error { got = id; return nil })
	if err := h.ProcessTask(context.Background(), asynq.NewTask("translate", []byte(`{"message_id":"m1"}`))); err != nil {
		t.Fatal(err)
	}
	if got != "m1" {
		t.Fatalf("process got %q", got)
	}

	err := h.ProcessTask(context.Background(), asynq.NewTask("translate", []byte(`{bad`)))
	if !errors.Is(err, asynq.SkipRetry) {
		t.Fatalf("bad payload err = %v, want SkipRetry", err)
	}
	err = h.ProcessTask(context.Background(), asynq.NewTask("translate", []byte(`{}`)))
	if !errors.Is(err, asynq.SkipRetry) {
		t.Fatalf("empty id err = %v, want SkipRetry", err)
	}
}

func TestTranslateHandler_ProcessErrorRetries(t *testing.T) {
	boom := errors.New("boom")
	h := NewTranslateHandler(func(context.Context, string) error { return boom })
	err := h.ProcessTask(context.Background(), asynq.NewTask("translate", []byte(`{"message_id":"m1"}`)))
	if !errors.Is(err, boom) || errors.Is(err, asynq.SkipRetry) {
		t.Fatalf("err = %v", err)
	}
}

func TestRunSweeper_Ticks(t *testing.T) {
	var n atomic.Int32
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	log.Warn("warm up") // the first slog call can take ~100ms on Windows and would eat the timing window
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		RunSweeper(ctx, 10*time.Millisecond, func(context.Context) (int, error) {
			n.Add(1)
			return 0, errors.New("sweep failed") // must not stop the loop
		}, log)
		close(done)
	}()
	time.Sleep(55 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("RunSweeper did not return after cancel")
	}
	if got := n.Load(); got < 4 {
		t.Fatalf("sweep called %d times, want >= 4", got)
	}
}

func TestPolishHandler(t *testing.T) {
	var got string
	h := NewPolishHandler(func(_ context.Context, id string) error { got = id; return nil })
	if err := h.ProcessTask(context.Background(), asynq.NewTask("polish", []byte(`{"delivery_id":"d1"}`))); err != nil {
		t.Fatal(err)
	}
	if got != "d1" {
		t.Fatalf("process got %q", got)
	}
	for _, body := range []string{`{bad`, `{}`} {
		if err := h.ProcessTask(context.Background(), asynq.NewTask("polish", []byte(body))); !errors.Is(err, asynq.SkipRetry) {
			t.Fatalf("%s: err = %v, want SkipRetry", body, err)
		}
	}
}

func TestRunSweeper_PanicDoesNotStopLoop(t *testing.T) {
	var n atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		RunSweeper(ctx, 5*time.Millisecond, func(context.Context) (int, error) {
			n.Add(1)
			panic("boom")
		}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	}()
	deadline := time.Now().Add(2 * time.Second)
	for n.Load() < 3 {
		if time.Now().After(deadline) {
			t.Fatalf("sweep ran %d times", n.Load())
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
}

func TestRunCleanup_StepErrorDoesNotStopOthers(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var second atomic.Int32
	steps := []CleanupStep{
		{Name: "boom", Run: func(context.Context) (int, error) { return 0, errors.New("boom") }},
		{Name: "panics", Run: func(context.Context) (int, error) { panic("oops") }},
		{Name: "count", Run: func(context.Context) (int, error) {
			if second.Add(1) == 2 {
				cancel()
			}
			return 1, nil
		}},
	}
	done := make(chan struct{})
	go func() {
		RunCleanup(ctx, time.Millisecond, steps, slog.New(slog.NewTextHandler(io.Discard, nil)))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("cleanup loop did not keep running the later steps")
	}
	if second.Load() < 2 {
		t.Fatalf("count step ran %d times", second.Load())
	}
}
