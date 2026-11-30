-- +goose Up
-- B7b: account deletion with a 3-day grace period (spec chapter 4).
alter table users drop constraint users_status_check;
alter table users add constraint users_status_check
    check (status in ('active','banned','pending_deletion','deleted'));
-- Set while pending_deletion (the deadline) and, once sealed as deleted, until the profile is scrubbed.
alter table users add column delete_after timestamptz;
create index idx_users_delete_after on users(delete_after) where delete_after is not null;
-- The 30-day message purge scans by age.
create index idx_messages_created on messages(created_at);

-- +goose Down
drop index if exists idx_messages_created;
drop index if exists idx_users_delete_after;
alter table users drop column if exists delete_after;
update users set status = 'deleted' where status = 'pending_deletion';
alter table users drop constraint users_status_check;
alter table users add constraint users_status_check check (status in ('active','banned','deleted'));
