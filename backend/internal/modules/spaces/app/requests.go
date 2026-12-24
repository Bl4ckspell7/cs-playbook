package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
)

const msgRequests = "Only the team's owner and admins answer join requests."

// JoinRequest is someone who asks to join a team.
type JoinRequest struct {
	Account     uuid.UUID
	Username    string
	DisplayName string
	CreatedAt   time.Time
}

// JoinRequests returns who asks to join, the longest waiting first.
func (s *Service) JoinRequests(ctx context.Context, a actor.Actor, slug string) ([]JoinRequest, error) {
	t, err := s.allowed(ctx, a, slug, policy.Manage, msgRequests)
	if err != nil {
		return nil, err
	}
	requests, err := s.store.JoinRequestsOf(ctx, t.Space)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(requests))
	for i, r := range requests {
		ids[i] = r.Account
	}
	people, err := s.people.People(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range requests {
		p := people[requests[i].Account]
		requests[i].Username, requests[i].DisplayName = p.Username, p.DisplayName
	}
	return requests, nil
}

// AskToJoin asks a public team that takes requests to let the actor in. Asking twice, or as a member,
// changes nothing.
func (s *Service) AskToJoin(ctx context.Context, a actor.Actor, slug string) error {
	if err := a.RequireSignIn(); err != nil {
		return err
	}
	return s.store.InTx(ctx, func(st Store) error {
		t, err := find(ctx, st, a, slug, true) // whoever isn't in it finds public teams only
		if err != nil || t.Role != policy.Nobody {
			return err
		}
		if !t.AcceptsRequests {
			return apperr.New(apperr.Conflict, "This team takes no join requests.")
		}
		return st.CreateJoinRequest(ctx, t.Space, a.AccountID, s.now())
	})
}

// AcceptJoinRequest lets someone who asked into the team.
func (s *Service) AcceptJoinRequest(ctx context.Context, a actor.Actor, slug string, account uuid.UUID, role policy.Role) error {
	if err := checkJoinRole(role); err != nil {
		return err
	}
	return s.manage(ctx, a, slug, msgRequests, func(st Store, t Team) error {
		if err := dropRequest(ctx, st, t.Space, account); err != nil {
			return err
		}
		return st.AddMember(ctx, t.Space, account, role, s.now())
	})
}

// DropJoinRequest declines a request, or takes back the actor's own. They can ask again.
func (s *Service) DropJoinRequest(ctx context.Context, a actor.Actor, slug string, account uuid.UUID) error {
	if a.SignedIn() && account == a.AccountID {
		return s.store.InTx(ctx, func(st Store) error {
			t, err := find(ctx, st, a, slug, true)
			if err != nil {
				return err
			}
			return dropRequest(ctx, st, t.Space, account)
		})
	}
	return s.manage(ctx, a, slug, msgRequests, func(st Store, t Team) error {
		return dropRequest(ctx, st, t.Space, account)
	})
}

func dropRequest(ctx context.Context, st Store, space, account uuid.UUID) error {
	found, err := st.DeleteJoinRequest(ctx, space, account)
	if err == nil && !found {
		return apperr.New(apperr.NotFound, "There is no such request any more.")
	}
	return err
}
