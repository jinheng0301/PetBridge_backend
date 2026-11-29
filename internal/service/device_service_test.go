package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/repository"
)

// recordingDevices records what DeviceService hands to the store.
type recordingDevices struct {
	DeviceStore
	got []model.DeviceRegistration
}

func (r *recordingDevices) Register(_ context.Context, _ string, d model.DeviceRegistration, _ time.Time) error {
	r.got = append(r.got, d)
	return nil
}

func TestDeviceService_Validation(t *testing.T) {
	store := &recordingDevices{}
	svc := NewDeviceService(store, time.Now)
	ok := func() model.DeviceRegistration {
		return model.DeviceRegistration{InstallID: "i1", Platform: "android", PushToken: strp("t")}
	}
	cases := []struct {
		name  string
		mut   func(*model.DeviceRegistration)
		field string
	}{
		{"empty install", func(d *model.DeviceRegistration) { d.InstallID = "" }, "install_id"},
		{"long install", func(d *model.DeviceRegistration) { d.InstallID = strings.Repeat("a", 129) }, "install_id"},
		{"platform", func(d *model.DeviceRegistration) { d.Platform = "web" }, "platform"},
		{"long token", func(d *model.DeviceRegistration) { d.PushToken = strp(strings.Repeat("a", 4097)) }, "push_token"},
	}
	for _, c := range cases {
		d := ok()
		c.mut(&d)
		var ve *ValidationError
		if err := svc.Register(bg, "u", d); !errors.As(err, &ve) || !slices.Contains(ve.Fields, c.field) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if len(store.got) != 0 {
		t.Fatalf("invalid input reached the store: %v", store.got)
	}
	// Boundaries are accepted; an unknown locale is dropped; an empty token means none.
	d := ok()
	d.InstallID, d.PushToken, d.Locale = strings.Repeat("a", 128), strp(strings.Repeat("a", 4096)), strp("fr")
	if err := svc.Register(bg, "u", d); err != nil {
		t.Fatal(err)
	}
	if store.got[0].Locale != nil {
		t.Fatalf("locale fr should be stored as null, got %v", *store.got[0].Locale)
	}
	d = ok()
	d.PushToken, d.Locale = strp(""), strp("zh-Hant")
	if err := svc.Register(bg, "u", d); err != nil {
		t.Fatal(err)
	}
	if store.got[1].PushToken != nil || *store.got[1].Locale != "zh-Hant" {
		t.Fatalf("got %+v", store.got[1])
	}
}

// failingClear makes ClearToken fail.
type failingClear struct{ DeviceStore }

func (failingClear) ClearToken(context.Context, string, string) error { return errors.New("db down") }

func TestLogout_ClearsDeviceToken(t *testing.T) {
	svc, pool, _ := setupAuth(t)
	devices := repository.NewDeviceRepo(pool)
	svc.WithDevices(devices)
	r, _ := svc.LoginWithIdentity(bg, "dev", "a@local", "i1")
	now := time.Now()
	_ = devices.Register(bg, r.UserID, model.DeviceRegistration{InstallID: "i1", Platform: "android", PushToken: strp("t1")}, now)
	_ = devices.Register(bg, r.UserID, model.DeviceRegistration{InstallID: "i2", Platform: "android", PushToken: strp("t2")}, now)
	if err := svc.Logout(bg, r.RefreshToken); err != nil {
		t.Fatal(err)
	}
	ds, _ := devices.ForPush(bg, r.UserID)
	if len(ds) != 1 || ds[0].PushToken != "t2" {
		t.Fatalf("after logout %v", ds)
	}

	// No device id at login: logout still works.
	r2, _ := svc.LoginWithIdentity(bg, "dev", "b@local", "")
	if err := svc.Logout(bg, r2.RefreshToken); err != nil {
		t.Fatal(err)
	}

	// Clearing fails: logout still succeeds and the family is revoked.
	svc.WithDevices(failingClear{devices})
	r3, _ := svc.LoginWithIdentity(bg, "dev", "c@local", "i3")
	if err := svc.Logout(bg, r3.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Refresh(bg, r3.RefreshToken); err == nil {
		t.Fatal("token must be revoked")
	}
}

func TestRefreshReplay_KeepsDeviceToken(t *testing.T) {
	svc, pool, c := setupAuth(t)
	devices := repository.NewDeviceRepo(pool)
	svc.WithDevices(devices)
	r, _ := svc.LoginWithIdentity(bg, "dev", "a@local", "i1")
	_ = devices.Register(bg, r.UserID, model.DeviceRegistration{InstallID: "i1", Platform: "android", PushToken: strp("t1")}, time.Now())
	if _, err := svc.Refresh(bg, r.RefreshToken); err != nil {
		t.Fatal(err)
	}
	c.advance(RefreshReuseGrace + time.Second)
	if _, err := svc.Refresh(bg, r.RefreshToken); !errors.Is(err, ErrRefreshReused) {
		t.Fatalf("replay %v", err)
	}
	if ds, _ := devices.ForPush(bg, r.UserID); len(ds) != 1 {
		t.Fatalf("device token cleared by replay: %v", ds)
	}
}

func TestLogin_ReleasesInstallFromOtherAccount(t *testing.T) {
	svc, pool, _ := setupAuth(t)
	devices := repository.NewDeviceRepo(pool)
	svc.WithDevices(devices)
	a, _ := svc.LoginWithIdentity(bg, "dev", "a@local", "phone-1")
	_ = devices.Register(bg, a.UserID, model.DeviceRegistration{InstallID: "phone-1", Platform: "android", PushToken: strp("t1")}, time.Now())
	_ = devices.Register(bg, a.UserID, model.DeviceRegistration{InstallID: "tablet", Platform: "android", PushToken: strp("t2")}, time.Now())
	// b logs in on the same phone and never registers it.
	if _, err := svc.LoginWithIdentity(bg, "dev", "b@local", "phone-1"); err != nil {
		t.Fatal(err)
	}
	ds, _ := devices.ForPush(bg, a.UserID)
	if len(ds) != 1 || ds[0].PushToken != "t2" {
		t.Fatalf("a still reachable on the shared phone: %v", ds)
	}
	// Logging in again on one's own phone keeps one's own registration.
	if _, err := svc.LoginWithIdentity(bg, "dev", "a@local", "tablet"); err != nil {
		t.Fatal(err)
	}
	if ds, _ := devices.ForPush(bg, a.UserID); len(ds) != 1 {
		t.Fatalf("own re-login dropped the device: %v", ds)
	}
}
