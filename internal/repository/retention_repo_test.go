package repository_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/platform/db/dbtest"
	"github.com/jinheng0301/petbridge/internal/repository"
)

func TestPurgeMessages_BatchedAndKeepsOpenReports(t *testing.T) {
	p := dbtest.Reset(t)
	sender, reader := mkUser(t, p), mkUser(t, p)
	room := mkRoom(t, p, sender)
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	old, recent := now.Add(-31*24*time.Hour), now.Add(-29*24*time.Hour)
	if _, err := p.Exec(bg, `insert into messages(id, room_id, sender_id, scope, kind, src_lang, body, client_msg_id, created_at)
		select gen_random_uuid(), $1, $2, 'room', 'text', 'ja', 'x', 'old-'||g, $3 from generate_series(1, 2500) g`, room, sender, old); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(bg, `insert into messages(id, room_id, sender_id, scope, kind, src_lang, body, client_msg_id, created_at)
		select gen_random_uuid(), $1, $2, 'room', 'text', 'ja', 'x', 'new-'||g, $3 from generate_series(1, 5) g`, room, sender, recent); err != nil {
		t.Fatal(err)
	}
	var openID, resolvedID string
	if err := p.QueryRow(bg, `select id::text from messages where client_msg_id='old-1'`).Scan(&openID); err != nil {
		t.Fatal(err)
	}
	if err := p.QueryRow(bg, `select id::text from messages where client_msg_id='old-2'`).Scan(&resolvedID); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(bg, `insert into deliveries(message_id, receiver_id, target_lang, translation_status)
		select id, $1, 'ja', 'done' from messages`, reader); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(bg, `insert into reports(reporter_id, target_id, room_id, message_id, reason, status)
		values($1,$2,$3,$4,'spam','open'), ($1,$2,$3,$5,'spam','resolved')`, reader, sender, room, openID, resolvedID); err != nil {
		t.Fatal(err)
	}
	repo := repository.NewMessageRepo(p)
	n, err := repo.PurgeBefore(bg, now.Add(-30*24*time.Hour), 1000)
	if err != nil || n != 1000 {
		t.Fatalf("first batch n=%d err=%v", n, err)
	}
	for {
		n, err := repo.PurgeBefore(bg, now.Add(-30*24*time.Hour), 1000)
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			break
		}
	}
	if got := count(t, p, `select count(*) from messages`); got != 6 {
		t.Fatalf("messages left = %d, want the 5 recent and the one with an open report", got)
	}
	if got := count(t, p, `select count(*) from messages where id=$1`, openID); got != 1 {
		t.Fatal("the message under an open report was purged")
	}
	if got := count(t, p, `select count(*) from deliveries`); got != 6 {
		t.Fatalf("deliveries left = %d", got)
	}
}

func TestPurgeModFlags_KeepsOpen(t *testing.T) {
	p := dbtest.Reset(t)
	u := mkUser(t, p)
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	old := now.Add(-31 * 24 * time.Hour)
	if _, err := p.Exec(bg, `insert into mod_flags(created_at, stage, verdict, source, user_id, status)
		values($2,'outgoing','block','wordlist',$1,'open'), ($2,'outgoing','block','wordlist',$1,'reviewed'),
		       ($3,'outgoing','block','wordlist',$1,'reviewed')`, u, old, now); err != nil {
		t.Fatal(err)
	}
	n, err := repository.NewModFlagRepo(p).PurgeReviewedBefore(bg, now.Add(-30*24*time.Hour), 1000)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if got := count(t, p, `select count(*) from mod_flags where status='open'`); got != 1 {
		t.Fatal("an open flag was purged")
	}
}

func count(t *testing.T, p *pgxpool.Pool, q string, args ...any) int {
	t.Helper()
	var n int
	if err := p.QueryRow(bg, q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
