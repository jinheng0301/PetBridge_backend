package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/repository"
)

type fakeStatus map[string]string

func (f fakeStatus) Status(_ context.Context, userID string) string {
	if s, ok := f[userID]; ok {
		return s
	}
	return model.PresenceOffline
}

func (e *joinEnv) widgetSvc(p fakeStatus) *WidgetService {
	return NewWidgetService(repository.NewUserRepo(e.pool), repository.NewRoomRepo(e.pool), repository.NewMessageRepo(e.pool),
		p, func() time.Time { return e.now })
}

// letter stores a room notice from sender to receivers with a body and a translation.
func (e *joinEnv) letter(t *testing.T, room, sender, cmid string, receivers ...string) {
	t.Helper()
	repo := repository.NewMessageRepo(e.pool)
	var id string
	if err := e.pool.QueryRow(bg, `select gen_random_uuid()::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.InsertMessage(bg, model.NewMessage{ID: id, RoomID: room, SenderID: sender, Scope: model.ScopeRoom,
		Kind: model.KindText, SrcLang: "ja", Body: "SECRET-BODY-" + cmid, ClientMsgID: cmid}); err != nil {
		t.Fatal(err)
	}
	var ds []model.NewDelivery
	for _, r := range receivers {
		tr := "SECRET-TRANSLATION-" + cmid
		ds = append(ds, model.NewDelivery{ReceiverID: r, TargetLang: "ja", BaseText: &tr, TranslationStatus: "done", PolishStatus: "none"})
	}
	if err := repo.InsertDeliveries(bg, id, ds); err != nil {
		t.Fatal(err)
	}
}

func TestWidgetSnapshot(t *testing.T) {
	e := newJoinEnv(t)
	me, host := e.user(t, "ws-me@local", "18_plus"), e.user(t, "ws-host@local", "18_plus")
	e.mustJoin(t, me, e.signupCode(t, host))
	hostRoom := e.roomOf(t, host)
	e.letter(t, hostRoom, host, "l1", me)
	snap, err := e.widgetSvc(fakeStatus{host: model.PresenceOnline}).Snapshot(bg, me)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Rooms) != 2 || !snap.Rooms[0].IsOwn || snap.Rooms[0].RoomID != e.roomOf(t, me) || snap.Rooms[1].IsOwn {
		t.Fatalf("rooms %+v", snap.Rooms)
	}
	own, theirs := snap.Rooms[0], snap.Rooms[1]
	if own.Members == nil || len(own.Members) != 0 || own.LatestLetter != nil {
		t.Fatalf("own room %+v", own)
	}
	if len(theirs.Members) != 1 || theirs.Members[0].UserID != host || theirs.Members[0].Presence != model.PresenceOnline ||
		theirs.Members[0].Nickname == nil || theirs.Members[0].PetType == nil {
		t.Fatalf("members %+v", theirs.Members)
	}
	if theirs.LatestLetter == nil || *theirs.LatestLetter.FromNickname != "Mimi" || theirs.LatestLetter.Scope != model.ScopeRoom {
		t.Fatalf("letter %+v", theirs.LatestLetter)
	}
	if snap.Me.PetType == nil || !snap.GeneratedAt.Equal(e.now) {
		t.Fatalf("me %+v at %v", snap.Me, snap.GeneratedAt)
	}
	b, _ := json.Marshal(snap)
	if strings.Contains(string(b), "SECRET") {
		t.Fatalf("snapshot leaks text: %s", b)
	}
	for _, k := range []string{`"generated_at"`, `"me"`, `"pet_type"`, `"rooms"`, `"room_id"`, `"is_own"`, `"members"`, `"latest_letter"`,
		`"from_nickname"`, `"scope"`, `"sent_at"`, `"user_id"`, `"nickname"`, `"presence"`} {
		if !strings.Contains(string(b), k) {
			t.Errorf("missing key %s", k)
		}
	}
}

func TestWidgetSnapshot_MaxSize(t *testing.T) {
	e := newJoinEnv(t)
	me, host := e.user(t, "wm-me@local", "18_plus"), e.user(t, "wm-host@local", "18_plus")
	e.mustJoin(t, me, e.signupCode(t, host))
	long := strings.Repeat("长", 20)
	fill := func(owner string, firstSeat, n int) []string {
		room := e.roomOf(t, owner)
		var ids []string
		for i := 0; i < n; i++ {
			id := e.user(t, fmt.Sprintf("wm-%s-%d@local", owner[:8], i), "18_plus")
			e.exec(t, `insert into room_members(room_id, user_id, seat_no, role) values($1,$2,$3,'member')`, room, id, firstSeat+i)
			ids = append(ids, id)
		}
		for _, id := range append(ids, owner) {
			e.exec(t, `update users set nickname=$2 where id=$1`, id, long)
		}
		return ids
	}
	mine := fill(me, 2, 4)    // my room: me + 4
	other := fill(host, 3, 3) // host's room: host + me (seat 2) + 3
	e.exec(t, `update users set nickname=$2 where id=$1`, me, long)
	e.letter(t, e.roomOf(t, me), mine[0], "a", me)
	e.letter(t, e.roomOf(t, host), other[0], "b", me)
	snap, err := e.widgetSvc(fakeStatus{}).Snapshot(bg, me)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(map[string]any{"data": snap})
	if len(snap.Rooms[0].Members) != 4 || len(snap.Rooms[1].Members) != 4 || len(b) > 2048 {
		t.Fatalf("%d bytes, members %d/%d", len(b), len(snap.Rooms[0].Members), len(snap.Rooms[1].Members))
	}
}

func TestShareCard(t *testing.T) {
	e := newJoinEnv(t)
	owner, a, stranger := e.user(t, "sc-o@local", "18_plus"), e.user(t, "sc-a@local", "18_plus"), e.user(t, "sc-s@local", "18_plus")
	svc := NewCodeService(repository.NewInviteCodeRepo(e.pool), func() time.Time { return e.now }).
		WithShare(repository.NewRoomRepo(e.pool), repository.NewRoomMemberRepo(e.pool), repository.NewUserRepo(e.pool))
	e.mustJoin(t, a, e.signupCode(t, owner))
	code := e.extraCode(t, owner)
	card, err := svc.ShareCard(bg, owner, code)
	if err != nil {
		t.Fatal(err)
	}
	if card.Code != code || card.Status != "unused" || card.MemberCount != 2 || card.Capacity != 5 ||
		len(card.MemberPets) != 2 || card.PetType == nil || !card.ExpiresAt.After(e.now) {
		t.Fatalf("card %+v", card)
	}
	for _, c := range []struct{ who, code string }{{stranger, code}, {owner, "ZZZZZZZZ"}, {owner, "bad"}} {
		if _, err := svc.ShareCard(bg, c.who, c.code); !errors.Is(err, ErrCodeNotFound) {
			t.Errorf("%s/%s: %v", c.who, c.code, err)
		}
	}
	used := e.signupCode(t, owner) // used by a's join
	if card, _ := svc.ShareCard(bg, owner, used); card.Status != "used" {
		t.Fatalf("used: %+v", card)
	}
	expired := e.extraCode(t, owner)
	e.exec(t, `update invite_codes set expires_at=$2 where code=$1`, expired, e.now)
	if card, _ := svc.ShareCard(bg, owner, expired); card.Status != "expired" {
		t.Fatalf("expired: %+v", card)
	}
	void := e.extraCode(t, owner)
	e.exec(t, `update invite_codes set status='void' where code=$1`, void)
	if card, _ := svc.ShareCard(bg, owner, void); card.Status != "void" {
		t.Fatalf("void: %+v", card)
	}
}
