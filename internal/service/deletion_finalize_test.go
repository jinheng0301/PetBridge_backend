package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/repository"
)

// finalizable is a delEnv whose u asked for deletion and whose clock is now
// at the deadline. The manage service notifies e.n as well.
func finalizable(t *testing.T) *delEnv {
	t.Helper()
	e := newDelEnv(t)
	e.mgr.WithNotifier(e.n)
	e.del.WithRooms(e.mgr, repository.NewRoomMemberRepo(e.pool), repository.NewRoomRepo(e.pool))
	if _, err := e.del.Request(bg, e.u); err != nil {
		t.Fatal(err)
	}
	e.clock.t = e.clock.t.Add(DeletionGrace)
	return e
}

func (e *delEnv) status(t *testing.T, uid string) string {
	t.Helper()
	var s string
	if err := e.pool.QueryRow(bg, `select status from users where id=$1`, uid).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestFinalize_LeavesAndCloses(t *testing.T) {
	e := finalizable(t)
	spare := e.extraCode(t, e.u) // an unused code of u's room
	ok, err := e.del.Finalize(bg, e.u)
	if err != nil || !ok {
		t.Fatalf("ok %v err %v", ok, err)
	}
	if n := count(t, e.pool, `select count(*) from room_members where room_id=$1 and user_id=$2 and left_reason='left'`, e.fRoom, e.u); n != 1 {
		t.Fatal("u did not leave f's room")
	}
	if n := count(t, e.pool, `select count(*) from room_members where room_id=$1 and user_id=$2 and left_reason='dissolved'`, e.uRoom, e.f); n != 1 {
		t.Fatal("f was not dissolved out of u's room")
	}
	if n := count(t, e.pool, `select count(*) from room_members where room_id=$1 and left_at is null`, e.uRoom); n != 0 {
		t.Fatalf("%d still seated in u's room", n)
	}
	if n := count(t, e.pool, `select count(*) from rooms where id=$1 and status='closed' and member_count=0`, e.uRoom); n != 1 {
		t.Fatal("u's room is not closed")
	}
	if st := e.codeStatus(t, spare); st != "void" {
		t.Fatalf("spare code %s", st)
	}
	if calls := e.n.of("dissolved"); len(calls) != 1 || calls[0].room != e.uRoom || len(calls[0].others) != 1 || calls[0].others[0] != e.f {
		t.Fatalf("dissolved calls %+v", calls)
	}
}

func TestFinalize_ScrubsProfile(t *testing.T) {
	e := finalizable(t)
	e.exec(t, `insert into blocks(blocker_id, blocked_id) values($1,$2), ($2,$1)`, e.u, e.f)
	e.exec(t, `insert into messages(id, room_id, sender_id, scope, kind, src_lang, body, client_msg_id)
		values(gen_random_uuid(), $1, $2, 'room', 'text', 'ja', 'hi', 'c1')`, e.fRoom, e.u)
	if ok, err := e.del.Finalize(bg, e.u); err != nil || !ok {
		t.Fatalf("ok %v err %v", ok, err)
	}
	if n := count(t, e.pool, `select count(*) from users where id=$1 and status='deleted' and deleted_at is not null
		and delete_after is null and nickname is null and native_lang is null and mbti is null and pet_type is null
		and age_band is null and tz is null and region is null and mbti_changed_at is null and onboarded_at is null`, e.u); n != 1 {
		t.Fatal("profile not scrubbed")
	}
	for _, q := range []string{
		`select count(*) from auth_identities where user_id=$1`,
		`select count(*) from refresh_tokens where user_id=$1`,
		`select count(*) from devices where user_id=$1`,
	} {
		if n := count(t, e.pool, q, e.u); n != 0 {
			t.Fatalf("%s: %d", q, n)
		}
	}
	// Blocks stay both ways, so what one side hid stays hidden after the other deletes.
	if n := count(t, e.pool, `select count(*) from blocks where blocker_id=$1 or blocked_id=$1`, e.u); n != 2 {
		t.Fatalf("blocks: %d, want 2", n)
	}
	if n := count(t, e.pool, `select count(*) from messages where sender_id=$1`, e.u); n != 1 {
		t.Fatal("u's letters must stay until the 30-day purge")
	}
}

func TestFinalize_NotYetDue(t *testing.T) {
	e := finalizable(t)
	e.clock.t = e.clock.t.Add(-time.Hour)
	ok, err := e.del.Finalize(bg, e.u)
	if err != nil || ok {
		t.Fatalf("ok %v err %v", ok, err)
	}
	if e.status(t, e.u) != "pending_deletion" {
		t.Fatal("status changed")
	}
}

func TestFinalize_NotOnboarded(t *testing.T) {
	e := finalizable(t)
	bare := e.bareUser(t, "bare@local")
	if _, err := e.del.Request(bg, bare); err != nil {
		t.Fatal(err)
	}
	e.clock.t = e.clock.t.Add(DeletionGrace)
	if ok, err := e.del.Finalize(bg, bare); err != nil || !ok {
		t.Fatalf("ok %v err %v", ok, err)
	}
	if e.status(t, bare) != "deleted" {
		t.Fatal("not deleted")
	}
}

func TestFinalize_ResumesAfterPartialRun(t *testing.T) {
	e := finalizable(t)
	// A first run sealed the account and dissolved u's room, then died.
	e.exec(t, `update users set status='deleted', deleted_at=$2 where id=$1`, e.u, e.clock.t)
	if _, err := e.mgr.Dissolve(bg, e.u, e.uRoom); err != nil {
		t.Fatal(err)
	}
	if ok, err := e.del.Finalize(bg, e.u); err != nil || !ok {
		t.Fatalf("ok %v err %v", ok, err)
	}
	if calls := e.n.of("dissolved"); len(calls) != 1 {
		t.Fatalf("dissolved notified %d times", len(calls))
	}
	if n := count(t, e.pool, `select count(*) from rooms where id=$1 and status='closed'`, e.uRoom); n != 1 {
		t.Fatal("room not closed")
	}
	if n := count(t, e.pool, `select count(*) from users where id=$1 and delete_after is null and nickname is null`, e.u); n != 1 {
		t.Fatal("not scrubbed")
	}
	// Once scrubbed there is nothing left to do.
	if ok, err := e.del.Finalize(bg, e.u); err != nil || ok {
		t.Fatalf("second run ok %v err %v", ok, err)
	}
}

func TestFinalize_RacesRestore(t *testing.T) {
	for i := 0; i < 20; i++ {
		e := finalizable(t)
		before := &clk{t: e.clock.t.Add(-time.Millisecond)}
		restorer := NewDeletionService(e.txm, e.del.users, e.del.cleanup, before.now, nil)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); _, _ = restorer.Restore(bg, e.u) }()
		go func() { defer wg.Done(); _, _ = e.del.Finalize(bg, e.u) }()
		wg.Wait()
		seated := count(t, e.pool, `select count(*) from room_members where user_id=$1 and left_at is null`, e.u)
		switch st := e.status(t, e.u); {
		case st == "active" && seated == 2:
		case st == "deleted" && seated == 0:
		default:
			t.Fatalf("round %d: status %s with %d seats", i, st, seated)
		}
	}
}

