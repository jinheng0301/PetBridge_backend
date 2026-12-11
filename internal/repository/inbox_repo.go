package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
)

// InboxRepo stores the inbox (notice replies spec 5.5, 5.6).
type InboxRepo struct{ pool *pgxpool.Pool }

func NewInboxRepo(pool *pgxpool.Pool) *InboxRepo { return &InboxRepo{pool: pool} }

// excerptRunes is how much of a notice or reply an item shows (spec 5.6).
const excerptRunes = 60

// Insert writes items in one statement and returns their ids, in order.
func (r *InboxRepo) Insert(ctx context.Context, items []model.NewInboxItem) ([]string, error) {
	if len(items) == 0 {
		return nil, nil
	}
	n := len(items)
	ids, users, kinds := make([]string, n), make([]string, n), make([]string, n)
	rooms, actors, msgs := make([]*string, n), make([]*string, n), make([]*string, n)
	ats := make([]time.Time, n)
	for i, it := range items {
		id, err := uuid.NewV7()
		if err != nil {
			return nil, fmt.Errorf("inbox id: %w", err)
		}
		ids[i], users[i], kinds[i] = id.String(), it.UserID, it.Kind
		rooms[i], actors[i], msgs[i], ats[i] = it.RoomID, it.ActorID, it.MessageID, it.At
	}
	_, err := conn(ctx, r.pool).Exec(ctx, `
		insert into inbox_items(id, user_id, kind, room_id, actor_id, message_id, created_at, updated_at)
		select id, u, k, rm, a, m, at, at
		from unnest($1::uuid[], $2::uuid[], $3::text[], $4::uuid[], $5::uuid[], $6::uuid[], $7::timestamptz[])
		     as t(id, u, k, rm, a, m, at)`, ids, users, kinds, rooms, actors, msgs, ats)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// UpsertReaction keeps one notice_reaction row per notice for its owner: the
// newest actor, the current count, and unread again (spec 5.5).
func (r *InboxRepo) UpsertReaction(ctx context.Context, userID, roomID, messageID, actorID string, actorCount int, at time.Time) (string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", fmt.Errorf("inbox id: %w", err)
	}
	var got string
	err = conn(ctx, r.pool).QueryRow(ctx, `
		insert into inbox_items(id, user_id, kind, room_id, actor_id, message_id, agg_key, actor_count, created_at, updated_at)
		values($1, $2, 'notice_reaction', $3, $4, $5::uuid, 'reaction:' || $5::text, $6, $7, $7)
		on conflict (user_id, agg_key) where agg_key is not null do update
		set actor_id = excluded.actor_id, actor_count = excluded.actor_count,
		    updated_at = excluded.updated_at, read_at = null
		returning id::text`, id.String(), userID, roomID, actorID, messageID, actorCount, at).Scan(&got)
	return got, err
}

// visible is the read-time filter (spec 5.6): no actor with a block either way
// with the owner, and a notice item's message still there and not withdrawn.
const visible = `
	(i.actor_id is null or not exists (select 1 from blocks b
		where (b.blocker_id = i.user_id and b.blocked_id = i.actor_id) or (b.blocker_id = i.actor_id and b.blocked_id = i.user_id)))
	and (i.kind not in ('notice_new', 'notice_reply', 'notice_reaction')
	     or exists (select 1 from messages vm where vm.id = i.message_id and vm.mod_status <> 'block'
	                  and not exists (select 1 from deliveries vd where vd.message_id = vm.id
	                                    and vd.receiver_id = i.user_id and vd.mod_status = 'block')))`

// List returns one page of userID's inbox, newest update first. before is the
// id of the last item of the previous page.
func (r *InboxRepo) List(ctx context.Context, userID, before string, limit int) ([]model.InboxItem, bool, error) {
	if !uuidRE.MatchString(userID) || (before != "" && !uuidRE.MatchString(before)) {
		return nil, false, nil
	}
	cond := ""
	args := []any{userID, limit + 1, excerptRunes}
	if before != "" {
		args = append(args, before)
		cond = ` and (i.updated_at, i.id) < (select c.updated_at, c.id from inbox_items c where c.id = $4 and c.user_id = $1)`
	}
	rows, err := conn(ctx, r.pool).Query(ctx, `
		select i.id::text, i.kind, i.room_id::text, ou.nickname, i.actor_id::text, au.nickname, au.pet_type,
		       i.actor_count, i.message_id::text, coalesce(m.parent_id, m.id)::text,
		       case when i.kind in ('notice_new', 'notice_reply') then left(coalesce(d.base_text, m.body), $3) end,
		       i.created_at, i.updated_at, i.read_at is not null
		from inbox_items i
		left join rooms rm on rm.id = i.room_id
		left join users ou on ou.id = rm.owner_id
		left join users au on au.id = i.actor_id
		left join messages m on m.id = i.message_id
		left join deliveries d on d.message_id = m.id and d.receiver_id = i.user_id
		where i.user_id = $1 and`+visible+cond+`
		order by i.updated_at desc, i.id desc
		limit $2`, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var items []model.InboxItem
	for rows.Next() {
		var it model.InboxItem
		var actorID, nick, pet *string
		if err := rows.Scan(&it.ID, &it.Kind, &it.RoomID, &it.RoomOwnerNickname, &actorID, &nick, &pet,
			&it.ActorCount, &it.MessageID, &it.NoticeID, &it.Excerpt, &it.CreatedAt, &it.UpdatedAt, &it.Read); err != nil {
			return nil, false, err
		}
		if actorID != nil {
			it.Actor = &model.SenderInfo{UserID: *actorID, Nickname: nick, PetType: pet}
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	more := len(items) > limit
	if more {
		items = items[:limit]
	}
	return items, more, nil
}

// HasUnread reports whether userID has an unread item List would show.
func (r *InboxRepo) HasUnread(ctx context.Context, userID string) (bool, error) {
	if !uuidRE.MatchString(userID) {
		return false, nil
	}
	var ok bool
	err := conn(ctx, r.pool).QueryRow(ctx, `
		select exists (select 1 from inbox_items i where i.user_id = $1 and i.read_at is null and`+visible+`)`,
		userID).Scan(&ok)
	return ok, err
}

// MarkRead marks one of userID's items read; anything else is ignored.
func (r *InboxRepo) MarkRead(ctx context.Context, userID, id string, now time.Time) error {
	if !uuidRE.MatchString(userID) || !uuidRE.MatchString(id) {
		return nil
	}
	_, err := conn(ctx, r.pool).Exec(ctx,
		`update inbox_items set read_at = $3 where id = $2 and user_id = $1 and read_at is null`, userID, id, now)
	return err
}

// MarkAllRead marks every unread item of userID read.
func (r *InboxRepo) MarkAllRead(ctx context.Context, userID string, now time.Time) error {
	if !uuidRE.MatchString(userID) {
		return nil
	}
	_, err := conn(ctx, r.pool).Exec(ctx,
		`update inbox_items set read_at = $2 where user_id = $1 and read_at is null`, userID, now)
	return err
}

// PurgeBefore deletes up to batch items last updated before `before`.
func (r *InboxRepo) PurgeBefore(ctx context.Context, before time.Time, batch int) (int, error) {
	tag, err := conn(ctx, r.pool).Exec(ctx, `delete from inbox_items where id in (
		select id from inbox_items where updated_at < $1 order by updated_at limit $2 for update skip locked)`, before, batch)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}
