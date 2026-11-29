package handler_test

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func getWithETag(a *app, path, token, etag string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	w := httptest.NewRecorder()
	a.r.ServeHTTP(w, req)
	return w
}

func TestWidgetRoute(t *testing.T) {
	a := newApp(t, nil)
	host := a.onboarded(t, "wr-host@local", "18_plus")
	me := a.onboarded(t, "wr-me@local", "18_plus")
	if w := a.join(me, host.code); w.Code != 200 {
		t.Fatalf("join %d %s", w.Code, w.Body.String())
	}
	w := getWithETag(a, "/api/v1/widget/snapshot", me.token, "")
	etag := w.Header().Get("ETag")
	if w.Code != 200 || !strings.HasPrefix(etag, `W/"`) {
		t.Fatalf("first: %d etag %q %s", w.Code, etag, w.Body.String())
	}
	rooms := asMap(t, w)["data"].(map[string]any)["rooms"].([]any)
	if len(rooms) != 2 {
		t.Fatalf("rooms %v", rooms)
	}
	// generated_at moves on, the content does not: same ETag, 304 without a body.
	w = getWithETag(a, "/api/v1/widget/snapshot", me.token, etag)
	if w.Code != 304 || w.Body.Len() != 0 || w.Header().Get("ETag") != etag {
		t.Fatalf("revalidate: %d %q %q", w.Code, w.Header().Get("ETag"), w.Body.String())
	}
	a.exec(t, `update users set nickname='Renamed' where id=$1`, host.id)
	w = getWithETag(a, "/api/v1/widget/snapshot", me.token, etag)
	if w.Code != 200 || w.Header().Get("ETag") == etag {
		t.Fatalf("after change: %d %q", w.Code, w.Header().Get("ETag"))
	}
	if w := call(a.r, "GET", "/api/v1/widget/snapshot", "", ""); w.Code != 401 {
		t.Fatalf("no token: %d", w.Code)
	}
}

func TestWidgetRoute_RateLimited(t *testing.T) {
	a := newApp(t, nil)
	m := a.onboarded(t, "wr-rl@local", "18_plus")
	for i := 1; i <= 30; i++ {
		if w := call(a.r, "GET", "/api/v1/widget/snapshot", "", m.token); w.Code != 200 {
			t.Fatalf("call %d: %d", i, w.Code)
		}
	}
	if w := call(a.r, "GET", "/api/v1/widget/snapshot", "", m.token); w.Code != 429 {
		t.Fatalf("31st: %d", w.Code)
	}
}

func TestShareCardRoute(t *testing.T) {
	a := newApp(t, nil)
	owner := a.onboarded(t, "sr-o@local", "18_plus")
	other := a.onboarded(t, "sr-x@local", "18_plus")
	code := a.extraCode(t, owner, "SHARE234")
	w := call(a.r, "GET", "/api/v1/codes/"+code+"/share-card", "", owner.token)
	if w.Code != 200 {
		t.Fatalf("owner: %d %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, k := range []string{`"user_id"`, `"nickname"`} {
		if strings.Contains(body, k) {
			t.Fatalf("share card leaks %s: %s", k, body)
		}
	}
	d := asMap(t, w)["data"].(map[string]any)
	if d["code"] != code || d["status"] != "unused" || d["member_count"].(float64) != 1 {
		t.Fatalf("card %v", d)
	}
	w = call(a.r, "GET", "/api/v1/codes/"+code+"/share-card", "", other.token)
	if w.Code != 404 || errCode(t, w) != "CODE_NOT_FOUND" {
		t.Fatalf("other: %d %s", w.Code, w.Body.String())
	}
	for i := 2; i <= 30; i++ {
		call(a.r, "GET", "/api/v1/codes/"+code+"/share-card", "", owner.token)
	}
	if w := call(a.r, "GET", "/api/v1/codes/"+code+"/share-card", "", owner.token); w.Code != 429 {
		t.Fatalf("31st: %d", w.Code)
	}
}
