package repository_test

import (
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/db/dbtest"
	"github.com/jinheng0301/petbridge/internal/repository"
)

func TestLatestLetter(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewMessageRepo(p)
	me, other := mkUser(t, p), mkUser(t, p)
	room := mkRoom(t, p, other)
	seat(t, p, room, me, 2)
	if _, err := p.Exec(bg, `update users set nickname='Mika' where id=$1`, other); err != nil {
		t.Fatal(err)
	}
	if l, err := r.LatestLetter(bg, room, me); err != nil || l != nil {
		t.Fatalf("empty room: %v %v", l, err)
	}
	send := func(sender, cmid, scope string, to []string) model.NewMessage {
		t.Helper()
		m := textMsg(t, p, room, sender, cmid)
		m.Scope = scope
		if scope == model.ScopeDM {
			m.ToUserID = &to[0]
		}
		if _, err := r.InsertMessage(bg, m); err != nil {
			t.Fatal(err)
		}
		var ds []model.NewDelivery
		for _, u := range to {
			ds = append(ds, model.NewDelivery{ReceiverID: u, TargetLang: "ja", TranslationStatus: "done", PolishStatus: "none"})
		}
		if err := r.InsertDeliveries(bg, m.ID, ds); err != nil {
			t.Fatal(err)
		}
		return m
	}
	send(other, "n1", model.ScopeRoom, []string{me})
	dm := send(other, "d1", model.ScopeDM, []string{me})
	l, err := r.LatestLetter(bg, room, me)
	if err != nil || l == nil || l.Scope != model.ScopeDM || l.FromNickname == nil || *l.FromNickname != "Mika" || l.SentAt.IsZero() {
		t.Fatalf("latest %+v %v", l, err)
	}
	send(me, "mine", model.ScopeRoom, []string{other}) // my own letter does not count
	if l, _ := r.LatestLetter(bg, room, me); l.Scope != model.ScopeDM {
		t.Fatalf("own letter counted: %+v", l)
	}
	// A hidden translation and a withdrawn message are skipped.
	if _, err := p.Exec(bg, `update deliveries set mod_status='block' where message_id=$1`, dm.ID); err != nil {
		t.Fatal(err)
	}
	if l, _ := r.LatestLetter(bg, room, me); l == nil || l.Scope != model.ScopeRoom {
		t.Fatalf("blocked delivery shown: %+v", l)
	}
	withdrawn := send(other, "w1", model.ScopeRoom, []string{me})
	if _, err := r.WithdrawMessage(bg, withdrawn.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if l, _ := r.LatestLetter(bg, room, me); l == nil || l.Scope != model.ScopeRoom {
		t.Fatalf("withdrawn shown: %+v", l)
	}
	if l, _ := r.LatestLetter(bg, "not-a-uuid", me); l != nil {
		t.Fatal("bad room id")
	}
}

func TestLatestLetter_HidesBlockedSender(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewMessageRepo(p)
	me, other := mkUser(t, p), mkUser(t, p)
	room := mkRoom(t, p, other)
	seat(t, p, room, me, 2)
	m := textMsg(t, p, room, other, "b1")
	if _, err := r.InsertMessage(bg, m); err != nil {
		t.Fatal(err)
	}
	if err := r.InsertDeliveries(bg, m.ID, []model.NewDelivery{{ReceiverID: me, TargetLang: "ja", TranslationStatus: "done", PolishStatus: "none"}}); err != nil {
		t.Fatal(err)
	}
	blocks := repository.NewBlockRepo(p)
	for _, dir := range [][2]string{{me, other}, {other, me}} {
		if err := blocks.Block(bg, dir[0], dir[1]); err != nil {
			t.Fatal(err)
		}
		if l, err := r.LatestLetter(bg, room, me); err != nil || l != nil {
			t.Fatalf("block %v: letter still shown %+v %v", dir, l, err)
		}
		if err := blocks.Unblock(bg, dir[0], dir[1]); err != nil {
			t.Fatal(err)
		}
	}
	if l, _ := r.LatestLetter(bg, room, me); l == nil {
		t.Fatal("unblocked: letter should be back")
	}
}
