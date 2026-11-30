package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/pushstore"
	pbredis "github.com/jinheng0301/petbridge/internal/platform/redis"
	"github.com/jinheng0301/petbridge/internal/repository"
	"github.com/jinheng0301/petbridge/pkg/fcm"
)

// fakeSender records messages; outcome[token] picks the result (default Sent).
type fakeSender struct {
	mu      sync.Mutex
	sent    []fcm.Message
	outcome map[string]fcm.Outcome
}

func (f *fakeSender) Send(_ context.Context, m fcm.Message) (fcm.Outcome, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, m)
	if o, ok := f.outcome[m.Token]; ok && o != fcm.Sent {
		return o, errors.New("fake failure")
	}
	return fcm.Sent, nil
}

func (f *fakeSender) take() []fcm.Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.sent
	f.sent = nil
	return out
}

type fakePresence struct {
	n   map[string]int
	err error
}

func (p *fakePresence) Count(_ context.Context, userID string, _ time.Time) (int, error) {
	return p.n[userID], p.err
}

// failingGate fails every Redis call.
type failingGate struct{}

func (failingGate) Merge(context.Context, string, string) (bool, error) {
	return false, errors.New("redis down")
}
func (failingGate) NudgeOnce(context.Context, string, string, string) (bool, error) {
	return false, errors.New("redis down")
}
func (failingGate) CountDaily(context.Context, string, string) (int64, error) {
	return 0, errors.New("redis down")
}
func (failingGate) WidgetWindow(context.Context, string, string, time.Time) (bool, time.Time, error) {
	return false, time.Time{}, errors.New("redis down")
}
func (failingGate) Gated(context.Context, string) (bool, error) { return false, errors.New("redis down") }
func (failingGate) MarkGated(context.Context, string) error    { return errors.New("redis down") }

type pushEnv struct {
	*joinEnv
	svc     *PushService
	sender  *fakeSender
	pres    *fakePresence
	devices *repository.DeviceRepo
	clock   time.Time
	results []string
	logs    *bytes.Buffer
	gate    PushGate
}

// tokyoNoon is 2026-11-29 12:00 in Tokyo.
var tokyoNoon = time.Date(2026, 11, 29, 3, 0, 0, 0, time.UTC)

func newPushEnv(t *testing.T) *pushEnv {
	t.Helper()
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		url = "redis://127.0.0.1:6379/0"
	}
	rdb, err := pbredis.Open(bg, url)
	if err != nil {
		t.Skipf("redis unavailable: %v", err)
	}
	prefix := fmt.Sprintf("test-%s-%d:", t.Name(), time.Now().UnixNano())
	t.Cleanup(func() {
		if keys, _ := rdb.Keys(bg, prefix+"*").Result(); len(keys) > 0 {
			rdb.Del(bg, keys...)
		}
		rdb.Close()
	})
	e := &pushEnv{joinEnv: newJoinEnv(t), sender: &fakeSender{outcome: map[string]fcm.Outcome{}},
		pres: &fakePresence{n: map[string]int{}}, clock: tokyoNoon, logs: &bytes.Buffer{}}
	e.devices = repository.NewDeviceRepo(e.pool)
	e.gate = pushstore.New(rdb, prefix)
	e.build()
	return e
}

func (e *pushEnv) build() {
	e.svc = NewPushService(repository.NewUserRepo(e.pool), repository.NewRoomMemberRepo(e.pool),
		repository.NewCheckinRepo(e.pool), e.pres, e.gate, e.devices, e.sender,
		func(kind, result string) { e.results = append(e.results, kind+"/"+result) },
		func() time.Time { return e.clock }, slog.New(slog.NewTextHandler(e.logs, nil)))
}

func (e *pushEnv) device(t *testing.T, uid, install, token string, locale *string, widget bool) {
	t.Helper()
	if err := e.devices.Register(bg, uid, model.DeviceRegistration{InstallID: install, Platform: "android",
		PushToken: &token, Locale: locale, WidgetInstalled: widget}, time.Now()); err != nil {
		t.Fatal(err)
	}
}

func (e *pushEnv) lastResult() string {
	if len(e.results) == 0 {
		return ""
	}
	return e.results[len(e.results)-1]
}

func job(kind, uid, room string) model.PushJob {
	return model.PushJob{Kind: kind, UserID: uid, RoomID: room, ActorID: "actor", ActorNickname: "Mika", EventAt: tokyoNoon}
}

