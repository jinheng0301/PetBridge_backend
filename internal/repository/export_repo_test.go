package repository_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/db/dbtest"
	"github.com/jinheng0301/petbridge/internal/repository"
)

// exMsg inserts a room message from sender with one delivery per receiver and
// returns its id. ids are time-ordered uuids, so later calls sort later.
func exMsg(t *testing.T, p *pgxpool.Pool, room, sender, client string, receivers ...string) string {
	t.Helper()
	var id string
	if err := p.QueryRow(bg, `insert into messages(id, room_id, sender_id, scope, kind, src_lang, body, client_msg_id)
		values($4, $1, $2, 'room', 'text', 'ja', 'body-'||$3, $3) returning id::text`, room, sender, client, uuid.Must(uuid.NewV7())).Scan(&id); err != nil {
		t.Fatal(err)
	}
	for _, r := range receivers {
		if _, err := p.Exec(bg, `insert into deliveries(message_id, receiver_id, target_lang, base_text, translation_status)
			values($1, $2, 'en', 'tr-'||$3, 'done')`, id, r, client); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func nick(t *testing.T, p *pgxpool.Pool, user, name string) {
	t.Helper()
	if _, err := p.Exec(bg, `update users set nickname=$2, pet_type='cat' where id=$1`, user, name); err != nil {
		t.Fatal(err)
	}
}

func sentPages(t *testing.T, r *repository.ExportRepo, user string) []model.ExportSent {
	t.Helper()
	var all []model.ExportSent
	after := ""
	for {
		page, err := r.SentPage(bg, user, after, 1000)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, page...)
		if len(page) < 1000 {
			return all
		}
		after = page[len(page)-1].ID
	}
}

func receivedPages(t *testing.T, r *repository.ExportRepo, user string, limit int) []model.ExportReceived {
	t.Helper()
	var all []model.ExportReceived
	after := ""
	for {
		page, err := r.ReceivedPage(bg, user, after, limit)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, page...)
		if len(page) < limit {
			return all
		}
		after = page[len(page)-1].ID
	}
}

func TestExportRepo_Visibility(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewExportRepo(p)
	a, b, c, d := mkUser(t, p), mkUser(t, p), mkUser(t, p), mkUser(t, p)
	nick(t, p, a, "A")
	nick(t, p, b, "B")
	nick(t, p, c, "C")
	nick(t, p, d, "D")
	room := mkRoom(t, p, a)
	mkMember(t, p, room, b)
	mkMember(t, p, room, c)

	exMsg(t, p, room, a, "a1", b, c)
	removed := exMsg(t, p, room, a, "a2", b, c)
	if _, err := p.Exec(bg, `update messages set mod_status='block' where id=$1`, removed); err != nil {
		t.Fatal(err)
	}
	exMsg(t, p, room, b, "b1", a, c)
	hidden := exMsg(t, p, room, c, "c1", a, b)
	if _, err := p.Exec(bg, `update deliveries set mod_status='block' where message_id=$1 and receiver_id=$2`, hidden, a); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(bg, `insert into blocks(blocker_id, blocked_id) values($1,$2)`, a, d); err != nil {
		t.Fatal(err)
	}

	sent := sentPages(t, r, a)
	if len(sent) != 2 || sent[0].Removed || !sent[1].Removed || sent[0].Body != "body-a1" {
		t.Fatalf("sent = %+v", sent)
	}
	got := receivedPages(t, r, a, 1000)
	if len(got) != 1 || got[0].Body != "body-b1" || got[0].SenderNickname == nil || *got[0].SenderNickname != "B" ||
		got[0].Translation == nil || *got[0].Translation != "tr-b1" || got[0].SenderDeleted {
		t.Fatalf("received = %+v", got)
	}
	blocks, err := r.Blocks(bg, a)
	if err != nil || len(blocks) != 1 || blocks[0].Nickname == nil || *blocks[0].Nickname != "D" {
		t.Fatalf("blocks = %+v %v", blocks, err)
	}
	rooms, err := r.Rooms(bg, a)
	if err != nil || len(rooms) != 1 || !rooms[0].IsOwner || len(rooms[0].Members) != 3 {
		t.Fatalf("rooms = %+v %v", rooms, err)
	}
	if past, err := r.PastMemberships(bg, a); err != nil || len(past) != 0 {
		t.Fatalf("past = %+v %v", past, err)
	}

	// After B blocks A, A's letters leave B's export; B's own stay.
	if _, err := p.Exec(bg, `insert into blocks(blocker_id, blocked_id) values($1,$2)`, b, a); err != nil {
		t.Fatal(err)
	}
	for _, m := range receivedPages(t, r, b, 1000) {
		if m.Body == "body-a1" {
			t.Fatal("a letter from a blocked user was exported")
		}
	}
	if s := sentPages(t, r, b); len(s) != 1 || s[0].Body != "body-b1" {
		t.Fatalf("B's sent after blocking = %+v", s)
	}
}

