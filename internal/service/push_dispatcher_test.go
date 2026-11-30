package service

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/pushstore"
	pbredis "github.com/jinheng0301/petbridge/internal/platform/redis"
	"github.com/jinheng0301/petbridge/internal/repository"
)

type queued struct {
	typ    string // "push" or "widget"
	push   model.PushJob
	widget model.WidgetJob
	id     string
	at     time.Time
}

// recordingPushQueue records jobs; block makes every enqueue wait for ctx to end.
type recordingPushQueue struct {
	mu    sync.Mutex
	jobs  []queued
	tries int
	block bool
}

func (q *recordingPushQueue) wait(ctx context.Context) error {
	q.mu.Lock()
	q.tries++
	q.mu.Unlock()
	if q.block {
		<-ctx.Done()
		return ctx.Err()
	}
	return nil
}

func (q *recordingPushQueue) EnqueuePush(ctx context.Context, j model.PushJob, id string) error {
	if err := q.wait(ctx); err != nil {
		return err
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.jobs = append(q.jobs, queued{typ: "push", push: j, id: id})
	return nil
}

func (q *recordingPushQueue) EnqueueWidget(ctx context.Context, j model.WidgetJob, id string, at time.Time) error {
	if err := q.wait(ctx); err != nil {
		return err
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.jobs = append(q.jobs, queued{typ: "widget", widget: j, id: id, at: at})
	return nil
}

// forUser lists the jobs for uid as "push:<kind>" or "widget".
func (q *recordingPushQueue) forUser(uid string) []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	var out []string
	for _, j := range q.jobs {
		switch {
		case j.typ == "push" && j.push.UserID == uid:
			out = append(out, "push:"+j.push.Kind)
		case j.typ == "widget" && j.widget.UserID == uid:
			out = append(out, "widget")
		}
	}
	slices.Sort(out)
	return out
}

func (q *recordingPushQueue) push(uid, kind string) *queued {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := range q.jobs {
		if q.jobs[i].typ == "push" && q.jobs[i].push.UserID == uid && q.jobs[i].push.Kind == kind {
			return &q.jobs[i]
		}
	}
	return nil
}

type dispEnv struct {
	*joinEnv
	q      *recordingPushQueue
	d      *PushDispatcher
	blocks *repository.BlockRepo
	gate   PushGate
	now    time.Time
}

func newDispEnv(t *testing.T) *dispEnv {
	t.Helper()
	rdb, err := pbredis.Open(bg, "redis://127.0.0.1:6379/0")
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
	e := &dispEnv{joinEnv: newJoinEnv(t), q: &recordingPushQueue{}, now: tokyoNoon}
	e.blocks = repository.NewBlockRepo(e.pool)
	e.gate = pushstore.New(rdb, prefix)
	e.build()
	return e
}

func (e *dispEnv) build() {
	e.d = NewPushDispatcher(repository.NewUserRepo(e.pool), e.blocks, e.q, e.gate,
		func() time.Time { return e.now }, discardLog())
}

func TestDispatcher_Letter(t *testing.T) {
	e := newDispEnv(t)
	a, b := e.user(t, "d-a@local", "18_plus"), e.user(t, "d-b@local", "18_plus")
	e.d.Letter(bg, "room-1", "msg-1", a, []string{b}, true)
	if got := e.q.forUser(b); !slices.Equal(got, []string{"push:message", "widget"}) {
		t.Fatalf("jobs %v", got)
	}
	j := e.q.push(b, PushMessage)
	if j.id != "push:message:msg-1:"+b || j.push.PeerID == nil || *j.push.PeerID != a ||
		j.push.ActorNickname != "Mimi" || j.push.ActorID != a || j.push.RoomID != "room-1" {
		t.Fatalf("job %+v id %s", j.push, j.id)
	}
	if len(e.q.forUser(a)) != 0 {
		t.Fatal("sender gets nothing")
	}
	e2 := newDispEnv(t)
	a2, b2 := e2.user(t, "d-a2@local", "18_plus"), e2.user(t, "d-b2@local", "18_plus")
	e2.d.Letter(bg, "room-1", "msg-2", a2, []string{b2}, false)
	if j := e2.q.push(b2, PushMessage); j == nil || j.push.PeerID != nil {
		t.Fatalf("notice job %+v", j)
	}
}

func TestDispatcher_Joined(t *testing.T) {
	e := newDispEnv(t)
	owner, m, joiner, holder := e.user(t, "j-o@local", "18_plus"), e.user(t, "j-m@local", "18_plus"),
		e.user(t, "j-j@local", "18_plus"), e.user(t, "j-h@local", "18_plus")
	e.d.Joined(bg, "room-1", owner, joiner, []string{owner, m}, []string{holder, joiner}, e.now)
	for _, u := range []string{owner, m} {
		if got := e.q.forUser(u); !slices.Equal(got, []string{"push:member_joined", "widget"}) {
			t.Fatalf("%s: %v", u, got)
		}
	}
	if got := e.q.forUser(holder); !slices.Equal(got, []string{"push:code_void"}) {
		t.Fatalf("holder: %v", got)
	}
	if j := e.q.push(holder, PushCodeVoid); j.push.RoomID != "room-1" {
		t.Fatalf("code_void room %q", j.push.RoomID)
	}
	if got := e.q.forUser(joiner); len(got) != 0 {
		t.Fatalf("joiner: %v", got)
	}
	if j := e.q.push(m, PushMemberJoined); j.push.ActorID != joiner || j.push.ActorNickname != "Mimi" {
		t.Fatalf("actor %+v", j.push)
	}
}

func TestDispatcher_KickedDissolvedLeft(t *testing.T) {
	e := newDispEnv(t)
	owner, x, y := e.user(t, "k-o@local", "18_plus"), e.user(t, "k-x@local", "18_plus"), e.user(t, "k-y@local", "18_plus")
	e.d.Kicked(bg, "r1", owner, x, []string{owner, y}, e.now)
	if got := e.q.forUser(x); !slices.Equal(got, []string{"push:kicked", "widget"}) {
		t.Fatalf("kicked: %v", got)
	}
	for _, u := range []string{owner, y} {
		if got := e.q.forUser(u); !slices.Equal(got, []string{"widget"}) {
			t.Fatalf("remaining %s: %v", u, got)
		}
	}
	e2 := newDispEnv(t)
	o2, x2, y2 := e2.user(t, "k-o2@local", "18_plus"), e2.user(t, "k-x2@local", "18_plus"), e2.user(t, "k-y2@local", "18_plus")
	e2.d.Dissolved(bg, "r2", o2, []string{x2, y2}, e2.now)
	for _, u := range []string{x2, y2} {
		if got := e2.q.forUser(u); !slices.Equal(got, []string{"push:dissolved", "widget"}) {
			t.Fatalf("dissolved %s: %v", u, got)
		}
	}
	e3 := newDispEnv(t)
	o3, l3 := e3.user(t, "k-o3@local", "18_plus"), e3.user(t, "k-l3@local", "18_plus")
	e3.d.Left(bg, "r3", l3, []string{o3}, e3.now)
	if got := e3.q.forUser(o3); !slices.Equal(got, []string{"widget"}) {
		t.Fatalf("left: %v", got)
	}
	if got := e3.q.forUser(l3); len(got) != 0 {
		t.Fatalf("leaver: %v", got)
	}
}

func TestDispatcher_CheckedIn(t *testing.T) {
	e := newDispEnv(t)
	a, b := e.user(t, "c-a@local", "18_plus"), e.user(t, "c-b@local", "18_plus")
	e.d.CheckedIn(bg, "r1", a, "2026-11-29", []string{b})
	if got := e.q.forUser(b); !slices.Equal(got, []string{"push:checkin_nudge"}) {
		t.Fatalf("jobs %v", got)
	}
	if j := e.q.push(b, PushCheckinNudge); j.id != "push:checkin_nudge:r1:"+a+":2026-11-29:"+b {
		t.Fatalf("id %s", j.id)
	}
}

func TestDispatcher_Blocks(t *testing.T) {
	for _, dir := range []string{"receiver blocks actor", "actor blocks receiver"} {
		t.Run(dir, func(t *testing.T) {
			e := newDispEnv(t)
			actor, r, ok := e.user(t, "b-a@local", "18_plus"), e.user(t, "b-r@local", "18_plus"), e.user(t, "b-ok@local", "18_plus")
			if dir == "receiver blocks actor" {
				_ = e.blocks.Block(bg, r, actor)
			} else {
				_ = e.blocks.Block(bg, actor, r)
			}
			e.d.Letter(bg, "r1", "m1", actor, []string{r, ok}, false)
			e.d.Joined(bg, "r1", actor, actor, []string{r, ok}, []string{r, ok}, e.now) // actor both joins and owns: both filters apply
			e.d.Kicked(bg, "r1", actor, r, []string{ok}, e.now)
			e.d.CheckedIn(bg, "r1", actor, "2026-11-29", []string{r, ok})
			if got := e.q.forUser(r); len(got) != 0 {
				t.Fatalf("blocked receiver got %v", got)
			}
			if len(e.q.forUser(ok)) == 0 {
				t.Fatal("unblocked receiver got nothing")
			}
		})
	}
}

func TestDispatcher_WidgetTrailing(t *testing.T) {
	e := newDispEnv(t)
	a, b := e.user(t, "w-a@local", "18_plus"), e.user(t, "w-b@local", "18_plus")
	for i := 0; i < 3; i++ {
		e.d.Letter(bg, "r1", fmt.Sprintf("m%d", i), a, []string{b}, true)
	}
	var widgets []queued
	for _, j := range e.q.jobs {
		if j.typ == "widget" {
			widgets = append(widgets, j)
		}
	}
	if len(widgets) != 3 || !widgets[0].at.IsZero() || widgets[1].at.IsZero() || widgets[1].id != widgets[2].id {
		t.Fatalf("widgets %+v", widgets)
	}
	if want := fmt.Sprintf("push:widget:trail:%s:r1:", b); len(widgets[1].id) <= len(want) || widgets[1].id[:len(want)] != want {
		t.Fatalf("trail id %s", widgets[1].id)
	}
	if d := widgets[1].at.Sub(e.now.Add(300 * time.Second)); d < -5*time.Second || d > 5*time.Second {
		t.Fatalf("trail at off by %v", d)
	}

	e2 := newDispEnv(t)
	e2.gate = failingGate{}
	e2.build()
	a2, b2 := e2.user(t, "w-a2@local", "18_plus"), e2.user(t, "w-b2@local", "18_plus")
	e2.d.Letter(bg, "r1", "m1", a2, []string{b2}, true)
	for _, j := range e2.q.jobs {
		if j.typ == "widget" && !j.at.IsZero() {
			t.Fatal("gate down: widget must go out now")
		}
	}
}

func TestDispatcher_QueueDownBounded(t *testing.T) {
	e := newDispEnv(t)
	e.q.block = true
	a := e.user(t, "q-a@local", "18_plus")
	var rs []string
	for i := 0; i < 5; i++ {
		rs = append(rs, e.user(t, fmt.Sprintf("q-r%d@local", i), "18_plus"))
	}
	start := time.Now()
	e.d.Letter(bg, "r1", "m1", a, rs, false)
	if d := time.Since(start); d > 1200*time.Millisecond {
		t.Fatalf("took %v", d)
	}
	if e.q.tries != 1 {
		t.Fatalf("tried %d enqueues after the first failed", e.q.tries)
	}
}

func TestDispatcher_DetachedContext(t *testing.T) {
	e := newDispEnv(t)
	a, b := e.user(t, "x-a@local", "18_plus"), e.user(t, "x-b@local", "18_plus")
	ctx, cancel := context.WithCancel(bg)
	cancel()
	e.d.Letter(ctx, "r1", "m1", a, []string{b}, true)
	if len(e.q.forUser(b)) != 2 {
		t.Fatalf("jobs %v", e.q.forUser(b))
	}
}



func TestDispatcher_LeavingSkipsBlocked(t *testing.T) {
	e := newDispEnv(t)
	actor, r, ok := e.user(t, "l-a@local", "18_plus"), e.user(t, "l-r@local", "18_plus"), e.user(t, "l-ok@local", "18_plus")
	_ = e.blocks.Block(bg, r, actor)
	e.d.Leaving(bg, "r1", actor, []string{actor, r, ok}, e.now)
	e.d.Returned(bg, "r1", actor, []string{r, ok}, e.now.Add(time.Hour))
	if got := e.q.forUser(r); len(got) != 0 {
		t.Fatalf("blocked receiver got %v", got)
	}
	if len(e.q.forUser(actor)) != 0 {
		t.Fatal("the actor gets nothing")
	}
	if got := e.q.forUser(ok); !slices.Equal(got, []string{"push:member_leaving", "push:member_returned"}) {
		t.Fatalf("jobs %v", got)
	}
	if j := e.q.push(ok, PushMemberLeaving); j.push.ActorNickname != "Mimi" || j.push.RoomID != "r1" {
		t.Fatalf("job %+v", j.push)
	}
}
