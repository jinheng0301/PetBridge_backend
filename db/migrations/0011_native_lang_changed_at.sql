-- +goose Up
-- Language detection spec 6.3: when the user last changed native_lang, for
-- the 30-day limit. Null means never changed (the onboarding choice does
-- not count).
alter table users add column native_lang_changed_at timestamptz;

-- +goose Down
alter table users drop column if exists native_lang_changed_at;
