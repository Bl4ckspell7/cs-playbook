// Package postgres keeps the spaces module's data in Postgres, schema spaces.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	identity "github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres/spacesdb"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/seal"
)

// PersonalSpaces gives each new account its personal space, in the transaction that creates the
// account: no account is ever without one.
func PersonalSpaces() events.Subscriber {
	return events.Subscriber{
		Name:  "spaces.personal_spaces",
		Types: []string{identity.AccountCreatedEvent},
		Within: func(ctx context.Context, tx pgx.Tx, e events.Delivered) error {
			var created identity.AccountCreated
			if err := json.Unmarshal(e.Payload, &created); err != nil {
				return fmt.Errorf("spaces: read %s: %w", e.Type, err)
			}
			return spacesdb.New(tx).InsertPersonalSpace(ctx, created.AccountID)
		},
	}
}

// Store implements app.Store.
type Store struct {
	pool      *pgxpool.Pool
	q         *spacesdb.Queries
	tx        pgx.Tx // set inside InTx
	publisher *events.Publisher
	box       *seal.Box
}

var _ app.Store = (*Store)(nil)

// New returns a store on pool that records events through publisher and encrypts the teams' details
// with box.
func New(pool *pgxpool.Pool, publisher *events.Publisher, box *seal.Box) *Store {
	return &Store{pool: pool, q: spacesdb.New(pool), publisher: publisher, box: box}
}

// InTx runs fn in a transaction, or in the current one when there is one.
func (s *Store) InTx(ctx context.Context, fn func(app.Store) error) error {
	return s.inTx(ctx, func(st *Store) error { return fn(st) })
}

func (s *Store) inTx(ctx context.Context, fn func(*Store) error) error {
	if s.tx != nil {
		return fn(s)
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(&Store{pool: s.pool, q: spacesdb.New(tx), tx: tx, publisher: s.publisher, box: s.box})
	})
}

// notFound turns pgx's "no rows" into the app's.
func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return app.ErrNotFound
	}
	return err
}

// PersonalSpace implements app.Store.
func (s *Store) PersonalSpace(ctx context.Context, account uuid.UUID) (uuid.UUID, error) {
	id, err := s.q.PersonalSpace(ctx, account)
	return id, notFound(err)
}

// LockTeamsOf implements app.Store.
func (s *Store) LockTeamsOf(ctx context.Context, account uuid.UUID) error {
	if s.tx == nil {
		return errors.New("spaces: LockTeamsOf outside a transaction")
	}
	_, err := s.q.LockPersonalSpace(ctx, account)
	return notFound(err)
}

// TeamsOf implements app.Store.
func (s *Store) TeamsOf(ctx context.Context, account uuid.UUID) ([]app.Membership, error) {
	rows, err := s.q.TeamsOf(ctx, account)
	if err != nil {
		return nil, err
	}
	out := make([]app.Membership, 0, len(rows))
	for _, r := range rows {
		out = append(out, app.Membership{
			Space: r.SpaceID, Slug: r.Slug, Name: r.Name, Tag: r.Tag, Role: policy.Role(r.Role), Members: int(r.Members),
		})
	}
	return out, nil
}

// CountOwnedTeams implements app.Store.
func (s *Store) CountOwnedTeams(ctx context.Context, account uuid.UUID) (int, error) {
	n, err := s.q.CountOwnedTeams(ctx, account)
	return int(n), err
}

// Role implements app.Store.
func (s *Store) Role(ctx context.Context, space, account uuid.UUID) (policy.Role, error) {
	role, err := s.q.RoleIn(ctx, spacesdb.RoleInParams{SpaceID: space, AccountID: account})
	if errors.Is(err, pgx.ErrNoRows) {
		return policy.Nobody, nil
	}
	return policy.Role(role), err
}

// CreateTeam implements app.Store.
func (s *Store) CreateTeam(ctx context.Context, t app.NewTeam, owner uuid.UUID, now time.Time) error {
	return s.inTx(ctx, func(s *Store) error {
		space, err := s.q.InsertTeamSpace(ctx, now)
		if err != nil {
			return err
		}
		if err := s.q.InsertTeam(ctx, spacesdb.InsertTeamParams{SpaceID: space, Name: t.Name, Tag: t.Tag}); err != nil {
			return err
		}
		if err := s.addSlug(ctx, space, t.Slug, now); err != nil {
			return err
		}
		if err := s.q.InsertRoster(ctx, space); err != nil {
			return err
		}
		return s.q.InsertMember(ctx, spacesdb.InsertMemberParams{
			SpaceID: space, AccountID: owner, Role: string(policy.Owner), Now: now,
		})
	})
}

