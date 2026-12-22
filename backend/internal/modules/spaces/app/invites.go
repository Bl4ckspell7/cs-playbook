package app

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/token"
)

// The codes of the failures around invites that the web app words itself.
const (
	CodeTooManyInvites = "too-many-invites"
	CodeRemoved        = "removed"
)

const (
	msgInvites    = "Only the team's owner and admins invite people."
	msgInviteGone = "This invite doesn't work any more. Ask the team for a new one."
)

// Invite is a link to join a team. It never makes an account: signing up takes an instance invite.
type Invite struct {
	ID        uuid.UUID
	Space     uuid.UUID
	Note      string
	Role      policy.Role // what people who join with it become
	MaxUses   *int        // nil: any number
	Uses      int
	CreatedBy uuid.UUID
	// CreatedByUsername is filled in for the list.
	CreatedByUsername string
	CreatedAt         time.Time
	ExpiresAt         *time.Time // nil: until someone ends it
}

func (i Invite) works(now time.Time) bool {
	return domain.InviteState{MaxUses: i.MaxUses, Uses: i.Uses, ExpiresAt: i.ExpiresAt}.Works(now)
}

// InviteRequest is the choices for a new invite.
type InviteRequest struct {
	Note    string
	Role    policy.Role
	Days    *int // nil: until someone ends it
	MaxUses *int // nil: any number
}

// CreatedInvite is a new invite and its link, which is shown this once.
type CreatedInvite struct {
	Invite Invite
	URL    string
}

// checkJoinRole refuses the roles nobody joins with. An admin is made later, by the owner.
func checkJoinRole(role policy.Role) error {
	if role != policy.Viewer && role != policy.Editor {
		return apperr.New(apperr.Invalid, "People join as a viewer or an editor.")
	}
	return nil
}

