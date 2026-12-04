package repository

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
)

var uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

const profileCols = `id::text, nickname, native_lang, mbti, pet_type, age_band, tz, onboarded_at is not null, status, delete_after, native_lang_changed_at`

type UserRepo struct{ pool *pgxpool.Pool }

func NewUserRepo(pool *pgxpool.Pool) *UserRepo { return &UserRepo{pool: pool} }

// CreateEmpty inserts a bare users row (login only creates this; profile
// comes from onboarding).
func (r *UserRepo) CreateEmpty(ctx context.Context) (string, error) {
	var id string
	err := conn(ctx, r.pool).QueryRow(ctx, `insert into users default values returning id::text`).Scan(&id)
	return id, err
}

// State returns the account status and whether onboarding is complete. It is
// the cheap lookup the auth middleware runs on every request. A malformed or
// unknown id returns ErrNotFound (no cast error, no 500).
func (r *UserRepo) State(ctx context.Context, userID string) (status string, onboarded bool, err error) {
	if !uuidRE.MatchString(userID) {
		return "", false, model.ErrNotFound
	}
	err = conn(ctx, r.pool).QueryRow(ctx, `select status, onboarded_at is not null from users where id=$1`, userID).Scan(&status, &onboarded)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, model.ErrNotFound
	}
	return
}

// Account returns the status and deletion deadline the auth middleware checks
// on every request. A malformed or unknown id returns ErrNotFound.
func (r *UserRepo) Account(ctx context.Context, userID string) (model.AccountState, error) {
	if !uuidRE.MatchString(userID) {
		return model.AccountState{}, model.ErrNotFound
	}
	var a model.AccountState
	err := conn(ctx, r.pool).QueryRow(ctx, `select status, delete_after from users where id=$1`, userID).Scan(&a.Status, &a.DeleteAfter)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AccountState{}, model.ErrNotFound
	}
	return a, err
}

// LockAccount reads the status and deadline and locks the row (FOR NO KEY
// UPDATE, as LoadProfile, so foreign-key checks are not blocked). Call it in a
// transaction.
func (r *UserRepo) LockAccount(ctx context.Context, userID string) (model.AccountState, error) {
	if !uuidRE.MatchString(userID) {
		return model.AccountState{}, model.ErrNotFound
	}
	var a model.AccountState
	err := conn(ctx, r.pool).QueryRow(ctx, `select status, delete_after from users where id=$1 for no key update`, userID).
		Scan(&a.Status, &a.DeleteAfter)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AccountState{}, model.ErrNotFound
	}
	return a, err
}

// MarkPendingDeletion starts the grace period.
func (r *UserRepo) MarkPendingDeletion(ctx context.Context, userID string, deleteAfter time.Time) error {
	_, err := conn(ctx, r.pool).Exec(ctx, `update users set status='pending_deletion', delete_after=$2 where id=$1`, userID, deleteAfter)
	return err
}

// ClearPendingDeletion cancels the grace period.
func (r *UserRepo) ClearPendingDeletion(ctx context.Context, userID string) error {
	_, err := conn(ctx, r.pool).Exec(ctx, `update users set status='active', delete_after=null where id=$1`, userID)
	return err
}

// SealDeletion marks the account deleted at the start of the final step;
// delete_after stays set until Scrub, meaning "not finished yet".
func (r *UserRepo) SealDeletion(ctx context.Context, userID string, at time.Time) error {
	_, err := conn(ctx, r.pool).Exec(ctx, `update users set status='deleted', deleted_at=$2 where id=$1`, userID, at)
	return err
}

// Scrub clears the personal profile of a deleted account (B7b spec 9).
func (r *UserRepo) Scrub(ctx context.Context, userID string) error {
	_, err := conn(ctx, r.pool).Exec(ctx, `update users set nickname=null, native_lang=null, mbti=null, pet_type=null,
		age_band=null, tz=null, region=null, mbti_changed_at=null, onboarded_at=null, delete_after=null where id=$1`, userID)
	return err
}

// DueDeletions lists accounts whose grace period is over, and deleted ones a
// previous run did not finish, oldest deadline first.
func (r *UserRepo) DueDeletions(ctx context.Context, now time.Time, limit int) ([]string, error) {
	return r.ids(ctx, `select id::text from users where delete_after is not null
		and ((status='pending_deletion' and delete_after <= $1) or status='deleted')
		order by delete_after limit $2`, now, limit)
}

// InGrace lists accounts still in their grace period.
func (r *UserRepo) InGrace(ctx context.Context, now time.Time) ([]string, error) {
	return r.ids(ctx, `select id::text from users where status='pending_deletion' and delete_after > $1
		order by delete_after`, now)
}

func (r *UserRepo) ids(ctx context.Context, q string, args ...any) ([]string, error) {
	rows, err := conn(ctx, r.pool).Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// LoadProfile returns the profile and the account status. lock adds
// FOR NO KEY UPDATE, which serialises concurrent onboarding and joins of the
// same user. It is not FOR UPDATE: that would also block the FOR KEY SHARE
// lock taken by foreign-key checks on rows referencing this user (e.g.
// invite_edges.inviter_id), so A joining B's room while B joins A's would
// deadlock. A malformed id returns ErrNotFound (keeps the id index usable,
// avoids a cast error).
func (r *UserRepo) LoadProfile(ctx context.Context, userID string, lock bool) (model.Profile, string, error) {
	if !uuidRE.MatchString(userID) {
		return model.Profile{}, "", model.ErrNotFound
	}
	var p model.Profile
	var status string
	sql := `select ` + profileCols + ` from users where id=$1`
	if lock {
		sql += ` for no key update`
	}
	err := conn(ctx, r.pool).QueryRow(ctx, sql, userID).
		Scan(&p.ID, &p.Nickname, &p.NativeLang, &p.MBTI, &p.PetType, &p.AgeBand, &p.TZ, &p.Onboarded, &status, &p.DeleteAfter, &p.NativeLangChangedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Profile{}, "", model.ErrNotFound
	}
	if err != nil {
		return model.Profile{}, "", err
	}
	p.AccountState = status
	return p, status, nil
}

// SetNativeLang changes native_lang and stamps native_lang_changed_at.
func (r *UserRepo) SetNativeLang(ctx context.Context, userID, lang string, at time.Time) error {
	_, err := conn(ctx, r.pool).Exec(ctx, `update users set native_lang=$2, native_lang_changed_at=$3 where id=$1`, userID, lang, at)
	return err
}

// CompleteOnboarding writes the profile columns and marks onboarding done.
func (r *UserRepo) CompleteOnboarding(ctx context.Context, userID string, in model.OnboardingInput, pet string, at time.Time) error {
	_, err := conn(ctx, r.pool).Exec(ctx, `update users set nickname=$2, native_lang=$3, mbti=$4, pet_type=$5, age_band=$6, tz=$7, onboarded_at=$8
		where id=$1`, userID, in.Nickname, in.NativeLang, in.MBTI, pet, in.AgeBand, in.TZ, at)
	return err
}
