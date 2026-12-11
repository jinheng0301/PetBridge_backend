package service

import (
	"errors"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/repository"
)

func reply(cmid, s, parent string) SendInput {
	in := text(cmid, s)
	in.ParentID = parent
	return in
}

// replyEnv is the owner's room with k seated and one notice from the owner.
type replyEnv struct {
	*polishChatEnv
	k, notice string
	n         *recordingNotifier
}

func newReplyEnv(t *testing.T) *replyEnv {
	t.Helper()
	pe := newPolishChatEnv(t, 30, true)
	e := &replyEnv{polishChatEnv: pe, n: &recordingNotifier{}}
	e.svc.WithNotifier(e.n).WithBlocks(repository.NewBlockRepo(e.pool))
	e.k = e.seat(t, "k@example.com", "ko", "18_plus", 2)
	v, err := e.svc.Send(bg, e.owner, e.room, text("n1", "tomorrow badminton ok?"))
	if err != nil {
		t.Fatal(err)
	}
	e.notice = v.ID
	return e
}

func TestSend_ReplyValidation(t *testing.T) {
	e := newReplyEnv(t)
	adultPeer := e.seat(t, "dm@example.com", "ja", "18_plus", 3)
	dm, err := e.svc.Send(bg, e.owner, e.room, SendInput{ClientMsgID: "dm1", Kind: model.KindText, Text: "hi",
		Scope: model.ScopeDM, ToUserID: adultPeer})
	if err != nil {
		t.Fatal(err)
	}
	r1, err := e.svc.Send(bg, e.k, e.room, reply("r1", "yes", e.notice))
	if err != nil {
		t.Fatal(err)
	}
	other := e.otherRoomNotice(t)

	_, err = e.svc.Send(bg, e.k, e.room, reply("x1", "a", dm.ID))
	if !errors.Is(err, ErrMessageNotFound) { // k cannot see the owner's DM to someone else
		wantFields(t, err, "parent_id")
	}
	_, err = e.svc.Send(bg, adultPeer, e.room, reply("x2", "a", dm.ID))
	wantFields(t, err, "parent_id") // a DM, even one the replier can see
	_, err = e.svc.Send(bg, e.owner, e.room, reply("x3", "a", r1.ID))
	wantFields(t, err, "parent_id") // a reply
	_, err = e.svc.Send(bg, e.k, e.room, reply("x4", "a", other))
	wantFields(t, err, "parent_id") // another room
	in := reply("x5", "", e.notice)
	in.Kind, in.PhraseID = model.KindPhrase, "good_morning"
	_, err = e.svc.Send(bg, e.k, e.room, in)
	wantFields(t, err, "parent_id")
	in = reply("x6", "a", e.notice)
	in.Scope, in.ToUserID = model.ScopeDM, e.owner
	_, err = e.svc.Send(bg, e.k, e.room, in)
	wantFields(t, err, "parent_id")
	if n := count(t, e.pool, `select count(*) from messages where parent_id is not null`); n != 1 {
		t.Fatalf("replies stored = %d", n)
	}
}

