package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres/spacesdb"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/seal"
)

// sealedDetails is the JSON inside a team's encrypted details. New fields can join without a migration.
type sealedDetails struct {
	Server         string `json:"server,omitempty"`
	ServerPassword string `json:"serverPassword,omitempty"`
	Voice          string `json:"voice,omitempty"`
}

// detailsContext binds the encrypted details to their team.
func detailsContext(space uuid.UUID) string { return "spaces.team_secret " + space.String() }

// Details implements app.Store.
func (s *Store) Details(ctx context.Context, space uuid.UUID) (app.Details, error) {
	r, err := s.q.TeamSecret(ctx, space)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Details{}, nil
	}
	if err != nil {
		return app.Details{}, err
	}
	plain, err := s.box.Open(seal.Sealed{KeyID: r.KeyID, Data: r.Sealed}, detailsContext(space))
	if err != nil {
		return app.Details{}, fmt.Errorf("%w: %w", app.ErrUnreadable, err)
	}
	var d sealedDetails
	if err := json.Unmarshal(plain, &d); err != nil {
		return app.Details{}, errors.New("spaces: the decrypted details are no JSON") // err could quote them
	}
	return app.Details(d), nil
}

// SetDetails implements app.Store.
func (s *Store) SetDetails(ctx context.Context, space uuid.UUID, d app.Details, now time.Time) error {
	if d == (app.Details{}) {
		return s.q.DeleteTeamSecret(ctx, space)
	}
	plain, err := json.Marshal(sealedDetails(d))
	if err != nil {
		return err
	}
	sealed := s.box.Seal(plain, detailsContext(space))
	return s.q.SetTeamSecret(ctx, spacesdb.SetTeamSecretParams{
		SpaceID: space, KeyID: sealed.KeyID, Sealed: sealed.Data, Now: now,
	})
}
