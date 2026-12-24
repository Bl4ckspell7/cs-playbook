package app

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
)

// CodeDetailsUnreadable is the code of details whose key the instance doesn't have any more.
const CodeDetailsUnreadable = "details-unreadable"

// ErrUnreadable is what the store answers for details it can't decrypt.
var ErrUnreadable = errors.New("spaces: the details can't be decrypted")

const msgDetails = "Only the team's members see its server and voice details."

// Details are how a team's members get onto its game server and into its voice channel. They are never
// public, and stored encrypted. Each is "" when there is none.
type Details struct {
	Server         string // the game server's address
	ServerPassword string
	Voice          string // free text
}

// DetailsChange is what to change about the details: only the fields that are set.
type DetailsChange struct {
	Server         *string
	ServerPassword *string
	Voice          *string
}

// complete reports whether the change says everything there is, so nothing of the old is needed.
func (c DetailsChange) complete() bool {
	return c.Server != nil && c.ServerPassword != nil && c.Voice != nil
}

// Details returns a team's server and voice details to its members.
func (s *Service) Details(ctx context.Context, a actor.Actor, slug string) (Details, error) {
	t, err := s.allowed(ctx, a, slug, policy.ReadDetails, msgDetails)
	if err != nil {
		return Details{}, err
	}
	d, err := s.store.Details(ctx, t.Space)
	return d, s.unreadable(ctx, t.Space, err)
}

// unreadable turns details without their key into an expected failure, and tells the operator.
func (s *Service) unreadable(ctx context.Context, space uuid.UUID, err error) error {
	if !errors.Is(err, ErrUnreadable) {
		return err
	}
	s.logger.WarnContext(ctx, "team details can't be decrypted: is a key missing from CSP_FIELD_KEY?", "space", space, "err", err)
	return apperr.Coded(apperr.Conflict, CodeDetailsUnreadable,
		"The key these details were stored with is missing on this site. The owner or an admin can enter them again.")
}

// UpdateDetails changes a team's server and voice details. When the stored ones can't be decrypted, only
// a change of all of them goes through: a partial one would drop the rest without anyone noticing.
func (s *Service) UpdateDetails(ctx context.Context, a actor.Actor, slug string, c DetailsChange) (Details, error) {
	var out Details
	err := s.manage(ctx, a, slug, "Only the team's owner and admins change its server and voice details.", func(st Store, t Team) error {
		if err := cleanDetails(&c); err != nil {
			return invalid(err)
		}
		d, err := st.Details(ctx, t.Space)
		if err != nil && (!errors.Is(err, ErrUnreadable) || !c.complete()) {
			return s.unreadable(ctx, t.Space, err)
		}
		for _, f := range []struct{ to, from *string }{
			{&d.Server, c.Server}, {&d.ServerPassword, c.ServerPassword}, {&d.Voice, c.Voice},
		} {
			if f.from != nil {
				*f.to = *f.from
			}
		}
		out = d
		return st.SetDetails(ctx, t.Space, d, s.now())
	})
	if err != nil {
		return Details{}, err
	}
	return out, nil
}

func cleanDetails(c *DetailsChange) error {
	if c.Server != nil {
		server, err := domain.CleanServer(*c.Server)
		if err != nil {
			return err
		}
		c.Server = &server
	}
	if c.ServerPassword != nil {
		if err := domain.CheckServerPassword(*c.ServerPassword); err != nil {
			return err
		}
	}
	if c.Voice != nil {
		voice, err := domain.CleanVoice(*c.Voice)
		if err != nil {
			return err
		}
		c.Voice = &voice
	}
	return nil
}
