package service

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/repository"
)

// Language detection spec 6.3: PATCH /me changes native_lang at most once
// per NATIVE_LANG_CHANGE_DAYS; the onboarding choice does not count.

type langEnv struct {
	*joinEnv
	svc *UserService
	at  time.Time
}

func newLangEnv(t *testing.T, days int) *langEnv {
	t.Helper()
	je := newJoinEnv(t)
	e := &langEnv{joinEnv: je, at: je.now}
	pool := je.pool
	e.svc = NewUserService(repository.NewUserRepo(pool), repository.NewRoomRepo(pool), repository.NewRoomMemberRepo(pool),
		repository.NewInviteCodeRepo(pool), je.txm, 7, func() time.Time { return e.at }).WithNativeLangCooldown(days)
	return e
}

func (e *langEnv) onboarded(t *testing.T, email string) string {
	t.Helper()
	id := e.bareUser(t, email)
	if _, err := e.svc.Onboard(bg, id, valid()); err != nil { // valid() is ja
		t.Fatal(err)
	}
	return id
}

func TestChangeNativeLang(t *testing.T) {
	e := newLangEnv(t, 30)
	id := e.onboarded(t, "lang@example.com")

	p, err := e.svc.ChangeNativeLang(bg, id, "ko")
	if err != nil {
		t.Fatalf("first change: %v", err)
	}
	next := e.at.Add(30 * 24 * time.Hour)
	if p.NativeLang == nil || *p.NativeLang != "ko" || p.NativeLangNextChangeAt == nil || !p.NativeLangNextChangeAt.Equal(next) {
		t.Fatalf("profile %+v", p)
	}

	// The same language is a no-op, not a change and not refused.
	e.at = e.at.Add(time.Hour)
	if p, err = e.svc.ChangeNativeLang(bg, id, "ko"); err != nil || !p.NativeLangNextChangeAt.Equal(next) {
		t.Fatalf("same language: %+v %v", p, err)
	}

	_, err = e.svc.ChangeNativeLang(bg, id, "en")
	var cd *NativeLangCooldownError
	if !errors.Is(err, ErrNativeLangCooldown) || !errors.As(err, &cd) || !cd.Next.Equal(next) {
		t.Fatalf("within cooldown: %v", err)
	}

	_, err = e.svc.ChangeNativeLang(bg, id, "fr")
	wantFields(t, err, "native_lang")

	e.at = e.joinEnv.now.Add(31 * 24 * time.Hour)
	if p, err = e.svc.ChangeNativeLang(bg, id, "en"); err != nil || *p.NativeLang != "en" {
		t.Fatalf("after cooldown: %+v %v", p, err)
	}
}

func TestChangeNativeLang_ZeroDays(t *testing.T) {
	e := newLangEnv(t, 0)
	id := e.onboarded(t, "zero@example.com")
	for _, l := range []string{"ko", "en", "zh-Hant"} {
		p, err := e.svc.ChangeNativeLang(bg, id, l)
		if err != nil || *p.NativeLang != l || p.NativeLangNextChangeAt != nil {
			t.Fatalf("%s: %+v %v", l, p, err)
		}
	}
}

func TestMeIncludesNextChangeAt(t *testing.T) {
	e := newLangEnv(t, 30)
	id := e.onboarded(t, "me@example.com")
	if p, err := e.svc.Me(bg, id); err != nil || p.NativeLangNextChangeAt != nil {
		t.Fatalf("never changed: %+v %v", p, err)
	}
	if _, err := e.svc.ChangeNativeLang(bg, id, "ko"); err != nil {
		t.Fatal(err)
	}
	if p, err := e.svc.Me(bg, id); err != nil || p.NativeLangNextChangeAt == nil {
		t.Fatalf("in cooldown: %+v %v", p, err)
	}
	e.at = e.at.Add(30 * 24 * time.Hour)
	if p, err := e.svc.Me(bg, id); err != nil || p.NativeLangNextChangeAt != nil {
		t.Fatalf("cooldown over: %+v %v", p, err)
	}
}

func TestChangeNativeLangConcurrentSecondGetsCooldown(t *testing.T) {
	e := newLangEnv(t, 30)
	id := e.onboarded(t, "race@example.com")
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, l := range []string{"ko", "en"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = e.svc.ChangeNativeLang(bg, id, l)
		}()
	}
	wg.Wait()
	ok, cool := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, ErrNativeLangCooldown):
			cool++
		default:
			t.Fatalf("unexpected: %v", err)
		}
	}
	if ok != 1 || cool != 1 {
		t.Fatalf("ok=%d cooldown=%d, want 1 and 1", ok, cool)
	}
}
