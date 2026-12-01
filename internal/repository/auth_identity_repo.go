package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
)

type AuthIdentityRepo struct{ pool *pgxpool.Pool }

func NewAuthIdentityRepo(pool *pgxpool.Pool) *AuthIdentityRepo { return &AuthIdentityRepo{pool: pool} }

// FindUserID returns the user behind (provider, subject), or model.ErrNotFound.
func (r *AuthIdentityRepo) FindUserID(ctx context.Context, provider, subject string) (string, error) {
	var id string
	err := conn(ctx, r.pool).QueryRow(ctx,
		`select user_id::text from auth_identities where provider=$1 and subject=$2`, provider, subject).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", model.ErrNotFound
	}
	return id, err
}

// Create links (provider, subject) to userID. A concurrent first login for the
// same identity returns model.ErrAlreadyExists.
func (r *AuthIdentityRepo) Create(ctx context.Context, provider, subject, userID string) error {
	_, err := conn(ctx, r.pool).Exec(ctx,
		`insert into auth_identities(provider, subject, user_id) values($1,$2,$3)`, provider, subject, userID)
	if IsUniqueViolation(err) {
		return model.ErrAlreadyExists
	}
	return err
}

// SetEmailHash stores the email hash of (provider, subject); "" clears it.
func (r *AuthIdentityRepo) SetEmailHash(ctx context.Context, provider, subject, hash string) error {
	_, err := conn(ctx, r.pool).Exec(ctx,
		`update auth_identities set email_hash = nullif($3, '') where provider=$1 and subject=$2`, provider, subject, hash)
	return err
}

// FindByEmailHash lists the sign-ins of accounts that are not deleted whose
// email hash is hash (B8a spec 5.2), oldest first.
func (r *AuthIdentityRepo) FindByEmailHash(ctx context.Context, hash string) ([]model.IdentityMatch, error) {
	if hash == "" {
		return nil, nil
	}
	rows, err := conn(ctx, r.pool).Query(ctx, `
		select a.user_id::text, a.provider from auth_identities a join users u on u.id = a.user_id
		where a.email_hash = $1 and u.status <> 'deleted' order by a.created_at, a.id`, hash)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.IdentityMatch, error) {
		var m model.IdentityMatch
		err := row.Scan(&m.UserID, &m.Provider)
		return m, err
	})
}
