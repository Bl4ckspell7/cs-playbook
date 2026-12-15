-- River's own migrator creates its tables in this schema (see backend/internal/platform/jobs).

-- +goose Up
CREATE SCHEMA river;

-- +goose Down
DROP SCHEMA river CASCADE;
