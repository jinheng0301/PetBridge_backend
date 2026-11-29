package repository_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/db/dbtest"
	"github.com/jinheng0301/petbridge/internal/repository"
	"github.com/jinheng0301/petbridge/internal/service"
)

var _ service.MessageStore = (*repository.MessageRepo)(nil)

func newUUID(t *testing.T, p *pgxpool.Pool) string {
	t.Helper()
	var id string
	if err := p.QueryRow(bg, `select gen_random_uuid()::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func seat(t *testing.T, p *pgxpool.Pool, room, user string, seatNo int) {
	t.Helper()
	if _, err := p.Exec(bg, `insert into room_members(room_id,user_id,seat_no,role) values($1,$2,$3,'member')`, room, user, seatNo); err != nil {
		t.Fatal(err)
	}
}

func textMsg(t *testing.T, p *pgxpool.Pool, room, sender, cmid string) model.NewMessage {
	t.Helper()
	return model.NewMessage{ID: newUUID(t, p), RoomID: room, SenderID: sender, Scope: model.ScopeRoom, Kind: model.KindText,
		SrcLang: "ja", Body: "hello " + cmid, ClientMsgID: cmid}
}

func TestMessageRepo_InsertIdempotent(t *testing.T) {
	p := dbtest.Reset(t)
	repo := repository.NewMessageRepo(p)
	owner := mkUser(t, p)
	room := mkRoom(t, p, owner)
	m := textMsg(t, p, room, owner, "c1")
	ok, err := repo.InsertMessage(bg, m)
	if err != nil || !ok {
		t.Fatalf("first insert ok=%v err=%v", ok, err)
	}
	m2 := textMsg(t, p, room, owner, "c1")
	ok, err = repo.InsertMessage(bg, m2)
	if err != nil || ok {
		t.Fatalf("second insert ok=%v err=%v", ok, err)
	}
	id, err := repo.FindByClientMsgID(bg, owner, "c1")
	if err != nil || id != m.ID {
		t.Fatalf("find id=%q err=%v want %q", id, err, m.ID)
	}
	if _, err := repo.FindByClientMsgID(bg, owner, "nope"); err != model.ErrNotFound {
		t.Fatalf("err=%v", err)
	}
	if _, err := repo.FindByClientMsgID(bg, "bad", "c1"); err != model.ErrNotFound {
		t.Fatalf("bad uuid err=%v", err)
	}
}

func TestMessageRepo_ActiveRecipients(t *testing.T) {
	p := dbtest.Reset(t)
	repo := repository.NewMessageRepo(p)
	owner, u2, u3 := mkUser(t, p), mkUser(t, p), mkUser(t, p)
	room := mkRoom(t, p, owner)
	seat(t, p, room, u2, 2)
	seat(t, p, room, u3, 3)
	p.Exec(bg, `update users set native_lang='ko', age_band='13_17' where id=$1`, u2)
	p.Exec(bg, `update room_members set left_at=now(), left_reason='left' where room_id=$1 and user_id=$2`, room, u3)
	rs, err := repo.ActiveRecipients(bg, room)
	if err != nil || len(rs) != 2 {
		t.Fatalf("rs=%+v err=%v", rs, err)
	}
	for _, r := range rs {
		if r.UserID == u2 && (r.NativeLang != "ko" || r.AgeBand != "13_17") {
			t.Fatalf("u2=%+v", r)
		}
		if r.UserID == owner && (r.NativeLang != "" || r.AgeBand != "") {
			t.Fatalf("owner=%+v", r)
		}
	}
}

func TestMessageRepo_ViewsOf(t *testing.T) {
	p := dbtest.Reset(t)
	repo := repository.NewMessageRepo(p)
	owner, u2 := mkUser(t, p), mkUser(t, p)
	room := mkRoom(t, p, owner)
	seat(t, p, room, u2, 2)
	p.Exec(bg, `update users set nickname='Mochi', pet_type='cat' where id=$1`, owner)
	m := textMsg(t, p, room, owner, "c1")
	if ok, err := repo.InsertMessage(bg, m); err != nil || !ok {
		t.Fatal(ok, err)
	}
	base := "こんにちは"
	err := repo.InsertDeliveries(bg, m.ID, []model.NewDelivery{
		{ReceiverID: u2, TargetLang: "ko", BaseText: &base, TranslationStatus: model.TranslationDone, PolishStatus: model.PolishNone},
	})
	if err != nil {
		t.Fatal(err)
	}
	v, err := repo.ViewsOf(bg, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if v.Sender.Delivery != nil || v.Sender.ClientMsgID == nil || *v.Sender.ClientMsgID != "c1" {
		t.Fatalf("sender view %+v", v.Sender)
	}
	if v.Sender.Sender.Nickname == nil || *v.Sender.Sender.Nickname != "Mochi" || *v.Sender.Sender.PetType != "cat" {
		t.Fatalf("sender info %+v", v.Sender.Sender)
	}
	rv, ok := v.Receivers[u2]
	if !ok || len(v.Receivers) != 1 {
		t.Fatalf("receivers %+v", v.Receivers)
	}
	var did string
	p.QueryRow(bg, `select id::text from deliveries where message_id=$1 and receiver_id=$2`, m.ID, u2).Scan(&did)
	if rv.ClientMsgID != nil || rv.Delivery == nil || rv.Delivery.ID != did || rv.Delivery.BaseText == nil || *rv.Delivery.BaseText != base ||
		rv.Delivery.TargetLang != "ko" || rv.Sender.Nickname == nil || *rv.Sender.Nickname != "Mochi" {
		t.Fatalf("receiver view %+v / %+v", rv, rv.Delivery)
	}
	if _, err := repo.ViewsOf(bg, newUUID(t, p)); err != model.ErrNotFound {
		t.Fatalf("err=%v", err)
	}
	if _, err := repo.ViewsOf(bg, "bad"); err != model.ErrNotFound {
		t.Fatalf("err=%v", err)
	}
}

func idsOf(items []model.MessageView) []string {
	var o []string
	for _, i := range items {
		o = append(o, i.ID)
	}
	return o
}

func TestMessageRepo_ListForViewer(t *testing.T) {
	p := dbtest.Reset(t)
	repo := repository.NewMessageRepo(p)
	a, b, c := mkUser(t, p), mkUser(t, p), mkUser(t, p)
	room := mkRoom(t, p, a)
	seat(t, p, room, b, 2)
	seat(t, p, room, c, 3)
	var dmID string
	for i := 1; i <= 5; i++ {
		m := textMsg(t, p, room, a, fmt.Sprintf("c%d", i))
		ds := []model.NewDelivery{{ReceiverID: b, TargetLang: "ko", TranslationStatus: model.TranslationPending, PolishStatus: model.PolishNone}}
		if i == 2 { // DM from a to c, invisible to b
			m.Scope, m.ToUserID = model.ScopeDM, &c
			ds = []model.NewDelivery{{ReceiverID: c, TargetLang: "ja", TranslationStatus: model.TranslationPending, PolishStatus: model.PolishNone}}
			dmID = m.ID
		}
		if ok, err := repo.InsertMessage(bg, m); err != nil || !ok {
			t.Fatal(ok, err)
		}
		if err := repo.InsertDeliveries(bg, m.ID, ds); err != nil {
			t.Fatal(err)
		}
	}
	// Message ids are random uuids, so order them the way the repository does.
	var sorted []string
	rows, err := p.Query(bg, `select id::text from messages order by id`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var s string
		rows.Scan(&s)
		sorted = append(sorted, s)
	}
	rows.Close()
	var vis []string // what b can see
	for _, s := range sorted {
		if s != dmID {
			vis = append(vis, s)
		}
	}
	items, more, err := repo.ListForViewer(bg, room, b, model.PageQuery{Limit: 2})
	if err != nil || !more || len(items) != 2 || items[0].ID != vis[2] || items[1].ID != vis[3] {
		t.Fatalf("latest: %v %v err=%v", idsOf(items), more, err)
	}
	if items[0].Delivery == nil || items[0].ClientMsgID != nil {
		t.Fatalf("receiver view expected: %+v", items[0])
	}
	items, more, err = repo.ListForViewer(bg, room, b, model.PageQuery{Limit: 2, Before: vis[2]})
	if err != nil || len(items) != 2 || items[0].ID != vis[0] || items[1].ID != vis[1] || more {
		t.Fatalf("before: %v %v err=%v", idsOf(items), more, err)
	}
	items, more, err = repo.ListForViewer(bg, room, b, model.PageQuery{Limit: 5, After: vis[1]})
	if err != nil || len(items) != 2 || items[0].ID != vis[2] || items[1].ID != vis[3] || more {
		t.Fatalf("after: %v %v err=%v", idsOf(items), more, err)
	}
	items, _, err = repo.ListForViewer(bg, room, a, model.PageQuery{Limit: 10})
	if err != nil || len(items) != 5 || items[0].Delivery != nil || items[0].ClientMsgID == nil {
		t.Fatalf("sender list %v err=%v", idsOf(items), err)
	}
	items, _, err = repo.ListForViewer(bg, room, c, model.PageQuery{Limit: 10})
	if err != nil || len(items) != 1 || items[0].ID != dmID {
		t.Fatalf("c list %v err=%v", idsOf(items), err)
	}
}

func TestMessageRepo_SetTranslationNeverRegresses(t *testing.T) {
	p := dbtest.Reset(t)
	repo := repository.NewMessageRepo(p)
	owner, u2 := mkUser(t, p), mkUser(t, p)
	room := mkRoom(t, p, owner)
	seat(t, p, room, u2, 2)
	m := textMsg(t, p, room, owner, "c1")
	repo.InsertMessage(bg, m)
	repo.InsertDeliveries(bg, m.ID, []model.NewDelivery{{ReceiverID: u2, TargetLang: "ko", TranslationStatus: model.TranslationPending, PolishStatus: model.PolishNone}})
	var did string
	p.QueryRow(bg, `select id::text from deliveries where message_id=$1`, m.ID).Scan(&did)
	now := time.Now()

	w, err := repo.TranslationWork(bg, m.ID)
	if err != nil || len(w.Pending) != 1 || w.Pending[0].ID != did || w.Body != m.Body || w.SrcLang != "ja" || w.RoomID != room {
		t.Fatalf("work %+v err=%v", w, err)
	}
	fail := model.TranslationFailed
	if ch, err := repo.SetTranslation(bg, did, nil, fail, model.ModOK, now); err != nil || !ch {
		t.Fatalf("failed write ch=%v err=%v", ch, err)
	}
	txt := "안녕"
	if ch, err := repo.SetTranslation(bg, did, &txt, model.TranslationDone, model.ModOK, now); err != nil || !ch {
		t.Fatalf("done write ch=%v err=%v", ch, err)
	}
	if ch, err := repo.SetTranslation(bg, did, nil, fail, model.ModOK, now); err != nil || ch {
		t.Fatalf("regress ch=%v err=%v", ch, err)
	}
	var st string
	var base *string
	var att int
	p.QueryRow(bg, `select translation_status, base_text, translate_attempts from deliveries where id=$1`, did).Scan(&st, &base, &att)
	if st != "done" || base == nil || *base != txt || att != 2 {
		t.Fatalf("st=%s base=%v att=%d", st, base, att)
	}
	w, err = repo.TranslationWork(bg, m.ID)
	if err != nil || len(w.Pending) != 0 || w.MessageID != m.ID {
		t.Fatalf("work after %+v err=%v", w, err)
	}
	if _, err := repo.TranslationWork(bg, newUUID(t, p)); err != model.ErrNotFound {
		t.Fatalf("err=%v", err)
	}
	if ch, err := repo.SetTranslation(bg, "bad", nil, fail, model.ModOK, now); err != nil || ch {
		t.Fatalf("bad id ch=%v err=%v", ch, err)
	}
}

func TestMessageRepo_StuckTranslations(t *testing.T) {
	p := dbtest.Reset(t)
	repo := repository.NewMessageRepo(p)
	owner, u2 := mkUser(t, p), mkUser(t, p)
	room := mkRoom(t, p, owner)
	seat(t, p, room, u2, 2)
	now := time.Now()
	mk := func(cm, status string, msgAge, updAge time.Duration) string {
		m := textMsg(t, p, room, owner, cm)
		if ok, err := repo.InsertMessage(bg, m); err != nil || !ok {
			t.Fatal(ok, err)
		}
		if err := repo.InsertDeliveries(bg, m.ID, []model.NewDelivery{{ReceiverID: u2, TargetLang: "ko", TranslationStatus: status, PolishStatus: model.PolishNone}}); err != nil {
			t.Fatal(err)
		}
		p.Exec(bg, `update messages set created_at=$2 where id=$1`, m.ID, now.Add(-msgAge))
		p.Exec(bg, `update deliveries set updated_at=$2 where message_id=$1`, m.ID, now.Add(-updAge))
		return m.ID
	}
	pendOld := mk("a", "pending", 4*time.Minute, 3*time.Minute)
	mk("b", "pending", 2*time.Minute, time.Minute)
	failRetry := mk("c", "failed", time.Hour, 11*time.Minute)
	mk("d", "failed", 25*time.Hour, 11*time.Minute)
	mk("e", "done", time.Hour, time.Hour)
	mk("f", "failed", time.Hour, time.Minute)

	got, err := repo.StuckTranslations(bg, now, 2*time.Minute, 10*time.Minute, 24*time.Hour, 10)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v err=%v", got, err)
	}
	want := map[string]bool{pendOld: true, failRetry: true}
	for _, id := range got {
		if !want[id] {
			t.Fatalf("unexpected %s", id)
		}
	}
	got, _ = repo.StuckTranslations(bg, now, 2*time.Minute, 10*time.Minute, 24*time.Hour, 1)
	if len(got) != 1 {
		t.Fatalf("limit: %v", got)
	}
}

func TestMessageRepo_ListForViewer_LimitDefaultAndMax(t *testing.T) {
	p := dbtest.Reset(t)
	repo := repository.NewMessageRepo(p)
	a := mkUser(t, p)
	room := mkRoom(t, p, a)
	for i := 0; i < 105; i++ {
		if ok, err := repo.InsertMessage(bg, textMsg(t, p, room, a, fmt.Sprintf("c%d", i))); err != nil || !ok {
			t.Fatal(ok, err)
		}
	}
	items, more, err := repo.ListForViewer(bg, room, a, model.PageQuery{})
	if err != nil || len(items) != model.DefaultPageLimit || !more {
		t.Fatalf("default: n=%d more=%v err=%v", len(items), more, err)
	}
	items, more, err = repo.ListForViewer(bg, room, a, model.PageQuery{Limit: 1000})
	if err != nil || len(items) != model.MaxPageLimit || !more {
		t.Fatalf("max: n=%d more=%v err=%v", len(items), more, err)
	}
}

func TestActiveRecipients_SkipsBanned(t *testing.T) {
	p := dbtest.Reset(t)
	repo := repository.NewMessageRepo(p)
	owner, u2 := mkUser(t, p), mkUser(t, p)
	room := mkRoom(t, p, owner)
	seat(t, p, room, u2, 2)
	if _, err := p.Exec(bg, `update users set status='banned' where id=$1`, u2); err != nil {
		t.Fatal(err)
	}
	rs, err := repo.ActiveRecipients(bg, room)
	if err != nil || len(rs) != 1 || rs[0].UserID != owner {
		t.Fatalf("rs=%+v err=%v", rs, err)
	}
}

// filterFixture seats a, b, c and stores, in id order: room(a), dm(a>b), dm(b>a), dm(a>c), room(b).
type filterFixture struct {
	p       *pgxpool.Pool
	repo    *repository.MessageRepo
	room    string
	a, b, c string
	ids     []string
}

func newFilterFixture(t *testing.T) *filterFixture {
	t.Helper()
	p := dbtest.Reset(t)
	f := &filterFixture{p: p, repo: repository.NewMessageRepo(p)}
	f.a, f.b, f.c = mkUser(t, p), mkUser(t, p), mkUser(t, p)
	f.room = mkRoom(t, p, f.a)
	seat(t, p, f.room, f.b, 2)
	seat(t, p, f.room, f.c, 3)
	all := []string{f.a, f.b, f.c}
	type spec struct {
		sender string
		to     string // "" = room
	}
	for i, s := range []spec{{f.a, ""}, {f.a, f.b}, {f.b, f.a}, {f.a, f.c}, {f.b, ""}} {
		m := textMsg(t, p, s.sender, s.sender, fmt.Sprintf("c%d", i+1))
		m.RoomID = f.room
		m.ID = fmt.Sprintf("00000000-0000-7000-8000-%012d", i+1) // ascending, so list order is known
		var recv []string
		if s.to == "" {
			for _, u := range all {
				if u != s.sender {
					recv = append(recv, u)
				}
			}
		} else {
			m.Scope, m.ToUserID = model.ScopeDM, &s.to
			recv = []string{s.to}
		}
		if ok, err := f.repo.InsertMessage(bg, m); err != nil || !ok {
			t.Fatal(ok, err)
		}
		var ds []model.NewDelivery
		for _, r := range recv {
			ds = append(ds, model.NewDelivery{ReceiverID: r, TargetLang: "ko", TranslationStatus: model.TranslationPending, PolishStatus: model.PolishNone})
		}
		if err := f.repo.InsertDeliveries(bg, m.ID, ds); err != nil {
			t.Fatal(err)
		}
		f.ids = append(f.ids, m.ID)
	}
	return f
}

func (f *filterFixture) list(t *testing.T, viewer string, q model.PageQuery) ([]string, bool) {
	t.Helper()
	items, more, err := f.repo.ListForViewer(bg, f.room, viewer, q)
	if err != nil {
		t.Fatal(err)
	}
	return idsOf(items), more
}

func sameIDs(got []string, want ...string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestMessageRepo_ListForViewer_Filters(t *testing.T) {
	f := newFilterFixture(t)
	id := f.ids
	if got, _ := f.list(t, f.a, model.PageQuery{Scope: "room"}); !sameIDs(got, id[0], id[4]) {
		t.Fatalf("scope room: %v", got)
	}
	if got, _ := f.list(t, f.a, model.PageQuery{PeerID: f.b}); !sameIDs(got, id[1], id[2]) {
		t.Fatalf("peer b: %v", got)
	}
	if got, _ := f.list(t, f.a, model.PageQuery{PeerID: f.c}); !sameIDs(got, id[3]) {
		t.Fatalf("peer c: %v", got)
	}
	if got, _ := f.list(t, f.a, model.PageQuery{PeerID: newUUID(t, f.p)}); len(got) != 0 {
		t.Fatalf("stranger peer: %v", got)
	}
	if got, _ := f.list(t, f.c, model.PageQuery{PeerID: f.a}); !sameIDs(got, id[3]) {
		t.Fatalf("c with a: %v", got)
	}
	if got, _ := f.list(t, f.a, model.PageQuery{PeerID: f.b, Before: id[2]}); !sameIDs(got, id[1]) {
		t.Fatalf("peer b before: %v", got)
	}
	if got, more := f.list(t, f.a, model.PageQuery{PeerID: f.b, Limit: 1}); !sameIDs(got, id[2]) || !more {
		t.Fatalf("peer b limit 1: %v %v", got, more)
	}
	if got, _ := f.list(t, f.a, model.PageQuery{PeerID: f.b, After: id[1]}); !sameIDs(got, id[2]) {
		t.Fatalf("peer b after: %v", got)
	}
}

func TestMessageRepo_ListForViewer_FiltersKeepVisibility(t *testing.T) {
	f := newFilterFixture(t)
	id := f.ids
	// A message with mod_status 'block' and its blocked delivery never come back.
	if _, err := f.p.Exec(bg, `update messages set mod_status='block' where id=$1`, id[4]); err != nil {
		t.Fatal(err)
	}
	if _, err := f.p.Exec(bg, `update deliveries set mod_status='block' where message_id=$1`, id[4]); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.list(t, f.a, model.PageQuery{Scope: "room"}); !sameIDs(got, id[0]) {
		t.Fatalf("blocked room msg leaked: %v", got)
	}
	if _, err := f.p.Exec(bg, `update deliveries set mod_status='block' where message_id=$1`, id[2]); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.list(t, f.a, model.PageQuery{PeerID: f.b}); !sameIDs(got, id[1]) {
		t.Fatalf("blocked dm leaked: %v", got)
	}
	// b leaves: a still reads the history with b.
	if _, err := f.p.Exec(bg, `update room_members set left_at=now(), left_reason='left' where room_id=$1 and user_id=$2`, f.room, f.b); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.list(t, f.a, model.PageQuery{PeerID: f.b}); !sameIDs(got, id[1]) {
		t.Fatalf("after b left: %v", got)
	}
	// A block between a and b hides the other side's messages under both filters.
	if _, err := f.p.Exec(bg, `update deliveries set mod_status='ok' where message_id=$1`, id[2]); err != nil {
		t.Fatal(err)
	}
	if _, err := f.p.Exec(bg, `insert into blocks(blocker_id, blocked_id) values($1,$2)`, f.a, f.b); err != nil {
		t.Fatal(err)
	}
	// Each side keeps only what it sent itself (existing block rule); the other side's messages are gone.
	if got, _ := f.list(t, f.a, model.PageQuery{PeerID: f.b}); !sameIDs(got, id[1]) {
		t.Fatalf("blocked peer: %v", got)
	}
	if got, _ := f.list(t, f.b, model.PageQuery{PeerID: f.a}); !sameIDs(got, id[2]) {
		t.Fatalf("blocked peer, other side: %v", got)
	}
	if got, _ := f.list(t, f.a, model.PageQuery{Scope: "room"}); !sameIDs(got, id[0]) {
		t.Fatalf("room scope with block: %v", got)
	}
}

func TestMessageRepo_CountNotices(t *testing.T) {
	p := dbtest.Reset(t)
	repo := repository.NewMessageRepo(p)
	owner, other := mkUser(t, p), mkUser(t, p)
	room := mkRoom(t, p, owner)
	room2 := mkRoom(t, p, other)
	seat(t, p, room, other, 2)
	seat(t, p, room2, owner, 2)
	ins := func(room, sender, scope string, to *string, cmid string, at time.Time) {
		t.Helper()
		if _, err := p.Exec(bg, `insert into messages(id, room_id, sender_id, scope, to_user_id, kind, src_lang, body, client_msg_id, created_at)
			values(gen_random_uuid(),$1,$2,$3,$4,'text','ja','x',$5,$6)`, room, sender, scope, to, cmid, at); err != nil {
			t.Fatal(err)
		}
	}
	var now time.Time
	if err := p.QueryRow(bg, `select now()`).Scan(&now); err != nil {
		t.Fatal(err)
	}
	from := now.Add(-time.Hour)
	ins(room, owner, "room", nil, "in1", now)
	ins(room, owner, "room", nil, "in2", from) // the boundary counts
	ins(room, owner, "room", nil, "old", from.Add(-time.Second))
	ins(room, owner, "dm", &other, "dm", now)
	ins(room, other, "room", nil, "theirs", now)
	ins(room2, owner, "room", nil, "elsewhere", now)
	n, err := repo.CountNotices(bg, owner, room, from)
	if err != nil || n != 2 {
		t.Fatalf("count = %d, %v; want 2", n, err)
	}
	if n, err := repo.CountNotices(bg, "bad", room, from); err != nil || n != 0 {
		t.Fatalf("bad uuid: %d, %v", n, err)
	}
}
