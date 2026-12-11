package handler_test

import (
	"testing"
)

func TestReactionHandler_Routes(t *testing.T) {
	a := newApp(t, nil)
	owner := a.onboarded(t, "a@local", "18_plus")
	b := a.onboarded(t, "b@local", "18_plus")
	a.join(b, owner.code)
	w := call(a.r, "POST", msgPath(owner.roomID),
		sendBody(map[string]any{"client_msg_id": "n-1", "kind": "text", "text": "badminton?"}), owner.token)
	notice := data(t, w)["id"].(string)
	path := msgPath(owner.roomID) + "/" + notice + "/reactions/"

	for i := 0; i < 2; i++ { // idempotent
		if w := call(a.r, "PUT", path+"joy", "", b.token); w.Code != 204 {
			t.Fatalf("put: %d %s", w.Code, w.Body.String())
		}
	}
	w = call(a.r, "GET", "/api/v1/rooms/"+owner.roomID+"/reactions?ids="+notice, "", owner.token)
	if w.Code != 200 {
		t.Fatalf("counts: %d %s", w.Code, w.Body.String())
	}
	cs, _ := data(t, w)[notice].([]any)
	if len(cs) != 1 || cs[0].(map[string]any)["emoji"] != "joy" || cs[0].(map[string]any)["count"] != float64(1) ||
		cs[0].(map[string]any)["mine"] != false {
		t.Fatalf("counts = %v", data(t, w))
	}
	if w := call(a.r, "DELETE", path+"joy", "", b.token); w.Code != 204 {
		t.Fatalf("delete: %d %s", w.Code, w.Body.String())
	}
	if w := call(a.r, "PUT", path+"fire", "", b.token); w.Code != 400 || errCode(t, w) != "VALIDATION_FAILED" {
		t.Fatalf("bad emoji: %d %s", w.Code, w.Body.String())
	}
	stranger := a.onboarded(t, "c@local", "18_plus")
	if w := call(a.r, "PUT", path+"joy", "", stranger.token); w.Code != 404 || errCode(t, w) != "ROOM_NOT_FOUND" {
		t.Fatalf("stranger: %d %s", w.Code, w.Body.String())
	}
	w = call(a.r, "PUT", msgPath(owner.roomID)+"/00000000-0000-0000-0000-000000000000/reactions/joy", "", b.token)
	if w.Code != 404 || errCode(t, w) != "MESSAGE_NOT_FOUND" {
		t.Fatalf("missing: %d %s", w.Code, w.Body.String())
	}
	w = call(a.r, "GET", "/api/v1/rooms/"+owner.roomID+"/reactions", "", owner.token)
	if w.Code != 200 || len(data(t, w)) != 0 {
		t.Fatalf("no ids: %d %s", w.Code, w.Body.String())
	}
}

// Reading counts does not use up the allowance for tapping emojis.
func TestReactionHandler_CountsHaveTheirOwnLimit(t *testing.T) {
	a := newApp(t, nil)
	owner := a.onboarded(t, "a@local", "18_plus")
	for i := 0; i < 61; i++ {
		if w := call(a.r, "GET", "/api/v1/rooms/"+owner.roomID+"/reactions", "", owner.token); w.Code != 200 {
			t.Fatalf("GET %d: %d", i, w.Code)
		}
	}
	w := call(a.r, "POST", msgPath(owner.roomID),
		sendBody(map[string]any{"client_msg_id": "n-1", "kind": "text", "text": "hi"}), owner.token)
	notice := data(t, w)["id"].(string)
	if w := call(a.r, "PUT", msgPath(owner.roomID)+"/"+notice+"/reactions/joy", "", owner.token); w.Code != 204 {
		t.Fatalf("PUT after many GETs: %d", w.Code)
	}
}