func TestRestore_ExpiredFinalizes(t *testing.T) {
	e := finalizable(t)
	if _, err := e.del.Restore(bg, e.u); !errors.Is(err, ErrAccountDisabled) {
		t.Fatalf("err = %v", err)
	}
	if e.status(t, e.u) != "deleted" {
		t.Fatal("expired restore must finalize")
	}
}

func TestLogin_PendingGetsTokens(t *testing.T) {
	e := finalizable(t)
	e.clock.t = e.clock.t.Add(-time.Hour)
	e.auth.WithDeletion(e.del)
	r, err := e.auth.LoginWithIdentity(bg, "dev", "del-u@local", "")
	if err != nil || r.UserID != e.u || r.AccessToken == "" || r.AccountState != "pending_deletion" || r.DeleteAfter == nil {
		t.Fatalf("result %+v err %v", r, err)
	}
}

func TestLogin_ExpiredPendingStartsFresh(t *testing.T) {
	e := finalizable(t)
	e.auth.WithDeletion(e.del)
	r, err := e.auth.LoginWithIdentity(bg, "dev", "del-u@local", "")
	if err != nil {
		t.Fatal(err)
	}
	if r.UserID == e.u || r.Onboarded || r.AccountState != "active" {
		t.Fatalf("result %+v", r)
	}
	if e.status(t, e.u) != "deleted" {
		t.Fatal("old account not finalized")
	}
}

