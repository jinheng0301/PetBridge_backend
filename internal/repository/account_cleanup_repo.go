package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// AccountCleanupRepo removes what ties an account to its sign-ins and devices
// (B7b spec 5.1, 9).
type AccountCleanupRepo struct{ pool *pgxpool.Pool }

func NewAccountCleanupRepo(pool *pgxpool.Pool) *AccountCleanupRepo {
	return &AccountCleanupRepo{pool: pool}
}

// RevokeAllTokens revokes every live refresh token of the user.
func (r *AccountCleanupRepo) RevokeAllTokens(ctx context.Context, userID string, now time.Time) error {
	_, err := conn(ctx, r.pool).Exec(ctx,
		`update refresh_tokens set revoked_at=$2 where user_id=$1 and revoked_at is null`, userID, now)
	return err
}

// DeleteDevices removes the user's device registrations, so pushes stop.
func (r *AccountCleanupRepo) DeleteDevices(ctx context.Context, userID string) error {
	_, err := conn(ctx, r.pool).Exec(ctx, `delete from devices where user_id=$1`, userID)
	return err
}

// DeleteIdentities removes the sign-ins, so the same Google account later
// signs up as a new user.
func (r *AccountCleanupRepo) DeleteIdentities(ctx context.Context, userID string) error {
	_, err := conn(ctx, r.pool).Exec(ctx, `delete from auth_identities where user_id=$1`, userID)
	return err
}

// DeleteTokens removes every refresh token row of the user.
func (r *AccountCleanupRepo) DeleteTokens(ctx context.Context, userID string) error {
	_, err := conn(ctx, r.pool).Exec(ctx, `delete from refresh_tokens where user_id=$1`, userID)
	return err
}

// DeleteBlocks removes the user's blocks in both directions.
func (r *AccountCleanupRepo) DeleteBlocks(ctx context.Context, userID string) error {
	_, err := conn(ctx, r.pool).Exec(ctx, `delete from blocks where blocker_id=$1 or blocked_id=$1`, userID)
	return err
}
