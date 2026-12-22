-- +goose Up
CREATE SCHEMA spaces;

-- All content lives in a space: an account's personal one, or a team. Accounts are referenced without
-- a cascade: deleting one has to settle its spaces and teams first.
CREATE TABLE spaces.space (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    kind text NOT NULL CHECK (kind IN ('personal', 'team')),
    personal_of uuid UNIQUE REFERENCES identity.account (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((kind = 'personal') = (personal_of IS NOT NULL))
);

CREATE TABLE spaces.team (
    space_id uuid PRIMARY KEY REFERENCES spaces.space (id) ON DELETE CASCADE,
    name text NOT NULL CHECK (char_length(name) BETWEEN 2 AND 40),
    tag text NOT NULL DEFAULT '' CHECK (tag = '' OR tag ~ '^[A-Z0-9]{2,5}$'),
    about text NOT NULL DEFAULT '' CHECK (char_length(about) <= 1000),
    discord_invite text NOT NULL DEFAULT '' CHECK (discord_invite = '' OR discord_invite LIKE 'https://discord.gg/%'),
    public boolean NOT NULL DEFAULT false
);

CREATE TABLE spaces.team_link (
    space_id uuid NOT NULL REFERENCES spaces.team (space_id) ON DELETE CASCADE,
    position integer NOT NULL CHECK (position BETWEEN 1 AND 10),
    label text NOT NULL CHECK (char_length(label) BETWEEN 1 AND 40),
    url text NOT NULL CHECK (url ~ '^https?://'),
    PRIMARY KEY (space_id, position)
);

-- A team's address, and its last old ones, which lead to it and which no other team can take.
CREATE TABLE spaces.team_slug (
    slug text PRIMARY KEY CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) BETWEEN 3 AND 32),
    space_id uuid NOT NULL REFERENCES spaces.team (space_id) ON DELETE CASCADE,
    current boolean NOT NULL,
    -- When it became the current one, or stopped being it.
    since timestamptz NOT NULL
);

CREATE UNIQUE INDEX team_slug_current_key ON spaces.team_slug (space_id) WHERE current;
CREATE INDEX team_slug_space_id_idx ON spaces.team_slug (space_id);

-- Who belongs to a space. A personal space has only its owner.
CREATE TABLE spaces.member (
    space_id uuid NOT NULL REFERENCES spaces.space (id) ON DELETE CASCADE,
    account_id uuid NOT NULL REFERENCES identity.account (id),
    role text NOT NULL CHECK (role IN ('owner', 'admin', 'editor', 'viewer')),
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (space_id, account_id)
);

CREATE UNIQUE INDEX member_owner_key ON spaces.member (space_id) WHERE role = 'owner';
CREATE INDEX member_account_id_idx ON spaces.member (account_id);

-- The accounts so far get their personal space here; later ones get it when they sign up.
INSERT INTO spaces.space (kind, personal_of)
SELECT 'personal', id FROM identity.account;

INSERT INTO spaces.member (space_id, account_id, role)
SELECT id, personal_of, 'owner' FROM spaces.space;

-- +goose Down
DROP SCHEMA spaces CASCADE;