// Invites returns the team's invites that still work, the newest first.
func (s *Service) Invites(ctx context.Context, a actor.Actor, slug string) ([]Invite, error) {
	t, err := s.managed(ctx, a, slug, msgInvites)
	if err != nil {
		return nil, err
	}
	invites, err := s.store.InvitesOf(ctx, t.Space)
	if err != nil {
		return nil, err
	}
	now := s.now()
	invites = slices.DeleteFunc(invites, func(i Invite) bool { return !i.works(now) })
	ids := make([]uuid.UUID, len(invites))
	for i, inv := range invites {
		ids[i] = inv.CreatedBy
	}
	people, err := s.people.People(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range invites {
		invites[i].CreatedByUsername = people[invites[i].CreatedBy].Username
	}
	return invites, nil
}

// managed returns the team at slug to an actor who may manage it, for reading what only they see.
func (s *Service) managed(ctx context.Context, a actor.Actor, slug, forbidden string) (Team, error) {
	if err := a.RequireSignIn(); err != nil {
		return Team{}, err
	}
	t, err := find(ctx, s.store, a, slug, false)
	if err == nil && !policy.Can(t.Role, policy.Manage) {
		err = apperr.New(apperr.Forbidden, forbidden)
	}
	return t, err
}

// CreateInvite makes a link to join the team.
func (s *Service) CreateInvite(ctx context.Context, a actor.Actor, slug string, in InviteRequest) (CreatedInvite, error) {
	note, err := domain.CheckInvite(in.Days, in.MaxUses, in.Note)
	if err != nil {
		return CreatedInvite{}, invalid(err)
	}
	if err := checkJoinRole(in.Role); err != nil {
		return CreatedInvite{}, err
	}
	now := s.now()
	inv := Invite{Note: note, Role: in.Role, MaxUses: in.MaxUses, CreatedBy: a.AccountID, CreatedAt: now}
	if in.Days != nil {
		expires := now.Add(time.Duration(*in.Days) * 24 * time.Hour)
		inv.ExpiresAt = &expires
	}
	code := token.New(token.Short)
	err = s.manage(ctx, a, slug, msgInvites, func(st Store, t Team) error {
		inv.Space = t.Space
		if err := st.DeleteSpentInvites(ctx, t.Space, now); err != nil {
			return err
		}
		open, err := st.InvitesOf(ctx, t.Space)
		if err != nil {
			return err
		}
		if len(open) >= domain.OpenInvitesMax {
			return apperr.Coded(apperr.Conflict, CodeTooManyInvites, "The team has 20 open invites, which is the most it can have. End one first.")
		}
		inv.ID, err = st.CreateInvite(ctx, token.Hash(code), inv)
		return err
	})
	if err != nil {
		return CreatedInvite{}, err
	}
	people, err := s.people.People(ctx, []uuid.UUID{a.AccountID})
	if err != nil {
		return CreatedInvite{}, err
	}
	inv.CreatedByUsername = people[a.AccountID].Username
	// In the fragment, the code never reaches a server's access log or another site's Referer.
	return CreatedInvite{Invite: inv, URL: s.publicURL + "/teams/join#" + code}, nil
}

// EndInvite stops an invite from working.
func (s *Service) EndInvite(ctx context.Context, a actor.Actor, slug string, id uuid.UUID) error {
	return s.manage(ctx, a, slug, msgInvites, func(st Store, t Team) error {
		found, err := st.DeleteInvite(ctx, t.Space, id)
		if err == nil && !found {
			return apperr.New(apperr.NotFound, "There is no such invite.")
		}
		return err
	})
}

// Invitation is a working invite as the page behind its link shows it.
type Invitation struct {
	Team   Team
	Invite Invite
}

// CheckInvite returns the team an invite leads to, a private one included. Anyone may ask: the code is
// the secret.
func (s *Service) CheckInvite(ctx context.Context, code string) (Invitation, error) {
	inv, err := s.store.InviteByCode(ctx, token.Hash(code))
	if err == nil && !inv.works(s.now()) {
		err = ErrNotFound
	}
	if err != nil {
		return Invitation{}, inviteGone(err)
	}
	t, err := s.store.TeamByID(ctx, inv.Space, false)
	return Invitation{Team: t, Invite: inv}, inviteGone(err) // when it was deleted in between
}

// inviteGone turns a missing invite, or a team that went with it, into an expected failure.
func inviteGone(err error) error {
	if errors.Is(err, ErrNotFound) {
		return apperr.New(apperr.Gone, msgInviteGone)
	}
	return err
}

// Join puts the actor into the team an invite leads to. For someone who is in it already nothing
// changes, and the invite isn't used.
func (s *Service) Join(ctx context.Context, a actor.Actor, code string) (Team, error) {
	if err := a.RequireSignIn(); err != nil {
		return Team{}, err
	}
	hash, now := token.Hash(code), s.now()
	var out Team
	err := s.store.InTx(ctx, func(st Store) error {
		inv, err := st.InviteByCode(ctx, hash)
		if err != nil {
			return inviteGone(err)
		}
		if out, err = st.TeamByID(ctx, inv.Space, true); err != nil {
			return inviteGone(err)
		}
		if out.Role, err = access(ctx, st, a, out.Space); err != nil || out.Role != policy.Nobody {
			return err
		}
		// Again, now that nobody else can use or end it.
		if inv, err = st.InviteByCode(ctx, hash); err != nil {
			return inviteGone(err)
		}
		if !inv.works(now) {
			return inviteGone(ErrNotFound)
		}
		switch removed, err := st.RemovedAt(ctx, out.Space, a.AccountID); {
		case errors.Is(err, ErrNotFound):
		case err != nil:
			return err
		case !inv.CreatedAt.After(removed):
			return apperr.Coded(apperr.Forbidden, CodeRemoved, "The team removed you after this invite was made. Ask them for a new one.")
		}
		if err := st.UseInvite(ctx, inv.ID); err != nil {
			return err
		}
		if err := st.AddMember(ctx, out.Space, a.AccountID, inv.Role, now); err != nil {
			return err
		}
		out, err = st.TeamByID(ctx, out.Space, false)
		out.Role = inv.Role
		return err
	})
	if err != nil {
		return Team{}, err
	}
	return out, nil
}
