package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/repository"
)

// setupDeletion returns a DeletionService and a UserService sharing one
// database and one clock, plus an onboarded user with a refresh token and a
// registered device.
func setupDeletion(t *testing.T) (*DeletionService, *UserService, *pgxpool.Pool, *clk, string) {
	t.Helper()
	users, pool, c := setupUser(t)
	del := NewDeletionService(repository.NewTxManager(pool), repository.NewUserRepo(pool),
		repository.NewAccountCleanupRepo(pool), c.now, nil)
	uid := newUser(t, pool)
	if _, err := users.Onboard(bg, uid, valid()); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(bg, `insert into refresh_tokens(user_id, token_hash, family_id, expires_at)
		values($1, $3, gen_random_uuid(), $2)`, uid, c.t.Add(720*time.Hour), "h-"+uid); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(bg, `insert into devices(user_id, platform, push_token, install_id)
		values($1, 'android', $2, 'inst-1')`, uid, "tok-"+uid); err != nil {
		t.Fatal(err)
	}
	return del, users, pool, c, uid
}

func TestRequest_EntersGrace(t *testing.T) {
	del, _, pool, c, uid := setupDeletion(t)
	st, err := del.Request(bg, uid)
	if err != nil {
		t.Fatal(err)
	}
	want := c.t.Add(72 * time.Hour)
	if st.Status != "pending_deletion" || st.DeleteAfter == nil || !st.DeleteAfter.Equal(want) {
		t.Fatalf("state = %+v", st)
	}
	if n := count(t, pool, `select count(*) from refresh_tokens where user_id=$1 and revoked_at is null`, uid); n != 0 {
		t.Fatalf("live refresh tokens = %d", n)
	}
	if n := count(t, pool, `select count(*) from devices where user_id=$1`, uid); n != 0 {
		t.Fatalf("devices = %d", n)
	}
	if n := count(t, pool, `select count(*) from users where id=$1 and status='pending_deletion' and delete_after=$2`, uid, want); n != 1 {
		t.Fatal("users row not pending")
	}
}

func TestRequest_RepeatKeepsDeadline(t *testing.T) {
	del, _, _, c, uid := setupDeletion(t)
	first, err := del.Request(bg, uid)
	if err != nil {
		t.Fatal(err)
	}
	c.t = c.t.Add(time.Hour)
	again, err := del.Request(bg, uid)
	if err != nil {
		t.Fatal(err)
	}
	if !again.DeleteAfter.Equal(*first.DeleteAfter) {
		t.Fatalf("deadline moved: %v -> %v", first.DeleteAfter, again.DeleteAfter)
	}
}

func TestRestore_BackToActive(t *testing.T) {
	del, _, pool, _, uid := setupDeletion(t)
	seats := count(t, pool, `select count(*) from room_members where user_id=$1 and left_at is null`, uid)
	if _, err := del.Request(bg, uid); err != nil {
		t.Fatal(err)
	}
	p, err := del.Restore(bg, uid)
	if err != nil {
		t.Fatal(err)
	}
	if p.AccountState != "active" || p.DeleteAfter != nil || p.Nickname == nil || *p.Nickname != "Mimi" {
		t.Fatalf("profile = %+v", p)
	}
	if n := count(t, pool, `select count(*) from room_members where user_id=$1 and left_at is null`, uid); n != seats || n == 0 {
		t.Fatalf("seats %d -> %d", seats, n)
	}
}

func TestRestore_ActiveIsNoop(t *testing.T) {
	del, _, _, _, uid := setupDeletion(t)
	p, err := del.Restore(bg, uid)
	if err != nil || p.AccountState != "active" {
		t.Fatalf("profile %+v, err %v", p, err)
	}
}

func TestRequest_BannedRejected(t *testing.T) {
	del, _, pool, _, uid := setupDeletion(t)
	if _, err := pool.Exec(bg, `update users set status='banned' where id=$1`, uid); err != nil {
		t.Fatal(err)
	}
	if _, err := del.Request(bg, uid); !errors.Is(err, ErrAccountDisabled) {
		t.Fatalf("err = %v", err)
	}
	if _, err := del.Restore(bg, uid); !errors.Is(err, ErrAccountDisabled) {
		t.Fatalf("restore err = %v", err)
	}
}

func TestMe_PendingReturnsProfile(t *testing.T) {
	del, users, _, _, uid := setupDeletion(t)
	if _, err := del.Request(bg, uid); err != nil {
		t.Fatal(err)
	}
	p, err := users.Me(bg, uid)
	if err != nil || p.AccountState != "pending_deletion" || p.DeleteAfter == nil {
		t.Fatalf("profile %+v, err %v", p, err)
	}
}

// delEnv: u owns room U where f sits, and sits in f's room F.
type delEnv struct {
	*joinEnv
	del   *DeletionService
	n     *recordingNotifier
	clock *clk
	u, f  string
	uRoom string
	fRoom string
}

func newDelEnv(t *testing.T) *delEnv {
	t.Helper()
	e := &delEnv{joinEnv: newJoinEnv(t), n: &recordingNotifier{}}
	e.clock = &clk{t: e.now}
	e.u, e.f = e.user(t, "del-u@local", "18_plus"), e.user(t, "del-f@local", "18_plus")
	e.mustJoin(t, e.f, e.signupCode(t, e.u))
	e.mustJoin(t, e.u, e.signupCode(t, e.f))
	e.uRoom, e.fRoom = e.roomOf(t, e.u), e.roomOf(t, e.f)
	e.del = NewDeletionService(e.txm, repository.NewUserRepo(e.pool), repository.NewAccountCleanupRepo(e.pool), e.clock.now, nil).
		WithNotify(repository.NewRoomRepo(e.pool), e.pub, e.n)
	e.pub.reset()
	return e
}

