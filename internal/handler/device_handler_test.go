package handler_test

import "testing"

const deviceBody = `{"install_id":"i1","platform":"android","push_token":"t1","locale":"ja","widget_installed":false}`

func TestDeviceRoute(t *testing.T) {
	a := newApp(t, nil)
	m := a.onboarded(t, "dev-a@local", "18_plus")
	if w := call(a.r, "PUT", "/api/v1/devices/current", deviceBody, m.token); w.Code != 204 || w.Body.Len() != 0 {
		t.Fatalf("register: %d %s", w.Code, w.Body.String())
	}
	var token string
	if err := a.pool.QueryRow(bg, `select push_token from devices where user_id=$1`, m.id).Scan(&token); err != nil || token != "t1" {
		t.Fatalf("stored %q %v", token, err)
	}
	// Login is enough: a user who has not onboarded can register.
	b := a.bare(t, "dev-b@local")
	if w := call(a.r, "PUT", "/api/v1/devices/current", `{"install_id":"i2","platform":"android","push_token":null}`, b.token); w.Code != 204 {
		t.Fatalf("bare user: %d %s", w.Code, w.Body.String())
	}
	if w := call(a.r, "PUT", "/api/v1/devices/current", deviceBody, ""); w.Code != 401 {
		t.Fatalf("no token: %d", w.Code)
	}
	for _, body := range []string{`not json`, `{"install_id":"","platform":"android"}`, `{"install_id":"i1","platform":"web"}`} {
		w := call(a.r, "PUT", "/api/v1/devices/current", body, m.token)
		if w.Code != 400 || errCode(t, w) != "VALIDATION_FAILED" {
			t.Fatalf("%s: %d %s", body, w.Code, w.Body.String())
		}
	}
}

func TestDeviceRoute_RateLimited(t *testing.T) {
	a := newApp(t, nil)
	m := a.onboarded(t, "dev-rl@local", "18_plus")
	for i := 1; i <= 10; i++ {
		if w := call(a.r, "PUT", "/api/v1/devices/current", deviceBody, m.token); w.Code != 204 {
			t.Fatalf("call %d: %d", i, w.Code)
		}
	}
	if w := call(a.r, "PUT", "/api/v1/devices/current", deviceBody, m.token); w.Code != 429 {
		t.Fatalf("11th: %d", w.Code)
	}
}
