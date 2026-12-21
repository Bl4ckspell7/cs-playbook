package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
)

const password = "correct horse battery"

func (b *browser) passwordSignUp(code, username string) apigen.PasswordSet {
	b.s.t.Helper()
	rec := b.do(http.MethodPost, "/api/v1/invites/"+code+"/accounts",
		apigen.PasswordSignUpRequest{Username: username, DisplayName: "Display " + username, Password: password})
	expect(b.s.t, rec, http.StatusCreated)
	checkCookie(b.s.t, cookie(rec, b.s.sessionCookie()), b.s.base.Scheme == "https", app.SessionLifetime)
	return decode[apigen.PasswordSet](b.s.t, rec)
}

func (s *site) sessionCookie() string {
	if s.base.Scheme == "https" {
		return "__Host-csp_session"
	}
	return "csp_session"
}

func TestPasswordSignUpSignInAndOut(t *testing.T) {
	for _, origin := range []string{"https://cs.example.org", "http://localhost:5173"} {
		t.Run(origin, func(t *testing.T) {
			s := newSite(t, origin)
			b := s.browser()
			set := b.passwordSignUp(s.bootstrap(), "boss")
			if !set.Account.Admin || len(set.RecoveryCodes) != 10 {
				t.Fatalf("signed up %+v", set)
			}
			expect(t, b.do(http.MethodGet, "/api/v1/me", nil), http.StatusOK)
			expect(t, b.do(http.MethodDelete, "/api/v1/session", nil), http.StatusNoContent)

			wrong := b.do(http.MethodPost, "/api/v1/session", apigen.PasswordSignInRequest{Username: "boss", Password: "nope"})
			expect(t, wrong, http.StatusUnauthorized)
			if p := decode[httpx.Problem](t, wrong); p.Detail != "Wrong username or password." {
				t.Errorf("problem %+v", p)
			}
			in := b.do(http.MethodPost, "/api/v1/session", apigen.PasswordSignInRequest{Username: "BOSS", Password: password})
			expect(t, in, http.StatusOK)
			checkCookie(t, cookie(in, s.sessionCookie()), s.base.Scheme == "https", app.SessionLifetime)
			if a := decode[apigen.SignedIn](t, in).Account; a.Username != "boss" || !a.Admin {
				t.Errorf("signed in as %+v", a)
			}
			expect(t, b.do(http.MethodGet, "/api/v1/me", nil), http.StatusOK)
		})
	}
}

func TestPasswordProblemsCarryACode(t *testing.T) {
	s := newSite(t, "https://cs.example.org")
	rec := s.browser().do(http.MethodPost, "/api/v1/invites/"+s.bootstrap()+"/accounts",
		apigen.PasswordSignUpRequest{Username: "boss", DisplayName: "Boss", Password: "short"})
	expect(t, rec, http.StatusBadRequest)
	if p := decode[httpx.Problem](t, rec); p.Code != "password-short" {
		t.Errorf("problem %+v, want code password-short", p)
	}
	gone := s.browser().do(http.MethodPost, "/api/v1/invites/no-such-code/accounts",
		apigen.PasswordSignUpRequest{Username: "boss", DisplayName: "Boss", Password: password})
	expect(t, gone, http.StatusGone)
}

func TestTooManyFailuresGetA429(t *testing.T) {
	s := newSite(t, "https://cs.example.org")
	b := s.browser()
	for range 5 {
		expect(t, b.do(http.MethodPost, "/api/v1/session", apigen.PasswordSignInRequest{Username: "x", Password: "y"}),
			http.StatusUnauthorized)
	}
	rec := b.do(http.MethodPost, "/api/v1/session", apigen.PasswordSignInRequest{Username: "x", Password: "y"})
	expect(t, rec, http.StatusTooManyRequests)
	if ra := rec.Header().Get("Retry-After"); ra != "1" {
		t.Errorf("Retry-After %q, want 1", ra)
	}
}

func TestRecoveryAndReset(t *testing.T) {
	s := newSite(t, "https://cs.example.org")
	b := s.browser()
	set := b.passwordSignUp(s.bootstrap(), "boss")

	other := s.browser()
	rec := other.do(http.MethodPost, "/api/v1/password-recovery",
		apigen.RecoveryRequest{Username: "boss", Code: set.RecoveryCodes[0], Password: "a whole new password"})
	expect(t, rec, http.StatusOK)
	checkCookie(t, cookie(rec, "__Host-csp_session"), true, app.SessionLifetime)
	if left := decode[apigen.Recovered](t, rec).RecoveryCodesLeft; left != 9 {
		t.Errorf("%d codes left, want 9", left)
	}
	expect(t, b.do(http.MethodGet, "/api/v1/me", nil), http.StatusUnauthorized)

	link, _, err := s.svc.CreatePasswordReset(t.Context(), "boss", nil)
	if err != nil {
		t.Fatal(err)
	}
	tok := link[strings.Index(link, "#")+1:]
	check := b.do(http.MethodPost, "/api/v1/password-reset/check", apigen.PasswordResetToken{Token: tok})
	expect(t, check, http.StatusOK)
	if c := decode[apigen.PasswordResetCheck](t, check); c.Username != "boss" {
		t.Errorf("check %+v", c)
	}
	reset := b.do(http.MethodPost, "/api/v1/password-reset", apigen.PasswordResetRequest{Token: tok, Password: "the newest password"})
	expect(t, reset, http.StatusOK)
	checkCookie(t, cookie(reset, "__Host-csp_session"), true, app.SessionLifetime)
	if codes := decode[apigen.PasswordSet](t, reset).RecoveryCodes; len(codes) != 10 {
		t.Errorf("%d new codes", len(codes))
	}
	expect(t, other.do(http.MethodGet, "/api/v1/me", nil), http.StatusUnauthorized)
	expect(t, b.do(http.MethodGet, "/api/v1/me", nil), http.StatusOK)
	expect(t, b.do(http.MethodPost, "/api/v1/password-reset", apigen.PasswordResetRequest{Token: tok, Password: "the newest password"}),
		http.StatusGone)
}
