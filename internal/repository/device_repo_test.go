package repository_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/db/dbtest"
	"github.com/jinheng0301/petbridge/internal/repository"
	"github.com/jinheng0301/petbridge/internal/service"
)

var _ service.DeviceStore = (*repository.DeviceRepo)(nil)

func str(s string) *string { return &s }

func reg(install string, token *string) model.DeviceRegistration {
	return model.DeviceRegistration{InstallID: install, Platform: "android", PushToken: token}
}

func deviceRows(t *testing.T, p *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := p.QueryRow(bg, `select count(*) from devices`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRegisterDevice_Upsert(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewDeviceRepo(p)
	u := mkUser(t, p)
	t0 := time.Date(2026, 11, 29, 1, 0, 0, 0, time.UTC)
	if err := r.Register(bg, u, model.DeviceRegistration{InstallID: "i1", Platform: "android", PushToken: str("t1"), Locale: str("ja")}, t0); err != nil {
		t.Fatal(err)
	}
	t1 := t0.Add(time.Hour)
	if err := r.Register(bg, u, model.DeviceRegistration{InstallID: "i1", Platform: "android", PushToken: str("t2"), Locale: str("ko"), WidgetInstalled: true}, t1); err != nil {
		t.Fatal(err)
	}
	if n := deviceRows(t, p); n != 1 {
		t.Fatalf("rows %d", n)
	}
	var token, locale string
	var widget bool
	var updated, seen time.Time
	if err := p.QueryRow(bg, `select push_token, locale, widget_installed, updated_at, last_seen_at from devices`).
		Scan(&token, &locale, &widget, &updated, &seen); err != nil {
		t.Fatal(err)
	}
	if token != "t2" || locale != "ko" || !widget || !updated.Equal(t1) || !seen.Equal(t1) {
		t.Fatalf("got %s %s %v %v %v", token, locale, widget, updated, seen)
	}
}

func TestRegisterDevice_TokenMovesToNewUser(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewDeviceRepo(p)
	a, b := mkUser(t, p), mkUser(t, p)
	now := time.Now()
	if err := r.Register(bg, a, reg("ia", str("t1")), now); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(bg, b, reg("ib", str("t1")), now); err != nil {
		t.Fatal(err)
	}
	if ds, err := r.ForPush(bg, a); err != nil || len(ds) != 0 {
		t.Fatalf("a still has %v %v", ds, err)
	}
	if n := deviceRows(t, p); n != 1 {
		t.Fatalf("rows %d, a's row should be gone", n)
	}
	if ds, _ := r.ForPush(bg, b); len(ds) != 1 || ds[0].PushToken != "t1" {
		t.Fatalf("b %v", ds)
	}
}

func TestRegisterDevice_SameInstallOtherUser(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewDeviceRepo(p)
	a, b := mkUser(t, p), mkUser(t, p)
	now := time.Now()
	if err := r.Register(bg, a, reg("i1", str("t1")), now); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(bg, b, reg("i1", nil), now); err != nil {
		t.Fatal(err)
	}
	if ds, _ := r.ForPush(bg, a); len(ds) != 0 {
		t.Fatalf("a still reachable: %v", ds)
	}
	var owner string
	if err := p.QueryRow(bg, `select user_id::text from devices where install_id='i1'`).Scan(&owner); err != nil || owner != b {
		t.Fatalf("owner %s %v", owner, err)
	}
}

func TestRegisterDevice_SameUserNewInstallSameToken(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewDeviceRepo(p)
	a := mkUser(t, p)
	now := time.Now()
	if err := r.Register(bg, a, reg("i1", str("t1")), now); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(bg, a, reg("i2", str("t1")), now); err != nil {
		t.Fatal(err)
	}
	var install string
	if err := p.QueryRow(bg, `select install_id from devices where push_token='t1'`).Scan(&install); err != nil || install != "i2" {
		t.Fatalf("token on %s %v", install, err)
	}
	if n := deviceRows(t, p); n != 1 {
		t.Fatalf("rows %d", n)
	}
}

func TestDeviceRepo_ForPushAndWidget(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewDeviceRepo(p)
	a := mkUser(t, p)
	now := time.Now()
	if err := r.Register(bg, a, reg("i1", nil), now); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(bg, a, model.DeviceRegistration{InstallID: "i2", Platform: "android", PushToken: str("t2"), Locale: str("ja")}, now); err != nil {
		t.Fatal(err)
	}
	ds, err := r.ForPush(bg, a)
	if err != nil || len(ds) != 1 || ds[0].PushToken != "t2" || ds[0].Locale == nil || *ds[0].Locale != "ja" || ds[0].WidgetInstalled {
		t.Fatalf("ForPush %+v %v", ds, err)
	}
	if ws, err := r.ForWidget(bg, a); err != nil || ws == nil || len(ws) != 0 {
		t.Fatalf("ForWidget %v %v", ws, err)
	}
	if err := r.Register(bg, a, model.DeviceRegistration{InstallID: "i2", Platform: "android", PushToken: str("t2"), WidgetInstalled: true}, now); err != nil {
		t.Fatal(err)
	}
	if ws, _ := r.ForWidget(bg, a); len(ws) != 1 {
		t.Fatalf("ForWidget after install %v", ws)
	}
	if err := r.DropToken(bg, "t2"); err != nil {
		t.Fatal(err)
	}
	if ds, _ := r.ForPush(bg, a); ds == nil || len(ds) != 0 {
		t.Fatalf("after drop %v", ds)
	}
}

func TestDeviceRepo_ClearToken(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewDeviceRepo(p)
	a := mkUser(t, p)
	now := time.Now()
	_ = r.Register(bg, a, reg("i1", str("t1")), now)
	_ = r.Register(bg, a, reg("i2", str("t2")), now)
	if err := r.ClearToken(bg, a, "i1"); err != nil {
		t.Fatal(err)
	}
	ds, _ := r.ForPush(bg, a)
	if len(ds) != 1 || ds[0].PushToken != "t2" {
		t.Fatalf("%v", ds)
	}
}

func TestOwnerOfHash(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewRefreshTokenRepo(p)
	u := mkUser(t, p)
	exp := time.Now().Add(time.Hour)
	if _, err := r.Insert(bg, u, "h1", "i1", exp, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Insert(bg, u, "h2", "", exp, nil); err != nil {
		t.Fatal(err)
	}
	got, dev, err := r.OwnerOfHash(bg, "h1")
	if err != nil || got != u || dev == nil || *dev != "i1" {
		t.Fatalf("h1: %s %v %v", got, dev, err)
	}
	if _, dev, err := r.OwnerOfHash(bg, "h2"); err != nil || dev != nil {
		t.Fatalf("h2: %v %v", dev, err)
	}
	if _, _, err := r.OwnerOfHash(bg, "nope"); err != model.ErrNotFound {
		t.Fatalf("unknown: %v", err)
	}
}

// Past MaxDevicesPerUser the least recently updated rows go; the one just
// registered always stays, and other users are untouched.
func TestRegisterDevice_KeepsNewestPerUser(t *testing.T) {
	p := dbtest.Reset(t)
	r := repository.NewDeviceRepo(p)
	u, other := mkUser(t, p), mkUser(t, p)
	t0 := time.Date(2026, 12, 1, 1, 0, 0, 0, time.UTC)
	if err := r.Register(bg, other, reg("o1", str("ot1")), t0); err != nil {
		t.Fatal(err)
	}
	n := repository.MaxDevicesPerUser + 3
	for i := 0; i < n; i++ {
		install := "i" + string(rune('a'+i))
		if err := r.Register(bg, u, reg(install, str("t"+install)), t0.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	// A registration with an older clock than the rest still keeps itself.
	if err := r.Register(bg, u, reg("late", str("tlate")), t0.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	var kept []string
	rows, err := p.Query(bg, `select install_id from devices where user_id=$1 order by updated_at desc`, u)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var s string
		rows.Scan(&s)
		kept = append(kept, s)
	}
	if len(kept) != repository.MaxDevicesPerUser {
		t.Fatalf("kept %d: %v", len(kept), kept)
	}
	want := map[string]bool{"late": true}
	for i := n - repository.MaxDevicesPerUser + 1; i < n; i++ {
		want["i"+string(rune('a'+i))] = true
	}
	for _, k := range kept {
		if !want[k] {
			t.Fatalf("kept %v, want the newest %d plus late", kept, repository.MaxDevicesPerUser-1)
		}
	}
	var others int
	p.QueryRow(bg, `select count(*) from devices where user_id=$1`, other).Scan(&others)
	if others != 1 {
		t.Fatalf("other user rows %d", others)
	}
}
