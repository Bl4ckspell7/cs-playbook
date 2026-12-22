package app

import (
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/domain"
)

// Account is a person's account.
type Account struct {
	ID          uuid.UUID
	Username    string
	DisplayName string
	Admin       bool
	CreatedAt   time.Time
}

// NewAccount is an account to create.
type NewAccount struct {
	Username    string
	DisplayName string
	InvitedBy   *uuid.UUID
	InviteID    *uuid.UUID
}

// AccountCreated is the event of a new account, for the modules that set things up for it.
type AccountCreated struct {
	AccountID uuid.UUID `json:"accountId"`
	InviteID  uuid.UUID `json:"inviteId"`
}

// AccountCreatedEvent is the outbox type of AccountCreated.
const AccountCreatedEvent = "identity.account_created"

// Session is a signed-in browser.
type Session struct {
	ID         uuid.UUID
	AccountID  uuid.UUID
	Admin      bool
	SignedInAt time.Time // every sign-in makes a new session
	LastSeenAt time.Time
	ExpiresAt  time.Time
}

// Flow is a sign-in in progress. Its External is empty until the provider has answered.
type Flow struct {
	ID       uuid.UUID
	Provider string
	ReturnTo string
	InviteID *uuid.UUID
	// LinkAccount is set for a flow that adds the login to this account instead of signing in.
	LinkAccount *uuid.UUID
	// Verifier is the flow's own secret, for providers with PKCE; gone once the provider has answered.
	Verifier string
	External
	ExpiresAt time.Time
}

// Login is a sign-in method of an account at a provider.
type Login struct {
	Provider   string
	Subject    string // the provider's id for the person, such as a SteamID64
	Handle     string // their @name there at the last sign-in; "" for providers without one
	LinkedAt   time.Time
	LastUsedAt time.Time
}

// Invite lets people sign up.
type Invite struct {
	ID                uuid.UUID
	Note              string
	GrantsAdmin       bool
	MaxUses           int
	Uses              int
	CreatedByUsername string // "" for the bootstrap command's links, or a deleted account
	CreatedAt         time.Time
	ExpiresAt         time.Time
	RevokedAt         *time.Time
}

// Status returns the invite's status at now.
func (i Invite) Status(now time.Time) domain.InviteStatus {
	return domain.InviteState{MaxUses: i.MaxUses, Uses: i.Uses, ExpiresAt: i.ExpiresAt, RevokedAt: i.RevokedAt}.Status(now)
}

// NewInvite is an invite to create.
type NewInvite struct {
	Note        string
	GrantsAdmin bool
	MaxUses     int
	CreatedBy   *uuid.UUID
	ExpiresAt   time.Time
}

// PasswordReset is a link to set a new password.
type PasswordReset struct {
	ID        uuid.UUID
	AccountID uuid.UUID
	Username  string
	ExpiresAt time.Time
	UsedAt    *time.Time
}

// Usable reports whether the link still works at now.
func (r PasswordReset) Usable(now time.Time) bool { return r.UsedAt == nil && now.Before(r.ExpiresAt) }

// NewPasswordReset is a link to create.
type NewPasswordReset struct {
	AccountID uuid.UUID
	CreatedBy *uuid.UUID // nil for the reset-password command
	ExpiresAt time.Time
}

// UsedInvite is what signing up needs from the invite it used.
type UsedInvite struct {
	GrantsAdmin bool
	CreatedBy   *uuid.UUID
}
