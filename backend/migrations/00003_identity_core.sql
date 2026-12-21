-- +goose Up
CREATE SCHEMA identity;

-- Usernames keep the case they were typed in but are unique ignoring it.
CREATE TABLE identity.account (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    username text NOT NULL CHECK (username ~ '^[A-Za-z0-9_-]{3,24}$'),
    display_name text NOT NULL CHECK (char_length(display_name) BETWEEN 1 AND 32),
    invited_by uuid REFERENCES identity.account (id) ON DELETE SET NULL,
    invite_id uuid,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX account_username_key ON identity.account (lower(username));

-- Admin rights belong to an account id, never to a name.
CREATE TABLE identity.admin (
    account_id uuid PRIMARY KEY REFERENCES identity.account (id) ON DELETE CASCADE,
    granted_by uuid REFERENCES identity.account (id) ON DELETE SET NULL,
    granted_at timestamptz NOT NULL DEFAULT now()
);

-- Instance invites. Only the code's SHA-256 is kept: the link is shown once. created_by is NULL for
-- the links of the bootstrap command.
CREATE TABLE identity.invite (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    code_hash bytea NOT NULL UNIQUE,
    note text NOT NULL DEFAULT '' CHECK (char_length(note) <= 80),
    grants_admin boolean NOT NULL DEFAULT false,
    max_uses integer NOT NULL CHECK (max_uses > 0),
    uses integer NOT NULL DEFAULT 0 CHECK (uses BETWEEN 0 AND max_uses),
    created_by uuid REFERENCES identity.account (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz
);

ALTER TABLE identity.account
    ADD FOREIGN KEY (invite_id) REFERENCES identity.invite (id) ON DELETE SET NULL;

-- One row per sign-in method of an account: the provider's id for the person (Steam, Discord, …).
CREATE TABLE identity.login (
    provider text NOT NULL CHECK (provider <> ''),
    subject text NOT NULL CHECK (subject <> ''),
    account_id uuid NOT NULL REFERENCES identity.account (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (provider, subject)
);

CREATE INDEX login_account_id_idx ON identity.login (account_id);

-- Server-side sessions. The cookie carries the token; only its SHA-256 is kept.
CREATE TABLE identity.session (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    token_hash bytea NOT NULL UNIQUE,
    account_id uuid NOT NULL REFERENCES identity.account (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL
);

CREATE INDEX session_account_id_idx ON identity.session (account_id);
CREATE INDEX session_expires_at_idx ON identity.session (expires_at);

-- A sign-in in progress, from its start to the provider's answer and, for a new account, to the
-- sign-up form. subject and name are set once the provider has answered.
CREATE TABLE identity.login_flow (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    state_hash bytea NOT NULL UNIQUE,
    provider text NOT NULL CHECK (provider <> ''),
    return_to text NOT NULL,
    invite_id uuid REFERENCES identity.invite (id) ON DELETE CASCADE,
    subject text,
    name text,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL
);

CREATE INDEX login_flow_expires_at_idx ON identity.login_flow (expires_at);

-- +goose Down
DROP SCHEMA identity CASCADE;
