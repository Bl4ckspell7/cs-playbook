package httpapi

import (
	"context"
	"net/http"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
)

// signedIn sets the cookie of a new session and clears a sign-in that was under way.
func (h *Handlers) signedIn(s app.NewSession) []*http.Cookie {
	return []*http.Cookie{h.cookies.set(sessionCookie, s.Token, s.ExpiresAt), h.cookies.clear(signInCookie)}
}

type signInResponse struct {
	apigen.SignIn200JSONResponse
	cookies []*http.Cookie
}

func (r signInResponse) VisitSignInResponse(w http.ResponseWriter) error {
	setCookies(w, r.cookies)
	return r.SignIn200JSONResponse.VisitSignInResponse(w)
}

// SignIn implements apigen.StrictServerInterface.
func (h *Handlers) SignIn(ctx context.Context, req apigen.SignInRequestObject) (apigen.SignInResponseObject, error) {
	in, err := h.svc.SignInWithPassword(ctx, app.PasswordSignIn{
		Username: req.Body.Username, Password: req.Body.Password,
		ClientIP: httpx.ClientIPFrom(ctx), OldSession: incomingFrom(ctx).session,
	})
	if err != nil {
		return nil, err
	}
	return signInResponse{
		SignIn200JSONResponse: apigen.SignIn200JSONResponse{Account: account(in.Account)},
		cookies:               h.signedIn(in.Session),
	}, nil
}

type createAccountResponse struct {
	apigen.CreateAccount201JSONResponse
	cookies []*http.Cookie
}

func (r createAccountResponse) VisitCreateAccountResponse(w http.ResponseWriter) error {
	setCookies(w, r.cookies)
	return r.CreateAccount201JSONResponse.VisitCreateAccountResponse(w)
}

// CreateAccount implements apigen.StrictServerInterface.
func (h *Handlers) CreateAccount(ctx context.Context, req apigen.CreateAccountRequestObject) (apigen.CreateAccountResponseObject, error) {
	set, err := h.svc.SignUpWithPassword(ctx, app.PasswordSignUp{
		Invite: req.Body.Invite, Username: req.Body.Username, DisplayName: req.Body.DisplayName,
		Password: req.Body.Password, OldSession: incomingFrom(ctx).session,
	})
	if err != nil {
		return nil, err
	}
	return createAccountResponse{
		CreateAccount201JSONResponse: apigen.CreateAccount201JSONResponse{
			Account: account(set.Account), RecoveryCodes: set.RecoveryCodes,
		},
		cookies: h.signedIn(set.Session),
	}, nil
}

type recoverPasswordResponse struct {
	apigen.RecoverPassword200JSONResponse
	cookies []*http.Cookie
}

func (r recoverPasswordResponse) VisitRecoverPasswordResponse(w http.ResponseWriter) error {
	setCookies(w, r.cookies)
	return r.RecoverPassword200JSONResponse.VisitRecoverPasswordResponse(w)
}

// RecoverPassword implements apigen.StrictServerInterface.
func (h *Handlers) RecoverPassword(ctx context.Context, req apigen.RecoverPasswordRequestObject) (apigen.RecoverPasswordResponseObject, error) {
	rec, err := h.svc.Recover(ctx, app.Recovery{
		Username: req.Body.Username, Code: req.Body.Code, Password: req.Body.Password,
		ClientIP: httpx.ClientIPFrom(ctx), OldSession: incomingFrom(ctx).session,
	})
	if err != nil {
		return nil, err
	}
	return recoverPasswordResponse{
		RecoverPassword200JSONResponse: apigen.RecoverPassword200JSONResponse{
			Account: account(rec.Account), RecoveryCodesLeft: rec.CodesLeft,
		},
		cookies: h.signedIn(rec.Session),
	}, nil
}

// CheckPasswordReset implements apigen.StrictServerInterface.
func (h *Handlers) CheckPasswordReset(ctx context.Context, req apigen.CheckPasswordResetRequestObject) (apigen.CheckPasswordResetResponseObject, error) {
	r, err := h.svc.CheckPasswordReset(ctx, req.Body.Token)
	if err != nil {
		return nil, err
	}
	return apigen.CheckPasswordReset200JSONResponse{Username: r.Username, ExpiresAt: r.ExpiresAt}, nil
}

type resetPasswordResponse struct {
	apigen.ResetPassword200JSONResponse
	cookies []*http.Cookie
}

func (r resetPasswordResponse) VisitResetPasswordResponse(w http.ResponseWriter) error {
	setCookies(w, r.cookies)
	return r.ResetPassword200JSONResponse.VisitResetPasswordResponse(w)
}

// ResetPassword implements apigen.StrictServerInterface.
func (h *Handlers) ResetPassword(ctx context.Context, req apigen.ResetPasswordRequestObject) (apigen.ResetPasswordResponseObject, error) {
	set, err := h.svc.ResetPassword(ctx, app.NewPassword{
		Token: req.Body.Token, Password: req.Body.Password, OldSession: incomingFrom(ctx).session,
	})
	if err != nil {
		return nil, err
	}
	return resetPasswordResponse{
		ResetPassword200JSONResponse: apigen.ResetPassword200JSONResponse{
			Account: account(set.Account), RecoveryCodes: set.RecoveryCodes,
		},
		cookies: h.signedIn(set.Session),
	}, nil
}
