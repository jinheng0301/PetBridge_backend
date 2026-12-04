package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
)

// DefaultNativeLangChangeDays is NATIVE_LANG_CHANGE_DAYS's default.
const DefaultNativeLangChangeDays = 30

// ErrNativeLangCooldown: native_lang changed less than the cooldown ago
// (language detection spec 6.3). The error is a *NativeLangCooldownError.
var ErrNativeLangCooldown = errors.New("native language changed recently")

// NativeLangCooldownError carries when the change becomes possible again.
type NativeLangCooldownError struct{ Next time.Time }

func (e *NativeLangCooldownError) Error() string        { return ErrNativeLangCooldown.Error() }
func (e *NativeLangCooldownError) Is(target error) bool { return target == ErrNativeLangCooldown }

// WithNativeLangCooldown sets NATIVE_LANG_CHANGE_DAYS; 0 turns the limit off
// (config allows that only with APP_ENV=local).
func (s *UserService) WithNativeLangCooldown(days int) *UserService {
	s.nativeLangDays = days
	return s
}

// nextNativeLangChange is when native_lang may change again, or nil when it
// may change now. The onboarding choice (changed_at nil) does not count.
func (s *UserService) nextNativeLangChange(p model.Profile) *time.Time {
	if p.NativeLangChangedAt == nil || s.nativeLangDays <= 0 {
		return nil
	}
	// Whole seconds, so Profile and the 409 details print the same instant.
	next := p.NativeLangChangedAt.Add(time.Duration(s.nativeLangDays) * 24 * time.Hour).UTC().Truncate(time.Second)
	if !s.now().Before(next) {
		return nil
	}
	return &next
}

// ChangeNativeLang is PATCH /me (spec 6.3). The same language is a no-op;
// a different one within the cooldown is a *NativeLangCooldownError. The row lock
// makes two concurrent changes run one after the other, so the second sees
// the first and is refused. Only messages sent afterwards use the new
// language; existing deliveries keep theirs.
func (s *UserService) ChangeNativeLang(ctx context.Context, userID, lang string) (model.Profile, error) {
	if !nativeLangs[lang] {
		return model.Profile{}, &ValidationError{Fields: []string{"native_lang"}}
	}
	var out model.Profile
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		p, err := s.loadProfile(ctx, userID, true)
		if err != nil {
			return err
		}
		if p.NativeLang != nil && *p.NativeLang == lang {
			out = p
			return nil
		}
		if next := s.nextNativeLangChange(p); next != nil {
			return &NativeLangCooldownError{Next: *next}
		}
		if err := s.users.SetNativeLang(ctx, userID, lang, s.now()); err != nil {
			return fmt.Errorf("set native lang: %w", err)
		}
		out, err = s.loadProfile(ctx, userID, false)
		return err
	})
	if err != nil {
		return model.Profile{}, err
	}
	out.NativeLangNextChangeAt = s.nextNativeLangChange(out)
	return out, nil
}
