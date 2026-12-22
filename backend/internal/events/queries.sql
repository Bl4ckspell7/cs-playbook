-- name: InsertEvent :one
INSERT INTO events.outbox (type, payload)
VALUES (@type, @payload)
RETURNING id, created_at;

-- name: GetEvent :one
SELECT id, type, payload, created_at
FROM events.outbox
WHERE id = @id;
