package app

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
)

// CodeOwnerStays is the code of an owner who tries to leave.
const CodeOwnerStays = "owner-stays"

// Member is someone in a team. Whoever isn't in it gets the DisplayName only.
type Member struct {
	Account     uuid.UUID
	Username    string
	DisplayName string
	Role        policy.Role
	JoinedAt    time.Time
}

// rank is the order of the roles in a list.
var rank = map[policy.Role]int{policy.Owner: 0, policy.Admin: 1, policy.Editor: 2, policy.Viewer: 3}

// Members returns who is in a team: for its members by role and name, for others, who can see a public
// team, only the names. The username stays out of those: people sign in with it.
func (s *Service) Members(ctx context.Context, a actor.Actor, slug string) ([]Member, error) {
	t, err := find(ctx, s.store, a, slug, false)
	if err != nil {
		return nil, err
	}
	members, err := s.store.MembersOf(ctx, t.Space)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(members))
	for i, m := range members {
		ids[i] = m.Account
	}
	people, err := s.people.People(ctx, ids)
	if err != nil {
		return nil, err
	}
	inside := policy.Can(t.Role, policy.View)
	for i := range members {
		p := people[members[i].Account]
		if inside {
			members[i].Username, members[i].DisplayName = p.Username, p.DisplayName
		} else {
			members[i] = Member{DisplayName: p.DisplayName}
		}
	}
	slices.SortStableFunc(members, func(a, b Member) int {
		return cmp.Or(
			cmp.Compare(rank[a.Role], rank[b.Role]),
			strings.Compare(strings.ToLower(a.DisplayName), strings.ToLower(b.DisplayName)),
			strings.Compare(a.Username, b.Username),
		)
	})
	return members, nil
}

// allowed returns the team at slug to an actor who may do action there, for reading what not everyone
// who sees the team may see. forbidden tells the others so.
func (s *Service) allowed(ctx context.Context, a actor.Actor, slug string, action policy.Action, forbidden string) (Team, error) {
	if err := a.RequireSignIn(); err != nil {
		return Team{}, err
	}
	t, err := find(ctx, s.store, a, slug, false)
	if err == nil && !policy.Can(t.Role, action) {
		err = apperr.New(apperr.Forbidden, forbidden)
	}
	return t, err
}

// manage runs fn with the team at slug locked, for an actor who may manage it. forbidden says what the
// others may not do.
func (s *Service) manage(ctx context.Context, a actor.Actor, slug, forbidden string, fn func(Store, Team) error) error {
	if err := a.RequireSignIn(); err != nil {
		return err
	}
	return s.store.InTx(ctx, func(st Store) error {
		t, err := find(ctx, st, a, slug, true)
		if err != nil {
			return err
		}
		if !policy.Can(t.Role, policy.Manage) {
			return apperr.New(apperr.Forbidden, forbidden)
		}
		return fn(st, t)
	})
}

// memberRole returns the role of someone who has to be in the team.
func memberRole(ctx context.Context, st Store, space, account uuid.UUID) (policy.Role, error) {
	role, err := st.Role(ctx, space, account)
	if err == nil && role == policy.Nobody {
		err = apperr.New(apperr.NotFound, "This person is not in the team.")
	}
	return role, err
}

const msgMembers = "Only the team's owner and admins manage its members."

// SetRole gives a member another role. The owner changes everyone else, admins only editors and
// viewers. The ownership isn't a role to give: HandOver passes it on.
func (s *Service) SetRole(ctx context.Context, a actor.Actor, slug string, account uuid.UUID, to policy.Role) error {
	return s.manage(ctx, a, slug, msgMembers, func(st Store, t Team) error {
		from, err := memberRole(ctx, st, t.Space, account)
		if err != nil {
			return err
		}
		if !policy.CanSetRole(t.Role, from, to) {
			return apperr.New(apperr.Forbidden, "Only the team's owner makes or changes admins, and the owner's role changes by handing the team over.")
		}
		if err := st.SetRole(ctx, t.Space, account, to); err != nil {
			return err
		}
		return endInvitesOf(ctx, st, t.Space, account, to)
	})
}

// endInvitesOf ends the invites of someone whose role, which may be nobody's, doesn't let them invite
// any more. Otherwise a link they kept would still bring people in.
func endInvitesOf(ctx context.Context, st Store, space, account uuid.UUID, role policy.Role) error {
	if policy.Can(role, policy.Manage) {
		return nil
	}
	return st.DeleteInvitesBy(ctx, space, account)
}

// RemoveMember takes someone out of a team; invites from before then don't let them back in. With the
// actor's own account it is leaving, which everyone but the owner can.
func (s *Service) RemoveMember(ctx context.Context, a actor.Actor, slug string, account uuid.UUID) error {
	if a.SignedIn() && account == a.AccountID {
		return s.leave(ctx, a, slug)
	}
	return s.manage(ctx, a, slug, msgMembers, func(st Store, t Team) error {
		role, err := memberRole(ctx, st, t.Space, account)
		if err != nil {
			return err
		}
		if !policy.CanRemove(t.Role, role) {
			return apperr.New(apperr.Forbidden, "Only the team's owner removes admins, and nobody removes the owner.")
		}
		if err := st.DeleteMember(ctx, t.Space, account); err != nil {
			return err
		}
		if err := st.RecordRemoval(ctx, t.Space, account, s.now()); err != nil {
			return err
		}
		return endInvitesOf(ctx, st, t.Space, account, policy.Nobody)
	})
}

func (s *Service) leave(ctx context.Context, a actor.Actor, slug string) error {
	return s.store.InTx(ctx, func(st Store) error {
		t, err := find(ctx, st, a, slug, true)
		if err != nil {
			return err
		}
		role, err := memberRole(ctx, st, t.Space, a.AccountID)
		if err != nil {
			return err
		}
		if role == policy.Owner {
			return apperr.Coded(apperr.Conflict, CodeOwnerStays, "Hand the team over or delete it before you leave.")
		}
		if err := st.DeleteMember(ctx, t.Space, a.AccountID); err != nil {
			return err
		}
		return endInvitesOf(ctx, st, t.Space, a.AccountID, policy.Nobody)
	})
}

// HandOver makes another member the owner, shortly after the owner signed in; the old one becomes an
// admin.
func (s *Service) HandOver(ctx context.Context, a actor.Actor, slug string, to uuid.UUID) error {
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
			return apperr.New(apperr.Forbidden, "Only the team's owner can hand it over.")
		}
		if err := a.RequireRecent(s.now(), "Sign in again to hand the team over."); err != nil {
			return err
		}
		if _, err := memberRole(ctx, st, t.Space, to); err != nil {
			return err
		}
		if to == a.AccountID {
			return apperr.New(apperr.Invalid, "You own the team already.")
		}
		// As in CreateTeam: a team they create right now counts, too.
		if err := st.LockTeamsOf(ctx, to); err != nil {
			return err
		}
		owned, err := st.CountOwnedTeams(ctx, to)
		if err != nil {
			return err
		}
		if owned >= domain.OwnedTeamsMax {
			return apperr.Coded(apperr.Conflict, CodeTooManyTeams, "They own 10 teams already, which is the most an account can have.")
		}
		space = t.Space
		// In this order: a team never has two owners, not even for a moment.
		if err := st.SetRole(ctx, t.Space, a.AccountID, policy.Admin); err != nil {
			return err
		}
		return st.SetRole(ctx, t.Space, to, policy.Owner)
	})
	if err != nil {
		return err
	}
	s.logger.InfoContext(ctx, "team handed over", "space", space, "from", a.AccountID, "to", to)
	return nil
}
