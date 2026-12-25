package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres/spacesdb"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
)

// RosterOf implements app.Store.
func (s *Store) RosterOf(ctx context.Context, space uuid.UUID) ([]app.Place, error) {
	rows, err := s.q.RosterOf(ctx, space)
	if err != nil {
		return nil, err
	}
	out := make([]app.Place, 0, len(rows))
	for _, r := range rows {
		p := app.Place{Number: int(r.Number), Colour: r.Colour, Roles: r.Roles}
		if r.AccountID != nil {
			p.Account = *r.AccountID
		}
		if r.Name != nil {
			p.Name = *r.Name
		}
		out = append(out, p)
	}
	return out, nil
}

// SaveRoster implements app.Store.
func (s *Store) SaveRoster(ctx context.Context, space uuid.UUID, places []app.Place) error {
	return s.inTx(ctx, func(s *Store) error {
		for _, p := range places {
			row := spacesdb.SetPlaceParams{SpaceID: space, Number: int32(p.Number), Colour: p.Colour, Roles: p.Roles} //nolint:gosec // 1 to domain.Places
			switch {
			case p.Account != uuid.Nil:
				row.AccountID = &p.Account
			case p.Name != "":
				row.Name = &p.Name
			}
			if err := s.q.SetPlace(ctx, row); err != nil {
				return err
			}
		}
		return nil
	})
}
