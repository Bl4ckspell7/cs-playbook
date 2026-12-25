package app

import (
	"context"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
)

// Place is one of the five on a team's roster. Strats and boards refer to it by its number, so whoever
// takes the place takes over what it has to do.
type Place struct {
	Number int
	Colour string
	// Account is the member on the place; uuid.Nil when it holds someone without an account, or nobody.
	Account  uuid.UUID
	Username string // the member's, filled in for the list
	// Name is the member's display name, or that of someone without an account; "" for nobody.
	Name  string
	Roles []string // in the game
}

// Player is who is on a place: a member by Account, someone without an account by Name, or nobody.
type Player struct {
	Account uuid.UUID
	Name    string
}

// PlaceChange is what to change about a place: only the fields that are set, so two people who change
// different ones don't undo each other.
type PlaceChange struct {
	Player *Player
	Colour *string
	Roles  *[]string
}

// Roster returns the team's five places to its members.
func (s *Service) Roster(ctx context.Context, a actor.Actor, slug string) ([]Place, error) {
	t, err := s.allowed(ctx, a, slug, policy.View, "Only the team's members see its roster.")
	if err != nil {
		return nil, err
	}
	places, err := s.store.RosterOf(ctx, t.Space)
	if err != nil {
		return nil, err
	}
	return s.named(ctx, places)
}

// named fills in the members' names.
func (s *Service) named(ctx context.Context, places []Place) ([]Place, error) {
	var ids []uuid.UUID
	for _, p := range places {
		if p.Account != uuid.Nil {
			ids = append(ids, p.Account)
		}
	}
	people, err := s.people.People(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i, p := range places {
		if p.Account != uuid.Nil {
			places[i].Username, places[i].Name = people[p.Account].Username, people[p.Account].DisplayName
		}
	}
	return places, nil
}

// UpdatePlace changes one place and returns the whole roster, since another one may change with it: a
// member leaves the place they had, and the place that had the colour gets this one's.
func (s *Service) UpdatePlace(ctx context.Context, a actor.Actor, slug string, number int, c PlaceChange) ([]Place, error) {
	var places []Place
	err := s.manage(ctx, a, slug, "Only the team's owner and admins change its roster.", func(st Store, t Team) error {
		if err := cleanPlace(&c); err != nil {
			return invalid(err)
		}
		if c.Player != nil && c.Player.Account != uuid.Nil {
			switch role, err := st.Role(ctx, t.Space, c.Player.Account); {
			case err != nil:
				return err
			case role == policy.Nobody:
				return apperr.New(apperr.Conflict, "This person is not in the team any more.")
			}
		}
		var err error
		if places, err = st.RosterOf(ctx, t.Space); err != nil {
			return err
		}
		if number < 1 || number > len(places) {
			return apperr.New(apperr.NotFound, "There is no such place on the roster.")
		}
		place := &places[number-1]
		if c.Colour != nil {
			for i := range places {
				if places[i].Colour == *c.Colour {
					places[i].Colour = place.Colour
				}
			}
			place.Colour = *c.Colour
		}
		if c.Player != nil {
			for i := range places {
				if c.Player.Account != uuid.Nil && places[i].Account == c.Player.Account {
					places[i].Account = uuid.Nil
				}
			}
			place.Account, place.Name = c.Player.Account, c.Player.Name
		}
		if c.Roles != nil {
			place.Roles = *c.Roles
		}
		return st.SaveRoster(ctx, t.Space, places)
	})
	if err != nil {
		return nil, err
	}
	return s.named(ctx, places)
}

// cleanPlace checks the set fields and brings them to the form they are stored in.
func cleanPlace(c *PlaceChange) error {
	if p := c.Player; p != nil {
		if p.Account != uuid.Nil && p.Name != "" {
			return &domain.RuleError{Message: "A place holds a member or a name, not both."}
		}
		if p.Name != "" {
			name, err := domain.CleanPlayerName(p.Name)
			if err != nil {
				return err
			}
			c.Player = &Player{Name: name}
		}
	}
	if c.Colour != nil {
		if err := domain.CheckColour(*c.Colour); err != nil {
			return err
		}
	}
	if c.Roles != nil {
		roles, err := domain.CleanGameRoles(*c.Roles)
		if err != nil {
			return err
		}
		c.Roles = &roles
	}
	return nil
}
