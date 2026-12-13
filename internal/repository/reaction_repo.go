package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
)

// ReactionRepo stores emoji reactions on room notices (notice replies spec 5.4).
type ReactionRepo struct{ pool *pgxpool.Pool }

func NewReactionRepo(pool *pgxpool.Pool) *ReactionRepo { return &ReactionRepo{pool: pool} }

// Add puts userID's emoji on messageID; added is false when it was already there.
func (r *ReactionRepo) Add(ctx context.Context, messageID, userID, emoji string) (bool, error) {
	tag, err := conn(ctx, r.pool).Exec(ctx, `
		insert into notice_reactions(message_id, user_id, emoji) values($1,$2,$3)
		on conflict do nothing`, messageID, userID, emoji)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// Remove takes userID's emoji off messageID; removed is false when it was not there.
func (r *ReactionRepo) Remove(ctx context.Context, messageID, userID, emoji string) (bool, error) {
	tag, err := conn(ctx, r.pool).Exec(ctx,
		`delete from notice_reactions where message_id=$1 and user_id=$2 and emoji=$3`, messageID, userID, emoji)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// Counts returns, per message, the nonzero emoji counts viewerID can see (no
// one with a block either way), in model.ReactionEmojis order. Only live
// top-level notices of roomID count: ids of other rooms' messages, replies or
// withdrawn notices are left out, so a member of one room cannot read another
// room's reactions by message id.
func (r *ReactionRepo) Counts(ctx context.Context, roomID, viewerID string, messageIDs []string) (map[string][]model.ReactionCount, error) {
	out := map[string][]model.ReactionCount{}
	var ids []string
	for _, id := range messageIDs {
		if uuidRE.MatchString(id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 || !uuidRE.MatchString(viewerID) || !uuidRE.MatchString(roomID) {
		return out, nil
	}
	rows, err := conn(ctx, r.pool).Query(ctx, `
		select nr.message_id::text, nr.emoji, count(*)::int, bool_or(nr.user_id = $1)
		from notice_reactions nr
		join messages m on m.id = nr.message_id
		where nr.message_id = any($2::uuid[])
		  and m.room_id = $4 and m.scope = 'room' and m.parent_id is null and m.mod_status <> 'block'
		  and not exists (select 1 from blocks b where (b.blocker_id = $1 and b.blocked_id = nr.user_id)
		                                          or (b.blocker_id = nr.user_id and b.blocked_id = $1))
		group by nr.message_id, nr.emoji
		order by nr.message_id, array_position($3::text[], nr.emoji)`, viewerID, ids, model.ReactionEmojis, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var c model.ReactionCount
		if err := rows.Scan(&id, &c.Emoji, &c.Count, &c.Mine); err != nil {
			return nil, err
		}
		out[id] = append(out[id], c)
	}
	return out, rows.Err()
}

// DistinctReactors counts the people other than ownerID, and with no block
// either way with ownerID, who have any reaction on messageID.
func (r *ReactionRepo) DistinctReactors(ctx context.Context, messageID, ownerID string) (int, error) {
	var n int
	err := conn(ctx, r.pool).QueryRow(ctx, `
		select count(distinct nr.user_id)::int from notice_reactions nr
		where nr.message_id = $1 and nr.user_id <> $2
		  and not exists (select 1 from blocks b where (b.blocker_id = $2 and b.blocked_id = nr.user_id)
		                                          or (b.blocker_id = nr.user_id and b.blocked_id = $2))`,
		messageID, ownerID).Scan(&n)
	return n, err
}
