package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
)

// endAfterCommit ends the request's context once the transaction committed,
// like a deadline that fires right then.
type endAfterCommit struct {
	TxRunner
	end context.CancelFunc
}

func (e endAfterCommit) WithTx(ctx context.Context, fn func(context.Context) error) error {
	err := e.TxRunner.WithTx(ctx, fn)
	e.end()
	return err
}

// brokenViews fails every ViewsOf.
type brokenViews struct{ MessageStore }

func (brokenViews) ViewsOf(context.Context, string) (model.MessageViews, error) {
	return model.MessageViews{}, errors.New("views down")
}

func roomText(id string) SendInput {
	return SendInput{ClientMsgID: id, Kind: model.KindText, Text: "你好", Scope: model.ScopeRoom}
}

// A retry of a stored message publishes nothing, so what follows the commit
// must happen even when the request has run out of time.
func TestSend_DeadlineAfterCommitStillDelivers(t *testing.T) {
	e := newChatEnv(t, 1)
	ja := e.seat(t, "ja@example.com", "ja", "18_plus", 2)
	ctx, end := context.WithCancel(bg)
	e.svc.tx = endAfterCommit{e.svc.tx, end}
	v, err := e.svc.Send(ctx, e.owner, e.room, roomText("after-commit"))
	if err != nil || v.ID == "" {
		t.Fatalf("send: %+v %v", v, err)
	}
	if n := len(e.newTo(ja)); n != 1 {
		t.Errorf("receiver got %d message.new events", n)
	}
	if n := len(e.newTo(e.owner)); n != 1 {
		t.Errorf("sender got %d message.new events", n)
	}
	if ids := e.q.calls(); len(ids) != 1 || ids[0] != v.ID {
		t.Errorf("queued %v", ids)
	}
}

// Without the views there is nothing to publish, but the translation must not
// wait for the sweep.
func TestSend_ViewsFailureStillTranslates(t *testing.T) {
	e := newChatEnv(t, 1)
	e.seat(t, "ja@example.com", "ja", "18_plus", 2)
	e.svc.msgs = brokenViews{e.svc.msgs}
	if _, err := e.svc.Send(bg, e.owner, e.room, roomText("no-views")); err == nil {
		t.Fatal("want an error")
	}
	if ids := e.q.calls(); len(ids) != 1 {
		t.Errorf("queued %v", ids)
	}
}

type hungFlags struct{ ModFlagStore }

func (hungFlags) Insert(ctx context.Context, _ model.ModFlag) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestRecordFlag_IsBounded(t *testing.T) {
	old := flagWriteTimeout
	flagWriteTimeout = 50 * time.Millisecond
	t.Cleanup(func() { flagWriteTimeout = old })
	done := make(chan struct{})
	go func() {
		defer close(done)
		recordFlag(bg, hungFlags{}, discardLog(), model.ModFlag{})
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("recordFlag waited on a hung database")
	}
}
