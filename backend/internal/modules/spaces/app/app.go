// Package app holds the spaces module's use cases: the personal space of each account, teams, and who
// may do what in a space. It defines the port its adapters implement.
package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
)

// Team is a team as its page and settings show it.
type Team struct {
	Space         uuid.UUID
	Slug          string // the current address
	Name          string
	Tag           string // "" for none
	About         string
	Links         []domain.Link
	DiscordInvite string // "" for none
	Public        bool
	Members       int
	// Role is the actor's; policy.Nobody for someone outside the team.
	Role policy.Role
}

// NewTeam is a team to create.
type NewTeam struct {
	Name string
	Tag  string
	Slug string
}

// TeamChange is what to change about a team: only the fields that are set.
type TeamChange struct {
	Name          *string
	Tag           *string
	Slug          *string
	About         *string
	Links         *[]domain.Link
	DiscordInvite *string
	Public        *bool
}

// Membership is a team an account belongs to.
type Membership struct {
	Space   uuid.UUID
	Slug    string
	Name    string
	Tag     string
	Role    policy.Role
	Members int
}

// TeamDeleted is the event of a deleted team, for the modules that kept something in it.
type TeamDeleted struct {
	SpaceID uuid.UUID `json:"spaceId"`
}

// TeamDeletedEvent is the outbox type of TeamDeleted. It is published before the space's row goes, so
// what refers to it can go first.
const TeamDeletedEvent = "spaces.team_deleted"

// What the store answers when a row isn't there or an address is taken.
var (
	ErrNotFound  = errors.New("spaces: not found")
	ErrSlugTaken = errors.New("spaces: the address is taken")
)

// Store keeps the spaces, their members and the teams.
type Store interface {
	// InTx runs fn with a store whose calls share one transaction, committed when fn returns nil.
	InTx(ctx context.Context, fn func(Store) error) error

	PersonalSpace(ctx context.Context, account uuid.UUID) (uuid.UUID, error)
	// LockTeamsOf holds the account's personal space until the transaction ends, so the changes that
	// count its teams take turns; only inside InTx.
	LockTeamsOf(ctx context.Context, account uuid.UUID) error
	// TeamsOf returns the teams the account belongs to, sorted by name.
	TeamsOf(ctx context.Context, account uuid.UUID) ([]Membership, error)
	CountOwnedTeams(ctx context.Context, account uuid.UUID) (int, error)
	// Role returns the account's role in a space, policy.Nobody when it has none.
	Role(ctx context.Context, space, account uuid.UUID) (policy.Role, error)

	// CreateTeam creates a private team with its owner. It fails with ErrSlugTaken.
	CreateTeam(ctx context.Context, t NewTeam, owner uuid.UUID, now time.Time) error
	// TeamBySlug finds the team at an address, an old one included. Its Role is left empty. lock holds
	// the team until the transaction ends.
	TeamBySlug(ctx context.Context, slug string, lock bool) (Team, error)
	// UpdateTeam changes the set fields, except for the address.
	UpdateTeam(ctx context.Context, space uuid.UUID, c TeamChange) error
	// MoveTeam gives the team a new address, or one of its old ones back, and keeps the last keep of
	// its earlier ones. It fails with ErrSlugTaken.
	MoveTeam(ctx context.Context, space uuid.UUID, slug string, keep int, now time.Time) error
	// DeleteTeam deletes the space with all the module keeps in it, and records the event in the
	// outbox; only inside InTx.
	DeleteTeam(ctx context.Context, space uuid.UUID) error
}

// Options configures a Service.
type Options struct {
	Store  Store
	Logger *slog.Logger     // nil logs nothing
	Now    func() time.Time // nil means time.Now
}

// Service runs the spaces use cases.
type Service struct {
	store  Store
	logger *slog.Logger
	now    func() time.Time
}

// New returns a Service.
func New(o Options) *Service {
	s := &Service{store: o.Store, logger: o.Logger, now: o.Now}
	if s.logger == nil {
		s.logger = slog.New(slog.DiscardHandler)
	}
	if s.now == nil {
		s.now = time.Now
	}
	return s
}

// Access returns the actor's role in a space, for policy.Can: every module asks it before it reads or
// changes something there.
func (s *Service) Access(ctx context.Context, a actor.Actor, space uuid.UUID) (policy.Role, error) {
	return access(ctx, s.store, a, space)
}

func access(ctx context.Context, st Store, a actor.Actor, space uuid.UUID) (policy.Role, error) {
	if !a.SignedIn() {
		return policy.Nobody, nil
	}
	return st.Role(ctx, space, a.AccountID)
}
