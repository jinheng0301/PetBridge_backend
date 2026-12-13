package repository_test

import (
	"testing"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/repository"
	"github.com/jinheng0301/petbridge/internal/service"
)

var _ service.ReactionStore = (*repository.ReactionRepo)(nil)

func TestReactionRepo_AddRemoveIdempotent(t *testing.T) {
	f := newReplyFixture(t)
	r := repository.NewReactionRepo(f.p)
	if ok, err := r.Add(bg, f.notice, f.b, "thumbs_up"); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if ok, err := r.Add(bg, f.notice, f.b, "thumbs_up"); err != nil || ok {
		t.Fatalf("second add ok=%v err=%v", ok, err)
	}
	if ok, err := r.Remove(bg, f.notice, f.b, "thumbs_up"); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if ok, err := r.Remove(bg, f.notice, f.b, "thumbs_up"); err != nil || ok {
		t.Fatalf("second remove ok=%v err=%v", ok, err)
	}
}

func TestReactionRepo_CountsHideBlocked(t *testing.T) {
	f := newReplyFixture(t)
	r := repository.NewReactionRepo(f.p)
	other := f.send(t, f.b, "n2", nil)
	for _, x := range []struct{ msg, user, emoji string }{
		{f.notice, f.b, "joy"}, {f.notice, f.c, "joy"}, {f.notice, f.b, "thumbs_up"}, {f.notice, f.a, "joy"}, {other, f.c, "heart"},
	} {
		if _, err := r.Add(bg, x.msg, x.user, x.emoji); err != nil {
			t.Fatal(err)
		}
	}
	got, err := r.Counts(bg, f.room, f.a, []string{f.notice, other})
	if err != nil {
		t.Fatal(err)
	}
	// Fixed order: thumbs_up, heart, joy, wow, sad, pray.
	want := []model.ReactionCount{{Emoji: "thumbs_up", Count: 1}, {Emoji: "joy", Count: 3, Mine: true}}
	if len(got[f.notice]) != 2 || got[f.notice][0] != want[0] || got[f.notice][1] != want[1] {
		t.Fatalf("notice counts %+v", got[f.notice])
	}
	if len(got[other]) != 1 || got[other][0] != (model.ReactionCount{Emoji: "heart", Count: 1}) {
		t.Fatalf("other counts %+v", got[other])
	}
	f.p.Exec(bg, `insert into blocks(blocker_id, blocked_id) values($1,$2)`, f.c, f.a)
	got, _ = r.Counts(bg, f.room, f.a, []string{f.notice, other})
	if got[f.notice][1].Count != 2 || len(got[other]) != 0 {
		t.Fatalf("after block %+v", got)
	}
}

// Counts answers only for live top-level notices of the room asked about: a
// member of one room must not read another room's reactions by message id.
func TestReactionRepo_CountsOnlyThisRoomsNotices(t *testing.T) {
	f := newReplyFixture(t)
	r := repository.NewReactionRepo(f.p)
	elsewhere := mkRoom(t, f.p, f.b)
	foreign := textMsg(t, f.p, elsewhere, f.b, "x0")
	if ok, err := f.repo.InsertMessage(bg, foreign); err != nil || !ok {
		t.Fatal(ok, err)
	}
	withdrawn := f.send(t, f.b, "w0", nil)
	reply := f.send(t, f.b, "r0", &f.notice)
	for _, id := range []string{f.notice, foreign.ID, withdrawn, reply} {
		if _, err := f.p.Exec(bg, `insert into notice_reactions(message_id, user_id, emoji) values($1,$2,'joy')`, id, f.c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.p.Exec(bg, `update messages set mod_status='block' where id=$1`, withdrawn); err != nil {
		t.Fatal(err)
	}
	got, err := r.Counts(bg, f.room, f.a, []string{f.notice, foreign.ID, withdrawn, reply})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got[f.notice]) != 1 {
		t.Fatalf("want only the room's live notice, got %+v", got)
	}
	if got, _ := r.Counts(bg, elsewhere, f.a, []string{foreign.ID}); len(got) != 1 {
		t.Fatalf("foreign notice in its own room: %+v", got)
	}
}

func TestReactionRepo_DistinctReactors(t *testing.T) {
	f := newReplyFixture(t)
	r := repository.NewReactionRepo(f.p)
	r.Add(bg, f.notice, f.b, "joy")
	r.Add(bg, f.notice, f.b, "heart")
	r.Add(bg, f.notice, f.c, "joy")
	r.Add(bg, f.notice, f.a, "joy") // the owner's own does not count
	if n, err := r.DistinctReactors(bg, f.notice, f.a); err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	f.p.Exec(bg, `insert into blocks(blocker_id, blocked_id) values($1,$2)`, f.a, f.c)
	if n, _ := r.DistinctReactors(bg, f.notice, f.a); n != 1 {
		t.Fatalf("after block n=%d", n)
	}
}