func TestPushSend_Sent(t *testing.T) {
	e := newPushEnv(t)
	u := e.user(t, "p-sent@local", "18_plus")
	e.exec(t, `update users set native_lang='ko' where id=$1`, u)
	e.device(t, u, "i1", "tok-ja", strp("ja"), false)
	e.device(t, u, "i2", "tok-ko", nil, false)
	j := job(PushMessage, u, "room-1")
	j.PeerID = strp("peer-1")
	if err := e.svc.Send(bg, j, ""); err != nil {
		t.Fatal(err)
	}
	msgs := e.sender.take()
	if len(msgs) != 2 {
		t.Fatalf("sent %d", len(msgs))
	}
	bodies := map[string]string{}
	for _, m := range msgs {
		bodies[m.Token] = m.Body
		if m.Title != "PetBridge" || m.ChannelID != "messages" || m.Tag != "room-1" || !m.HighPriority {
			t.Fatalf("message %+v", m)
		}
		if m.Data["type"] != "message" || m.Data["room_id"] != "room-1" || m.Data["peer_id"] != "peer-1" || len(m.Data) != 3 {
			t.Fatalf("data %v", m.Data)
		}
	}
	if bodies["tok-ja"] != "Mikaさんから手紙が届いたよ ✉️" || bodies["tok-ko"] != "Mika님이 편지를 보냈어요 ✉️" {
		t.Fatalf("bodies %v", bodies)
	}
	if e.lastResult() != "message/sent" {
		t.Fatalf("result %v", e.results)
	}
}

func TestPushSend_Drops(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(t *testing.T, e *pushEnv, u string)
		result string
	}{
		{"banned", func(t *testing.T, e *pushEnv, u string) { e.exec(t, `update users set status='banned' where id=$1`, u) }, "inactive"},
		{"online", func(t *testing.T, e *pushEnv, u string) { e.pres.n[u] = 1 }, "online"},
		{"quiet", func(t *testing.T, e *pushEnv, u string) { e.clock = time.Date(2026, 11, 29, 14, 30, 0, 0, time.UTC) }, "quiet"},
		{"no device", func(t *testing.T, e *pushEnv, u string) {
			e.exec(t, `update devices set push_token=null where user_id=$1`, u)
		}, "no_device"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newPushEnv(t)
			u := e.user(t, "p-drop@local", "18_plus")
			e.device(t, u, "i1", "tok", nil, false)
			c.setup(t, e, u)
			if err := e.svc.Send(bg, job(PushMessage, u, "r1"), ""); err != nil {
				t.Fatal(err)
			}
			if n := len(e.sender.take()); n != 0 {
				t.Fatalf("sent %d", n)
			}
			if e.lastResult() != "message/"+c.result {
				t.Fatalf("results %v", e.results)
			}
		})
	}
}

func TestPushSend_PresenceErrorStillSends(t *testing.T) {
	e := newPushEnv(t)
	u := e.user(t, "p-pres@local", "18_plus")
	e.device(t, u, "i1", "tok", nil, false)
	e.pres.err = errors.New("redis down")
	if err := e.svc.Send(bg, job(PushMessage, u, "r1"), ""); err != nil || len(e.sender.take()) != 1 {
		t.Fatalf("err %v results %v", err, e.results)
	}
}

func TestPushSend_NoTZ(t *testing.T) {
	e := newPushEnv(t)
	u := e.user(t, "p-notz@local", "18_plus")
	e.exec(t, `update users set tz=null where id=$1`, u)
	e.device(t, u, "i1", "tok", nil, false)
	e.clock = time.Date(2026, 11, 29, 23, 30, 0, 0, time.UTC)
	_ = e.svc.Send(bg, job(PushKicked, u, "r1"), "")
	if e.lastResult() != "kicked/quiet" {
		t.Fatalf("23:30 UTC: %v", e.results)
	}
	e.clock = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	_ = e.svc.Send(bg, job(PushKicked, u, "r1"), "")
	if e.lastResult() != "kicked/sent" {
		t.Fatalf("12:00 UTC: %v", e.results)
	}
}

