package httpapi

import (
	"context"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
)

// ListTeamMembers implements apigen.StrictServerInterface.
func (h *Handlers) ListTeamMembers(ctx context.Context, req apigen.ListTeamMembersRequestObject) (apigen.ListTeamMembersResponseObject, error) {
	members, err := h.svc.Members(ctx, actor.From(ctx), req.Slug)
	if err != nil {
		return nil, err
	}
	out := apigen.ListTeamMembers200JSONResponse{Members: make([]apigen.TeamMember, 0, len(members))}
	for _, m := range members {
		member := apigen.TeamMember{DisplayName: m.DisplayName}
		if m.Role != policy.Nobody { // someone outside the team isn't told more
			role := apigen.TeamRole(m.Role)
			member.Id, member.Username, member.Role, member.JoinedAt = &m.Account, &m.Username, &role, &m.JoinedAt
		}
		out.Members = append(out.Members, member)
	}
	return out, nil
}

// SetTeamRole implements apigen.StrictServerInterface.
func (h *Handlers) SetTeamRole(ctx context.Context, req apigen.SetTeamRoleRequestObject) (apigen.SetTeamRoleResponseObject, error) {
	if err := h.svc.SetRole(ctx, actor.From(ctx), req.Slug, req.Account, policy.Role(req.Body.Role)); err != nil {
		return nil, err
	}
	return apigen.SetTeamRole204Response{}, nil
}

// RemoveTeamMember implements apigen.StrictServerInterface.
func (h *Handlers) RemoveTeamMember(ctx context.Context, req apigen.RemoveTeamMemberRequestObject) (apigen.RemoveTeamMemberResponseObject, error) {
	if err := h.svc.RemoveMember(ctx, actor.From(ctx), req.Slug, req.Account); err != nil {
		return nil, err
	}
	return apigen.RemoveTeamMember204Response{}, nil
}

// HandOverTeam implements apigen.StrictServerInterface.
func (h *Handlers) HandOverTeam(ctx context.Context, req apigen.HandOverTeamRequestObject) (apigen.HandOverTeamResponseObject, error) {
	if err := h.svc.HandOver(ctx, actor.From(ctx), req.Slug, req.Body.Account); err != nil {
		return nil, err
	}
	return apigen.HandOverTeam204Response{}, nil
}

func invite(i app.Invite) apigen.TeamInvite {
	return apigen.TeamInvite{
		Id: i.ID, Note: i.Note, Role: apigen.JoinRole(i.Role), MaxUses: i.MaxUses, Uses: i.Uses,
		CreatedBy: i.CreatedByUsername, CreatedAt: i.CreatedAt, ExpiresAt: i.ExpiresAt,
	}
}

// ListTeamInvites implements apigen.StrictServerInterface.
func (h *Handlers) ListTeamInvites(ctx context.Context, req apigen.ListTeamInvitesRequestObject) (apigen.ListTeamInvitesResponseObject, error) {
	invites, err := h.svc.Invites(ctx, actor.From(ctx), req.Slug)
	if err != nil {
		return nil, err
	}
	out := apigen.ListTeamInvites200JSONResponse{Invites: make([]apigen.TeamInvite, 0, len(invites))}
	for _, i := range invites {
		out.Invites = append(out.Invites, invite(i))
	}
	return out, nil
}

// CreateTeamInvite implements apigen.StrictServerInterface.
func (h *Handlers) CreateTeamInvite(ctx context.Context, req apigen.CreateTeamInviteRequestObject) (apigen.CreateTeamInviteResponseObject, error) {
	in := app.InviteRequest{Role: policy.Role(req.Body.Role), Days: req.Body.ExpiresInDays, MaxUses: req.Body.MaxUses}
	if req.Body.Note != nil {
		in.Note = *req.Body.Note
	}
	created, err := h.svc.CreateInvite(ctx, actor.From(ctx), req.Slug, in)
	if err != nil {
		return nil, err
	}
	return apigen.CreateTeamInvite201JSONResponse{Invite: invite(created.Invite), Url: created.URL}, nil
}

// EndTeamInvite implements apigen.StrictServerInterface.
func (h *Handlers) EndTeamInvite(ctx context.Context, req apigen.EndTeamInviteRequestObject) (apigen.EndTeamInviteResponseObject, error) {
	if err := h.svc.EndInvite(ctx, actor.From(ctx), req.Slug, req.Id); err != nil {
		return nil, err
	}
	return apigen.EndTeamInvite204Response{}, nil
}

// CheckTeamInvite implements apigen.StrictServerInterface.
func (h *Handlers) CheckTeamInvite(ctx context.Context, req apigen.CheckTeamInviteRequestObject) (apigen.CheckTeamInviteResponseObject, error) {
	found, err := h.svc.CheckInvite(ctx, req.Body.Code)
	if err != nil {
		return nil, err
	}
	t := found.Team
	return apigen.CheckTeamInvite200JSONResponse{
		Team: apigen.InvitedTeam{Id: t.Space, Slug: t.Slug, Name: t.Name, Tag: t.Tag, Public: t.Public},
		Role: apigen.JoinRole(found.Invite.Role), ExpiresAt: found.Invite.ExpiresAt,
	}, nil
}

// JoinTeam implements apigen.StrictServerInterface.
func (h *Handlers) JoinTeam(ctx context.Context, req apigen.JoinTeamRequestObject) (apigen.JoinTeamResponseObject, error) {
	t, err := h.svc.Join(ctx, actor.From(ctx), req.Body.Code)
	if err != nil {
		return nil, err
	}
	return apigen.JoinTeam200JSONResponse(team(t)), nil
}

// ListJoinRequests implements apigen.StrictServerInterface.
func (h *Handlers) ListJoinRequests(ctx context.Context, req apigen.ListJoinRequestsRequestObject) (apigen.ListJoinRequestsResponseObject, error) {
	requests, err := h.svc.JoinRequests(ctx, actor.From(ctx), req.Slug)
	if err != nil {
		return nil, err
	}
	out := apigen.ListJoinRequests200JSONResponse{Requests: make([]apigen.JoinRequest, 0, len(requests))}
	for _, r := range requests {
		out.Requests = append(out.Requests, apigen.JoinRequest{
			Account: r.Account, Username: r.Username, DisplayName: r.DisplayName, CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}

// AskToJoin implements apigen.StrictServerInterface.
func (h *Handlers) AskToJoin(ctx context.Context, req apigen.AskToJoinRequestObject) (apigen.AskToJoinResponseObject, error) {
	if err := h.svc.AskToJoin(ctx, actor.From(ctx), req.Slug); err != nil {
		return nil, err
	}
	return apigen.AskToJoin204Response{}, nil
}

// AcceptJoinRequest implements apigen.StrictServerInterface.
func (h *Handlers) AcceptJoinRequest(ctx context.Context, req apigen.AcceptJoinRequestRequestObject) (apigen.AcceptJoinRequestResponseObject, error) {
	if err := h.svc.AcceptJoinRequest(ctx, actor.From(ctx), req.Slug, req.Account, policy.Role(req.Body.Role)); err != nil {
		return nil, err
	}
	return apigen.AcceptJoinRequest204Response{}, nil
}

// DropJoinRequest implements apigen.StrictServerInterface.
func (h *Handlers) DropJoinRequest(ctx context.Context, req apigen.DropJoinRequestRequestObject) (apigen.DropJoinRequestResponseObject, error) {
	if err := h.svc.DropJoinRequest(ctx, actor.From(ctx), req.Slug, req.Account); err != nil {
		return nil, err
	}
	return apigen.DropJoinRequest204Response{}, nil
}
