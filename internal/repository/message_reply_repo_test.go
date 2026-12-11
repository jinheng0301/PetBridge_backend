package repository_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/db/dbtest"
	"github.com/jinheng0301/petbridge/internal/repository"
)

// replyFixture is a room of a (owner), b and c with one notice from a.
type replyFixture struct {
	p       *pgxpool.Pool
	repo    *repository.MessageRepo
	room    string
	a, b, c string
	notice  string
}

func newReplyFixture(t *testing.T) *replyFixture {
	t.Helper()
	p := dbtest.Reset(t)
	f := &replyFixture{p: p, repo: repository.NewMessageRepo(p)}
	f.a, f.b, f.c = mkUser(t, p), mkUser(t, p), mkUser(t, p)
	f.room = mkRoom(t, p, f.a)
	seat(t, p, f.room, f.b, 2)
	seat(t, p, f.room, f.c, 3)
	f.notice = f.send(t, f.a, "n0", nil)
	return f
}

// send stores a room message from sender with a delivery to every other member.
func (f *replyFixture) send(t *testing.T, sender, cmid string, parent *string) string {
	t.Helper()
	m := textMsg(t, f.p, f.room, sender, cmid)
	m.ParentID = parent
	if ok, err := f.repo.InsertMessage(bg, m); err != nil || !ok {
		t.Fatal(ok, err)
	}
	var ds []model.NewDelivery
	for _, u := range []string{f.a, f.b, f.c} {
		if u != sender {
			ds = append(ds, model.NewDelivery{ReceiverID: u, TargetLang: "ko", TranslationStatus: model.TranslationPending, PolishStatus: model.PolishNone})
		}
	}
	if err := f.repo.InsertDeliveries(bg, m.ID, ds); err != nil {
		t.Fatal(err)
	}
	return m.ID
}

