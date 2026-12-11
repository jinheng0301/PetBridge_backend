-- +goose Up
-- Notice replies, reactions and the inbox (spec 2026-12-10 notice-replies-inbox, 5.1 / 5.4 / 5.5).

-- A reply is a room message under a top-level notice; it goes with its parent.
alter table messages add column parent_id uuid references messages(id) on delete cascade;
alter table messages add constraint ck_messages_parent_room check (parent_id is null or scope = 'room');
create index ix_messages_parent on messages(parent_id, id) where parent_id is not null;

create table notice_reactions (
    message_id uuid not null references messages(id) on delete cascade,
    user_id    uuid not null references users(id) on delete cascade,
    emoji      text not null check (emoji in ('thumbs_up','heart','joy','wow','sad','pray')),
    created_at timestamptz not null default now(),
    primary key (message_id, user_id, emoji)
);

create table inbox_items (
    id          uuid primary key,
    user_id     uuid not null references users(id) on delete cascade,
    room_id     uuid,
    kind        text not null,
    actor_id    uuid,
    message_id  uuid,
    agg_key     text,
    actor_count int not null default 1,
    created_at  timestamptz not null,
    updated_at  timestamptz not null,
    read_at     timestamptz
);
create index ix_inbox_user_updated on inbox_items(user_id, updated_at desc, id desc);
create unique index uq_inbox_user_agg on inbox_items(user_id, agg_key) where agg_key is not null;
create index ix_inbox_user_unread on inbox_items(user_id) where read_at is null;
create index ix_inbox_updated on inbox_items(updated_at);

-- +goose Down
drop table if exists inbox_items;
drop table if exists notice_reactions;
drop index if exists ix_messages_parent;
alter table messages drop constraint if exists ck_messages_parent_room;
alter table messages drop column if exists parent_id;