func TestPushSend_Merge(t *testing.T) {
	e := newPushEnv(t)
	u := e.user(t, "p-merge@local", "18_plus")
	e.device(t, u, "i1", "tok", nil, false)
	steps := []struct{ kind, room, want string }{
		{PushMessage, "r1", "message/sent"},
		{PushMessage, "r1", "message/merged"},
		{PushMemberJoined, "r1", "member_joined/merged"},
		{PushMessage, "r2", "message/sent"},
		{PushKicked, "r1", "kicked/sent"},
		{PushCodeVoid, "r1", "code_void/sent"},
	}
	for i, s := range steps {
		_ = e.svc.Send(bg, job(s.kind, u, s.room), "")
		if e.lastResult() != s.want {
			t.Fatalf("step %d: %v", i, e.results)
		}
	}
	for _, m := range e.sender.take() {
		if (m.Data["type"] == PushKicked || m.Data["type"] == PushCodeVoid) && m.Tag != "" {
			t.Fatalf("%s must not carry a tag", m.Data["type"])
		}
	}
}

func TestPushSend_DailyCap(t *testing.T) {
	e := newPushEnv(t)
	u := e.user(t, "p-cap@local", "18_plus")
	e.device(t, u, "i1", "tok", nil, false)
	for i := 1; i <= 11; i++ {
		_ = e.svc.Send(bg, job(PushKicked, u, fmt.Sprintf("r%d", i)), "")
		want := "kicked/sent"
		if i == 11 {
			want = "kicked/daily_cap"
		}
		if e.lastResult() != want {
			t.Fatalf("push %d: %v", i, e.lastResult())
		}
	}
}

// nudgeRoom seats b in a's room and returns the room id.
func (e *pushEnv) nudgeRoom(t *testing.T, a, b string) string {
	t.Helper()
	e.mustJoin(t, b, e.signupCode(t, a))
	return e.roomOf(t, a)
}

func TestPushSend_Nudge(t *testing.T) {
	e := newPushEnv(t)
	a, b := e.user(t, "n-a@local", "18_plus"), e.user(t, "n-b@local", "18_plus")
	room := e.nudgeRoom(t, a, b)
	e.device(t, b, "i1", "tok", nil, false)
	_ = e.svc.Send(bg, job(PushCheckinNudge, b, room), "")
	msgs := e.sender.take()
	if e.lastResult() != "checkin_nudge/sent" || len(msgs) != 1 || msgs[0].Tag != room ||
		msgs[0].Body != "Mikaさんがチェックインしたよ。一緒にしよう ✨" {
		t.Fatalf("first: %v %+v", e.results, msgs)
	}
	_ = e.svc.Send(bg, job(PushCheckinNudge, b, room), "")
	if e.lastResult() != "checkin_nudge/nudged" {
		t.Fatalf("second: %v", e.results)
	}

	// b checks in today (Tokyo date): the reminder is stale.
	e2 := newPushEnv(t)
	a2, b2 := e2.user(t, "n-a2@local", "18_plus"), e2.user(t, "n-b2@local", "18_plus")
	room2 := e2.nudgeRoom(t, a2, b2)
	e2.device(t, b2, "i1", "tok", nil, false)
	if _, err := repository.NewCheckinRepo(e2.pool).InsertCheckin(bg, room2, b2, "2026-11-29", 10, tokyoNoon); err != nil {
		t.Fatal(err)
	}
	_ = e2.svc.Send(bg, job(PushCheckinNudge, b2, room2), "")
	if e2.lastResult() != "checkin_nudge/stale" {
		t.Fatalf("checked in: %v", e2.results)
	}

	// b left the room: stale.
	e3 := newPushEnv(t)
	a3, b3 := e3.user(t, "n-a3@local", "18_plus"), e3.user(t, "n-b3@local", "18_plus")
	room3 := e3.nudgeRoom(t, a3, b3)
	e3.device(t, b3, "i1", "tok", nil, false)
	if err := e3.mgr.Leave(bg, b3, room3); err != nil {
		t.Fatal(err)
	}
	_ = e3.svc.Send(bg, job(PushCheckinNudge, b3, room3), "")
	if e3.lastResult() != "checkin_nudge/stale" {
		t.Fatalf("left: %v", e3.results)
	}
}

func TestPushSend_NudgeOnlineDoesNotConsume(t *testing.T) {
	e := newPushEnv(t)
	a, b := e.user(t, "no-a@local", "18_plus"), e.user(t, "no-b@local", "18_plus")
	room := e.nudgeRoom(t, a, b)
	e.device(t, b, "i1", "tok", nil, false)
	e.pres.n[b] = 1
	_ = e.svc.Send(bg, job(PushCheckinNudge, b, room), "")
	if e.lastResult() != "checkin_nudge/online" {
		t.Fatalf("online: %v", e.results)
	}
	e.pres.n[b] = 0
	_ = e.svc.Send(bg, job(PushCheckinNudge, b, room), "")
	if e.lastResult() != "checkin_nudge/sent" {
		t.Fatalf("offline later: %v", e.results)
	}
}

