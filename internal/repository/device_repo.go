package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
)

// MaxDevicesPerUser is how many installations one account keeps. Registering
// another drops the least recently updated ones: install ids are chosen by
// the client, and the worker sends to every device in turn, so one account
// must not grow a long list.
const MaxDevicesPerUser = 10

// DeviceRepo stores the installations that receive pushes (B7a spec 5).
type DeviceRepo struct{ pool *pgxpool.Pool }

func NewDeviceRepo(pool *pgxpool.Pool) *DeviceRepo { return &DeviceRepo{pool: pool} }

// Register records d for userID in one transaction (a savepoint inside an
// outer one): another account's row for the same installation goes, the
// token leaves every other row, then (user, install) is upserted and the
// user's rows beyond MaxDevicesPerUser, oldest first, are deleted.
func (r *DeviceRepo) Register(ctx context.Context, userID string, d model.DeviceRegistration, now time.Time) error {
	fn := func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `delete from devices where user_id <> $1 and install_id = $2`, userID, d.InstallID); err != nil {
			return err
		}
		if d.PushToken != nil {
			if _, err := tx.Exec(ctx, `delete from devices where push_token = $1 and not (user_id = $2 and install_id = $3)`,
				*d.PushToken, userID, d.InstallID); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `insert into devices(user_id, install_id, platform, push_token, locale, widget_installed, last_seen_at, updated_at)
			values($1, $2, $3, $4, $5, $6, $7, $7)
			on conflict (user_id, install_id) do update set platform = excluded.platform, push_token = excluded.push_token,
				locale = excluded.locale, widget_installed = excluded.widget_installed,
				last_seen_at = excluded.last_seen_at, updated_at = excluded.updated_at`,
			userID, d.InstallID, d.Platform, d.PushToken, d.Locale, d.WidgetInstalled, now)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `delete from devices where id in (
			select id from devices where user_id = $1 and install_id <> $2
			order by updated_at desc, id desc offset $3)`, userID, d.InstallID, MaxDevicesPerUser-1)
		return err
	}
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return pgx.BeginFunc(ctx, tx, fn)
	}
	return pgx.BeginFunc(ctx, r.pool, fn)
}

// ForPush lists the user's devices that have a push token. Never nil.
func (r *DeviceRepo) ForPush(ctx context.Context, userID string) ([]model.Device, error) {
	return r.list(ctx, `select id::text, push_token, locale, widget_installed from devices
		where user_id = $1 and push_token is not null order by updated_at`, userID)
}

// ForWidget lists the user's devices that have a push token and an installed Widget. Never nil.
func (r *DeviceRepo) ForWidget(ctx context.Context, userID string) ([]model.Device, error) {
	return r.list(ctx, `select id::text, push_token, locale, widget_installed from devices
		where user_id = $1 and push_token is not null and widget_installed order by updated_at`, userID)
}

func (r *DeviceRepo) list(ctx context.Context, q, userID string) ([]model.Device, error) {
	if !uuidRE.MatchString(userID) {
		return []model.Device{}, nil
	}
	rows, err := conn(ctx, r.pool).Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Device, error) {
		var d model.Device
		err := row.Scan(&d.ID, &d.PushToken, &d.Locale, &d.WidgetInstalled)
		return d, err
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		out = []model.Device{}
	}
	return out, nil
}

// DropToken forgets a token FCM reported as no longer valid.
func (r *DeviceRepo) DropToken(ctx context.Context, token string) error {
	_, err := conn(ctx, r.pool).Exec(ctx, `update devices set push_token = null where push_token = $1`, token)
	return err
}

// ReleaseInstall removes every other account's registration of installID, so
// a phone someone else now logs in on stops getting their notifications.
func (r *DeviceRepo) ReleaseInstall(ctx context.Context, userID, installID string) error {
	if !uuidRE.MatchString(userID) {
		return nil
	}
	_, err := conn(ctx, r.pool).Exec(ctx, `delete from devices where install_id = $2 and user_id <> $1`, userID, installID)
	return err
}

// ClearToken stops pushes to one installation of the user (logout).
func (r *DeviceRepo) ClearToken(ctx context.Context, userID, installID string) error {
	if !uuidRE.MatchString(userID) {
		return nil
	}
	_, err := conn(ctx, r.pool).Exec(ctx,
		`update devices set push_token = null where user_id = $1 and install_id = $2`, userID, installID)
	return err
}
