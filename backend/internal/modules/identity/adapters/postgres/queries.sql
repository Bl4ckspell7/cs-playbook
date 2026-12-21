-- name: AccountByID :one
SELECT a.id, a.username, a.display_name, a.created_at,
    EXISTS (SELECT 1 FROM identity.admin ad WHERE ad.account_id = a.id) AS admin
FROM identity.account a
WHERE a.id = @id;

-- name: AccountByLogin :one
SELECT a.id, a.username, a.display_name, a.created_at,
    EXISTS (SELECT 1 FROM identity.admin ad WHERE ad.account_id = a.id) AS admin
FROM identity.account a
JOIN identity.login l ON l.account_id = a.id
WHERE l.provider = @provider AND l.subject = @subject;

-- name: InsertAccount :one
INSERT INTO identity.account (username, display_name, invited_by, invite_id)
VALUES (@username, @display_name, @invited_by, @invite_id)
RETURNING id, created_at;

-- name: InsertLogin :exec
INSERT INTO identity.login (provider, subject, account_id)
VALUES (@provider, @subject, @account_id);

-- name: TouchLogin :exec
UPDATE identity.login SET last_used_at = @now
WHERE provider = @provider AND subject = @subject;

-- name: InsertAdmin :exec
INSERT INTO identity.admin (account_id, granted_by)
VALUES (@account_id, @granted_by)
ON CONFLICT (account_id) DO NOTHING;

-- name: AdminExists :one
SELECT EXISTS (SELECT 1 FROM identity.admin);

-- name: DeleteExpiredSessions :exec
DELETE FROM identity.session WHERE expires_at <= @now;

-- name: InsertSession :exec
INSERT INTO identity.session (token_hash, account_id, created_at, last_seen_at, expires_at)
VALUES (@token_hash, @account_id, @now, @now, @expires_at);

-- name: SessionByToken :one
SELECT s.id, s.account_id, s.last_seen_at, s.expires_at,
    EXISTS (SELECT 1 FROM identity.admin ad WHERE ad.account_id = s.account_id) AS admin
FROM identity.session s
WHERE s.token_hash = @token_hash AND s.expires_at > @now;

-- name: ExtendSession :exec
UPDATE identity.session SET last_seen_at = @now, expires_at = @expires_at
WHERE id = @id;

-- name: DeleteSession :exec
DELETE FROM identity.session WHERE token_hash = @token_hash;

-- name: DeleteExpiredFlows :exec
DELETE FROM identity.login_flow WHERE expires_at <= @now;

-- name: InsertFlow :exec
INSERT INTO identity.login_flow (state_hash, provider, return_to, invite_id, created_at, expires_at)
VALUES (@state_hash, @provider, @return_to, @invite_id, @now, @expires_at);

-- name: FlowByState :one
SELECT id, provider, return_to, invite_id, subject, name, expires_at
FROM identity.login_flow
WHERE state_hash = @state_hash AND expires_at > @now;

-- name: LockFlowByState :one
SELECT id, provider, return_to, invite_id, subject, name, expires_at
FROM identity.login_flow
WHERE state_hash = @state_hash AND expires_at > @now
FOR UPDATE;

-- name: SetFlowIdentity :exec
UPDATE identity.login_flow SET subject = @subject, name = @name, expires_at = @expires_at
WHERE id = @id;

-- name: DeleteFlow :exec
DELETE FROM identity.login_flow WHERE id = @id;

-- name: InsertInvite :one
INSERT INTO identity.invite (code_hash, note, grants_admin, max_uses, created_by, created_at, expires_at)
VALUES (@code_hash, @note, @grants_admin, @max_uses, @created_by, @now, @expires_at)
RETURNING id;

-- name: InviteByCode :one
SELECT id, note, grants_admin, max_uses, uses, created_by, created_at, expires_at, revoked_at
FROM identity.invite
WHERE code_hash = @code_hash;

-- name: InviteByID :one
SELECT id, note, grants_admin, max_uses, uses, created_by, created_at, expires_at, revoked_at
FROM identity.invite
WHERE id = @id;

-- Counts one use, unless the invite is used up, revoked or expired. Concurrent sign-ups wait for each
-- other on the row, so a one-use invite is used once.
-- name: UseInvite :one
UPDATE identity.invite SET uses = uses + 1
WHERE id = @id AND uses < max_uses AND revoked_at IS NULL AND expires_at > @now
RETURNING grants_admin, created_by;

-- Invites that still work come first, so the limit never hides one an admin may need to revoke.
-- name: ListInvites :many
SELECT i.id, i.note, i.grants_admin, i.max_uses, i.uses, i.created_by, i.created_at, i.expires_at,
    i.revoked_at, a.username AS created_by_username
FROM identity.invite i
LEFT JOIN identity.account a ON a.id = i.created_by
ORDER BY (i.revoked_at IS NULL AND i.uses < i.max_uses AND i.expires_at > @now::timestamptz) DESC,
    i.created_at DESC, i.id DESC
LIMIT 200;

-- name: RevokeInvite :execrows
UPDATE identity.invite SET revoked_at = coalesce(revoked_at, @now::timestamptz)
WHERE id = @id;

-- Bootstrap runs one at a time, so each new link can revoke every earlier one.
-- name: LockBootstrap :exec
SELECT pg_advisory_xact_lock(hashtext('identity.bootstrap'));

-- name: RevokeBootstrapInvites :exec
UPDATE identity.invite SET revoked_at = @now::timestamptz
WHERE grants_admin AND created_by IS NULL AND revoked_at IS NULL AND uses < max_uses;
