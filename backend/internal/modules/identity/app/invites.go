package app

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/token"
)

// ErrAdminExists stops the bootstrap command once the instance has an admin.
var ErrAdminExists = errors.New("the instance has an admin already: admins invite people and make others admin in the app " +
	"(--force issues a link anyway, for an instance whose admins are locked out)")

func requireAdmin(a actor.Actor) error {
	switch {
	case !a.SignedIn():
		return apperr.New(apperr.Unauthenticated, msgNotSignedIn)
	case !a.Admin:
		return apperr.New(apperr.Forbidden, "Only admins manage invites.")
	}
	return nil
}

// InviteRequest is an admin's choice for a new invite.
type InviteRequest struct {
	Note    string
	Days    int
	MaxUses int
}

// CreatedInvite is a new invite and its link, which is shown this once.
type CreatedInvite struct {
	Invite Invite
	URL    string
}

// CreateInvite makes an instance invite.
func (s *Service) CreateInvite(ctx context.Context, a actor.Actor, in InviteRequest) (CreatedInvite, error) {
	if err := requireAdmin(a); err != nil {
		return CreatedInvite{}, err
	}
	note, err := domain.CheckNewInvite(in.Days, in.MaxUses, in.Note)
	if err != nil {
		return CreatedInvite{}, apperr.New(apperr.Invalid, err.Error())
	}
	acct, err := s.Me(ctx, a)
	if err != nil {
		return CreatedInvite{}, err
	}
	now := s.now()
	ni := NewInvite{Note: note, MaxUses: in.MaxUses, CreatedBy: &a.AccountID,
		ExpiresAt: now.Add(time.Duration(in.Days) * 24 * time.Hour)}
	code := token.New(token.Short)
	id, err := s.store.CreateInvite(ctx, token.Hash(code), ni, now)
	if err != nil {
		return CreatedInvite{}, err
	}
	return CreatedInvite{
		Invite: Invite{ID: id, Note: note, MaxUses: ni.MaxUses, CreatedByUsername: acct.Username,
			CreatedAt: now, ExpiresAt: ni.ExpiresAt},
		URL: s.joinURL(code),
	}, nil
}

// joinURL carries the code in the fragment, which never reaches a server's access log or another site's
// Referer.
func (s *Service) joinURL(code string) string { return s.publicURL + "/join#" + code }

// ListInvites returns the newest invites first.
func (s *Service) ListInvites(ctx context.Context, a actor.Actor) ([]Invite, error) {
	if err := requireAdmin(a); err != nil {
		return nil, err
	}
	return s.store.ListInvites(ctx, s.now())
}

// RevokeInvite stops an invite from working. Revoking it again changes nothing.
func (s *Service) RevokeInvite(ctx context.Context, a actor.Actor, id uuid.UUID) error {
	if err := requireAdmin(a); err != nil {
		return err
	}
	found, err := s.store.RevokeInvite(ctx, id, s.now())
	if err == nil && !found {
		return apperr.New(apperr.NotFound, "There is no such invite.")
	}
	return err
}

// CheckInvite returns a usable invite, for the page its link opens. Anyone may ask: the code is the
// secret.
func (s *Service) CheckInvite(ctx context.Context, code string) (Invite, error) {
	inv, err := s.store.InviteByCode(ctx, token.Hash(code))
	if errors.Is(err, ErrNotFound) || err == nil && inv.Status(s.now()) != domain.InviteActive {
		return Invite{}, apperr.New(apperr.Gone, msgInviteGone)
	}
	return inv, err
}

// Bootstrap returns a link that makes the account signed up through it an admin: once, within
// BootstrapLifetime. Earlier unused bootstrap links stop working. Once an admin exists it refuses
// with ErrAdminExists, unless force.
func (s *Service) Bootstrap(ctx context.Context, force bool) (link string, expires time.Time, err error) {
	now := s.now()
	code := token.New(token.Short)
	err = s.store.InTx(ctx, func(st Store) error {
		if err := st.LockBootstrap(ctx); err != nil {
			return err
		}
		exists, err := st.AdminExists(ctx)
		if err != nil {
			return err
		}
		if exists && !force {
			return ErrAdminExists
		}
		if err := st.RevokeBootstrapInvites(ctx, now); err != nil {
			return err
		}
		_, err = st.CreateInvite(ctx, token.Hash(code),
			NewInvite{GrantsAdmin: true, MaxUses: 1, ExpiresAt: now.Add(BootstrapLifetime)}, now)
		return err
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return s.joinURL(code), now.Add(BootstrapLifetime), nil
}
