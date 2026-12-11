package handler_test

import (
	"testing"
)

func TestChatHandler_SendWithParentID(t *testing.T) {
	a := newApp(t, nil)
	owner := a.onboarded(t, "a@local", "18_plus")
	b := a.onboarded(t, "b@local", "18_plus")
	if w := a.join(b, owner.code); w.Code != 200 {
		t.Fatalf("join: %d %s", w.Code, w.Body.String())
	}
	w := call(a.r, "POST", msgPath(owner.roomID),
		sendBody(map[string]any{"client_msg_id": "n-1", "kind": "text", "text": "badminton?"}), owner.token)
	if w.Code != 202 {
		t.Fatalf("notice: %d %s", w.Code, w.Body.String())
	}
	notice := data(t, w)["id"].(string)
	if v, ok := data(t, w)["parent_id"]; !ok || v != nil {
		t.Fatalf("notice parent_id = %v (present %v)", v, ok)
	}
	w = call(a.r, "POST", msgPath(owner.roomID),
		sendBody(map[string]any{"client_msg_id": "r-1", "kind": "text", "text": "yes", "parent_id": notice}), b.token)
	if w.Code != 202 || data(t, w)["parent_id"] != notice {
		t.Fatalf("reply: %d %s", w.Code, w.Body.String())
	}
	w = call(a.r, "POST", msgPath(owner.roomID),
		sendBody(map[string]any{"client_msg_id": "r-2", "kind": "text", "text": "yes", "parent_id": "00000000-0000-0000-0000-000000000000"}), b.token)
	if w.Code != 404 || errCode(t, w) != "MESSAGE_NOT_FOUND" {
		t.Fatalf("missing parent: %d %s", w.Code, w.Body.String())
	}
}

func TestChatHandler_Replies(t *testing.T) {
	a := newApp(t, nil)
	owner := a.onboarded(t, "a@local", "18_plus")
	b := a.onboarded(t, "b@local", "18_plus")
	a.join(b, owner.code)
	w := call(a.r, "POST", msgPath(owner.roomID),
		sendBody(map[string]any{"client_msg_id": "n-1", "kind": "text", "text": "badminton?"}), owner.token)
	notice := data(t, w)["id"].(string)
	for _, c := range []string{"r-1", "r-2"} {
		call(a.r, "POST", msgPath(owner.roomID),
			sendBody(map[string]any{"client_msg_id": c, "kind": "text", "text": "yes", "parent_id": notice}), b.token)
	}
	w = call(a.r, "GET", msgPath(owner.roomID)+"/"+notice+"/replies?limit=1", "", owner.token)
	if w.Code != 200 {
		t.Fatalf("replies: %d %s", w.Code, w.Body.String())
	}
	d := data(t, w)
	if items := d["items"].([]any); len(items) != 1 || d["has_more"] != true {
		t.Fatalf("data = %v", d)
	}
	stranger := a.onboarded(t, "c@local", "18_plus")
	w = call(a.r, "GET", msgPath(owner.roomID)+"/"+notice+"/replies", "", stranger.token)
	if w.Code != 404 || errCode(t, w) != "ROOM_NOT_FOUND" {
		t.Fatalf("stranger: %d %s", w.Code, w.Body.String())
	}
	// The notice list keeps only the notice.
	w = call(a.r, "GET", msgPath(owner.roomID)+"?scope=room", "", owner.token)
	if items := data(t, w)["items"].([]any); len(items) != 1 {
		t.Fatalf("notice list n=%d", len(items))
	}
}