func TestRefresh_ExpiredPendingDisabled(t *testing.T) {
	e := finalizable(t)
	e.clock.t = e.clock.t.Add(-time.Hour)
	e.auth.WithDeletion(e.del)
	r, err := e.auth.LoginWithIdentity(bg, "dev", "del-u@local", "")
	if err != nil {
		t.Fatal(err)
	}
	e.clock.t = e.clock.t.Add(time.Hour)
	if _, err := e.auth.Refresh(bg, r.RefreshToken); !errors.Is(err, ErrAccountDisabled) {
		t.Fatalf("err = %v", err)
	}
}

func TestFinalize_ConcurrentRunsKeepRoomClosed(t *testing.T) {
	for i := 0; i < 10; i++ {
		e := finalizable(t)
		var wg sync.WaitGroup
		for j := 0; j < 3; j++ {
			wg.Add(1)
			go func() { defer wg.Done(); _, _ = e.del.Finalize(bg, e.u) }()
		}
		wg.Wait()
		if n := count(t, e.pool, `select count(*) from rooms where id=$1 and status='closed' and member_count=0`, e.uRoom); n != 1 {
			t.Fatalf("round %d: room reopened", i)
		}
		if e.status(t, e.u) != "deleted" {
			t.Fatalf("round %d: not deleted", i)
		}
	}
}

// finishedByOther finalizes for real but reports false, as when the worker's
// scan finished the account while this caller was waiting.
type finishedByOther struct{ del *DeletionService }

func (f finishedByOther) Finalize(ctx context.Context, userID string) (bool, error) {
	_, err := f.del.Finalize(ctx, userID)
	return false, err
}

func TestLogin_FinishedByAnotherRunStartsFresh(t *testing.T) {
	e := finalizable(t)
	e.auth.WithDeletion(finishedByOther{e.del})
	r, err := e.auth.LoginWithIdentity(bg, "dev", "del-u@local", "")
	if err != nil {
		t.Fatal(err)
	}
	if r.UserID == e.u || r.Onboarded || r.AccountState != "active" {
		t.Fatalf("result %+v", r)
	}
	if n := count(t, e.pool, `select count(*) from refresh_tokens where user_id=$1`, e.u); n != 0 {
		t.Fatalf("tokens issued to the deleted account: %d", n)
	}
}

func TestRefresh_FinishedByAnotherRunDisabled(t *testing.T) {
	e := finalizable(t)
	e.clock.t = e.clock.t.Add(-time.Hour)
	r, err := e.auth.LoginWithIdentity(bg, "dev", "del-u@local", "")
	if err != nil {
		t.Fatal(err)
	}
	e.clock.t = e.clock.t.Add(time.Hour)
	e.auth.WithDeletion(finishedByOther{e.del})
	if _, err := e.auth.Refresh(bg, r.RefreshToken); !errors.Is(err, ErrAccountDisabled) {
		t.Fatalf("err = %v", err)
	}
	if n := count(t, e.pool, `select count(*) from refresh_tokens where user_id=$1 and revoked_at is null`, e.u); n != 0 {
		t.Fatalf("live tokens for the deleted account: %d", n)
	}
}