func (s *Store) addSlug(ctx context.Context, space uuid.UUID, slug string, now time.Time) error {
	n, err := s.q.InsertSlug(ctx, spacesdb.InsertSlugParams{Slug: slug, SpaceID: space, Now: now})
	if err == nil && n == 0 {
		return app.ErrSlugTaken
	}
	return err
}

// TeamBySlug implements app.Store.
func (s *Store) TeamBySlug(ctx context.Context, slug string, lock bool) (app.Team, error) {
	if lock {
		if s.tx == nil {
			return app.Team{}, errors.New("spaces: locking a team outside a transaction")
		}
		if _, err := s.q.LockTeamBySlug(ctx, slug); err != nil {
			return app.Team{}, notFound(err)
		}
	}
	return s.team(ctx, slug)
}

// TeamByID implements app.Store.
func (s *Store) TeamByID(ctx context.Context, space uuid.UUID, lock bool) (app.Team, error) {
	if lock {
		if s.tx == nil {
			return app.Team{}, errors.New("spaces: locking a team outside a transaction")
		}
		if _, err := s.q.LockTeam(ctx, space); err != nil {
			return app.Team{}, notFound(err)
		}
	}
	slug, err := s.q.CurrentSlug(ctx, space)
	if err != nil {
		return app.Team{}, notFound(err)
	}
	return s.team(ctx, slug)
}

func (s *Store) team(ctx context.Context, slug string) (app.Team, error) {
	r, err := s.q.TeamBySlug(ctx, slug)
	if err != nil {
		return app.Team{}, notFound(err)
	}
	links, err := s.q.LinksOf(ctx, r.SpaceID)
	if err != nil {
		return app.Team{}, err
	}
	t := app.Team{
		Space: r.SpaceID, Slug: r.Slug, Name: r.Name, Tag: r.Tag, About: r.About, DiscordInvite: r.DiscordInvite,
		Public: r.Public, AcceptsRequests: r.AcceptsRequests, Members: int(r.Members), OpenRequests: int(r.OpenRequests),
		Links: make([]domain.Link, 0, len(links)),
	}
	for _, l := range links {
		t.Links = append(t.Links, domain.Link{Label: l.Label, URL: l.Url})
	}
	return t, nil
}

// UpdateTeam implements app.Store.
func (s *Store) UpdateTeam(ctx context.Context, space uuid.UUID, c app.TeamChange) error {
	return s.inTx(ctx, func(s *Store) error {
		err := s.q.UpdateTeam(ctx, spacesdb.UpdateTeamParams{
			SpaceID: space, Name: c.Name, Tag: c.Tag, About: c.About, DiscordInvite: c.DiscordInvite, Public: c.Public,
			AcceptsRequests: c.AcceptsRequests,
		})
		if err != nil || c.Links == nil {
			return err
		}
		if err := s.q.DeleteLinks(ctx, space); err != nil {
			return err
		}
		p := spacesdb.InsertLinksParams{SpaceID: space}
		for _, l := range *c.Links {
			p.Labels = append(p.Labels, l.Label)
			p.Urls = append(p.Urls, l.URL)
		}
		return s.q.InsertLinks(ctx, p)
	})
}

// MoveTeam implements app.Store.
func (s *Store) MoveTeam(ctx context.Context, space uuid.UUID, slug string, keep int, now time.Time) error {
	return s.inTx(ctx, func(s *Store) error {
		if err := s.q.RetireSlug(ctx, spacesdb.RetireSlugParams{SpaceID: space, Now: now}); err != nil {
			return err
		}
		revived, err := s.q.ReviveSlug(ctx, spacesdb.ReviveSlugParams{Slug: slug, SpaceID: space, Now: now})
		if err != nil {
			return err
		}
		if revived == 0 {
			if err := s.addSlug(ctx, space, slug, now); err != nil {
				return err
			}
		}
		return s.q.DropOldSlugs(ctx, spacesdb.DropOldSlugsParams{SpaceID: space, Keep: int32(keep)}) //nolint:gosec // domain.OldSlugsMax
	})
}

// DeleteTeam implements app.Store.
func (s *Store) DeleteTeam(ctx context.Context, space uuid.UUID) error {
	if s.tx == nil {
		return errors.New("spaces: DeleteTeam outside a transaction")
	}
	e := events.Event{Type: app.TeamDeletedEvent, Payload: app.TeamDeleted{SpaceID: space}}
	if _, err := s.publisher.Publish(ctx, s.tx, e); err != nil {
		return err
	}
	return s.q.DeleteSpace(ctx, space)
}
