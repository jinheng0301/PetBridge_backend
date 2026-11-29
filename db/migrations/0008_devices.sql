-- +goose Up
-- B7a: devices are matched to an installation (spec 5.1). No code wrote devices before, so it is empty.
alter table devices add column install_id text;
alter table devices add column updated_at timestamptz not null default now();
delete from devices;
alter table devices alter column install_id set not null;
create unique index uq_devices_user_install on devices(user_id, install_id);
create unique index uq_devices_push_token on devices(push_token) where push_token is not null;

-- +goose Down
drop index if exists uq_devices_push_token;
drop index if exists uq_devices_user_install;
alter table devices drop column if exists updated_at;
alter table devices drop column if exists install_id;
