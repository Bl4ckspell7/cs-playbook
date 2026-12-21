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
)

// Store keeps accounts, logins, sessions, sign-in flows and invites.
type Store interface {
	// InTx runs fn with a store whose calls share one transaction, committed when fn returns nil.
	InTx(ctx context.Context, fn func(Store) error) error

	AccountByID(ctx context.Context, id uuid.UUID) (Account, error)
	AccountByLogin(ctx context.Context, provider, subject string) (Account, error)
	CreateAccount(ctx context.Context, a NewAccount) (Account, error)
	CreateLogin(ctx context.Context, provider, subject string, account uuid.UUID) error
	TouchLogin(ctx context.Context, provider, subject string, now time.Time) error
	GrantAdmin(ctx context.Context, account uuid.UUID, by *uuid.UUID) error
	AdminExists(ctx context.Context) (bool, error)
	// AccountCreated records the event in the outbox; only inside InTx.
	AccountCreated(ctx context.Context, e AccountCreated) error

	// CreateSession also deletes every expired session.
	CreateSession(ctx context.Context, tokenHash []byte, account uuid.UUID, now, expires time.Time) error
	SessionByToken(ctx context.Context, tokenHash []byte, now time.Time) (Session, error)
	ExtendSession(ctx context.Context, id uuid.UUID, now, expires time.Time) error
	DeleteSession(ctx context.Context, tokenHash []byte) error

	// CreateFlow also deletes every expired flow.
	CreateFlow(ctx context.Context, stateHash []byte, f Flow, now time.Time) error
	// FlowByState returns an unexpired flow; lock holds its row until the transaction ends.
	FlowByState(ctx context.Context, stateHash []byte, now time.Time, lock bool) (Flow, error)
	SetFlowIdentity(ctx context.Context, id uuid.UUID, subject, name string, expires time.Time) error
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

// External is the person a login provider vouches for.
type External struct {
	Subject string // the provider's stable id for them
	Name    string // their name there, to suggest a username and display name from
}

// StartInput is what a provider needs to send the browser off.
type StartInput struct {
	State    string   // ties the callback to this flow and this browser
	Callback *url.URL // where the provider sends the browser back, without a query
	Hint     string   // what the person typed, for providers that take a name
}

// VerifyInput is the provider's answer as it arrived at the callback.
type VerifyInput struct {
	State    string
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
