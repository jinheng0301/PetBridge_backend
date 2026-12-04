package handler_test

import (
	"testing"
	"time"
)

// Language detection spec 6.3: PATCH /me.
func TestPatchMe_NativeLang(t *testing.T) {
	r, _ := newRouter(t)
	tok, _ := devLogin(t, r, "patch@local")
	call(r, "POST", "/api/v1/me/onboarding", onboardBody, tok)

	if w := call(r, "PATCH", "/api/v1/me", `{"native_lang":"ko"}`, ""); w.Code != 401 {
		t.Fatalf("no token: %d", w.Code)
	}

	w := call(r, "PATCH", "/api/v1/me", `{"native_lang":"ko"}`, tok)
	if w.Code != 200 {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
	d := asMap(t, w)["data"].(map[string]any)
	next, _ := d["native_lang_next_change_at"].(string)
	if d["native_lang"] != "ko" {
		t.Fatalf("data %v", d)
	}
	if _, err := time.Parse(time.RFC3339, next); err != nil {
		t.Fatalf("native_lang_next_change_at %q: %v", next, err)
	}
	me := asMap(t, call(r, "GET", "/api/v1/me", "", tok))["data"].(map[string]any)
	if me["native_lang"] != "ko" || me["native_lang_next_change_at"] != next {
		t.Fatalf("GET /me after: %v", me)
	}

	w = call(r, "PATCH", "/api/v1/me", `{"native_lang":"en"}`, tok)
	e, _ := asMap(t, w)["error"].(map[string]any)
	det, _ := e["details"].(map[string]any)
	if w.Code != 409 || e["code"] != "NATIVE_LANG_COOLDOWN" || det["next_change_at"] != next {
		t.Fatalf("cooldown: %d %s", w.Code, w.Body.String())
	}

	for _, body := range []string{`{"nickname":"x"}`, `{"native_lang":"fr"}`, `{}`, `{"native_lang":"ko","nickname":"x"}`} {
		w = call(r, "PATCH", "/api/v1/me", body, tok)
		e, _ = asMap(t, w)["error"].(map[string]any)
		if w.Code != 400 || e["code"] != "VALIDATION_FAILED" {
			t.Errorf("%s: %d %s", body, w.Code, w.Body.String())
		}
	}
}

func TestPatchMe_PendingBlocked(t *testing.T) {
	r, _ := newRouter(t)
	tok, _ := devLogin(t, r, "patchpend@local")
	call(r, "POST", "/api/v1/me/onboarding", onboardBody, tok)
	call(r, "DELETE", "/api/v1/me", "", tok)
	w := call(r, "PATCH", "/api/v1/me", `{"native_lang":"ko"}`, tok)
	e, _ := asMap(t, w)["error"].(map[string]any)
	if w.Code != 403 || e["code"] != "ACCOUNT_PENDING_DELETION" {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}
