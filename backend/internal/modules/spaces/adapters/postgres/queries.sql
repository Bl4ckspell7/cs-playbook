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
SELECT t.space_id, c.slug, t.name, t.tag, t.about, t.discord_invite, t.public, t.accepts_requests,
    (SELECT count(*) FROM spaces.member m WHERE m.space_id = t.space_id) AS members,
    (SELECT count(*) FROM spaces.join_request r WHERE r.space_id = t.space_id) AS open_requests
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

-- name: LockTeam :one
SELECT space_id FROM spaces.team WHERE space_id = @space_id FOR NO KEY UPDATE;

-- name: CurrentSlug :one
SELECT slug FROM spaces.team_slug WHERE space_id = @space_id AND current;

-- name: UpdateTeam :exec
UPDATE spaces.team SET
    name = coalesce(sqlc.narg(name), name),
    tag = coalesce(sqlc.narg(tag), tag),
    about = coalesce(sqlc.narg(about), about),
    discord_invite = coalesce(sqlc.narg(discord_invite), discord_invite),
    public = coalesce(sqlc.narg(public), public),
    accepts_requests = coalesce(sqlc.narg(accepts_requests), accepts_requests)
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

-- name: MembersOf :many
SELECT account_id, role, joined_at FROM spaces.member WHERE space_id = @space_id;

-- name: SetRole :exec
UPDATE spaces.member SET role = @role WHERE space_id = @space_id AND account_id = @account_id;

-- name: DeleteMember :exec
DELETE FROM spaces.member WHERE space_id = @space_id AND account_id = @account_id;

-- name: RecordRemoval :exec
INSERT INTO spaces.removed_member (space_id, account_id, removed_at)
VALUES (@space_id, @account_id, @now)
ON CONFLICT (space_id, account_id) DO UPDATE SET removed_at = excluded.removed_at;

-- name: RemovedAt :one
SELECT removed_at FROM spaces.removed_member WHERE space_id = @space_id AND account_id = @account_id;

-- name: InsertInvite :one
INSERT INTO spaces.invite (space_id, code_hash, note, role, max_uses, created_by, created_at, expires_at)
VALUES (@space_id, @code_hash, @note, @role, @max_uses, @created_by, @now, @expires_at)
RETURNING id;

-- name: InviteByCode :one
SELECT id, space_id, note, role, max_uses, uses, created_by, created_at, expires_at
FROM spaces.invite
WHERE code_hash = @code_hash;

-- name: InvitesOf :many
SELECT id, space_id, note, role, max_uses, uses, created_by, created_at, expires_at
FROM spaces.invite
WHERE space_id = @space_id
ORDER BY created_at DESC, id DESC;

-- name: UseInvite :exec
UPDATE spaces.invite SET uses = uses + 1 WHERE id = @id;

-- name: DeleteInvite :execrows
DELETE FROM spaces.invite WHERE id = @id AND space_id = @space_id;

-- name: DeleteInvitesBy :exec
DELETE FROM spaces.invite WHERE space_id = @space_id AND created_by = @account_id;

-- Used-up and expired ones.
-- name: DeleteSpentInvites :exec
DELETE FROM spaces.invite
WHERE space_id = @space_id AND (uses >= max_uses OR expires_at <= @now::timestamptz);

-- Asking again changes nothing.
-- name: InsertJoinRequest :exec
INSERT INTO spaces.join_request (space_id, account_id, created_at)
VALUES (@space_id, @account_id, @now)
ON CONFLICT (space_id, account_id) DO NOTHING;

-- name: JoinRequestsOf :many
SELECT account_id, created_at FROM spaces.join_request
WHERE space_id = @space_id
ORDER BY created_at, account_id;

-- name: HasJoinRequest :one
SELECT EXISTS (
    SELECT 1 FROM spaces.join_request WHERE space_id = @space_id AND account_id = @account_id
);

-- name: DeleteJoinRequest :execrows
DELETE FROM spaces.join_request WHERE space_id = @space_id AND account_id = @account_id;

-- name: DeleteJoinRequests :exec
DELETE FROM spaces.join_request WHERE space_id = @space_id;

-- name: TeamSecret :one
SELECT key_id, sealed FROM spaces.team_secret WHERE space_id = @space_id;

-- name: SetTeamSecret :exec
INSERT INTO spaces.team_secret (space_id, key_id, sealed, updated_at)
VALUES (@space_id, @key_id, @sealed, @now)
ON CONFLICT (space_id) DO UPDATE
SET key_id = excluded.key_id, sealed = excluded.sealed, updated_at = excluded.updated_at;

-- name: DeleteTeamSecret :exec
DELETE FROM spaces.team_secret WHERE space_id = @space_id;

-- The five places of a new team, in the colours the game gives teammates.
-- name: InsertRoster :exec
INSERT INTO spaces.roster_place (space_id, number, colour)
VALUES (@space_id, 1, 'blue'), (@space_id, 2, 'green'), (@space_id, 3, 'yellow'), (@space_id, 4, 'orange'),
    (@space_id, 5, 'purple');

-- name: RosterOf :many
SELECT number, colour, account_id, name, roles
FROM spaces.roster_place
WHERE space_id = @space_id
ORDER BY number;

-- name: SetPlace :exec
UPDATE spaces.roster_place
SET colour = @colour, account_id = sqlc.narg(account_id), name = sqlc.narg(name), roles = @roles
WHERE space_id = @space_id AND number = @number;
