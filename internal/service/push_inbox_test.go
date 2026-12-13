package service

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/repository"
)

// recordingInbox records inbox writes; UpsertReaction keeps one row per (user, message).
type recordingInbox struct {
	InboxStore
	mu     sync.Mutex
	items  []model.NewInboxItem
	upsert map[string]int // user+message -> actor count
}

func (r *recordingInbox) Insert(_ context.Context, items []model.NewInboxItem) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, items...)
	ids := make([]string, len(items))
	for i := range ids {
		ids[i] = "id"
	}
	return ids, nil
}

func (r *recordingInbox) UpsertReaction(_ context.Context, userID, _, messageID, _ string, n int, _ time.Time) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.upsert == nil {
		r.upsert = map[string]int{}
	}
	r.upsert[userID+messageID] = n
	return "id", nil
}

// kinds lists "<user>:<kind>" for every inserted row, sorted.
func (r *recordingInbox) kinds() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	for _, it := range r.items {
		out = append(out, it.UserID+":"+it.Kind)
	}
	slices.Sort(out)
	return out
}

type failingPushQueue struct{}

func (failingPushQueue) EnqueuePush(context.Context, model.PushJob, string) error {
	return errors.New("redis down")
}
func (failingPushQueue) EnqueueWidget(context.Context, model.WidgetJob, string, time.Time) error {
	return errors.New("redis down")
}

// fixedReactors answers DistinctReactors with n.
type fixedReactors struct {
	ReactionStore
	n int
}

func (f fixedReactors) DistinctReactors(context.Context, string, string) (int, error) {
	return f.n, nil
}

func (e *dispEnv) withInbox(q PushQueue, reactors ReactionStore) *recordingInbox {
	in := &recordingInbox{}
	e.d = NewPushDispatcher(repository.NewUserRepo(e.pool), e.blocks, q, e.gate, func() time.Time { return e.now }, discardLog()).
		WithInbox(in, reactors, e.pub)
	return in
}

func TestDispatcher_InboxWrittenWhenQueueFails(t *testing.T) {
	e := newDispEnv(t)
	a, b, c := e.user(t, "i-a@local", "18_plus"), e.user(t, "i-b@local", "18_plus"), e.user(t, "i-c@local", "18_plus")
	in := e.withInbox(failingPushQueue{}, fixedReactors{n: 1})
	room := "00000000-0000-0000-0000-0000000000aa"
	e.d.Letter(bg, room, "msg-1", a, []string{b, c}, false)
	e.d.Joined(bg, room, a, b, []string{a, c}, []string{c}, e.now)
	e.d.Kicked(bg, room, a, b, []string{c}, e.now)
	e.d.Dissolved(bg, room, a, []string{b, c}, e.now)
	e.d.CheckedIn(bg, room, a, "2026-12-10", []string{b})
	e.d.Leaving(bg, room, a, []string{b}, e.now)
	e.d.Returned(bg, room, a, []string{c}, e.now)
	e.d.Reply(bg, room, "reply-1", b, a)
	want := []string{
		a + ":member_joined", a + ":notice_reply",
		b + ":checkin_nudge", b + ":dissolved", b + ":kicked", b + ":member_leaving", b + ":notice_new",
		c + ":code_void", c + ":dissolved", c + ":member_joined", c + ":member_returned", c + ":notice_new",
	}
	slices.Sort(want)
	if got := in.kinds(); !slices.Equal(got, want) {
		t.Fatalf("inbox\n got %v\nwant %v", got, want)
	}
	for _, it := range in.items {
		if it.Kind == model.InboxNoticeReply && (it.MessageID == nil || *it.MessageID != "reply-1" || *it.ActorID != b) {
			t.Fatalf("reply item %+v", it)
		}
	}
}

func TestDispatcher_DMLetterNoInbox(t *testing.T) {
	e := newDispEnv(t)
	a, b := e.user(t, "dm-a@local", "18_plus"), e.user(t, "dm-b@local", "18_plus")
	in := e.withInbox(e.q, fixedReactors{})
	e.d.Letter(bg, "room-1", "msg-1", a, []string{b}, true)
	if len(in.kinds()) != 0 {
		t.Fatalf("dm in inbox: %v", in.kinds())
	}
	if len(e.q.forUser(b)) == 0 {
		t.Fatal("dm push gone")
	}
}

