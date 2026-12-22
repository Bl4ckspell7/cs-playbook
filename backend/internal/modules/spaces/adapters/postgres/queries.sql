-- name: InsertPersonalSpace :exec
WITH space AS (
    INSERT INTO spaces.space (kind, personal_of)
    VALUES ('personal', @account_id::uuid)
    RETURNING id
)
INSERT INTO spaces.member (space_id, account_id, role)
SELECT id, @account_id::uuid, 'owner' FROM space;

-- name: PersonalSpace :one
SELECT id FROM spaces.space WHERE personal_of = @account_id::uuid;

-- name: LockPersonalSpace :one
SELECT id FROM spaces.space WHERE personal_of = @account_id::uuid FOR NO KEY UPDATE;

-- name: TeamsOf :many
SELECT t.space_id, s.slug, t.name, t.tag, m.role,
    (SELECT count(*) FROM spaces.member o WHERE o.space_id = t.space_id) AS members
FROM spaces.member m
JOIN spaces.team t ON t.space_id = m.space_id
JOIN spaces.team_slug s ON s.space_id = t.space_id AND s.current
WHERE m.account_id = @account_id
ORDER BY lower(t.name), s.slug;

-- name: CountOwnedTeams :one
SELECT count(*)
FROM spaces.member m
JOIN spaces.team t ON t.space_id = m.space_id
WHERE m.account_id = @account_id AND m.role = 'owner';

-- name: RoleIn :one
SELECT role FROM spaces.member WHERE space_id = @space_id AND account_id = @account_id;

-- name: InsertTeamSpace :one
INSERT INTO spaces.space (kind, created_at) VALUES ('team', @now) RETURNING id;

-- name: InsertTeam :exec
INSERT INTO spaces.team (space_id, name, tag) VALUES (@space_id, @name, @tag);

-- name: InsertMember :exec
INSERT INTO spaces.member (space_id, account_id, role, joined_at)
VALUES (@space_id, @account_id, @role, @now);

-- The team at an address, which may be one of its old ones.
-- name: TeamBySlug :one
SELECT t.space_id, c.slug, t.name, t.tag, t.about, t.discord_invite, t.public,
    (SELECT count(*) FROM spaces.member m WHERE m.space_id = t.space_id) AS members
FROM spaces.team_slug a
JOIN spaces.team t ON t.space_id = a.space_id
JOIN spaces.team_slug c ON c.space_id = t.space_id AND c.current
WHERE a.slug = @slug;

-- name: LinksOf :many
SELECT label, url FROM spaces.team_link WHERE space_id = @space_id ORDER BY position;

-- Changes to a team take turns.
-- name: LockTeamBySlug :one
SELECT t.space_id
FROM spaces.team_slug a
JOIN spaces.team t ON t.space_id = a.space_id
WHERE a.slug = @slug
FOR NO KEY UPDATE OF t;

-- name: UpdateTeam :exec
UPDATE spaces.team SET
    name = coalesce(sqlc.narg(name), name),
    tag = coalesce(sqlc.narg(tag), tag),
    about = coalesce(sqlc.narg(about), about),
    discord_invite = coalesce(sqlc.narg(discord_invite), discord_invite),
    public = coalesce(sqlc.narg(public), public)
WHERE space_id = @space_id;

-- name: DeleteLinks :exec
DELETE FROM spaces.team_link WHERE space_id = @space_id;

-- name: InsertLinks :exec
INSERT INTO spaces.team_link (space_id, position, label, url)
SELECT @space_id, i, (@labels::text[])[i], (@urls::text[])[i]
FROM generate_subscripts(@labels::text[], 1) AS i;

-- name: RetireSlug :exec
UPDATE spaces.team_slug SET current = false, since = @now WHERE space_id = @space_id AND current;

-- name: ReviveSlug :execrows
UPDATE spaces.team_slug SET current = true, since = @now WHERE slug = @slug AND space_id = @space_id;

-- Adds nothing when any team has the address, as its current or an old one.
-- name: InsertSlug :execrows
INSERT INTO spaces.team_slug (slug, space_id, current, since)
VALUES (@slug, @space_id, true, @now)
ON CONFLICT (slug) DO NOTHING;

-- name: DropOldSlugs :exec
DELETE FROM spaces.team_slug d
WHERE d.slug IN (
    SELECT s.slug FROM spaces.team_slug s
    WHERE s.space_id = @space_id AND NOT s.current
    ORDER BY s.since DESC, s.slug
    OFFSET @keep::integer
);

-- name: DeleteSpace :exec
DELETE FROM spaces.space WHERE id = @id;
