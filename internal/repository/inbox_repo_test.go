package repository_test

import (
	"strings"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/repository"
	"github.com/jinheng0301/petbridge/internal/service"
)

var _ service.InboxStore = (*repository.InboxRepo)(nil)

func sp(s string) *string { return &s }

func (f *replyFixture) inbox(t *testing.T, items ...model.NewInboxItem) []string {
	t.Helper()
	ids, err := repository.NewInboxRepo(f.p).Insert(bg, items)
	if err != nil || len(ids) != len(items) {
		t.Fatalf("insert ids=%v err=%v", ids, err)
	}
	return ids
}

func TestInboxRepo_UpsertReactionResetsRead(t *testing.T) {
	f := newReplyFixture(t)
	r := repository.NewInboxRepo(f.p)
	now := time.Now()
	id1, err := r.UpsertReaction(bg, f.a, f.room, f.notice, f.b, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.MarkRead(bg, f.a, id1, now); err != nil {
		t.Fatal(err)
	}
	id2, err := r.UpsertReaction(bg, f.a, f.room, f.notice, f.c, 2, now.Add(time.Second))
	if err != nil || id2 != id1 {
		t.Fatalf("id2=%s id1=%s err=%v", id2, id1, err)
	}
	var n, count int
	var actor string
	var read *time.Time
	f.p.QueryRow(bg, `select count(*) over (), actor_count, actor_id::text, read_at from inbox_items`).Scan(&n, &count, &actor, &read)
	if n != 1 || count != 2 || actor != f.c || read != nil {
		t.Fatalf("rows=%d count=%d actor=%s read=%v", n, count, actor, read)
	}
}

func TestInboxRepo_ListFiltersBlockedActor(t *testing.T) {
	f := newReplyFixture(t)
	r := repository.NewInboxRepo(f.p)
	now := time.Now()
	f.p.Exec(bg, `update users set nickname='Owner' where id=$1`, f.a)
	f.inbox(t,
		model.NewInboxItem{UserID: f.a, Kind: "member_joined", RoomID: &f.room, ActorID: &f.b, At: now},
		model.NewInboxItem{UserID: f.a, Kind: "member_joined", RoomID: &f.room, ActorID: &f.c, At: now.Add(time.Second)})
	f.p.Exec(bg, `insert into blocks(blocker_id, blocked_id) values($1,$2)`, f.c, f.a)
	items, _, err := r.List(bg, f.a, "", 30)
	if err != nil || len(items) != 1 || items[0].Actor == nil || items[0].Actor.UserID != f.b {
		t.Fatalf("items %+v err=%v", items, err)
	}
	if items[0].RoomOwnerNickname == nil || *items[0].RoomOwnerNickname != "Owner" || items[0].Read || items[0].Kind != "member_joined" {
		t.Fatalf("item %+v", items[0])
	}
}

func TestInboxRepo_ListDropsWithdrawnOrPurgedTarget(t *testing.T) {
	f := newReplyFixture(t)
	r := repository.NewInboxRepo(f.p)
	now := time.Now()
	gone := f.send(t, f.b, "n2", nil)
	reply := f.send(t, f.b, "r1", &f.notice)
	f.inbox(t,
		model.NewInboxItem{UserID: f.a, Kind: "notice_new", RoomID: &f.room, ActorID: &f.b, MessageID: &gone, At: now},
		model.NewInboxItem{UserID: f.a, Kind: "notice_reply", RoomID: &f.room, ActorID: &f.b, MessageID: &reply, At: now},
		model.NewInboxItem{UserID: f.c, Kind: "notice_new", RoomID: &f.room, ActorID: &f.b, MessageID: &gone, At: now})
	if _, err := r.UpsertReaction(bg, f.a, f.room, f.notice, f.b, 1, now); err != nil {
		t.Fatal(err)
	}
	items, _, _ := r.List(bg, f.a, "", 30)
	if len(items) != 3 {
		t.Fatalf("before: %d", len(items))
	}
	for _, it := range items { // a reply's item points at its notice too
		want := map[string]string{"notice_new": gone, "notice_reply": f.notice, "notice_reaction": f.notice}[it.Kind]
		if it.NoticeID == nil || *it.NoticeID != want {
			t.Fatalf("%s notice_id %v", it.Kind, it.NoticeID)
		}
	}
	f.repo.WithdrawMessage(bg, reply, now)
	f.p.Exec(bg, `delete from messages where id=$1`, gone)
	items, _, err := r.List(bg, f.a, "", 30)
	if err != nil || len(items) != 1 || items[0].Kind != "notice_reaction" {
		t.Fatalf("after: %+v err=%v", items, err)
	}
	f.repo.WithdrawMessage(bg, f.notice, now)
	if items, _, _ := r.List(bg, f.a, "", 30); len(items) != 0 {
		t.Fatalf("reaction on withdrawn notice listed: %+v", items)
	}
}

func TestInboxRepo_ExcerptIsViewersTranslationTruncated60(t *testing.T) {
	f := newReplyFixture(t)
	r := repository.NewInboxRepo(f.p)
	long := f.send(t, f.b, "n2", nil)
	f.p.Exec(bg, `update messages set body=$2 where id=$1`, long, strings.Repeat("あ", 61))
	f.p.Exec(bg, `update deliveries set base_text='你好', translation_status='done' where message_id=$1 and receiver_id=$2`, f.notice, f.b)
	now := time.Now()
	f.inbox(t,
		model.NewInboxItem{UserID: f.b, Kind: "notice_new", RoomID: &f.room, ActorID: &f.a, MessageID: &f.notice, At: now},
		model.NewInboxItem{UserID: f.a, Kind: "notice_new", RoomID: &f.room, ActorID: &f.b, MessageID: &long, At: now})
	items, _, _ := r.List(bg, f.b, "", 30)
	if len(items) != 1 || items[0].Excerpt == nil || *items[0].Excerpt != "你好" {
		t.Fatalf("translated excerpt %+v", items)
	}
	items, _, _ = r.List(bg, f.a, "", 30)
	if len(items) != 1 || items[0].Excerpt == nil || *items[0].Excerpt != strings.Repeat("あ", 60) {
		t.Fatalf("source excerpt %+v", items)
	}
}

func TestInboxRepo_OrderByUpdatedAt(t *testing.T) {
	f := newReplyFixture(t)
	r := repository.NewInboxRepo(f.p)
	t0 := time.Now().Add(-time.Hour)
	if _, err := r.UpsertReaction(bg, f.a, f.room, f.notice, f.b, 1, t0); err != nil {
		t.Fatal(err)
	}
	f.inbox(t, model.NewInboxItem{UserID: f.a, Kind: "member_joined", RoomID: &f.room, ActorID: &f.c, At: t0.Add(time.Minute)})
	items, _, _ := r.List(bg, f.a, "", 30)
	if len(items) != 2 || items[0].Kind != "member_joined" {
		t.Fatalf("before %+v", items)
	}
	r.UpsertReaction(bg, f.a, f.room, f.notice, f.c, 2, t0.Add(2*time.Minute))
	items, more, _ := r.List(bg, f.a, "", 1)
	if len(items) != 1 || items[0].Kind != "notice_reaction" || items[0].ActorCount != 2 || !more {
		t.Fatalf("after %+v more=%v", items, more)
	}
	next, more, _ := r.List(bg, f.a, items[0].ID, 1)
	if len(next) != 1 || next[0].Kind != "member_joined" || more {
		t.Fatalf("page 2 %+v more=%v", next, more)
	}
}

func TestInboxRepo_MarkReadOnlyOwn(t *testing.T) {
	f := newReplyFixture(t)
	r := repository.NewInboxRepo(f.p)
	ids := f.inbox(t, model.NewInboxItem{UserID: f.a, Kind: "member_joined", RoomID: &f.room, ActorID: &f.b, At: time.Now()})
	if err := r.MarkRead(bg, f.b, ids[0], time.Now()); err != nil {
		t.Fatal(err)
	}
	if u, _ := r.HasUnread(bg, f.a); !u {
		t.Fatal("someone else marked it read")
	}
	if err := r.MarkRead(bg, f.a, "bad", time.Now()); err != nil {
		t.Fatal(err)
	}
	r.MarkRead(bg, f.a, ids[0], time.Now())
	if u, _ := r.HasUnread(bg, f.a); u {
		t.Fatal("still unread")
	}
	f.inbox(t,
		model.NewInboxItem{UserID: f.a, Kind: "member_joined", RoomID: &f.room, ActorID: &f.b, At: time.Now()},
		model.NewInboxItem{UserID: f.a, Kind: "member_joined", RoomID: &f.room, ActorID: &f.c, At: time.Now()})
	if err := r.MarkAllRead(bg, f.a, time.Now()); err != nil {
		t.Fatal(err)
	}
	items, _, _ := r.List(bg, f.a, "", 30)
	for _, it := range items {
		if !it.Read {
			t.Fatalf("unread after read-all %+v", it)
		}
	}
}

func TestInboxRepo_HasUnreadIgnoresFiltered(t *testing.T) {
	f := newReplyFixture(t)
	r := repository.NewInboxRepo(f.p)
	f.inbox(t, model.NewInboxItem{UserID: f.a, Kind: "member_joined", RoomID: &f.room, ActorID: &f.c, At: time.Now()})
	f.p.Exec(bg, `insert into blocks(blocker_id, blocked_id) values($1,$2)`, f.a, f.c)
	if u, err := r.HasUnread(bg, f.a); err != nil || u {
		t.Fatalf("unread=%v err=%v", u, err)
	}
}

func TestInboxRepo_Purge30Days(t *testing.T) {
	f := newReplyFixture(t)
	r := repository.NewInboxRepo(f.p)
	now := time.Now()
	f.inbox(t,
		model.NewInboxItem{UserID: f.a, Kind: "member_joined", RoomID: &f.room, ActorID: &f.b, At: now.Add(-31 * 24 * time.Hour)},
		model.NewInboxItem{UserID: f.a, Kind: "kicked", RoomID: &f.room, ActorID: sp(f.b), At: now})
	n, err := r.PurgeBefore(bg, now.Add(-30*24*time.Hour), 100)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if items, _, _ := r.List(bg, f.a, "", 30); len(items) != 1 || items[0].Kind != "kicked" {
		t.Fatalf("left %+v", items)
	}
}