func TestDispatcher_BlockLookupFailsNoInbox(t *testing.T) {
	e := newDispEnv(t)
	a, b := e.user(t, "bl-a@local", "18_plus"), e.user(t, "bl-b@local", "18_plus")
	in := e.withInbox(e.q, fixedReactors{})
	e.pool.Close() // block lookups now fail
	e.d.Letter(bg, "room-1", "msg-1", a, []string{b}, false)
	if len(in.kinds()) != 0 || len(e.q.forUser(b)) != 0 {
		t.Fatalf("inbox %v push %v", in.kinds(), e.q.forUser(b))
	}
}

func TestDispatcher_ReactedUpsertsOneRow(t *testing.T) {
	e := newDispEnv(t)
	a, b := e.user(t, "r-a@local", "18_plus"), e.user(t, "r-b@local", "18_plus")
	in := e.withInbox(e.q, fixedReactors{n: 3})
	e.d.Reacted(bg, "room-1", "msg-1", b, a)
	e.d.Reacted(bg, "room-1", "msg-1", b, a)
	if len(in.upsert) != 1 || in.upsert[a+"msg-1"] != 3 {
		t.Fatalf("upserts %v", in.upsert)
	}
	if len(e.q.forUser(a)) != 0 {
		t.Fatal("a reaction was pushed")
	}
	if len(in.kinds()) != 0 {
		t.Fatal("reaction inserted instead of upserted")
	}
}

func TestDispatcher_PublishesInboxNew(t *testing.T) {
	e := newDispEnv(t)
	a, b := e.user(t, "p-a@local", "18_plus"), e.user(t, "p-b@local", "18_plus")
	e.withInbox(e.q, fixedReactors{n: 1})
	e.d.Joined(bg, "room-1", a, b, []string{a}, nil, e.now)
	e.d.Reacted(bg, "room-1", "msg-1", b, a)
	evs := e.pub.ofType(EventInboxNew)
	if len(evs) != 2 {
		t.Fatalf("events %+v", evs)
	}
	for _, ev := range evs {
		if ev.Kind != KindPersonal || len(ev.To) != 1 || ev.To[0] != a || ev.Data["id"] != "id" {
			t.Fatalf("event %+v", ev)
		}
	}
}

func TestDispatcher_ReplyPushesPosterOnly(t *testing.T) {
	e := newDispEnv(t)
	a, b := e.user(t, "rp-a@local", "18_plus"), e.user(t, "rp-b@local", "18_plus")
	e.d.Reply(bg, "room-1", "reply-1", b, a)
	if got := e.q.forUser(a); !slices.Equal(got, []string{"push:" + PushReply}) {
		t.Fatalf("jobs %v", got)
	}
	if j := e.q.push(a, PushReply); j.push.ActorID != b || j.push.ActorNickname != "Mimi" || j.id != "push:notice_reply:reply-1:"+a {
		t.Fatalf("job %+v id %s", j.push, j.id)
	}
}

func TestPushText_NoticeReply(t *testing.T) {
	want := map[string]string{
		"zh-Hans": "N 回复了你的通知 💬",
		"zh-Hant": "N 回覆了你的通知 💬",
		"ja":      "Nさんがあなたのお知らせに返信したよ 💬",
		"ko":      "N님이 내 공지에 답글을 남겼어요 💬",
		"en":      "N replied to your notice 💬",
	}
	for lang, w := range want {
		if got := PushText(PushReply, lang, "N"); got != w {
			t.Errorf("%s: %q", lang, got)
		}
	}
}

func TestGates_NoticeReplyMergesAndCounts(t *testing.T) {
	e := newPushEnv(t)
	u := e.user(t, "p-reply@local", "18_plus")
	e.device(t, u, "i1", "tok", nil, false)
	_ = e.svc.Send(bg, job(PushReply, u, "r1"), "")
	if e.lastResult() != "notice_reply/sent" {
		t.Fatalf("first %v", e.results)
	}
	_ = e.svc.Send(bg, job(PushMessage, u, "r1"), "")
	if e.lastResult() != "message/merged" {
		t.Fatalf("merge %v", e.results)
	}
	for i := 0; i < 9; i++ {
		_ = e.svc.Send(bg, job(PushKicked, u, "k"+string(rune('a'+i))), "")
	}
	_ = e.svc.Send(bg, job(PushReply, u, "r9"), "")
	if e.lastResult() != "notice_reply/daily_cap" {
		t.Fatalf("cap %v", e.results)
	}
}
