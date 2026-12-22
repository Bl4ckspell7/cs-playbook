// Package httpapi serves the spaces module's operations of the generated API.
package httpapi

import (
	"context"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
)

// Handlers implements the spaces operations of apigen.StrictServerInterface.
type Handlers struct{ svc *app.Service }

// New returns the handlers for svc.
func New(svc *app.Service) *Handlers { return &Handlers{svc: svc} }

func team(t app.Team) apigen.Team {
	out := apigen.Team{
		Id: t.Space, Slug: t.Slug, Name: t.Name, Tag: t.Tag, About: t.About, DiscordInvite: t.DiscordInvite,
		Public: t.Public, AcceptsRequests: t.AcceptsRequests, Members: t.Members, Requested: t.Requested,
		Links: make([]apigen.TeamLink, 0, len(t.Links)),
	}
	for _, l := range t.Links {
		out.Links = append(out.Links, apigen.TeamLink{Label: l.Label, Url: l.URL})
	}
	if t.Role != policy.Nobody {
		role := apigen.TeamRole(t.Role)
		out.Role = &role
	}
	if policy.Can(t.Role, policy.Manage) {
		out.OpenRequests = &t.OpenRequests
	}
	return out
}

// GetMySpaces implements apigen.StrictServerInterface.
func (h *Handlers) GetMySpaces(ctx context.Context, _ apigen.GetMySpacesRequestObject) (apigen.GetMySpacesResponseObject, error) {
	mine, err := h.svc.Spaces(ctx, actor.From(ctx))
	if err != nil {
		return nil, err
	}
	out := apigen.GetMySpaces200JSONResponse{
		Personal: apigen.PersonalSpace{Id: mine.Personal}, Teams: make([]apigen.TeamSummary, 0, len(mine.Teams)),
	}
	for _, m := range mine.Teams {
		out.Teams = append(out.Teams, apigen.TeamSummary{
			Id: m.Space, Slug: m.Slug, Name: m.Name, Tag: m.Tag, Role: apigen.TeamRole(m.Role), Members: m.Members,
		})
	}
	return out, nil
}

// CreateTeam implements apigen.StrictServerInterface.
func (h *Handlers) CreateTeam(ctx context.Context, req apigen.CreateTeamRequestObject) (apigen.CreateTeamResponseObject, error) {
	in := app.NewTeam{Name: req.Body.Name, Slug: req.Body.Slug}
	if req.Body.Tag != nil {
		in.Tag = *req.Body.Tag
	}
	t, err := h.svc.CreateTeam(ctx, actor.From(ctx), in)
	if err != nil {
		return nil, err
	}
	return apigen.CreateTeam201JSONResponse(team(t)), nil
}

// GetTeam implements apigen.StrictServerInterface.
func (h *Handlers) GetTeam(ctx context.Context, req apigen.GetTeamRequestObject) (apigen.GetTeamResponseObject, error) {
	t, err := h.svc.Team(ctx, actor.From(ctx), req.Slug)
	if err != nil {
		return nil, err
	}
	return apigen.GetTeam200JSONResponse(team(t)), nil
}

// UpdateTeam implements apigen.StrictServerInterface.
func (h *Handlers) UpdateTeam(ctx context.Context, req apigen.UpdateTeamRequestObject) (apigen.UpdateTeamResponseObject, error) {
	c := app.TeamChange{
		Name: req.Body.Name, Tag: req.Body.Tag, Slug: req.Body.Slug, About: req.Body.About,
		DiscordInvite: req.Body.DiscordInvite, Public: req.Body.Public, AcceptsRequests: req.Body.AcceptsRequests,
	}
	if req.Body.Links != nil {
		links := make([]domain.Link, 0, len(*req.Body.Links))
		for _, l := range *req.Body.Links {
			links = append(links, domain.Link{Label: l.Label, URL: l.Url})
		}
		c.Links = &links
	}
	t, err := h.svc.UpdateTeam(ctx, actor.From(ctx), req.Slug, c)
	if err != nil {
		return nil, err
	}
	return apigen.UpdateTeam200JSONResponse(team(t)), nil
}

// DeleteTeam implements apigen.StrictServerInterface.
func (h *Handlers) DeleteTeam(ctx context.Context, req apigen.DeleteTeamRequestObject) (apigen.DeleteTeamResponseObject, error) {
	if err := h.svc.DeleteTeam(ctx, actor.From(ctx), req.Slug); err != nil {
		return nil, err
	}
	return apigen.DeleteTeam204Response{}, nil
}
