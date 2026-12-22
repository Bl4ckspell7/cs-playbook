package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
)

// invite has the signed-in admin b create an invite for uses sign-ups.
func (b *browser) invite(uses int) string {
	b.s.t.Helper()
	rec := b.do(http.MethodPost, "/api/v1/admin/invites", apigen.InviteRequest{ExpiresInDays: 7, MaxUses: uses})
	expect(b.s.t, rec, http.StatusCreated)
	link := decode[apigen.CreatedInvite](b.s.t, rec).Url
	return link[strings.LastIndex(link, "/")+1:]
}

// link starts linking the dev sign-in as name and follows it back to the callback.
func (b *browser) link(name string) *httptest.ResponseRecorder {
	b.s.t.Helper()
	rec := b.do(http.MethodPost, "/api/v1/me/sign-in-methods/dev", apigen.LinkRequest{Hint: &name})
	expect(b.s.t, rec, http.StatusOK)
	checkCookie(b.s.t, cookie(rec, "__Host-csp_signin"), true, 10*time.Minute)
	return b.do(http.MethodGet, decode[apigen.SignInRedirect](b.s.t, rec).Url, nil)
}

func (b *browser) methods() apigen.SignInMethods {
	b.s.t.Helper()
	rec := b.do(http.MethodGet, "/api/v1/me/sign-in-methods", nil)
	expect(b.s.t, rec, http.StatusOK)
	return decode[apigen.SignInMethods](b.s.t, rec)
}

func wantProblem(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	expect(t, rec, status)
	if p := decode[httpx.Problem](t, rec); p.Code != code {
		t.Errorf("problem %+v, want code %q", p, code)
	}
}

func TestLinkAndUnlink(t *testing.T) {
	s := newSite(t, "https://cs.example.org")
	b := s.browser()
	b.passwordSignUp(s.bootstrap(), "boss")

	m := b.methods()
	if !m.Password || len(m.Logins) != 0 || m.RecentFor < 590 || m.RecentFor > 600 {
		t.Fatalf("methods %+v", m)
	}

	cb := b.link("Boss Dev")
	expect(t, cb, http.StatusSeeOther)
	if loc := cb.Header().Get("Location"); loc != "/settings?linked=dev" {
		t.Errorf("Location %q", loc)
	}
	if ck := cookie(cb, "__Host-csp_signin"); ck == nil || ck.MaxAge >= 0 {
		t.Errorf("the sign-in cookie isn't cleared: %v", ck)
	}
	if m := b.methods(); len(m.Logins) != 1 || m.Logins[0].Provider != "dev" || m.Logins[0].Subject != "boss dev" {
		t.Errorf("methods after linking %+v", m)
	}
	wantProblem(t, b.do(http.MethodPost, "/api/v1/me/sign-in-methods/dev", apigen.LinkRequest{}), http.StatusConflict, app.CodeHasProvider)

	// The linked method signs in to the same account.
	other := s.browser()
	expect(t, other.signIn("BOSS DEV", "", "/"), http.StatusSeeOther)
	me := other.do(http.MethodGet, "/api/v1/me", nil)
	expect(t, me, http.StatusOK)
	if a := decode[apigen.Account](t, me); a.Username != "boss" {
		t.Errorf("signed in as %+v", a)
	}

	expect(t, b.do(http.MethodDelete, "/api/v1/me/sign-in-methods/dev", nil), http.StatusNoContent)
	expect(t, b.do(http.MethodDelete, "/api/v1/me/sign-in-methods/dev", nil), http.StatusNotFound)
}

func TestLinkProblems(t *testing.T) {
	s := newSite(t, "https://cs.example.org")
	boss := s.browser()
	boss.passwordSignUp(s.bootstrap(), "boss")
	kim := s.browser()
	kim.signUp("kim", boss.invite(1))

	// Kim's dev sign-in is Kim's.
	if loc := boss.link("Kim").Header().Get("Location"); loc != "/settings?problem=taken" {
		t.Errorf("Location %q", loc)
	}
	// An answer that lost its flow, here this browser's cookie, still goes back to the settings.
	name := "Boss Again"
	start := boss.do(http.MethodPost, "/api/v1/me/sign-in-methods/dev", apigen.LinkRequest{Hint: &name})
	expect(t, start, http.StatusOK)
	lost := s.browser().do(http.MethodGet, decode[apigen.SignInRedirect](t, start).Url, nil)
	if loc := lost.Header().Get("Location"); loc != "/settings?problem=expired" {
		t.Errorf("lost flow: Location %q", loc)
	}
	// Kim's dev sign-in is Kim's only one.
	wantProblem(t, kim.do(http.MethodDelete, "/api/v1/me/sign-in-methods/dev", nil), http.StatusConflict, app.CodeLastMethod)

	// Ten minutes after signing in, sign in again first.
	*s.ahead = app.RecentSignIn + time.Minute
	wantProblem(t, boss.do(http.MethodPost, "/api/v1/me/sign-in-methods/dev", apigen.LinkRequest{}), http.StatusForbidden, app.CodeSignInAgain)
	wantProblem(t, kim.do(http.MethodDelete, "/api/v1/me/sign-in-methods/dev", nil), http.StatusForbidden, app.CodeSignInAgain)

	expect(t, s.browser().do(http.MethodGet, "/api/v1/me/sign-in-methods", nil), http.StatusUnauthorized)
	expect(t, s.browser().do(http.MethodPost, "/api/v1/me/sign-in-methods/dev", apigen.LinkRequest{}), http.StatusUnauthorized)
}
