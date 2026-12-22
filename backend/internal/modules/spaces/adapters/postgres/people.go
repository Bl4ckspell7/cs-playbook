package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres/spacesdb"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
)

// MembersOf implements app.Store.
func (s *Store) MembersOf(ctx context.Context, space uuid.UUID) ([]app.Member, error) {
	rows, err := s.q.MembersOf(ctx, space)
	if err != nil {
		return nil, err
	}
	out := make([]app.Member, 0, len(rows))
	for _, r := range rows {
		out = append(out, app.Member{Account: r.AccountID, Role: policy.Role(r.Role), JoinedAt: r.JoinedAt})
	}
	return out, nil
}

// AddMember implements app.Store.
func (s *Store) AddMember(ctx context.Context, space, account uuid.UUID, role policy.Role, now time.Time) error {
	return s.inTx(ctx, func(s *Store) error {
		err := s.q.InsertMember(ctx, spacesdb.InsertMemberParams{SpaceID: space, AccountID: account, Role: string(role), Now: now})
		if err != nil {
			return err
		}
		_, err = s.DeleteJoinRequest(ctx, space, account)
		return err
	})
}

// SetRole implements app.Store.
func (s *Store) SetRole(ctx context.Context, space, account uuid.UUID, role policy.Role) error {
	return s.q.SetRole(ctx, spacesdb.SetRoleParams{SpaceID: space, AccountID: account, Role: string(role)})
}

// DeleteMember implements app.Store.
func (s *Store) DeleteMember(ctx context.Context, space, account uuid.UUID) error {
	return s.q.DeleteMember(ctx, spacesdb.DeleteMemberParams{SpaceID: space, AccountID: account})
}

// RecordRemoval implements app.Store.
func (s *Store) RecordRemoval(ctx context.Context, space, account uuid.UUID, now time.Time) error {
	return s.q.RecordRemoval(ctx, spacesdb.RecordRemovalParams{SpaceID: space, AccountID: account, Now: now})
}

// RemovedAt implements app.Store.
func (s *Store) RemovedAt(ctx context.Context, space, account uuid.UUID) (time.Time, error) {
	at, err := s.q.RemovedAt(ctx, spacesdb.RemovedAtParams{SpaceID: space, AccountID: account})
	return at, notFound(err)
}

// CreateInvite implements app.Store.
func (s *Store) CreateInvite(ctx context.Context, codeHash []byte, i app.Invite) (uuid.UUID, error) {
	p := spacesdb.InsertInviteParams{
		SpaceID: i.Space, CodeHash: codeHash, Note: i.Note, Role: string(i.Role), CreatedBy: i.CreatedBy,
		Now: i.CreatedAt, ExpiresAt: i.ExpiresAt,
	}
	if i.MaxUses != nil {
		n := int32(*i.MaxUses) //nolint:gosec // at most domain.InviteUsesMax
		p.MaxUses = &n
	}
	return s.q.InsertInvite(ctx, p)
}

func invite(r spacesdb.InvitesOfRow) app.Invite {
	out := app.Invite{
		ID: r.ID, Space: r.SpaceID, Note: r.Note, Role: policy.Role(r.Role), Uses: int(r.Uses),
		CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt,
	}
	if r.MaxUses != nil {
		n := int(*r.MaxUses)
		out.MaxUses = &n
	}
	return out
}

// InviteByCode implements app.Store.
func (s *Store) InviteByCode(ctx context.Context, codeHash []byte) (app.Invite, error) {
	r, err := s.q.InviteByCode(ctx, codeHash)
	if err != nil {
		return app.Invite{}, notFound(err)
	}
	return invite(spacesdb.InvitesOfRow(r)), nil
}

// InvitesOf implements app.Store.
func (s *Store) InvitesOf(ctx context.Context, space uuid.UUID) ([]app.Invite, error) {
	rows, err := s.q.InvitesOf(ctx, space)
	if err != nil {
		return nil, err
	}
	out := make([]app.Invite, 0, len(rows))
	for _, r := range rows {
		out = append(out, invite(r))
	}
	return out, nil
}

// UseInvite implements app.Store.
func (s *Store) UseInvite(ctx context.Context, id uuid.UUID) error { return s.q.UseInvite(ctx, id) }

// DeleteInvite implements app.Store.
func (s *Store) DeleteInvite(ctx context.Context, space, id uuid.UUID) (bool, error) {
	n, err := s.q.DeleteInvite(ctx, spacesdb.DeleteInviteParams{ID: id, SpaceID: space})
	return n > 0, err
}

// DeleteInvitesBy implements app.Store.
func (s *Store) DeleteInvitesBy(ctx context.Context, space, account uuid.UUID) error {
	return s.q.DeleteInvitesBy(ctx, spacesdb.DeleteInvitesByParams{SpaceID: space, AccountID: account})
}

// DeleteSpentInvites implements app.Store.
func (s *Store) DeleteSpentInvites(ctx context.Context, space uuid.UUID, now time.Time) error {
	return s.q.DeleteSpentInvites(ctx, spacesdb.DeleteSpentInvitesParams{SpaceID: space, Now: now})
}

// CreateJoinRequest implements app.Store.
func (s *Store) CreateJoinRequest(ctx context.Context, space, account uuid.UUID, now time.Time) error {
	return s.q.InsertJoinRequest(ctx, spacesdb.InsertJoinRequestParams{SpaceID: space, AccountID: account, Now: now})
}

// HasJoinRequest implements app.Store.
func (s *Store) HasJoinRequest(ctx context.Context, space, account uuid.UUID) (bool, error) {
	return s.q.HasJoinRequest(ctx, spacesdb.HasJoinRequestParams{SpaceID: space, AccountID: account})
}

// JoinRequestsOf implements app.Store.
func (s *Store) JoinRequestsOf(ctx context.Context, space uuid.UUID) ([]app.JoinRequest, error) {
	rows, err := s.q.JoinRequestsOf(ctx, space)
	if err != nil {
		return nil, err
	}
	out := make([]app.JoinRequest, 0, len(rows))
	for _, r := range rows {
		out = append(out, app.JoinRequest{Account: r.AccountID, CreatedAt: r.CreatedAt})
	}
	return out, nil
}

// DeleteJoinRequest implements app.Store.
func (s *Store) DeleteJoinRequest(ctx context.Context, space, account uuid.UUID) (bool, error) {
	n, err := s.q.DeleteJoinRequest(ctx, spacesdb.DeleteJoinRequestParams{SpaceID: space, AccountID: account})
	return n > 0, err
}

// DeleteJoinRequests implements app.Store.
func (s *Store) DeleteJoinRequests(ctx context.Context, space uuid.UUID) error {
	return s.q.DeleteJoinRequests(ctx, space)
}
