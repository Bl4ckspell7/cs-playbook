-- +goose Up
-- A password is a sign-in method of its own, one per account: an argon2id PHC string.
CREATE TABLE identity.password (
    account_id uuid PRIMARY KEY REFERENCES identity.account (id) ON DELETE CASCADE,
    hash text NOT NULL CHECK (hash <> ''),
    changed_at timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz
);

-- One-time codes for when the password is lost. Only their SHA-256 is kept: they are random, 80 bits.
CREATE TABLE identity.recovery_code (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    account_id uuid NOT NULL REFERENCES identity.account (id) ON DELETE CASCADE,
    code_hash bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    used_at timestamptz,
    UNIQUE (account_id, code_hash)
);

-- One-time links to set a new password, the last resort. Only the token's SHA-256 is kept. created_by
-- is NULL for the links of the reset-password command.
CREATE TABLE identity.password_reset (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    token_hash bytea NOT NULL UNIQUE,
    account_id uuid NOT NULL REFERENCES identity.account (id) ON DELETE CASCADE,
    created_by uuid REFERENCES identity.account (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    used_at timestamptz
);

CREATE INDEX password_reset_account_id_idx ON identity.password_reset (account_id);

-- Password sign-in attempts per key (a username, or the address they come from), for growing delays.
-- An attempt counts before its password is checked, so parallel ones see each other; a successful one
-- takes its count back.
CREATE TABLE identity.sign_in_throttle (
    key text PRIMARY KEY,
    attempts integer NOT NULL CHECK (attempts > 0),
    last_attempt_at timestamptz NOT NULL,
    blocked_until timestamptz
);

CREATE INDEX sign_in_throttle_last_attempt_at_idx ON identity.sign_in_throttle (last_attempt_at);

-- +goose Down
DROP TABLE identity.sign_in_throttle;
DROP TABLE identity.password_reset;
DROP TABLE identity.recovery_code;
DROP TABLE identity.password;