func TestRequest_NotifiesRoommates(t *testing.T) {
	e := newDelEnv(t)
	st, err := e.del.Request(bg, e.u)
	if err != nil {
		t.Fatal(err)
	}
	calls := e.n.of("leaving")
	if len(calls) != 2 {
		t.Fatalf("calls %+v", calls)
	}
	rooms := map[string]bool{}
	for _, c := range calls {
		rooms[c.room] = true
		if c.actor != e.u || !slices.Equal(c.others, []string{e.f}) {
			t.Fatalf("call %+v", c)
		}
	}
	if !rooms[e.uRoom] || !rooms[e.fRoom] {
		t.Fatalf("rooms %v", rooms)
	}
	evs := e.pub.ofType(EventMemberLeaving)
	if len(evs) != 2 {
		t.Fatalf("events %+v", evs)
	}
	for _, ev := range evs {
		if ev.Data["user_id"] != e.u || ev.Data["leaving_at"] != st.DeleteAfter.UTC().Format(time.RFC3339) ||
			!slices.Equal(ev.To, []string{e.f}) {
			t.Fatalf("event %+v", ev)
		}
	}
	// A repeat notifies nobody again.
	if _, err := e.del.Request(bg, e.u); err != nil {
		t.Fatal(err)
	}
	if len(e.n.of("leaving")) != 2 {
		t.Fatal("repeat notified again")
	}
}

func TestRestore_NotifiesReturned(t *testing.T) {
	e := newDelEnv(t)
	if _, err := e.del.Request(bg, e.u); err != nil {
		t.Fatal(err)
	}
	e.pub.reset()
	if _, err := e.del.Restore(bg, e.u); err != nil {
		t.Fatal(err)
	}
	if calls := e.n.of("returned"); len(calls) != 2 {
		t.Fatalf("calls %+v", calls)
	}
	evs := e.pub.ofType(EventMemberLeaving)
	if len(evs) != 2 || evs[0].Data["leaving_at"] != nil {
		t.Fatalf("events %+v", evs)
	}
	// Restoring an active account notifies nobody.
	if _, err := e.del.Restore(bg, e.u); err != nil {
		t.Fatal(err)
	}
	if len(e.n.of("returned")) != 2 {
		t.Fatal("no-op restore notified")
	}
}

func TestAutoCheckins_AllSeatedRooms(t *testing.T) {
	e := newDelEnv(t)
	e.del.WithCheckin(NewCheckinService(e.txm, repository.NewUserRepo(e.pool), repository.NewRoomRepo(e.pool),
		repository.NewRoomMemberRepo(e.pool), repository.NewCheckinRepo(e.pool), e.pub, e.clock.now))
	if _, err := e.del.Request(bg, e.u); err != nil {
		t.Fatal(err)
	}
	n, err := e.del.AutoCheckins(bg)
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if got := count(t, e.pool, `select count(*) from checkins where user_id=$1`, e.u); got != 2 {
		t.Fatalf("check-ins = %d", got)
	}
	if n, err := e.del.AutoCheckins(bg); err != nil || n != 0 {
		t.Fatalf("second run n=%d err=%v", n, err)
	}
	// Past the deadline nobody is checked in for.
	e.clock.t = e.clock.t.Add(DeletionGrace + time.Hour)
	if n, err := e.del.AutoCheckins(bg); err != nil || n != 0 {
		t.Fatalf("expired n=%d err=%v", n, err)
	}
}

func TestRetention_PurgeMessagesStopsAtBatchLimit(t *testing.T) {
	f := &fakePurger{left: 25_000}
	r := NewRetentionService(f, f, func() time.Time { return time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC) })
	n, err := r.PurgeMessages(bg)
	if err != nil || n != 20_000 || f.calls != 20 {
		t.Fatalf("n=%d calls=%d err=%v", n, f.calls, err)
	}
	if !f.before.Equal(time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("cutoff %v", f.before)
	}
	f.left, f.calls = 1500, 0
	if n, _ := r.PurgeMessages(bg); n != 1500 || f.calls != 2 {
		t.Fatalf("short run n=%d calls=%d", n, f.calls)
	}
}

type fakePurger struct {
	left, calls int
	before      time.Time
}

func (f *fakePurger) take(before time.Time, batch int) (int, error) {
	f.calls++
	f.before = before
	n := min(batch, f.left)
	f.left -= n
	return n, nil
}
func (f *fakePurger) PurgeBefore(_ context.Context, before time.Time, batch int) (int, error) {
	return f.take(before, batch)
}
func (f *fakePurger) PurgeReviewedBefore(_ context.Context, before time.Time, batch int) (int, error) {
	return f.take(before, batch)
}

func TestRetention_PurgeInbox(t *testing.T) {
	f := &fakePurger{left: 1200}
	r := NewRetentionService(&fakePurger{}, &fakePurger{}, func() time.Time { return time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC) }).
		WithInbox(f)
	n, err := r.PurgeInbox(bg)
	if err != nil || n != 1200 || f.calls != 2 {
		t.Fatalf("n=%d calls=%d err=%v", n, f.calls, err)
	}
	if !f.before.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("cutoff %v", f.before)
	}
	if n, err := NewRetentionService(f, f, time.Now).PurgeInbox(bg); n != 0 || err != nil {
		t.Fatalf("no inbox: n=%d err=%v", n, err)
	}
}
