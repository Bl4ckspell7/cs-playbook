-- +goose Up
-- handle: the person's @name at the provider as of the last sign-in, for providers that have one. A
-- flow carries it to the sign-up form and the new login.
ALTER TABLE identity.login ADD COLUMN handle text;

-- verifier: the flow's PKCE secret. Cleared once the provider has answered.
ALTER TABLE identity.login_flow
    ADD COLUMN handle text,
    ADD COLUMN verifier text;

-- +goose Down
ALTER TABLE identity.login_flow
    DROP COLUMN handle,
    DROP COLUMN verifier;
ALTER TABLE identity.login DROP COLUMN handle;
