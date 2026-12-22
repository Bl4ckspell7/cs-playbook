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
INSERT INTO identity.login (provider, subject, handle, account_id)
VALUES (@provider, @subject, @handle, @account_id);

-- name: TouchLogin :exec
UPDATE identity.login SET last_used_at = @now, handle = @handle
WHERE provider = @provider AND subject = @subject;

-- name: LoginsOf :many
SELECT provider, subject, handle, created_at, last_used_at
FROM identity.login
WHERE account_id = @account_id
ORDER BY provider;

-- name: DeleteLogin :execrows
DELETE FROM identity.login WHERE account_id = @account_id AND provider = @provider;

-- Changes to an account's sign-in methods take turns. NO KEY UPDATE: rows that only refer to the
-- account (sessions, logins) can still be added meanwhile.
-- name: LockAccount :exec
SELECT id FROM identity.account WHERE id = @id FOR NO KEY UPDATE;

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
SELECT s.id, s.account_id, s.created_at, s.last_seen_at, s.expires_at,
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
INSERT INTO identity.login_flow
    (state_hash, provider, return_to, invite_id, link_account_id, verifier, created_at, expires_at)
VALUES (@state_hash, @provider, @return_to, @invite_id, @link_account_id, @verifier, @now, @expires_at);

-- name: FlowByState :one
SELECT id, provider, return_to, invite_id, link_account_id, verifier, subject, name, handle, expires_at
FROM identity.login_flow
WHERE state_hash = @state_hash AND expires_at > @now;

-- name: LockFlowByState :one
SELECT id, provider, return_to, invite_id, link_account_id, verifier, subject, name, handle, expires_at
FROM identity.login_flow
WHERE state_hash = @state_hash AND expires_at > @now
FOR UPDATE;

-- The provider has answered, so the verifier has served its purpose.
-- name: SetFlowIdentity :exec
UPDATE identity.login_flow
SET subject = @subject, name = @name, handle = @handle, verifier = NULL, expires_at = @expires_at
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

-- name: AccountByUsername :one
SELECT a.id, a.username, a.display_name, a.created_at,
    EXISTS (SELECT 1 FROM identity.admin ad WHERE ad.account_id = a.id) AS admin
FROM identity.account a
WHERE lower(a.username) = lower(@username);

-- name: PeopleByID :many
SELECT id, username, display_name FROM identity.account WHERE id = ANY(@ids::uuid[]);

-- name: PasswordHash :one
SELECT hash FROM identity.password WHERE account_id = @account_id;

-- name: HasPassword :one
SELECT EXISTS (SELECT 1 FROM identity.password WHERE account_id = @account_id);

-- name: SetPassword :exec
INSERT INTO identity.password (account_id, hash, changed_at)
VALUES (@account_id, @hash, @now)
ON CONFLICT (account_id) DO UPDATE SET hash = excluded.hash, changed_at = excluded.changed_at;

-- Records a sign-in, and a fresh hash when the stored one's parameters are outdated. Only while the
-- stored hash is still the one the password was checked against: a reset or recovery in between wins.
-- name: PasswordUsed :execrows
UPDATE identity.password SET last_used_at = @now::timestamptz, hash = coalesce(sqlc.narg(rehash), hash)
WHERE account_id = @account_id AND hash = @verified;

-- name: DeleteRecoveryCodes :exec
DELETE FROM identity.recovery_code WHERE account_id = @account_id;

-- name: InsertRecoveryCodes :exec
INSERT INTO identity.recovery_code (account_id, code_hash, created_at)
SELECT @account_id, unnest(@code_hashes::bytea[]), @now::timestamptz;

-- name: UseRecoveryCode :execrows
UPDATE identity.recovery_code SET used_at = @now
WHERE account_id = @account_id AND code_hash = @code_hash AND used_at IS NULL;

-- name: RecoveryCodesLeft :one
SELECT count(*) FROM identity.recovery_code WHERE account_id = @account_id AND used_at IS NULL;

-- name: DeleteSessionsOf :exec
DELETE FROM identity.session WHERE account_id = @account_id;

-- name: DeleteOtherSessions :exec
DELETE FROM identity.session WHERE account_id = @account_id AND token_hash <> @keep::bytea;

-- A new link ends the account's earlier open ones. Spent and expired links stay until cutoff, for the
-- record.
-- name: DeleteOldPasswordResets :exec
DELETE FROM identity.password_reset
WHERE (account_id = @account_id AND used_at IS NULL) OR expires_at <= @cutoff::timestamptz;

-- name: InsertPasswordReset :exec
INSERT INTO identity.password_reset (token_hash, account_id, created_by, created_at, expires_at)
VALUES (@token_hash, @account_id, @created_by, @now, @expires_at);

-- name: PasswordResetByToken :one
SELECT r.id, r.account_id, a.username, r.expires_at, r.used_at
FROM identity.password_reset r
JOIN identity.account a ON a.id = r.account_id
WHERE r.token_hash = @token_hash;

-- name: LockPasswordResetByToken :one
SELECT r.id, r.account_id, a.username, r.expires_at, r.used_at
FROM identity.password_reset r
JOIN identity.account a ON a.id = r.account_id
WHERE r.token_hash = @token_hash
FOR UPDATE OF r;

-- name: UsePasswordReset :exec
UPDATE identity.password_reset SET used_at = @now WHERE id = @id;

-- Drops keys nobody tried since reset_before. SKIP LOCKED: it never waits on an attempt in progress,
-- so it can't deadlock with one.
-- name: SweepThrottles :exec
DELETE FROM identity.sign_in_throttle
WHERE key IN (
    SELECT s.key FROM identity.sign_in_throttle s
    WHERE s.last_attempt_at <= @reset_before::timestamptz
        AND (s.blocked_until IS NULL OR s.blocked_until <= @now::timestamptz)
    LIMIT 100
    FOR UPDATE SKIP LOCKED
);

-- Counts an attempt against key, unless the key is blocked at now; the count starts again once the
-- last attempt is older than reset_before. The row stays locked until the transaction ends, so
-- parallel attempts take turns. Returns the count and the block in force.
-- name: CountAttempt :one
INSERT INTO identity.sign_in_throttle AS t (key, attempts, last_attempt_at)
VALUES (@key, 1, @now::timestamptz)
ON CONFLICT (key) DO UPDATE SET
    attempts = CASE
        WHEN t.blocked_until > @now::timestamptz THEN t.attempts
        WHEN t.last_attempt_at <= @reset_before::timestamptz THEN 1
        ELSE t.attempts + 1
    END,
    last_attempt_at = CASE
        WHEN t.blocked_until > @now::timestamptz THEN t.last_attempt_at
        ELSE excluded.last_attempt_at
    END
RETURNING attempts, blocked_until;

-- A successful attempt takes its count back.
-- name: ForgiveAttempt :exec
UPDATE identity.sign_in_throttle SET attempts = attempts - 1 WHERE key = @key AND attempts > 1;

-- name: DeleteForgivenThrottle :exec
DELETE FROM identity.sign_in_throttle
WHERE key = @key AND attempts <= 1 AND (blocked_until IS NULL OR blocked_until <= @now::timestamptz);

-- name: BlockKey :exec
UPDATE identity.sign_in_throttle
SET blocked_until = greatest(coalesce(blocked_until, @until::timestamptz), @until::timestamptz)
WHERE key = @key;

-- name: ClearThrottle :exec
DELETE FROM identity.sign_in_throttle WHERE key = @key;
