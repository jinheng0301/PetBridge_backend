package handler_test

import (
	"testing"
	"time"
)

func TestInboxHandler_ListPaging(t *testing.T) {
	a := newApp(t, nil)
	owner := a.onboarded(t, "a@local", "18_plus")
	b := a.onboarded(t, "b@local", "18_plus")
	for i := 0; i < 3; i++ {
		a.exec(t, `insert into inbox_items(id, user_id, kind, room_id, actor_id, created_at, updated_at)
			values(gen_random_uuid(), $1, 'member_joined', $2, $3, $4, $4)`, owner.id, owner.roomID, b.id,
			time.Now().Add(time.Duration(i)*time.Second))
	}
	w := call(a.r, "GET", "/api/v1/inbox?limit=2", "", owner.token)
	if w.Code != 200 {
		t.Fatalf("list: %d %s", w.Code, w.Body.String())
	}
	d := data(t, w)
	items := d["items"].([]any)
	if len(items) != 2 || d["has_more"] != true {
		t.Fatalf("page 1 %v", d)
	}
	last := items[1].(map[string]any)["id"].(string)
	d = data(t, call(a.r, "GET", "/api/v1/inbox?before="+last, "", owner.token))
	if len(d["items"].([]any)) != 1 || d["has_more"] != false {
		t.Fatalf("page 2 %v", d)
	}
	if w := call(a.r, "GET", "/api/v1/inbox?limit=0", "", owner.token); w.Code != 400 {
		t.Fatalf("limit 0: %d", w.Code)
	}
	if w := call(a.r, "GET", "/api/v1/inbox?before=bad", "", owner.token); w.Code != 400 {
		t.Fatalf("bad cursor: %d", w.Code)
	}
	if w := call(a.r, "GET", "/api/v1/inbox", "", ""); w.Code != 401 {
		t.Fatalf("no token: %d", w.Code)
	}
	// Someone else's inbox is empty.
	if d := data(t, call(a.r, "GET", "/api/v1/inbox", "", b.token)); len(d["items"].([]any)) != 0 {
		t.Fatalf("b sees %v", d)
	}
}

func TestInboxHandler_ReadAll(t *testing.T) {
	a := newApp(t, nil)
	owner := a.onboarded(t, "a@local", "18_plus")
	b := a.onboarded(t, "b@local", "18_plus")
	var id string
	for i := 0; i < 2; i++ {
		a.pool.QueryRow(bg, `insert into inbox_items(id, user_id, kind, room_id, actor_id, created_at, updated_at)
			values(gen_random_uuid(), $1, 'member_joined', $2, $3, now(), now()) returning id::text`,
			owner.id, owner.roomID, b.id).Scan(&id)
	}
	if d := data(t, call(a.r, "GET", "/api/v1/inbox/unread", "", owner.token)); d["has_unread"] != true {
		t.Fatalf("unread %v", d)
	}
	if w := call(a.r, "POST", "/api/v1/inbox/"+id+"/read", "", owner.token); w.Code != 204 {
		t.Fatalf("read one: %d %s", w.Code, w.Body.String())
	}
	if d := data(t, call(a.r, "GET", "/api/v1/inbox/unread", "", owner.token)); d["has_unread"] != true {
		t.Fatalf("one still unread %v", d)
	}
	if w := call(a.r, "POST", "/api/v1/inbox/read-all", "", owner.token); w.Code != 204 {
		t.Fatalf("read all: %d", w.Code)
	}
	if d := data(t, call(a.r, "GET", "/api/v1/inbox/unread", "", owner.token)); d["has_unread"] != false {
		t.Fatalf("after read-all %v", d)
	}
}

func TestInboxHandler_ReadBadID(t *testing.T) {
	a := newApp(t, nil)
	owner := a.onboarded(t, "a@local", "18_plus")
	for _, id := range []string{"bad", "00000000-0000-0000-0000-000000000000"} {
		if w := call(a.r, "POST", "/api/v1/inbox/"+id+"/read", "", owner.token); w.Code != 204 {
			t.Fatalf("%s: %d", id, w.Code)
		}
	}
}
