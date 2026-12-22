package app

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/google/uuid"
)

// What the store answers when a row isn't there or a unique key is taken.
var (
	ErrNotFound      = errors.New("identity: not found")
	ErrUsernameTaken = errors.New("identity: username taken")
	ErrLoginTaken    = errors.New("identity: login belongs to another account")
	ErrProviderTaken = errors.New("identity: the account has a login of this provider already")
)

// Store keeps accounts, logins, passwords, sessions, sign-in flows, invites and the sign-in throttle.
type Store interface {
	// InTx runs fn with a store whose calls share one transaction, committed when fn returns nil.
	InTx(ctx context.Context, fn func(Store) error) error

	AccountByID(ctx context.Context, id uuid.UUID) (Account, error)
	AccountByLogin(ctx context.Context, provider, subject string) (Account, error)
	// AccountByUsername finds an account by its username, ignoring case.
	AccountByUsername(ctx context.Context, username string) (Account, error)
	// People returns the people behind these ids; an id nobody has is missing.
	People(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]Person, error)
	CreateAccount(ctx context.Context, a NewAccount) (Account, error)
	// CreateLogin gives account the login of who at provider, with their handle. It fails with
	// ErrLoginTaken or ErrProviderTaken.
	CreateLogin(ctx context.Context, provider string, who External, account uuid.UUID) error
	// TouchLogin records a sign-in and the handle who has now.
	TouchLogin(ctx context.Context, provider string, who External, now time.Time) error
	// LoginsOf returns the account's logins, sorted by provider.
	LoginsOf(ctx context.Context, account uuid.UUID) ([]Login, error)
	// DeleteLogin reports whether the account had a login of this provider.
	DeleteLogin(ctx context.Context, account uuid.UUID, provider string) (bool, error)
	// LockAccount holds the account's row until the transaction ends, so changes to its sign-in
	// methods take turns; only inside InTx.
	LockAccount(ctx context.Context, account uuid.UUID) error
	GrantAdmin(ctx context.Context, account uuid.UUID, by *uuid.UUID) error
	AdminExists(ctx context.Context) (bool, error)
	// AccountCreated records the event in the outbox; only inside InTx.
	AccountCreated(ctx context.Context, e AccountCreated) error

	// PasswordHash returns the account's password hash; ErrNotFound when it has no password.
	PasswordHash(ctx context.Context, account uuid.UUID) (string, error)
	HasPassword(ctx context.Context, account uuid.UUID) (bool, error)
	SetPassword(ctx context.Context, account uuid.UUID, hash string, now time.Time) error
	// PasswordUsed records a sign-in with the password, whose hash was verified; a rehash that isn't
	// empty replaces it. It reports false, and changes nothing, when the stored hash isn't verified
	// any more: the password changed meanwhile.
	PasswordUsed(ctx context.Context, account uuid.UUID, now time.Time, verified, rehash string) (bool, error)
	// ReplaceRecoveryCodes deletes the account's recovery codes and stores these.
	ReplaceRecoveryCodes(ctx context.Context, account uuid.UUID, hashes [][]byte, now time.Time) error
	// UseRecoveryCode reports whether the account had this code unused; now it is used.
	UseRecoveryCode(ctx context.Context, account uuid.UUID, hash []byte, now time.Time) (bool, error)
	RecoveryCodesLeft(ctx context.Context, account uuid.UUID) (int, error)

	// CreatePasswordReset also ends the account's earlier open links, and deletes the links that
	// expired before cutoff.
	CreatePasswordReset(ctx context.Context, tokenHash []byte, r NewPasswordReset, now, cutoff time.Time) error
	// PasswordResetByToken finds a link; lock holds its row until the transaction ends.
	PasswordResetByToken(ctx context.Context, tokenHash []byte, lock bool) (PasswordReset, error)
	UsePasswordReset(ctx context.Context, id uuid.UUID, now time.Time) error

	// SweepThrottles drops keys nobody tried since resetBefore. It never waits on a key in use, so
	// it runs outside the attempts' transactions.
	SweepThrottles(ctx context.Context, now, resetBefore time.Time) error
	// CountAttempt counts a sign-in attempt against key, unless the key is blocked at now, and keeps
	// its row locked until the transaction ends. A count whose last attempt came before resetBefore
	// starts again. It returns the count and the end of the block in force, if any.
	CountAttempt(ctx context.Context, key string, now, resetBefore time.Time) (attempts int, blockedUntil *time.Time, err error)
	// Block keeps key blocked until until, or longer if it is already.
	Block(ctx context.Context, key string, until time.Time) error
	// ForgiveAttempt takes back the count of a successful attempt.
	ForgiveAttempt(ctx context.Context, key string, now time.Time) error
	ClearThrottle(ctx context.Context, key string) error

	// CreateSession also deletes every expired session.
	CreateSession(ctx context.Context, tokenHash []byte, account uuid.UUID, now, expires time.Time) error
	SessionByToken(ctx context.Context, tokenHash []byte, now time.Time) (Session, error)
	ExtendSession(ctx context.Context, id uuid.UUID, now, expires time.Time) error
	DeleteSession(ctx context.Context, tokenHash []byte) error
	// DeleteSessionsOf signs the account out everywhere.
	DeleteSessionsOf(ctx context.Context, account uuid.UUID) error
	// DeleteOtherSessions signs the account out everywhere but in the session keep.
	DeleteOtherSessions(ctx context.Context, account uuid.UUID, keep []byte) error

	// CreateFlow also deletes every expired flow.
	CreateFlow(ctx context.Context, stateHash []byte, f Flow, now time.Time) error
	// FlowByState returns an unexpired flow; lock holds its row until the transaction ends.
	FlowByState(ctx context.Context, stateHash []byte, now time.Time, lock bool) (Flow, error)
	// SetFlowIdentity records who the provider vouched for, and drops the flow's verifier.
	SetFlowIdentity(ctx context.Context, id uuid.UUID, who External, expires time.Time) error
	DeleteFlow(ctx context.Context, id uuid.UUID) error

	CreateInvite(ctx context.Context, codeHash []byte, i NewInvite, now time.Time) (uuid.UUID, error)
	InviteByCode(ctx context.Context, codeHash []byte) (Invite, error)
	InviteByID(ctx context.Context, id uuid.UUID) (Invite, error)
	// UseInvite counts one use; ErrNotFound when the invite is used up, revoked or expired.
	UseInvite(ctx context.Context, id uuid.UUID, now time.Time) (UsedInvite, error)
	// ListInvites returns the invites that still work first, then the newest.
	ListInvites(ctx context.Context, now time.Time) ([]Invite, error)
	// RevokeInvite reports whether the invite exists.
	RevokeInvite(ctx context.Context, id uuid.UUID, now time.Time) (bool, error)
	RevokeBootstrapInvites(ctx context.Context, now time.Time) error
	// LockBootstrap holds the bootstrap lock until the transaction ends; only inside InTx.
	LockBootstrap(ctx context.Context) error
}

