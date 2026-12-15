-- +goose Up
CREATE SCHEMA events;

-- Domain events, written in the same transaction as the change they describe. Delivery to
-- subscribers runs as River jobs; the rows stay as the event log.
CREATE TABLE events.outbox (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    type text NOT NULL CHECK (type <> ''),
    payload jsonb NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP SCHEMA events CASCADE;