func TestExportRepo_LeftRoomAndDeletedSender(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewExportRepo(p)
	owner, a, gone := mkUser(t, p), mkUser(t, p), mkUser(t, p)
	room := mkRoom(t, p, owner)
	mkMember(t, p, room, a)
	exMsg(t, p, room, a, "mine", owner)
	exMsg(t, p, room, owner, "theirs", a)
	if _, err := p.Exec(bg, `update room_members set left_at=now(), left_reason='left' where room_id=$1 and user_id=$2`, room, a); err != nil {
		t.Fatal(err)
	}
	if s := sentPages(t, r, a); len(s) != 1 || s[0].Body != "body-mine" {
		t.Fatalf("sent in a left room = %+v", s)
	}
	if got := receivedPages(t, r, a, 1000); len(got) != 0 {
		t.Fatalf("received from a left room = %+v", got)
	}
	past, err := r.PastMemberships(bg, a)
	if err != nil || len(past) != 1 || past[0].RoomID != room || past[0].LeftReason != "left" {
		t.Fatalf("past = %+v %v", past, err)
	}
	if rooms, _ := r.Rooms(bg, a); len(rooms) != 0 {
		t.Fatalf("rooms = %+v", rooms)
	}

	// A letter from an account that has since been deleted.
	room2 := mkRoom(t, p, gone)
	mkMember(t, p, room2, a)
	exMsg(t, p, room2, gone, "ghost", a)
	if _, err := p.Exec(bg, `update users set status='deleted', nickname=null where id=$1`, gone); err != nil {
		t.Fatal(err)
	}
	got := receivedPages(t, r, a, 1000)
	if len(got) != 1 || !got[0].SenderDeleted || got[0].SenderNickname != nil {
		t.Fatalf("deleted sender = %+v", got)
	}
}

func TestExportRepo_Paging(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewExportRepo(p)
	owner, a := mkUser(t, p), mkUser(t, p)
	room := mkRoom(t, p, owner)
	mkMember(t, p, room, a)
	if _, err := p.Exec(bg, `insert into messages(id, room_id, sender_id, scope, kind, src_lang, body, client_msg_id)
		select ('00000000-0000-7000-8000-' || lpad(g::text, 12, '0'))::uuid, $1, $2, 'room', 'text', 'ja', 'x', 'p-'||g from generate_series(1, 2500) g`, room, owner); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(bg, `insert into deliveries(message_id, receiver_id, target_lang, translation_status)
		select id, $1, 'en', 'done' from messages`, a); err != nil {
		t.Fatal(err)
	}
	got := receivedPages(t, r, a, 1000)
	seen := map[string]bool{}
	for i, m := range got {
		if seen[m.ID] || (i > 0 && got[i-1].ID >= m.ID) {
			t.Fatalf("page order broken at %d", i)
		}
		seen[m.ID] = true
	}
	if len(got) != 2500 {
		t.Fatalf("got %d, want 2500", len(got))
	}
}

func TestExportRepo_SmallTables(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewExportRepo(p)
	a := mkUser(t, p)
	nick(t, p, a, "A")
	room := mkRoom(t, p, a)
	mkCode(t, p, "ABCDEFGH", room, &a, "signup", "used", time.Now().Add(24*time.Hour))
	if _, err := p.Exec(bg, `insert into auth_identities(provider, subject, user_id) values('dev','a@x',$1)`, a); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(bg, `insert into checkins(room_id, user_id, local_day, energy, created_at) values($1,$2,'2026-11-30',10,now())`, room, a); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(bg, `insert into devices(user_id, platform, push_token, install_id) values($1,'android','secret-token','i1')`, a); err != nil {
		t.Fatal(err)
	}
	acct, err := r.Account(bg, a)
	if err != nil || acct.UserID != a || acct.Nickname == nil || *acct.Nickname != "A" || len(acct.LoginProviders) != 1 || acct.LoginProviders[0] != "dev" {
		t.Fatalf("account = %+v %v", acct, err)
	}
	codes, err := r.InviteCodes(bg, a)
	if err != nil || len(codes) != 1 || codes[0].Code != "ABCDEFGH" || !codes[0].Used {
		t.Fatalf("codes = %+v %v", codes, err)
	}
	cks, err := r.Checkins(bg, a)
	if err != nil || len(cks) != 1 || cks[0].LocalDay != "2026-11-30" || cks[0].Energy != 10 {
		t.Fatalf("checkins = %+v %v", cks, err)
	}
	devs, err := r.Devices(bg, a)
	if err != nil || len(devs) != 1 || devs[0].Platform != "android" {
		t.Fatalf("devices = %+v %v", devs, err)
	}
	if reps, err := r.Reports(bg, a); err != nil || len(reps) != 0 {
		t.Fatalf("reports = %+v %v", reps, err)
	}
	if _, err := r.Account(bg, "00000000-0000-0000-0000-000000000000"); err != model.ErrNotFound {
		t.Fatalf("missing account err = %v", err)
	}
}
