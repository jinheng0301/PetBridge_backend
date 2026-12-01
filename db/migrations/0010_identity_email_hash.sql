-- +goose Up
-- B8a: a keyed hash of the verified login email, so an emailed deletion
-- request can be matched to its account (spec 5.2). Never the address itself.
alter table auth_identities add column email_hash text;
create index idx_auth_identities_email_hash on auth_identities(email_hash) where email_hash is not null;

-- +goose Down
drop index if exists idx_auth_identities_email_hash;
alter table auth_identities drop column if exists email_hash;
