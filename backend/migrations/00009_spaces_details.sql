-- +goose Up
-- A team's server and voice details, encrypted by the app as one value. key_id says which key opens it.
CREATE TABLE spaces.team_secret (
    space_id uuid PRIMARY KEY REFERENCES spaces.team (space_id) ON DELETE CASCADE,
    key_id text NOT NULL,
    sealed bytea NOT NULL,
    updated_at timestamptz NOT NULL
);

-- The five players. Strats and boards point at a place, not at a person: whoever takes the place takes
-- over what it has to do. It holds a member, the name of someone without an account, or nobody.
CREATE TABLE spaces.roster_place (
    space_id uuid NOT NULL REFERENCES spaces.space (id) ON DELETE CASCADE,
    number integer NOT NULL CHECK (number BETWEEN 1 AND 5),
    colour text NOT NULL CHECK (colour IN ('blue', 'green', 'yellow', 'orange', 'purple')),
    account_id uuid,
    name text CHECK (char_length(name) BETWEEN 1 AND 32),
    roles text[] NOT NULL DEFAULT '{}' CHECK (cardinality(roles) <= 3),
    PRIMARY KEY (space_id, number),
    CHECK (account_id IS NULL OR name IS NULL),
    -- Checked at the end of a transaction, so two places can swap.
    UNIQUE (space_id, colour) DEFERRABLE INITIALLY DEFERRED,
    UNIQUE (space_id, account_id) DEFERRABLE INITIALLY DEFERRED,
    -- Someone who leaves the team leaves the place empty.
    FOREIGN KEY (space_id, account_id) REFERENCES spaces.member (space_id, account_id)
        ON DELETE SET NULL (account_id)
);

INSERT INTO spaces.roster_place (space_id, number, colour)
SELECT t.space_id, p.number, p.colour
FROM spaces.team t
CROSS JOIN (VALUES (1, 'blue'), (2, 'green'), (3, 'yellow'), (4, 'orange'), (5, 'purple')) AS p (number, colour);

-- +goose Down
DROP TABLE spaces.roster_place;
DROP TABLE spaces.team_secret;
