-- +goose Up
-- A flow with link_account_id adds its login to that account instead of signing in.
ALTER TABLE identity.login_flow
    ADD COLUMN link_account_id uuid REFERENCES identity.account (id) ON DELETE CASCADE;

-- One login per provider and account: one Steam account each, which the profile shows. It also
-- serves the lookups by account, so the old index on account_id goes.
CREATE UNIQUE INDEX login_account_provider_key ON identity.login (account_id, provider);
DROP INDEX identity.login_account_id_idx;

-- +goose Down
CREATE INDEX login_account_id_idx ON identity.login (account_id);
DROP INDEX identity.login_account_provider_key;
ALTER TABLE identity.login_flow DROP COLUMN link_account_id;
