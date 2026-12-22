package httpapi

import (
	"context"
	"net/http"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
)

// GetSignInMethods implements apigen.StrictServerInterface.
func (h *Handlers) GetSignInMethods(ctx context.Context, _ apigen.GetSignInMethodsRequestObject) (apigen.GetSignInMethodsResponseObject, error) {
	m, err := h.svc.SignInMethods(ctx, actor.From(ctx))
	if err != nil {
		return nil, err
	}
	out := apigen.GetSignInMethods200JSONResponse{
		Password: m.Password, Logins: make([]apigen.Login, 0, len(m.Logins)), RecentFor: int(m.RecentFor.Seconds()),
	}
	for _, l := range m.Logins {
		login := apigen.Login{Provider: l.Provider, Subject: l.Subject, LinkedAt: l.LinkedAt, LastUsedAt: l.LastUsedAt}
		if l.Handle != "" {
			login.Handle = &l.Handle
		}
		out.Logins = append(out.Logins, login)
	}
	return out, nil
}

type linkResponse struct {
	apigen.LinkSignInMethod200JSONResponse
	cookies []*http.Cookie
}

func (r linkResponse) VisitLinkSignInMethodResponse(w http.ResponseWriter) error {
	setCookies(w, r.cookies)
	return r.LinkSignInMethod200JSONResponse.VisitLinkSignInMethodResponse(w)
}

// LinkSignInMethod implements apigen.StrictServerInterface.
func (h *Handlers) LinkSignInMethod(ctx context.Context, req apigen.LinkSignInMethodRequestObject) (apigen.LinkSignInMethodResponseObject, error) {
	started, err := h.svc.StartLink(ctx, actor.From(ctx), req.Provider, deref(req.Body.Hint))
	if err != nil {
		return nil, err
	}
	return linkResponse{
		LinkSignInMethod200JSONResponse: apigen.LinkSignInMethod200JSONResponse{Url: started.URL},
		cookies:                         []*http.Cookie{h.cookies.set(signInCookie, started.State, started.ExpiresAt)},
	}, nil
}

// UnlinkSignInMethod implements apigen.StrictServerInterface.
func (h *Handlers) UnlinkSignInMethod(ctx context.Context, req apigen.UnlinkSignInMethodRequestObject) (apigen.UnlinkSignInMethodResponseObject, error) {
	if err := h.svc.Unlink(ctx, actor.From(ctx), req.Provider, incomingFrom(ctx).session); err != nil {
		return nil, err
	}
	return apigen.UnlinkSignInMethod204Response{}, nil
}