// PasswordHasher hashes passwords with a slow hash.
type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	// Verify reports whether password matches encoded, and whether encoded should be replaced by a
	// fresh Hash because its parameters are outdated.
	Verify(ctx context.Context, password, encoded string) (ok, outdated bool, err error)
}

// CommonPasswords knows the most used passwords.
type CommonPasswords interface {
	// Contains reports whether password, NFKC-normalised already, is one of them, ignoring case.
	Contains(password string) bool
}

// External is the person a login provider vouches for.
type External struct {
	Subject string // the provider's stable id for them
	Name    string // their name there, to suggest a display name from (and a username without a Handle)
	Handle  string // their unique @name there, if the provider has such, to suggest a username from
}

// StartInput is what a provider needs to send the browser off.
type StartInput struct {
	State    string   // ties the callback to this flow and this browser
	Verifier string   // a secret of this flow that no URL carries, for PKCE; Verify gets it again
	Callback *url.URL // where the provider sends the browser back, without a query
	Hint     string   // what the person typed, for providers that take a name
}

// VerifyInput is the provider's answer as it arrived at the callback.
type VerifyInput struct {
	State    string
	Verifier string
	Callback *url.URL
	Query    url.Values
}

// LoginProvider is one way to sign in: Steam, Discord, a password, or the dev sign-in.
type LoginProvider interface {
	Name() string
	// Start returns where to send the browser. An apperr reaches the user as it is.
	Start(ctx context.Context, in StartInput) (string, error)
	// Verify checks the provider's answer and returns who signed in.
	Verify(ctx context.Context, in VerifyInput) (External, error)
}

// NameFinder is a provider whose answer carries no name, but that can look one up: Verify leaves
// External.Name empty, and the sign-up form asks FindName.
type NameFinder interface {
	// FindName returns the name of the person with this subject; "" when it has none to offer.
	FindName(ctx context.Context, subject string) (string, error)
}