// otherRoomNotice stores a notice in a second room and returns its id.
func (e *replyEnv) otherRoomNotice(t *testing.T) string {
	t.Helper()
	o := e.langUser(t, "o2@example.com", "ja", "18_plus")
	room := e.roomOf(t, o)
	var id string
	if err := e.pool.QueryRow(bg, `insert into messages(id, room_id, sender_id, scope, kind, src_lang, body, client_msg_id)
		values(gen_random_uuid(), $1, $2, 'room', 'text', 'ja', 'x', 'o2n') returning id::text`, room, o).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestSend_ReplyToWithdrawnIsNotFound(t *testing.T) {
	e := newReplyEnv(t)
	e.exec(t, `update messages set mod_status='block' where id=$1`, e.notice)
	_, err := e.svc.Send(bg, e.k, e.room, reply("r1", "yes", e.notice))
	if !errors.Is(err, ErrMessageNotFound) {
		t.Fatalf("err = %v", err)
	}
	_, err = e.svc.Send(bg, e.k, e.room, reply("r2", "yes", "00000000-0000-0000-0000-000000000000"))
	if !errors.Is(err, ErrMessageNotFound) {
		t.Fatalf("missing parent err = %v", err)
	}
}

func TestSend_ReplyDailyLimit(t *testing.T) {
	e := newReplyEnv(t)
	for i := 0; i < replyDailyLimit; i++ {
		e.exec(t, `insert into messages(id, room_id, sender_id, scope, kind, src_lang, body, client_msg_id, parent_id, created_at)
			values(gen_random_uuid(), $1, $2, 'room', 'text', 'ko', 'seed', gen_random_uuid()::text, $3, $4)`,
			e.room, e.k, e.notice, e.now.Add(-time.Minute))
	}
	_, err := e.svc.Send(bg, e.k, e.room, reply("r31", "yes", e.notice))
	var rl *RateLimitedError
	if !errors.As(err, &rl) || rl.Reason != ReasonReplyDaily {
		t.Fatalf("err = %v, want reply_daily", err)
	}
	// Replies do not use the notice allowance.
	if _, err := e.svc.Send(bg, e.k, e.room, text("n2", "a notice")); err != nil {
		t.Fatalf("notice after replies: %v", err)
	}
}

func TestSend_ReplyNeverPolished(t *testing.T) {
	e := newReplyEnv(t)
	in := reply("r1", "yes I can come tomorrow", e.notice)
	in.Polish = true
	v, err := e.svc.Send(bg, e.k, e.room, in)
	if err != nil {
		t.Fatal(err)
	}
	if v.PolishRequested || v.ParentID == nil || *v.ParentID != e.notice {
		t.Fatalf("view %+v", v)
	}
	if n := count(t, e.pool, `select count(*) from deliveries where message_id=$1 and polish_status <> 'none'`, v.ID); n != 0 {
		t.Fatalf("polish rows = %d", n)
	}
	if n := e.lim.n(e.k); n != 0 {
		t.Fatalf("polish charged %d", n)
	}
}

func TestSend_ReplyNotifiesOnlyParentSender(t *testing.T) {
	e := newReplyEnv(t)
	letters := len(e.n.of("letter"))
	v, err := e.svc.Send(bg, e.k, e.room, reply("r1", "yes", e.notice))
	if err != nil {
		t.Fatal(err)
	}
	rs := e.n.of("reply")
	if len(rs) != 1 || rs[0].actor != e.k || rs[0].subject != v.ID || len(rs[0].others) != 1 || rs[0].others[0] != e.owner {
		t.Fatalf("reply calls %+v", rs)
	}
	if len(e.n.of("letter")) != letters {
		t.Fatal("a reply sent a letter")
	}
	if _, err := e.svc.Send(bg, e.owner, e.room, reply("r2", "see you", e.notice)); err != nil {
		t.Fatal(err)
	}
	if len(e.n.of("reply")) != 1 {
		t.Fatal("own reply notified the poster")
	}
	// Every member still gets the reply as a message, with its parent.
	evs := e.newTo(e.owner)
	last := evs[len(evs)-1].Data["message"].(model.MessageView)
	if last.ParentID == nil || *last.ParentID != e.notice {
		t.Fatalf("event parent %+v", last.ParentID)
	}
}

func TestPolish_ReplyDeliveryRejected(t *testing.T) {
	e := newReplyEnv(t)
	v, err := e.svc.Send(bg, e.k, e.room, reply("r1", "yes I can come tomorrow", e.notice))
	if err != nil {
		t.Fatal(err)
	}
	var did string
	e.pool.QueryRow(bg, `select id::text from deliveries where message_id=$1 and receiver_id=$2`, v.ID, e.owner).Scan(&did)
	e.exec(t, `update deliveries set translation_status='done', base_text='好的' where id=$1`, did)
	_, err = e.svc.Polish(bg, e.owner, did)
	wantFields(t, err, "id")
}

func TestChat_Replies(t *testing.T) {
	e := newReplyEnv(t)
	for _, c := range []string{"r1", "r2", "r3"} {
		if _, err := e.svc.Send(bg, e.k, e.room, reply(c, "yes", e.notice)); err != nil {
			t.Fatal(err)
		}
	}
	pg, err := e.svc.Replies(bg, e.owner, e.room, e.notice, model.PageQuery{Limit: 2})
	if err != nil || len(pg.Items) != 2 || !pg.HasMore {
		t.Fatalf("page %+v err=%v", pg, err)
	}
	outsider := e.langUser(t, "out@example.com", "ja", "18_plus")
	if _, err := e.svc.Replies(bg, outsider, e.room, e.notice, model.PageQuery{}); !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("outsider err = %v", err)
	}
	if _, err := e.svc.Replies(bg, e.owner, e.room, e.notice, model.PageQuery{Before: "bad"}); err == nil {
		t.Fatal("bad cursor accepted")
	}
}

func TestTranslationWithdraw_CascadesReplies(t *testing.T) {
	e := newModTranslateEnv(t)
	j, k := e.seat(t, "j@example.com", 2), e.seat(t, "k@example.com", 3)
	e.tr.risk = map[string]string{"ko": "block"}
	msg, _ := e.messageOrdered(t, []dspec{{receiver: j, lang: "ja"}, {receiver: k, lang: "ko"}})
	var r string
	if err := e.pool.QueryRow(bg, `insert into messages(id, room_id, sender_id, scope, kind, src_lang, body, client_msg_id, parent_id)
		select gen_random_uuid(), room_id, $2, 'room', 'text', 'ja', 'yes', 'rep1', id from messages where id=$1
		returning id::text`, msg, j).Scan(&r); err != nil {
		t.Fatal(err)
	}
	e.exec(t, `insert into deliveries(message_id, receiver_id, target_lang, translation_status) values($1,$2,'ko','done'),($1,$3,'zh-Hans','done')`,
		r, k, e.owner)

	if err := e.svc.Process(bg, msg); err != nil {
		t.Fatal(err)
	}
	gotReply := map[string]bool{}
	for _, ev := range e.pub.ofType(EventMessageRemoved) {
		if ev.Data["message_id"] == r {
			gotReply[ev.To[0]] = true
		}
	}
	for _, u := range []string{j, k, e.owner} {
		if !gotReply[u] {
			t.Fatalf("no message.removed of the reply to %s: %v", u, gotReply)
		}
	}
	var mst string
	e.pool.QueryRow(bg, `select mod_status from messages where id=$1`, r).Scan(&mst)
	if mst != model.ModBlock {
		t.Fatalf("reply mod_status=%s", mst)
	}
}
