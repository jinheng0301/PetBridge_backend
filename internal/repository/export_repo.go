package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
)

// ExportRepo reads what GET /me/export returns (B8a spec 5.1). Every rule
// about what a user may see is in its SQL. Run it inside
// TxManager.WithReadOnlySnapshot so all reads see one moment.
type ExportRepo struct{ pool *pgxpool.Pool }

func NewExportRepo(pool *pgxpool.Pool) *ExportRepo { return &ExportRepo{pool: pool} }

// collect runs a query and scans every row with scan.
func collect[T any](ctx context.Context, db DBTX, scan func(pgx.Row, *T) error, sql string, args ...any) ([]T, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		var v T
		if err := scan(rows, &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// Account returns the user's own profile, or model.ErrNotFound.
func (r *ExportRepo) Account(ctx context.Context, userID string) (model.ExportAccount, error) {
	var a model.ExportAccount
	if !uuidRE.MatchString(userID) {
		return a, model.ErrNotFound
	}
	db := conn(ctx, r.pool)
	err := db.QueryRow(ctx, `
		select id::text, nickname, native_lang, mbti, pet_type, age_band, tz, region, status, created_at, onboarded_at, delete_after,
			coalesce((select array_agg(provider order by provider) from auth_identities where user_id = users.id), '{}')
		from users where id = $1`, userID).
		Scan(&a.UserID, &a.Nickname, &a.NativeLang, &a.MBTI, &a.PetType, &a.AgeBand, &a.TZ, &a.Region, &a.Status,
			&a.CreatedAt, &a.OnboardedAt, &a.DeleteAfter, &a.LoginProviders)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, model.ErrNotFound
	}
	return a, err
}

// Rooms lists the rooms the user sits in now, with what each name tag shows.
func (r *ExportRepo) Rooms(ctx context.Context, userID string) ([]model.ExportRoom, error) {
	db := conn(ctx, r.pool)
	rooms, err := collect(ctx, db, func(row pgx.Row, v *model.ExportRoom) error {
		return row.Scan(&v.RoomID, &v.IsOwner, &v.JoinedAt, &v.Energy, &v.Decor)
	}, `
		select m.room_id::text, m.role = 'owner', m.joined_at, coalesce(p.energy_total, 0),
			coalesce((select array_agg(item_id order by unlocked_at, item_id) from room_decor d where d.room_id = m.room_id), '{}')
		from room_members m left join room_progress p on p.room_id = m.room_id
		where m.user_id = $1 and m.left_at is null order by m.joined_at`, userID)
	if err != nil {
		return nil, err
	}
	for i := range rooms {
		rooms[i].Members, err = collect(ctx, db, func(row pgx.Row, v *model.ExportMember) error {
			return row.Scan(&v.Nickname, &v.PetType, &v.Role)
		}, `
			select u.nickname, u.pet_type, m.role from room_members m join users u on u.id = m.user_id
			where m.room_id = $1 and m.left_at is null order by m.seat_no`, rooms[i].RoomID)
		if err != nil {
			return nil, err
		}
	}
	return rooms, nil
}

// PastMemberships lists seats the user has left, without their members.
func (r *ExportRepo) PastMemberships(ctx context.Context, userID string) ([]model.ExportPastMembership, error) {
	return collect(ctx, conn(ctx, r.pool), func(row pgx.Row, v *model.ExportPastMembership) error {
		return row.Scan(&v.RoomID, &v.JoinedAt, &v.LeftAt, &v.LeftReason)
	}, `select room_id::text, joined_at, left_at, left_reason from room_members
		where user_id = $1 and left_at is not null order by joined_at, id`, userID)
}

// InviteCodes lists the codes issued to the user; who used them is left out.
func (r *ExportRepo) InviteCodes(ctx context.Context, userID string) ([]model.ExportCode, error) {
	return collect(ctx, conn(ctx, r.pool), func(row pgx.Row, v *model.ExportCode) error {
		return row.Scan(&v.Code, &v.Source, &v.Status, &v.IssuedAt, &v.ExpiresAt, &v.Used)
	}, `select code, source, status, issued_at, expires_at, used_by is not null or status = 'used' from invite_codes
		where issued_to = $1 order by issued_at, code`, userID)
}

// Checkins lists the user's check-ins.
func (r *ExportRepo) Checkins(ctx context.Context, userID string) ([]model.ExportCheckin, error) {
	return collect(ctx, conn(ctx, r.pool), func(row pgx.Row, v *model.ExportCheckin) error {
		return row.Scan(&v.RoomID, &v.LocalDay, &v.Energy, &v.CreatedAt)
	}, `select room_id::text, to_char(local_day, 'YYYY-MM-DD'), energy, created_at from checkins
		where user_id = $1 order by local_day, room_id`, userID)
}

// Blocks lists the people the user blocked, by nickname.
func (r *ExportRepo) Blocks(ctx context.Context, userID string) ([]model.ExportBlock, error) {
	return collect(ctx, conn(ctx, r.pool), func(row pgx.Row, v *model.ExportBlock) error {
		return row.Scan(&v.Nickname, &v.CreatedAt)
	}, `select u.nickname, b.created_at from blocks b join users u on u.id = b.blocked_id
		where b.blocker_id = $1 order by b.created_at`, userID)
}

// Reports lists the reports the user filed, without the operator's notes or target.
func (r *ExportRepo) Reports(ctx context.Context, userID string) ([]model.ExportReport, error) {
	return collect(ctx, conn(ctx, r.pool), func(row pgx.Row, v *model.ExportReport) error {
		return row.Scan(&v.CreatedAt, &v.Reason, &v.Note, &v.Status)
	}, `select created_at, reason, note, status from reports where reporter_id = $1 order by created_at`, userID)
}

// Devices lists the user's devices, never their push tokens.
func (r *ExportRepo) Devices(ctx context.Context, userID string) ([]model.ExportDevice, error) {
	return collect(ctx, conn(ctx, r.pool), func(row pgx.Row, v *model.ExportDevice) error {
		return row.Scan(&v.Platform, &v.Locale, &v.WidgetInstalled, &v.LastSeenAt)
	}, `select platform, locale, widget_installed, last_seen_at from devices where user_id = $1 order by updated_at`, userID)
}

// SentPage returns up to limit messages the user sent after afterID ("" =
// from the start), oldest first, in any room, including ones moderation took
// down (Removed).
func (r *ExportRepo) SentPage(ctx context.Context, userID, afterID string, limit int) ([]model.ExportSent, error) {
	if afterID == "" {
		afterID = "00000000-0000-0000-0000-000000000000"
	}
	return collect(ctx, conn(ctx, r.pool), func(row pgx.Row, v *model.ExportSent) error {
		return row.Scan(&v.ID, &v.CreatedAt, &v.RoomID, &v.Scope, &v.ToNickname, &v.Kind, &v.PhraseID, &v.SrcLang, &v.Body,
			&v.PolishRequested, &v.Removed)
	}, `
		select m.id::text, m.created_at, m.room_id::text, m.scope, t.nickname, m.kind, m.phrase_id, m.src_lang, m.body,
			m.polish_requested, m.mod_status = 'block'
		from messages m left join users t on t.id = m.to_user_id
		where m.sender_id = $1 and m.id > $2::uuid order by m.id limit $3`, userID, afterID, limit)
}

// ReceivedPage returns up to limit messages delivered to the user after
// afterID, oldest first, as the app shows them: only rooms the user still sits
// in, nothing moderation hid from them, nothing across a block either way.
func (r *ExportRepo) ReceivedPage(ctx context.Context, userID, afterID string, limit int) ([]model.ExportReceived, error) {
	if afterID == "" {
		afterID = "00000000-0000-0000-0000-000000000000"
	}
	return collect(ctx, conn(ctx, r.pool), func(row pgx.Row, v *model.ExportReceived) error {
		return row.Scan(&v.ID, &v.CreatedAt, &v.RoomID, &v.Scope, &v.SenderNickname, &v.SenderDeleted, &v.Kind, &v.PhraseID,
			&v.SrcLang, &v.Body, &v.TargetLang, &v.Translation, &v.Polished)
	}, `
		select m.id::text, m.created_at, m.room_id::text, m.scope,
			case when u.status = 'deleted' then null else u.nickname end, u.status = 'deleted',
			m.kind, m.phrase_id, m.src_lang, m.body, d.target_lang, d.base_text, d.polished_text
		from deliveries d
		join messages m on m.id = d.message_id
		join users u on u.id = m.sender_id
		where d.receiver_id = $1 and d.mod_status <> 'block' and m.sender_id <> $1 and m.id > $2::uuid
		and exists (select 1 from room_members rm where rm.room_id = m.room_id and rm.user_id = $1 and rm.left_at is null)
		and not exists (select 1 from blocks b where (b.blocker_id = $1 and b.blocked_id = m.sender_id)
			or (b.blocker_id = m.sender_id and b.blocked_id = $1))
		order by m.id limit $3`, userID, afterID, limit)
}

// WithReadOnlySnapshot runs fn in a read-only repeatable-read transaction, so
// every read inside sees the same moment (B8a spec 5.1).
func (m *TxManager) WithReadOnlySnapshot(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := m.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx)) //nolint:errcheck
	return fn(context.WithValue(ctx, txKey{}, tx))
}
