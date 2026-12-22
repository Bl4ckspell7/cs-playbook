package app

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
)

// The codes of the failures the web app words itself; domain.CodeSlugReserved and
// actor.CodeSignInAgain are the others.
const (
	CodeSlugTaken    = "slug-taken"
	CodeTooManyTeams = "too-many-teams"
)

// Spaces are the spaces an account can switch between.
type Spaces struct {
	Personal uuid.UUID
	Teams    []Membership
}

// Spaces returns the actor's spaces.
func (s *Service) Spaces(ctx context.Context, a actor.Actor) (Spaces, error) {
	if err := a.RequireSignIn(); err != nil {
		return Spaces{}, err
	}
	personal, err := s.store.PersonalSpace(ctx, a.AccountID)
	if err != nil {
		return Spaces{}, err
	}
	teams, err := s.store.TeamsOf(ctx, a.AccountID)
	if err != nil {
		return Spaces{}, err
	}
	return Spaces{Personal: personal, Teams: teams}, nil
}

// CreateTeam creates a private team that the actor owns.
func (s *Service) CreateTeam(ctx context.Context, a actor.Actor, in NewTeam) (Team, error) {
	if err := a.RequireSignIn(); err != nil {
		return Team{}, err
	}
	var err error
	if in.Name, err = domain.CleanName(in.Name); err != nil {
		return Team{}, invalid(err)
	}
	if in.Tag, err = domain.CleanTag(in.Tag); err != nil {
		return Team{}, invalid(err)
	}
	if err := domain.CheckSlug(in.Slug); err != nil {
		return Team{}, invalid(err)
	}
	var out Team
	err = s.store.InTx(ctx, func(st Store) error {
		// Two teams created at once would each see room for one more.
		if err := st.LockTeamsOf(ctx, a.AccountID); err != nil {
			return err
		}
		owned, err := st.CountOwnedTeams(ctx, a.AccountID)
		if err != nil {
			return err
		}
		if owned >= domain.OwnedTeamsMax {
			return apperr.Coded(apperr.Conflict, CodeTooManyTeams, "You own 10 teams, which is the most an account can have.")
		}
		if err := st.CreateTeam(ctx, in, a.AccountID, s.now()); err != nil {
			return slugTaken(err)
		}
		out, err = find(ctx, st, a, in.Slug, false)
		return err
	})
	if err != nil {
		return Team{}, err
	}
	s.logger.InfoContext(ctx, "team created", "space", out.Space, "account", a.AccountID)
	return out, nil
}

// Team returns the team at an address, an old one included: a public team to anyone, a private one to
// its members only.
func (s *Service) Team(ctx context.Context, a actor.Actor, slug string) (Team, error) {
	t, err := find(ctx, s.store, a, slug, false)
	if err == nil && a.SignedIn() && t.Role == policy.Nobody {
		t.Requested, err = s.store.HasJoinRequest(ctx, t.Space, a.AccountID)
	}
	return t, err
}

// UpdateTeam changes a team's page and settings.
func (s *Service) UpdateTeam(ctx context.Context, a actor.Actor, slug string, c TeamChange) (Team, error) {
	var out Team
	err := s.manage(ctx, a, slug, "Only the team's owner and admins can change its settings.", func(st Store, t Team) error {
		if err := clean(&c, t.Slug); err != nil {
			return invalid(err)
		}
		if err := st.UpdateTeam(ctx, t.Space, c); err != nil {
			return err
		}
		if c.Public != nil && !*c.Public {
			// Whoever asked can't see the team any more, and so couldn't take the request back.
			if err := st.DeleteJoinRequests(ctx, t.Space); err != nil {
				return err
			}
		}
		if c.Slug != nil && *c.Slug != t.Slug {
			if err := st.MoveTeam(ctx, t.Space, *c.Slug, domain.OldSlugsMax, s.now()); err != nil {
				return slugTaken(err)
			}
			t.Slug = *c.Slug
		}
		var err error
		out, err = find(ctx, st, a, t.Slug, false)
		return err
	})
	if err != nil {
		return Team{}, err
	}
	return out, nil
}

// clean checks the set fields and brings them to the form they are stored in. A team keeps the address
// it has, even one that is reserved since.
func clean(c *TeamChange, current string) error {
	for _, f := range []struct {
		value *string
		clean func(string) (string, error)
	}{
		{c.Name, domain.CleanName},
		{c.Tag, domain.CleanTag},
		{c.About, domain.CleanAbout},
		{c.DiscordInvite, domain.CleanDiscordInvite},
	} {
		if f.value == nil {
			continue
		}
		v, err := f.clean(*f.value)
		if err != nil {
			return err
		}
		*f.value = v
	}
	if c.Links != nil {
		links, err := domain.CleanLinks(*c.Links)
		if err != nil {
			return err
		}
		c.Links = &links
	}
	if c.Slug != nil && *c.Slug != current {
		return domain.CheckSlug(*c.Slug)
	}
	return nil
}

// DeleteTeam deletes a team for good, with everything in it. Only its owner can, shortly after signing
// in.
func (s *Service) DeleteTeam(ctx context.Context, a actor.Actor, slug string) error {
	if err := a.RequireSignIn(); err != nil {
		return err
	}
	var space uuid.UUID
	err := s.store.InTx(ctx, func(st Store) error {
		t, err := find(ctx, st, a, slug, true)
		if err != nil {
			return err
		}
		if !policy.Can(t.Role, policy.Own) {
			return apperr.New(apperr.Forbidden, "Only the team's owner can delete it.")
		}
		if err := a.RequireRecent(s.now(), "Sign in again to delete the team."); err != nil {
			return err
		}
		space = t.Space
		return st.DeleteTeam(ctx, t.Space)
	})
	if err != nil {
		return err
	}
	s.logger.InfoContext(ctx, "team deleted", "space", space, "account", a.AccountID)
	return nil
}

// find returns the team at an address if the actor may know about it. For anyone else a private team
// fails exactly like an address nobody has.
func find(ctx context.Context, st Store, a actor.Actor, slug string, lock bool) (Team, error) {
	t, err := st.TeamBySlug(ctx, strings.ToLower(slug), lock)
	if err == nil {
		t.Role, err = access(ctx, st, a, t.Space)
	}
	if errors.Is(err, ErrNotFound) || err == nil && !t.Public && !policy.Can(t.Role, policy.View) {
		return Team{}, apperr.New(apperr.NotFound, "There is no team at this address, or it is private.")
	}
	return t, err
}

// invalid turns a broken rule into an expected failure.
func invalid(err error) error {
	var re *domain.RuleError
	if errors.As(err, &re) {
		return apperr.Coded(apperr.Invalid, re.Code, re.Message)
	}
	return err
}

func slugTaken(err error) error {
	if errors.Is(err, ErrSlugTaken) {
		return apperr.Coded(apperr.Conflict, CodeSlugTaken, "Another team has this address.")
	}
	return err
}