func TestPushSend_BadToken(t *testing.T) {
	e := newPushEnv(t)
	u := e.user(t, "p-bad@local", "18_plus")
	e.device(t, u, "i1", "tok-bad", nil, false)
	e.device(t, u, "i2", "tok-good", nil, false)
	e.sender.outcome["tok-bad"] = fcm.BadToken
	if err := e.svc.Send(bg, job(PushKicked, u, "r1"), ""); err != nil {
		t.Fatal(err)
	}
	ds, _ := e.devices.ForPush(bg, u)
	if len(ds) != 1 || ds[0].PushToken != "tok-good" {
		t.Fatalf("devices %v", ds)
	}
	if e.lastResult() != "kicked/sent" {
		t.Fatalf("results %v", e.results)
	}
}

func TestPushSend_AllRetryable(t *testing.T) {
	e := newPushEnv(t)
	u := e.user(t, "p-retry@local", "18_plus")
	e.device(t, u, "i1", "tok", nil, false)
	e.sender.outcome["tok"] = fcm.Retryable
	if err := e.svc.Send(bg, job(PushMessage, u, "r1"), "task-1"); err == nil {
		t.Fatal("want an error so asynq retries")
	}
	e.sender.outcome["tok"] = fcm.Sent
	e.sender.take()
	// The retry of the same task already passed the gates: it is not merged with itself.
	if err := e.svc.Send(bg, job(PushMessage, u, "r1"), "task-1"); err != nil {
		t.Fatal(err)
	}
	if n := len(e.sender.take()); n != 1 || e.lastResult() != "message/sent" {
		t.Fatalf("retry: sent %d, %v", n, e.results)
	}
	// Another task in the window still is.
	_ = e.svc.Send(bg, job(PushMessage, u, "r1"), "task-2")
	if e.lastResult() != "message/merged" {
		t.Fatalf("other task: %v", e.results)
	}
}

// flakyUsers fails LoadProfile the first n times.
type flakyUsers struct {
	UserStore
	n int
}

func (f *flakyUsers) LoadProfile(ctx context.Context, id string, lock bool) (model.Profile, string, error) {
	if f.n > 0 {
		f.n--
		return model.Profile{}, "", errors.New("db blip")
	}
	return f.UserStore.LoadProfile(ctx, id, lock)
}

func TestPushSend_RetryBeforeGatesStillGated(t *testing.T) {
	e := newPushEnv(t)
	a, c := e.user(t, "rg-a@local", "18_plus"), e.user(t, "rg-c@local", "18_plus")
	room := e.nudgeRoom(t, a, c)
	e.device(t, c, "i1", "tok", nil, false)
	users := &flakyUsers{UserStore: repository.NewUserRepo(e.pool), n: 2}
	e.svc = NewPushService(users, repository.NewRoomMemberRepo(e.pool), repository.NewCheckinRepo(e.pool),
		e.pres, e.gate, e.devices, e.sender, func(kind, result string) { e.results = append(e.results, kind+"/"+result) },
		func() time.Time { return e.clock }, discardLog())
	// Two reminders for c, both failing before the gates.
	for _, id := range []string{"n-1", "n-2"} {
		if err := e.svc.Send(bg, job(PushCheckinNudge, c, room), id); err == nil {
			t.Fatalf("%s: want the db error", id)
		}
	}
	// Their retries: only one reminder goes out.
	_ = e.svc.Send(bg, job(PushCheckinNudge, c, room), "n-1")
	_ = e.svc.Send(bg, job(PushCheckinNudge, c, room), "n-2")
	if n := len(e.sender.take()); n != 1 || e.lastResult() != "checkin_nudge/nudged" {
		t.Fatalf("sent %d, results %v", n, e.results)
	}
}

func TestPushSend_AuthFailed(t *testing.T) {
	e := newPushEnv(t)
	u := e.user(t, "p-auth@local", "18_plus")
	e.device(t, u, "i1", "tok", nil, false)
	e.sender.outcome["tok"] = fcm.AuthFailed
	if err := e.svc.Send(bg, job(PushKicked, u, "r1"), ""); !errors.Is(err, ErrPushAuth) {
		t.Fatalf("err %v", err)
	}
	if ds, _ := e.devices.ForPush(bg, u); len(ds) != 1 {
		t.Fatalf("token must stay: %v", ds)
	}
}