func TestMessageRepo_ReplyNotCountedAsNotice(t *testing.T) {
	f := newReplyFixture(t)
	f.send(t, f.a, "r1", &f.notice)
	f.send(t, f.a, "r2", &f.notice)
	n, err := f.repo.CountNotices(bg, f.a, f.room, time.Now().Add(-time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("notices n=%d err=%v", n, err)
	}
}

func TestMessageRepo_CountReplies(t *testing.T) {
	f := newReplyFixture(t)
	f.send(t, f.b, "r1", &f.notice)
	f.send(t, f.b, "n1", nil)
	n, err := f.repo.CountReplies(bg, f.b, f.room, time.Now().Add(-time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("replies n=%d err=%v", n, err)
	}
}

func TestMessageRepo_ScopeRoomListExcludesReplies(t *testing.T) {
	f := newReplyFixture(t)
	r1 := f.send(t, f.b, "r1", &f.notice)
	f.send(t, f.c, "r2", &f.notice)
	items, _, err := f.repo.ListForViewer(bg, f.room, f.b, model.PageQuery{Scope: model.ScopeRoom})
	if err != nil || len(items) != 1 || items[0].ID != f.notice || items[0].ParentID != nil {
		t.Fatalf("scope room: %+v err=%v", items, err)
	}
	all, _, err := f.repo.ListForViewer(bg, f.room, f.b, model.PageQuery{})
	if err != nil || len(all) != 3 {
		t.Fatalf("all: n=%d err=%v", len(all), err)
	}
	for _, v := range all {
		if v.ID == r1 && (v.ParentID == nil || *v.ParentID != f.notice) {
			t.Fatalf("reply parent: %+v", v.ParentID)
		}
	}
}

func TestMessageRepo_LatestLetterSkipsReplies(t *testing.T) {
	f := newReplyFixture(t)
	f.p.Exec(bg, `update messages set created_at = now() - interval '1 hour' where id=$1`, f.notice)
	f.send(t, f.c, "r1", &f.notice)
	l, err := f.repo.LatestLetter(bg, f.room, f.b)
	if err != nil || l == nil {
		t.Fatal(l, err)
	}
	if time.Since(l.SentAt) < 30*time.Minute {
		t.Fatalf("latest letter is the reply: %v", l.SentAt)
	}
}

func TestMessageRepo_ParentOf(t *testing.T) {
	f := newReplyFixture(t)
	r1 := f.send(t, f.b, "r1", &f.notice)
	pi, err := f.repo.ParentOf(bg, f.notice, f.b)
	if err != nil || pi.RoomID != f.room || pi.SenderID != f.a || pi.Scope != model.ScopeRoom || pi.ParentID != nil || pi.ModStatus != model.ModOK {
		t.Fatalf("parent: %+v err=%v", pi, err)
	}
	if pi, err := f.repo.ParentOf(bg, r1, f.c); err != nil || pi.ParentID == nil || *pi.ParentID != f.notice {
		t.Fatalf("reply as parent: %+v err=%v", pi, err)
	}
	if _, err := f.repo.WithdrawMessage(bg, f.notice, time.Now()); err != nil {
		t.Fatal(err)
	}
	if pi, err := f.repo.ParentOf(bg, f.notice, f.b); err != nil || pi.ModStatus != model.ModBlock {
		t.Fatalf("withdrawn: %+v err=%v", pi, err)
	}
	f.p.Exec(bg, `insert into blocks(blocker_id, blocked_id) values($1,$2)`, f.c, f.a)
	if _, err := f.repo.ParentOf(bg, f.notice, f.c); err != model.ErrNotFound {
		t.Fatalf("blocked: err=%v", err)
	}
	if _, err := f.repo.ParentOf(bg, newUUID(t, f.p), f.b); err != model.ErrNotFound {
		t.Fatalf("missing: err=%v", err)
	}
	if _, err := f.repo.ParentOf(bg, "bad", f.b); err != model.ErrNotFound {
		t.Fatalf("bad id: err=%v", err)
	}
}

func TestMessageRepo_WithdrawReplies(t *testing.T) {
	f := newReplyFixture(t)
	r1 := f.send(t, f.b, "r1", &f.notice)
	r2 := f.send(t, f.c, "r2", &f.notice)
	other := f.send(t, f.b, "n1", nil)
	f.send(t, f.c, "r3", &other)
	got, err := f.repo.WithdrawReplies(bg, f.notice, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		r1 + f.a: true, r1 + f.c: true, r1 + f.b: true, // receivers + sender
		r2 + f.a: true, r2 + f.b: true, r2 + f.c: true,
	}
	if len(got) != len(want) {
		t.Fatalf("removed: %+v", got)
	}
	for _, r := range got {
		if !want[r.MessageID+r.ReceiverID] {
			t.Fatalf("unexpected %+v", r)
		}
	}
	items, _, _ := f.repo.ListForViewer(bg, f.room, f.a, model.PageQuery{})
	for _, v := range items {
		if v.ID == r1 || v.ID == r2 {
			t.Fatalf("withdrawn reply still listed: %s", v.ID)
		}
	}
}

func TestMessageRepo_ListReplies(t *testing.T) {
	f := newReplyFixture(t)
	var ids []string
	for i := 0; i < 3; i++ {
		ids = append(ids, f.send(t, f.b, fmt.Sprintf("r%d", i), &f.notice))
	}
	cr := f.send(t, f.c, "rc", &f.notice)
	items, more, err := f.repo.ListReplies(bg, f.room, f.notice, f.a, model.PageQuery{Limit: 1})
	if err != nil || len(items) != 1 || !more {
		t.Fatalf("page: n=%d more=%v err=%v", len(items), more, err)
	}
	all, more, err := f.repo.ListReplies(bg, f.room, f.notice, f.a, model.PageQuery{})
	if err != nil || len(all) != 4 || more {
		t.Fatalf("all: n=%d more=%v err=%v", len(all), more, err)
	}
	for i := 1; i < len(all); i++ {
		if all[i-1].ID > all[i].ID {
			t.Fatal("not ascending")
		}
	}
	f.p.Exec(bg, `insert into blocks(blocker_id, blocked_id) values($1,$2)`, f.a, f.c)
	all, _, _ = f.repo.ListReplies(bg, f.room, f.notice, f.a, model.PageQuery{})
	for _, v := range all {
		if v.ID == cr {
			t.Fatal("blocked sender's reply listed")
		}
	}
	if len(all) != 3 {
		t.Fatalf("after block n=%d", len(all))
	}
}

func TestMessageRepo_PurgeKeepsThreadWithReportedReply(t *testing.T) {
	f := newReplyFixture(t)
	r1 := f.send(t, f.b, "r1", &f.notice)
	f.p.Exec(bg, `update messages set created_at = now() - interval '40 days'`)
	var reportID string
	if err := f.p.QueryRow(bg, `insert into reports(reporter_id, target_id, room_id, message_id, reason, status)
		values($1,$2,$3,$4,'spam','open') returning id::text`, f.a, f.b, f.room, r1).Scan(&reportID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.PurgeBefore(bg, time.Now().Add(-30*24*time.Hour), 100); err != nil {
		t.Fatal(err)
	}
	var n int
	f.p.QueryRow(bg, `select count(*) from messages where id in ($1,$2)`, f.notice, r1).Scan(&n)
	if n != 2 {
		t.Fatalf("thread purged with open report: n=%d", n)
	}
	f.p.Exec(bg, `update reports set status='resolved' where id=$1`, reportID)
	if _, err := f.repo.PurgeBefore(bg, time.Now().Add(-30*24*time.Hour), 100); err != nil {
		t.Fatal(err)
	}
	f.p.QueryRow(bg, `select count(*) from messages`).Scan(&n)
	if n != 0 {
		t.Fatalf("left %d", n)
	}
}

func TestMessageRepo_PurgeKeepsRepliesOfReportedNotice(t *testing.T) {
	f := newReplyFixture(t)
	r1 := f.send(t, f.b, "r1", &f.notice)
	r2 := f.send(t, f.c, "r2", &f.notice)
	f.p.Exec(bg, `update messages set created_at = now() - interval '40 days'`)
	// A report on the notice, or on a sibling reply, keeps every reply too.
	if _, err := f.p.Exec(bg, `insert into reports(reporter_id, target_id, room_id, message_id, reason, status)
		values($1,$2,$3,$4,'spam','open')`, f.b, f.a, f.room, f.notice); err != nil {
		t.Fatal(err)
	}
	if _, err := f.repo.PurgeBefore(bg, time.Now().Add(-30*24*time.Hour), 100); err != nil {
		t.Fatal(err)
	}
	var n int
	f.p.QueryRow(bg, `select count(*) from messages where id in ($1,$2,$3)`, f.notice, r1, r2).Scan(&n)
	if n != 3 {
		t.Fatalf("thread of a reported notice purged: left %d of 3", n)
	}
	f.p.Exec(bg, `update reports set status='resolved'`)
	f.p.Exec(bg, `insert into reports(reporter_id, target_id, room_id, message_id, reason, status)
		values($1,$2,$3,$4,'spam','open')`, f.a, f.b, f.room, r1)
	f.repo.PurgeBefore(bg, time.Now().Add(-30*24*time.Hour), 100)
	f.p.QueryRow(bg, `select count(*) from messages where id in ($1,$2,$3)`, f.notice, r1, r2).Scan(&n)
	if n != 3 {
		t.Fatalf("thread with a reported reply purged: left %d of 3", n)
	}
}
