package service

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/repository"
)

func (e *replyEnv) reactions() *ReactionService {
	return NewReactionService(repository.NewRoomMemberRepo(e.pool), e.repo, repository.NewReactionRepo(e.pool),
		repository.NewBlockRepo(e.pool), e.pub, discardLog()).WithNotifier(e.n)
}

func TestReact_UnknownEmoji(t *testing.T) {
	e := newReplyEnv(t)
	wantFields(t, e.reactions().React(bg, e.k, e.room, e.notice, "fire", true), "emoji")
}

func TestReact_ReplyOrDMIsValidation(t *testing.T) {
	e := newReplyEnv(t)
	r, err := e.svc.Send(bg, e.k, e.room, reply("r1", "yes", e.notice))
	if err != nil {
		t.Fatal(err)
	}
	wantFields(t, e.reactions().React(bg, e.owner, e.room, r.ID, "joy", true), "message_id")
	peer := e.seat(t, "dm@example.com", "ja", "18_plus", 3)
	dm, err := e.svc.Send(bg, e.owner, e.room, SendInput{ClientMsgID: "dm1", Kind: model.KindText, Text: "hi",
		Scope: model.ScopeDM, ToUserID: peer})
	if err != nil {
		t.Fatal(err)
	}
	wantFields(t, e.reactions().React(bg, peer, e.room, dm.ID, "joy", true), "message_id")
}

func TestReact_WithdrawnIsNotFound(t *testing.T) {
	e := newReplyEnv(t)
	e.exec(t, `update messages set mod_status='block' where id=$1`, e.notice)
	if err := e.reactions().React(bg, e.k, e.room, e.notice, "joy", true); !errors.Is(err, ErrMessageNotFound) {
		t.Fatalf("err = %v", err)
	}
	if n := count(t, e.pool, `select count(*) from notice_reactions`); n != 0 {
		t.Fatalf("stored %d", n)
	}
}

func TestReact_NonMemberRoomNotFound(t *testing.T) {
	e := newReplyEnv(t)
	out := e.langUser(t, "out@example.com", "ja", "18_plus")
	if err := e.reactions().React(bg, out, e.room, e.notice, "joy", true); !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("err = %v", err)
	}
	if _, err := e.reactions().Counts(bg, out, e.room, []string{e.notice}); !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("counts err = %v", err)
	}
}

func TestReact_PublishesToSeatedUnblocked(t *testing.T) {
	e := newReplyEnv(t)
	z := e.seat(t, "z@example.com", "ja", "18_plus", 3)
	e.exec(t, `insert into blocks(blocker_id, blocked_id) values($1,$2)`, z, e.k)
	if err := e.reactions().React(bg, e.k, e.room, e.notice, "joy", true); err != nil {
		t.Fatal(err)
	}
	to := map[string]bool{}
	for _, ev := range e.pub.ofType(EventNoticeReaction) {
		if ev.Kind != KindTransient || ev.Data["message_id"] != e.notice || ev.Data["emoji"] != "joy" ||
			ev.Data["op"] != "add" || ev.Data["user_id"] != e.k {
			t.Fatalf("event %+v", ev)
		}
		for _, u := range ev.To {
			to[u] = true
		}
	}
	if !to[e.owner] || !to[e.k] || to[z] {
		t.Fatalf("to = %v", to)
	}
}

func TestReact_AddCallsReactedRemoveDoesNot(t *testing.T) {
	e := newReplyEnv(t)
	svc := e.reactions()
	for i := 0; i < 2; i++ {
		if err := svc.React(bg, e.k, e.room, e.notice, "joy", true); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.React(bg, e.k, e.room, e.notice, "joy", false); err != nil {
		t.Fatal(err)
	}
	rs := e.n.of("reacted")
	if len(rs) != 1 || rs[0].actor != e.k || rs[0].subject != e.notice || rs[0].others[0] != e.owner {
		t.Fatalf("reacted %+v", rs)
	}
	// The owner's own reaction tells nobody.
	if err := svc.React(bg, e.owner, e.room, e.notice, "heart", true); err != nil {
		t.Fatal(err)
	}
	if len(e.n.of("reacted")) != 1 {
		t.Fatal("own reaction notified")
	}
}

func TestReact_PosterWhoLeftIsNotTold(t *testing.T) {
	e := newReplyEnv(t)
	v, err := e.svc.Send(bg, e.k, e.room, text("kn", "see you"))
	if err != nil {
		t.Fatal(err)
	}
	e.exec(t, `update room_members set left_at=now(), left_reason='left' where room_id=$1 and user_id=$2`, e.room, e.k)
	if err := e.reactions().React(bg, e.owner, e.room, v.ID, "joy", true); err != nil {
		t.Fatal(err)
	}
	if rs := e.n.of("reacted"); len(rs) != 0 {
		t.Fatalf("reacted %+v", rs)
	}
}

func TestCounts_MoreThan100IDs(t *testing.T) {
	e := newReplyEnv(t)
	ids := make([]string, 101)
	for i := range ids {
		ids[i] = fmt.Sprintf("00000000-0000-0000-0000-%012d", i)
	}
	_, err := e.reactions().Counts(bg, e.k, e.room, ids)
	wantFields(t, err, "ids")
	got, err := e.reactions().Counts(bg, e.k, e.room, []string{e.notice})
	if err != nil || len(got) != 0 {
		t.Fatalf("empty counts %+v err=%v", got, err)
	}
}