func TestPushSend_GateErrorsLetThrough(t *testing.T) {
	e := newPushEnv(t)
	e.gate = failingGate{}
	e.build()
	u := e.user(t, "p-gate@local", "18_plus")
	e.device(t, u, "i1", "tok", nil, false)
	for i := 0; i < 2; i++ {
		if err := e.svc.Send(bg, job(PushMessage, u, "r1"), ""); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(e.sender.take()); n != 2 {
		t.Fatalf("sent %d, want 2 (no merging while Redis is down)", n)
	}
}

func TestPushSend_NoLeaks(t *testing.T) {
	e := newPushEnv(t)
	u := e.user(t, "p-leak@local", "18_plus")
	e.device(t, u, "i1", "secret-token-1", nil, false)
	e.device(t, u, "i2", "secret-token-2", nil, false)
	e.sender.outcome["secret-token-2"] = fcm.BadToken
	j := job(PushMessage, u, "r1")
	j.ActorNickname = "SecretNick"
	_ = e.svc.Send(bg, j, "")
	e.sender.outcome["secret-token-1"] = fcm.Rejected
	_ = e.svc.Send(bg, job(PushKicked, u, "r2"), "")
	logs := e.logs.String()
	for _, s := range []string{"secret-token", "SecretNick"} {
		if strings.Contains(logs, s) {
			t.Fatalf("logs leak %q: %s", s, logs)
		}
	}
}

func TestPushWidget(t *testing.T) {
	e := newPushEnv(t)
	u := e.user(t, "w-1@local", "18_plus")
	e.device(t, u, "i1", "tok-w", nil, true)
	e.device(t, u, "i2", "tok-plain", nil, false)
	e.clock = time.Date(2026, 11, 29, 14, 30, 0, 0, time.UTC) // 23:30 in Tokyo: refreshes still go
	if err := e.svc.Widget(bg, model.WidgetJob{UserID: u, RoomID: "r1"}); err != nil {
		t.Fatal(err)
	}
	msgs := e.sender.take()
	if len(msgs) != 1 || msgs[0].Token != "tok-w" || msgs[0].Body != "" || msgs[0].HighPriority ||
		msgs[0].Data["type"] != "widget.refresh" || len(msgs[0].Data) != 1 {
		t.Fatalf("widget %+v", msgs)
	}
	e.pres.n[u] = 1
	_ = e.svc.Widget(bg, model.WidgetJob{UserID: u, RoomID: "r1"})
	if n := len(e.sender.take()); n != 0 {
		t.Fatalf("online: sent %d", n)
	}
	// Refreshes do not count toward the daily limit.
	e.pres.n[u] = 0
	e.clock = tokyoNoon
	for i := 0; i < 5; i++ {
		_ = e.svc.Widget(bg, model.WidgetJob{UserID: u, RoomID: "r1"})
	}
	for i := 1; i <= 10; i++ {
		_ = e.svc.Send(bg, job(PushKicked, u, fmt.Sprintf("r%d", i)), "")
		if e.lastResult() != "kicked/sent" {
			t.Fatalf("kick %d after refreshes: %v", i, e.lastResult())
		}
	}
}

func TestPushSend_LeavingSkipsMergeAndCap(t *testing.T) {
	e := newPushEnv(t)
	u := e.user(t, "p-leave@local", "18_plus")
	e.device(t, u, "i1", "tok", nil, false)
	_ = e.svc.Send(bg, job(PushMessage, u, "r1"), "") // opens r1's merge window
	for i := 2; i <= 10; i++ {
		_ = e.svc.Send(bg, job(PushKicked, u, fmt.Sprintf("r%d", i)), "")
	}
	for _, kind := range []string{PushMemberLeaving, PushMemberReturned} {
		_ = e.svc.Send(bg, job(kind, u, "r1"), "")
		if e.lastResult() != kind+"/sent" {
			t.Fatalf("%s: %v", kind, e.results)
		}
	}
	// They did not count: the 11th ordinary notification is the one capped.
	_ = e.svc.Send(bg, job(PushKicked, u, "r11"), "")
	if e.lastResult() != "kicked/daily_cap" {
		t.Fatalf("results %v", e.results)
	}
	e.sender.take()
	e.clock = time.Date(2026, 11, 29, 14, 30, 0, 0, time.UTC) // 23:30 in Tokyo
	_ = e.svc.Send(bg, job(PushMemberLeaving, u, "r1"), "")
	if e.lastResult() != "member_leaving/quiet" {
		t.Fatalf("night: %v", e.results)
	}
}
