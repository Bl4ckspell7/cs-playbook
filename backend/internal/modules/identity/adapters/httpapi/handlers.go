// Package httpapi serves the identity module over HTTP: its operations of the generated API, the
// middleware that turns a session cookie into the request's actor, and the callback that sign-in
// providers send the browser back to.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
)

// Handlers implements the identity operations of apigen.StrictServerInterface.
type Handlers struct {
	svc     *app.Service
	cookies Cookies
	logger  *slog.Logger
}

// New returns the handlers for svc.
func New(svc *app.Service, cookies Cookies, logger *slog.Logger) *Handlers {
	return &Handlers{svc: svc, cookies: cookies, logger: logger}
}

// Methods lists the instance's sign-in methods.
func (h *Handlers) Methods() []string { return h.svc.Methods() }

// incoming holds the request's cookies for the strict handlers, which see only a context.
type incoming struct{ session, signIn string }

type incomingKey struct{}

func incomingFrom(ctx context.Context) incoming {
	in, _ := ctx.Value(incomingKey{}).(incoming)
	return in
}

// HasSignIn reports whether the request carries a sign-in cookie; the API's security check asks.
func HasSignIn(ctx context.Context) bool { return incomingFrom(ctx).signIn != "" }

// Authenticate puts the session's actor into the request context. An unknown or expired session
// cookie is cleared; a session that was extended gets its cookie renewed.
func (h *Handlers) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		in := incoming{session: h.cookies.read(r, sessionCookie), signIn: h.cookies.read(r, signInCookie)}
		ctx := context.WithValue(r.Context(), incomingKey{}, in)
		if in.session != "" {
			auth, ok, err := h.svc.Authenticate(ctx, in.session)
			switch {
			case err != nil:
				h.logger.ErrorContext(ctx, "session lookup failed", "err", err,
					"request_id", httpx.RequestIDFrom(ctx))
				httpx.WriteProblem(w, r, http.StatusInternalServerError, "")
				return
			case !ok:
				http.SetCookie(w, h.cookies.clear(sessionCookie))
			default:
				if auth.Extended {
					http.SetCookie(w, h.cookies.set(sessionCookie, in.session, auth.ExpiresAt))
				}
				ctx = actor.With(ctx, auth.Actor)
			}
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func account(a app.Account) apigen.Account {
	return apigen.Account{Id: a.ID, Username: a.Username, DisplayName: a.DisplayName, Admin: a.Admin}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// GetMe implements apigen.StrictServerInterface.
func (h *Handlers) GetMe(ctx context.Context, _ apigen.GetMeRequestObject) (apigen.GetMeResponseObject, error) {
	acct, err := h.svc.Me(ctx, actor.From(ctx))
	if err != nil {
		return nil, err
	}
	return apigen.GetMe200JSONResponse(account(acct)), nil
}

type signOutResponse struct {
	apigen.SignOut204Response
	cookies []*http.Cookie
}

func (r signOutResponse) VisitSignOutResponse(w http.ResponseWriter) error {
	setCookies(w, r.cookies)
	return r.SignOut204Response.VisitSignOutResponse(w)
}

// SignOut implements apigen.StrictServerInterface.
func (h *Handlers) SignOut(ctx context.Context, _ apigen.SignOutRequestObject) (apigen.SignOutResponseObject, error) {
	if err := h.svc.SignOut(ctx, incomingFrom(ctx).session); err != nil {
		return nil, err
	}
	return signOutResponse{cookies: []*http.Cookie{h.cookies.clear(sessionCookie)}}, nil
}

type startSignInResponse struct {
	apigen.StartSignIn200JSONResponse
	cookies []*http.Cookie
}

func (r startSignInResponse) VisitStartSignInResponse(w http.ResponseWriter) error {
	setCookies(w, r.cookies)
	return r.StartSignIn200JSONResponse.VisitStartSignInResponse(w)
}

// StartSignIn implements apigen.StrictServerInterface.
func (h *Handlers) StartSignIn(ctx context.Context, req apigen.StartSignInRequestObject) (apigen.StartSignInResponseObject, error) {
	started, err := h.svc.StartSignIn(ctx, app.StartSignIn{
		Provider: req.Provider,
		ReturnTo: deref(req.Body.ReturnTo),
		Invite:   deref(req.Body.Invite),
		Hint:     deref(req.Body.Hint),
	})
	if err != nil {
		return nil, err
	}
	return startSignInResponse{
		StartSignIn200JSONResponse: apigen.StartSignIn200JSONResponse{Url: started.URL},
		cookies:                    []*http.Cookie{h.cookies.set(signInCookie, started.State, started.ExpiresAt)},
	}, nil
}

// GetSignUp implements apigen.StrictServerInterface.
func (h *Handlers) GetSignUp(ctx context.Context, _ apigen.GetSignUpRequestObject) (apigen.GetSignUpResponseObject, error) {
	p, err := h.svc.PendingSignUp(ctx, incomingFrom(ctx).signIn)
	if err != nil {
		return nil, err
	}
	return apigen.GetSignUp200JSONResponse{Provider: p.Provider, Username: p.Username, DisplayName: p.DisplayName}, nil
}

type signUpResponse struct {
	apigen.SignUp201JSONResponse
	cookies []*http.Cookie
}

func (r signUpResponse) VisitSignUpResponse(w http.ResponseWriter) error {
	setCookies(w, r.cookies)
	return r.SignUp201JSONResponse.VisitSignUpResponse(w)
}

// SignUp implements apigen.StrictServerInterface.
func (h *Handlers) SignUp(ctx context.Context, req apigen.SignUpRequestObject) (apigen.SignUpResponseObject, error) {
	in := incomingFrom(ctx)
	up, err := h.svc.SignUp(ctx, app.SignUp{
		State: in.signIn, OldSession: in.session, Username: req.Body.Username, DisplayName: req.Body.DisplayName,
	})
	if err != nil {
		return nil, err
	}
	return signUpResponse{
		SignUp201JSONResponse: apigen.SignUp201JSONResponse{Account: account(up.Account), ReturnTo: up.ReturnTo},
		cookies: []*http.Cookie{
			h.cookies.set(sessionCookie, up.Session.Token, up.Session.ExpiresAt),
			h.cookies.clear(signInCookie),
		},
	}, nil
}

// GetInvite implements apigen.StrictServerInterface.
func (h *Handlers) GetInvite(ctx context.Context, req apigen.GetInviteRequestObject) (apigen.GetInviteResponseObject, error) {
	inv, err := h.svc.CheckInvite(ctx, req.Code)
	if err != nil {
		return nil, err
	}
	return apigen.GetInvite200JSONResponse{ExpiresAt: inv.ExpiresAt, GrantsAdmin: inv.GrantsAdmin}, nil
}

func (h *Handlers) invite(i app.Invite) apigen.Invite {
	out := apigen.Invite{
		Id: i.ID, Note: i.Note, GrantsAdmin: i.GrantsAdmin, MaxUses: i.MaxUses, Uses: i.Uses,
		Status: apigen.InviteStatus(i.Status(h.svc.Now())), CreatedAt: i.CreatedAt, ExpiresAt: i.ExpiresAt,
		RevokedAt: i.RevokedAt,
	}
	if i.CreatedByUsername != "" {
		out.CreatedBy = &i.CreatedByUsername
	}
	return out
}

// ListInvites implements apigen.StrictServerInterface.
func (h *Handlers) ListInvites(ctx context.Context, _ apigen.ListInvitesRequestObject) (apigen.ListInvitesResponseObject, error) {
	list, err := h.svc.ListInvites(ctx, actor.From(ctx))
	if err != nil {
		return nil, err
	}
	out := apigen.ListInvites200JSONResponse{Invites: make([]apigen.Invite, 0, len(list))}
	for _, i := range list {
		out.Invites = append(out.Invites, h.invite(i))
	}
	return out, nil
}

// CreateInvite implements apigen.StrictServerInterface.
func (h *Handlers) CreateInvite(ctx context.Context, req apigen.CreateInviteRequestObject) (apigen.CreateInviteResponseObject, error) {
	created, err := h.svc.CreateInvite(ctx, actor.From(ctx), app.InviteRequest{
		Note: deref(req.Body.Note), Days: req.Body.ExpiresInDays, MaxUses: req.Body.MaxUses,
	})
	if err != nil {
		return nil, err
	}
	return apigen.CreateInvite201JSONResponse{Invite: h.invite(created.Invite), Url: created.URL}, nil
}

// RevokeInvite implements apigen.StrictServerInterface.
func (h *Handlers) RevokeInvite(ctx context.Context, req apigen.RevokeInviteRequestObject) (apigen.RevokeInviteResponseObject, error) {
	if err := h.svc.RevokeInvite(ctx, actor.From(ctx), req.Id); err != nil {
		return nil, err
	}
	return apigen.RevokeInvite204Response{}, nil
}
