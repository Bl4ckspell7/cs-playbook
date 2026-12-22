package app_test

import (
	"context"
	"net/url"
	"testing"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
)

// verifying is a provider that notes the verifiers it is given, as one with PKCE uses them.
type verifying struct {
	fake
	started, verified *[]string
}

func (v verifying) Start(ctx context.Context, in app.StartInput) (string, error) {
	*v.started = append(*v.started, in.Verifier)
	return v.fake.Start(ctx, in)
}

func (v verifying) Verify(ctx context.Context, in app.VerifyInput) (app.External, error) {
	*v.verified = append(*v.verified, in.Verifier)
	return v.fake.Verify(ctx, in)
}

// answerAs is provider's answer for who, arriving in the browser with session.
func (h *harness) answerAs(st app.Started, provider string, who app.External, session string) app.Completed {
	h.t.Helper()
	q := url.Values{"state": {st.State}, "subject": {who.Subject}, "name": {who.Name}, "handle": {who.Handle}}
	done, err := h.svc.CompleteSignIn(h.t.Context(), app.CompleteSignIn{
		Provider: provider, CookieState: st.State, Query: q, OldSession: session,
	})
	if err != nil {
		h.t.Fatalf("CompleteSignIn: %v", err)
	}
	return done
}

// handleOf is the handle kept with the account's login of provider.
func (h *harness) handleOf(a actor.Actor, provider string) string {
	h.t.Helper()
	m, err := h.svc.SignInMethods(h.t.Context(), a)
	if err != nil {
		h.t.Fatal(err)
	}
	for _, l := range m.Logins {
		if l.Provider == provider {
			return l.Handle
		}
	}
	h.t.Fatalf("no login of %s in %+v", provider, m.Logins)
	return ""
}

func TestEachFlowHasItsOwnVerifier(t *testing.T) {
	var started, verified []string
	h := newHarnessWith(t, nil, verifying{fake{"pkce"}, &started, &verified})
	admin := h.admin()

	signUp, err := h.svc.StartSignIn(t.Context(), app.StartSignIn{Provider: "pkce", Invite: h.invite(admin, 1)})
	if err != nil {
		t.Fatal(err)
	}
	if done := h.answerAs(signUp, "pkce", app.External{Subject: "p-1", Name: "Pat"}, ""); done.Outcome != app.NeedsSignUp {
		t.Fatalf("%+v", done)
	}
	// The flow waits on for the sign-up form, up to half an hour, without the verifier.
	var kept int
	if err := h.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM identity.login_flow WHERE subject = 'p-1' AND verifier IS NOT NULL").Scan(&kept); err != nil {
		t.Fatal(err)
	}
	if kept != 0 {
		t.Error("the verifier outlived the provider's answer")
	}

	up := h.signUp(h.invite(admin, 1), "test-kim", "kim")
	link := h.startLink(h.actorOf(up), "pkce")
	if done := h.answerAs(link, "pkce", app.External{Subject: "p-2"}, up.Session.Token); done.Outcome != app.Linked {
		t.Fatalf("link: %+v", done)
	}

	// 43 characters, the least RFC 7636 allows, hold 256 bits.
	if len(started) != 2 || len(started[0]) < 43 || started[0] == started[1] {
		t.Fatalf("verifiers at the start: %q, want two different long ones", started)
	}
	if len(verified) != 2 || verified[0] != started[0] || verified[1] != started[1] {
		t.Errorf("verifiers at the answer: %q, want %q", verified, started)
	}
}

func TestHandles(t *testing.T) {
	h := newHarness(t)
	admin := h.admin()
	robin := app.External{Subject: "other-robin", Name: "Robin ☆", Handle: "robin.cs"}

	st, err := h.svc.StartSignIn(t.Context(), app.StartSignIn{Provider: "other", Invite: h.invite(admin, 1)})
	if err != nil {
		t.Fatal(err)
	}
	if done := h.answerAs(st, "other", robin, ""); done.Outcome != app.NeedsSignUp {
		t.Fatalf("%+v", done)
	}
	pending, err := h.svc.PendingSignUp(t.Context(), st.State)
	if err != nil || pending != (app.PendingSignUp{Provider: "other", Username: "robin_cs", DisplayName: "Robin ☆"}) {
		t.Fatalf("suggestions %+v, %v", pending, err)
	}
	up, err := h.svc.SignUp(t.Context(), app.SignUp{State: st.State, Username: "robin", DisplayName: "Robin"})
	if err != nil {
		t.Fatal(err)
	}
	if got := h.handleOf(h.actorOf(up), "other"); got != "robin.cs" {
		t.Errorf("after signing up: handle %q", got)
	}

	// The next sign-in brings the handle they have by then.
	robin.Handle = "robin.new"
	if done := h.answerAs(h.mustStart("other"), "other", robin, ""); done.Outcome != app.SignedIn {
		t.Fatalf("%+v", done)
	}
	if got := h.handleOf(h.actorOf(up), "other"); got != "robin.new" {
		t.Errorf("after signing in again: handle %q", got)
	}

	// Linking keeps it too, without characters that could disguise it.
	kimUp := h.signUp(h.invite(admin, 1), "test-kim", "kim")
	kim := h.actorOf(kimUp)
	who := app.External{Subject: "other-kim", Handle: "kim\u202e.cs"}
	if done := h.answerAs(h.startLink(kim, "other"), "other", who, kimUp.Session.Token); done.Outcome != app.Linked {
		t.Fatalf("%+v", done)
	}
	if got := h.handleOf(kim, "other"); got != "kim.cs" {
		t.Errorf("after linking: handle %q", got)
	}
	if got := h.handleOf(kim, "test"); got != "" {
		t.Errorf("a provider without handles: %q", got)
	}
}

func TestAHandleTooShortForAUsernameFallsBackToTheName(t *testing.T) {
	h := newHarness(t)
	st, err := h.svc.StartSignIn(t.Context(), app.StartSignIn{Provider: "other", Invite: h.invite(h.admin(), 1)})
	if err != nil {
		t.Fatal(err)
	}
	h.answerAs(st, "other", app.External{Subject: "other-1", Name: "Al Bundy", Handle: "al"}, "")
	if pending, err := h.svc.PendingSignUp(t.Context(), st.State); err != nil || pending.Username != "Al_Bundy" {
		t.Errorf("suggestions %+v, %v", pending, err)
	}
}
