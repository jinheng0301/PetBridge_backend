package service

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/repository"
)

type noticeCall struct {
	kind                 string
	room, actor, subject string // subject: message id, joiner, target or day
	others, extra        []string
	dm                   bool
}

type recordingNotifier struct {
	mu    sync.Mutex
	calls []noticeCall
}

func (r *recordingNotifier) add(c noticeCall) {
	r.mu.Lock()
	defer r.mu.Unlock()
	slices.Sort(c.others)
	slices.Sort(c.extra)
	r.calls = append(r.calls, c)
}

func (r *recordingNotifier) Letter(_ context.Context, room, msg, sender string, receivers []string, dm bool) {
	r.add(noticeCall{kind: "letter", room: room, actor: sender, subject: msg, others: slices.Clone(receivers), dm: dm})
}
func (r *recordingNotifier) Joined(_ context.Context, room, owner, joiner string, others, holders []string, _ time.Time) {
	r.add(noticeCall{kind: "joined", room: room, actor: owner, subject: joiner, others: slices.Clone(others), extra: slices.Clone(holders)})
}
func (r *recordingNotifier) Left(_ context.Context, room, leaver string, remaining []string, _ time.Time) {
	r.add(noticeCall{kind: "left", room: room, subject: leaver, others: slices.Clone(remaining)})
}
func (r *recordingNotifier) Kicked(_ context.Context, room, owner, target string, remaining []string, _ time.Time) {
	r.add(noticeCall{kind: "kicked", room: room, actor: owner, subject: target, others: slices.Clone(remaining)})
}
func (r *recordingNotifier) Dissolved(_ context.Context, room, owner string, removed []string, _ time.Time) {
	r.add(noticeCall{kind: "dissolved", room: room, actor: owner, others: slices.Clone(removed)})
}
func (r *recordingNotifier) Leaving(_ context.Context, room, actor string, others []string, _ time.Time) {
	r.add(noticeCall{kind: "leaving", room: room, actor: actor, others: slices.Clone(others)})
}
func (r *recordingNotifier) Returned(_ context.Context, room, actor string, others []string, _ time.Time) {
	r.add(noticeCall{kind: "returned", room: room, actor: actor, others: slices.Clone(others)})
}
func (r *recordingNotifier) CheckedIn(_ context.Context, room, actor, day string, pending []string) {
	r.add(noticeCall{kind: "checkin", room: room, actor: actor, subject: day, others: slices.Clone(pending)})
}

func (r *recordingNotifier) Reply(_ context.Context, room, reply, sender, parentSender string) {
	r.add(noticeCall{kind: "reply", room: room, actor: sender, subject: reply, others: []string{parentSender}})
}
func (r *recordingNotifier) Reacted(_ context.Context, room, msg, actor, owner string) {
	r.add(noticeCall{kind: "reacted", room: room, actor: actor, subject: msg, others: []string{owner}})
}

func (r *recordingNotifier) of(kind string) []noticeCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []noticeCall
	for _, c := range r.calls {
		if c.kind == kind {
			out = append(out, c)
		}
	}
	return out
}

func TestTrigger_SendLetter(t *testing.T) {
	e := newChatEnv(t, 1)
	n := &recordingNotifier{}
	e.svc.WithNotifier(n).WithBlocks(repository.NewBlockRepo(e.pool))
	peer := e.seat(t, "tl-peer@local", "ja", "18_plus", 2)
	other := e.seat(t, "tl-other@local", "ja", "18_plus", 3)
	v, err := e.svc.Send(bg, e.owner, e.room, SendInput{ClientMsgID: "dm1", Kind: model.KindText, Text: "hi", Scope: model.ScopeDM, ToUserID: peer})
	if err != nil {
		t.Fatal(err)
	}
	calls := n.of("letter")
	if len(calls) != 1 || calls[0].subject != v.ID || calls[0].room != e.room || calls[0].actor != e.owner ||
		!slices.Equal(calls[0].others, []string{peer}) || !calls[0].dm {
		t.Fatalf("dm calls %+v", calls)
	}
	// A replay notifies nobody.
	if _, err := e.svc.Send(bg, e.owner, e.room, SendInput{ClientMsgID: "dm1", Kind: model.KindText, Text: "hi", Scope: model.ScopeDM, ToUserID: peer}); err != nil {
		t.Fatal(err)
	}
	if len(n.of("letter")) != 1 {
		t.Fatal("replay notified")
	}
	// A room notice goes to everyone else seated.
	if _, err := e.svc.Send(bg, e.owner, e.room, text("n1", "hello all")); err != nil {
		t.Fatal(err)
	}
	if c := n.of("letter")[1]; c.dm || !slices.Equal(c.others, sorted(peer, other)) {
		t.Fatalf("notice call %+v", c)
	}
	// A DM to a peer who blocked the sender has no delivery and no notice.
	if err := repository.NewBlockRepo(e.pool).Block(bg, peer, e.owner); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Send(bg, e.owner, e.room, SendInput{ClientMsgID: "dm2", Kind: model.KindText, Text: "hi", Scope: model.ScopeDM, ToUserID: peer}); err != nil {
		t.Fatal(err)
	}
	if len(n.of("letter")) != 2 {
		t.Fatalf("blocked dm notified: %+v", n.of("letter"))
	}
}

