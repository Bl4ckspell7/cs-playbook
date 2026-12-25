package httpapi

import (
	"context"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
)

// GetTeamDetails implements apigen.StrictServerInterface.
func (h *Handlers) GetTeamDetails(ctx context.Context, req apigen.GetTeamDetailsRequestObject) (apigen.GetTeamDetailsResponseObject, error) {
	d, err := h.svc.Details(ctx, actor.From(ctx), req.Slug)
	if err != nil {
		return nil, err
	}
	return apigen.GetTeamDetails200JSONResponse(d), nil
}

// UpdateTeamDetails implements apigen.StrictServerInterface.
func (h *Handlers) UpdateTeamDetails(ctx context.Context, req apigen.UpdateTeamDetailsRequestObject) (apigen.UpdateTeamDetailsResponseObject, error) {
	d, err := h.svc.UpdateDetails(ctx, actor.From(ctx), req.Slug, app.DetailsChange(*req.Body))
	if err != nil {
		return nil, err
	}
	return apigen.UpdateTeamDetails200JSONResponse(d), nil
}

func roster(places []app.Place) apigen.Roster {
	out := apigen.Roster{Places: make([]apigen.RosterPlace, 0, len(places))}
	for _, p := range places {
		place := apigen.RosterPlace{Number: p.Number, Colour: apigen.RosterColour(p.Colour), Roles: p.Roles}
		if p.Account != uuid.Nil {
			place.Account, place.Username = &p.Account, &p.Username
		}
		if p.Name != "" {
			place.Name = &p.Name
		}
		out.Places = append(out.Places, place)
	}
	return out
}

// GetRoster implements apigen.StrictServerInterface.
func (h *Handlers) GetRoster(ctx context.Context, req apigen.GetRosterRequestObject) (apigen.GetRosterResponseObject, error) {
	places, err := h.svc.Roster(ctx, actor.From(ctx), req.Slug)
	if err != nil {
		return nil, err
	}
	return apigen.GetRoster200JSONResponse(roster(places)), nil
}

// UpdateRosterPlace implements apigen.StrictServerInterface.
func (h *Handlers) UpdateRosterPlace(ctx context.Context, req apigen.UpdateRosterPlaceRequestObject) (apigen.UpdateRosterPlaceResponseObject, error) {
	c := app.PlaceChange{Colour: (*string)(req.Body.Colour), Roles: req.Body.Roles}
	if p := req.Body.Player; p != nil {
		c.Player = &app.Player{}
		if p.Account != nil {
			c.Player.Account = *p.Account
		}
		if p.Name != nil {
			c.Player.Name = *p.Name
		}
	}
	places, err := h.svc.UpdatePlace(ctx, actor.From(ctx), req.Slug, req.Number, c)
	if err != nil {
		return nil, err
	}
	return apigen.UpdateRosterPlace200JSONResponse(roster(places)), nil
}
