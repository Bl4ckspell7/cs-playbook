-- +goose Up
-- Whether people outside a public team can ask to join it.
ALTER TABLE spaces.team ADD COLUMN accepts_requests boolean NOT NULL DEFAULT false;

-- Links to join a team. Only the code's SHA-256 is kept: the link is shown once. No max_uses: any
-- number; no expires_at: until someone ends it.
CREATE TABLE spaces.invite (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    space_id uuid NOT NULL REFERENCES spaces.team (space_id) ON DELETE CASCADE,
    code_hash bytea NOT NULL UNIQUE,
    note text NOT NULL DEFAULT '' CHECK (char_length(note) <= 80),
    role text NOT NULL CHECK (role IN ('editor', 'viewer')),
    max_uses integer CHECK (max_uses > 0),
    uses integer NOT NULL DEFAULT 0 CHECK (uses >= 0 AND uses <= max_uses),
    created_by uuid NOT NULL REFERENCES identity.account (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL,
    expires_at timestamptz
);

CREATE INDEX invite_space_id_idx ON spaces.invite (space_id);
CREATE INDEX invite_created_by_idx ON spaces.invite (created_by);

-- People who ask to join a team, until it accepts or declines.
CREATE TABLE spaces.join_request (
    space_id uuid NOT NULL REFERENCES spaces.team (space_id) ON DELETE CASCADE,
    account_id uuid NOT NULL REFERENCES identity.account (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (space_id, account_id)
);

CREATE INDEX join_request_account_id_idx ON spaces.join_request (account_id);

-- When a team removed someone: invites from before then don't let them back in.
CREATE TABLE spaces.removed_member (
    space_id uuid NOT NULL REFERENCES spaces.team (space_id) ON DELETE CASCADE,
    account_id uuid NOT NULL REFERENCES identity.account (id) ON DELETE CASCADE,
    removed_at timestamptz NOT NULL,
    PRIMARY KEY (space_id, account_id)
);

CREATE INDEX removed_member_account_id_idx ON spaces.removed_member (account_id);

-- +goose Down
DROP TABLE spaces.removed_member;
DROP TABLE spaces.join_request;
DROP TABLE spaces.invite;
ALTER TABLE spaces.team DROP COLUMN accepts_requests;