func TestTrigger_Join(t *testing.T) {
	e := newJoinEnv(t)
	n := &recordingNotifier{}
	e.svc.WithNotifier(n)
	owner := e.user(t, "tj-o@local", "18_plus")
	room := e.roomOf(t, owner)
	e.exec(t, `update rooms set capacity=3 where id=$1`, room)
	a := e.user(t, "tj-a@local", "18_plus")
	extra := e.extraCode(t, owner)
	e.extraCode(t, owner) // still unused when the room fills
	e.mustJoin(t, a, e.signupCode(t, owner))
	calls := n.of("joined")
	if len(calls) != 1 || calls[0].room != room || calls[0].actor != owner || calls[0].subject != a ||
		!slices.Equal(calls[0].others, []string{owner}) || len(calls[0].extra) != 0 {
		t.Fatalf("first join %+v", calls)
	}
	b := e.user(t, "tj-b@local", "18_plus")
	e.mustJoin(t, b, extra) // fills the room: remaining codes are voided
	c := n.of("joined")[1]
	if !slices.Equal(c.others, sorted(owner, a)) || len(c.extra) == 0 {
		t.Fatalf("full join %+v", c)
	}
}

func TestTrigger_RemoveLeaveDissolve(t *testing.T) {
	e := newJoinEnv(t)
	n := &recordingNotifier{}
	e.mgr.WithNotifier(n)
	owner := e.user(t, "tm-o@local", "18_plus")
	room := e.roomOf(t, owner)
	ids := e.seat(t, owner, 3)
	x, y, z := ids[0], ids[1], ids[2]
	if _, err := e.mgr.Remove(bg, owner, room, x); err != nil {
		t.Fatal(err)
	}
	if _, err := e.mgr.Remove(bg, owner, room, x); err != nil { // idempotent second removal
		t.Fatal(err)
	}
	k := n.of("kicked")
	if len(k) != 1 || k[0].subject != x || k[0].actor != owner || !slices.Equal(k[0].others, sorted(owner, y, z)) {
		t.Fatalf("kicked %+v", k)
	}
	if err := e.mgr.Leave(bg, y, room); err != nil {
		t.Fatal(err)
	}
	if l := n.of("left"); len(l) != 1 || l[0].subject != y || !slices.Equal(l[0].others, sorted(owner, z)) {
		t.Fatalf("left %+v", l)
	}
	if _, err := e.mgr.Dissolve(bg, owner, room); err != nil {
		t.Fatal(err)
	}
	if d := n.of("dissolved"); len(d) != 1 || d[0].actor != owner || !slices.Equal(d[0].others, []string{z}) {
		t.Fatalf("dissolved %+v", d)
	}
}

func TestTrigger_Checkin(t *testing.T) {
	e := newCheckinEnv(t)
	n := &recordingNotifier{}
	svc := func() *CheckinService { return e.svcTx(e.txm).WithNotifier(n) }
	owner := e.user(t, "tc-o@local", "18_plus")
	room := e.roomOf(t, owner)
	ids := e.seat(t, owner, 2)
	b, c := ids[0], ids[1]
	e.at = mustUTC(t, "2026-11-29T03:00:00Z") // 12:00 in Tokyo
	if _, err := svc().Checkin(bg, b, room); err != nil {
		t.Fatal(err)
	}
	if _, err := svc().Checkin(bg, owner, room); err != nil {
		t.Fatal(err)
	}
	calls := n.of("checkin")
	if len(calls) != 2 {
		t.Fatalf("calls %+v", calls)
	}
	last := calls[1]
	if last.actor != owner || last.subject != "2026-11-29" || !slices.Equal(last.others, []string{c}) {
		t.Fatalf("owner's check-in %+v", last)
	}
	// A repeat notifies nobody.
	if _, err := svc().Checkin(bg, owner, room); err != nil {
		t.Fatal(err)
	}
	if len(n.of("checkin")) != 2 {
		t.Fatal("repeat notified")
	}
	// c lives in Los Angeles and already checked in on its own today: not pending.
	e.exec(t, `update users set tz='America/Los_Angeles' where id=$1`, c)
	e.at = mustUTC(t, "2026-11-29T16:00:00Z") // Tokyo: the 30th, 01:00; LA: the 29th, 08:00
	if _, err := e.store.InsertCheckin(bg, room, c, "2026-11-29", 10, e.at); err != nil {
		t.Fatal(err)
	}
	d := e.user(t, "tc-d@local", "18_plus")
	e.exec(t, `insert into room_members(room_id, user_id, seat_no, role) values($1,$2,4,'member')`, room, d)
	if _, err := svc().Checkin(bg, d, room); err != nil {
		t.Fatal(err)
	}
	got := n.of("checkin")[2]
	if !slices.Equal(got.others, sorted(owner, b)) {
		t.Fatalf("pending %+v (c checked in on its LA day? %v)", got.others, got)
	}

	// A one-person room has nobody to remind.
	solo := e.user(t, "tc-solo@local", "18_plus")
	before := len(n.of("checkin"))
	if _, err := svc().Checkin(bg, solo, e.roomOf(t, solo)); err != nil {
		t.Fatal(err)
	}
	if len(n.of("checkin")) != before {
		t.Fatal("solo check-in notified")
	}
}

func TestTrigger_NotifierNilSafe(t *testing.T) {
	e := newCheckinEnv(t)
	owner := e.user(t, "tn-o@local", "18_plus")
	room := e.roomOf(t, owner)
	e.seat(t, owner, 1)
	if _, err := e.svcTx(e.txm).Checkin(bg, owner, room); err != nil {
		t.Fatal(err)
	}
	a := e.user(t, "tn-a@local", "18_plus")
	e.mustJoin(t, a, e.signupCode(t, owner))
	if err := e.mgr.Leave(bg, a, room); err != nil {
		t.Fatal(err)
	}
}
