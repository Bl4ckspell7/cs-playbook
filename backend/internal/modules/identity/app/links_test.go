package app_test

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
)

// startLink starts linking provider to the account behind a.
func (h *harness) startLink(a actor.Actor, provider string) app.Started {
	h.t.Helper()
	st, err := h.svc.StartLink(h.t.Context(), a, provider, "")
	if err != nil {
		h.t.Fatalf("StartLink %s: %v", provider, err)
	}
	return st
}

// linkAnswer is provider's answer for subject to a link flow, arriving in the browser with session.
func (h *harness) linkAnswer(st app.Started, provider, subject, session string) app.Completed {
	h.t.Helper()
	q := url.Values{"state": {st.State}, "subject": {subject}}
	done, err := h.svc.CompleteSignIn(h.t.Context(), app.CompleteSignIn{
		Provider: provider, CookieState: st.State, Query: q, OldSession: session,
	})
	if err != nil {
		h.t.Fatalf("CompleteSignIn: %v", err)
	}
	return done
}

// mustStart starts a sign-in with provider, without an invite.
func (h *harness) mustStart(provider string) app.Started {
	h.t.Helper()
	st, err := h.svc.StartSignIn(h.t.Context(), app.StartSignIn{Provider: provider})
	if err != nil {
		h.t.Fatalf("StartSignIn %s: %v", provider, err)
	}
	return st
}

// methods returns the providers of the account's logins, and whether it has a password.
func (h *harness) methods(a actor.Actor) ([]string, bool) {
	h.t.Helper()
	m, err := h.svc.SignInMethods(h.t.Context(), a)
	if err != nil {
		h.t.Fatal(err)
	}
	var providers []string
	for _, l := range m.Logins {
		providers = append(providers, l.Provider)
	}
	return providers, m.Password
}

func wantCode(t *testing.T, err error, kind apperr.Kind, code string) {
	t.Helper()
	ae := apperr.As(err)
	if ae == nil || ae.Kind != kind || ae.Code != code {
		t.Fatalf("error %#v, want kind %d with code %q", err, kind, code)
	}
}

func TestLinkAddsALogin(t *testing.T) {
	h := newHarness(t)
	admin := h.admin()
	up := h.signUp(h.invite(admin, 1), "test-1", "kim")
	kim := h.actorOf(up)

	done := h.linkAnswer(h.startLink(kim, "other"), "other", "other-1", up.Session.Token)
	if done != (app.Completed{Outcome: app.Linked, Link: true, ReturnTo: "/settings"}) {
		t.Fatalf("link: %+v", done)
	}
	if got, password := h.methods(kim); !slices.Equal(got, []string{"other", "test"}) || password {
		t.Errorf("methods %v, password %v", got, password)
	}
	// The session goes on, and the new login signs in to the same account.
	if !h.signedIn(up.Session.Token) {
		t.Error("linking ended the session")
	}
	st, err := h.svc.StartSignIn(t.Context(), app.StartSignIn{Provider: "other"})
	if err != nil {
		t.Fatal(err)
	}
	in := h.linkAnswer(st, "other", "other-1", "")
	if in.Outcome != app.SignedIn {
		t.Fatalf("sign-in with the linked login: %+v", in)
	}
	if a, ok, err := h.svc.Authenticate(t.Context(), in.Session.Token); err != nil || !ok || a.Actor.AccountID != kim.AccountID {
		t.Errorf("signed in as %+v, %v, %v", a, ok, err)
	}
}

func TestChangingMethodsNeedsARecentSignIn(t *testing.T) {
	h := newHarness(t)
	admin := h.admin()
	up := h.signUp(h.invite(admin, 1), "test-1", "kim")
	kim := h.actorOf(up)
	m, err := h.svc.SignInMethods(t.Context(), kim)
	if err != nil || m.RecentFor != actor.RecentSignIn {
		t.Fatalf("RecentFor %v, %v", m.RecentFor, err)
	}

	h.advance(actor.RecentSignIn) // still just recent
	if _, err := h.svc.StartLink(t.Context(), kim, "other", ""); err != nil {
		t.Fatalf("StartLink at the limit: %v", err)
	}
	h.advance(time.Second)
	if m, err := h.svc.SignInMethods(t.Context(), kim); err != nil || m.RecentFor != 0 {
		t.Fatalf("RecentFor %v, %v", m.RecentFor, err)
	}
	_, err = h.svc.StartLink(t.Context(), kim, "other", "")
	wantCode(t, err, apperr.Forbidden, actor.CodeSignInAgain)
	wantCode(t, h.svc.Unlink(t.Context(), kim, "test", up.Session.Token), apperr.Forbidden, actor.CodeSignInAgain)

	_, err = h.svc.StartLink(t.Context(), actor.Actor{}, "other", "")
	wantFailure(t, err, apperr.Unauthenticated, "")
	wantFailure(t, h.svc.Unlink(t.Context(), actor.Actor{}, "test", ""), apperr.Unauthenticated, "")
	_, err = h.svc.SignInMethods(t.Context(), actor.Actor{})
	wantFailure(t, err, apperr.Unauthenticated, "")
}

func TestLinkRefusals(t *testing.T) {
	h := newHarness(t)
	admin := h.admin()
	kimUp := h.signUp(h.invite(admin, 1), "test-kim", "kim")
	kim := h.actorOf(kimUp)
	joUp := h.signUp(h.invite(admin, 1), "test-jo", "joey")
	jo := h.actorOf(joUp)
	if done := h.linkAnswer(h.startLink(jo, "other"), "other", "other-jo", joUp.Session.Token); done.Outcome != app.Linked {
		t.Fatalf("jo links: %+v", done)
	}

	t.Run("an unknown method", func(t *testing.T) {
		_, err := h.svc.StartLink(t.Context(), kim, "nope", "")
		wantFailure(t, err, apperr.NotFound, "")
		_, err = h.svc.StartLink(t.Context(), kim, app.PasswordMethod, "")
		wantFailure(t, err, apperr.NotFound, "")
	})

	t.Run("a provider the account has", func(t *testing.T) {
		_, err := h.svc.StartLink(t.Context(), kim, "test", "")
		wantCode(t, err, apperr.Conflict, app.CodeHasProvider)
	})

	t.Run("another account's login", func(t *testing.T) {
		done := h.linkAnswer(h.startLink(kim, "other"), "other", "other-jo", kimUp.Session.Token)
		if done.Outcome != app.LinkTaken || !done.Link {
			t.Fatalf("%+v", done)
		}
		if got, _ := h.methods(kim); !slices.Equal(got, []string{"test"}) {
			t.Errorf("kim's methods %v", got)
		}
	})

	t.Run("the session changed hands meanwhile", func(t *testing.T) {
		for _, session := range []string{"", joUp.Session.Token, "no-such-session"} {
			st := h.startLink(kim, "other")
			if done := h.linkAnswer(st, "other", "other-kim", session); done.Outcome != app.Expired || !done.Link {
				t.Errorf("session %q: %+v", session, done)
			}
		}
		if got, _ := h.methods(kim); !slices.Equal(got, []string{"test"}) {
			t.Errorf("kim's methods %v", got)
		}
	})

	t.Run("an answer the provider rejects", func(t *testing.T) {
		st := h.startLink(kim, "other")
		q := url.Values{"state": {st.State}, "subject": {"other-kim"}, "fail": {"1"}}
		done, err := h.svc.CompleteSignIn(t.Context(), app.CompleteSignIn{
			Provider: "other", CookieState: st.State, Query: q, OldSession: kimUp.Session.Token,
		})
		if err != nil || done != (app.Completed{Outcome: app.Failed, Link: true, ReturnTo: "/settings"}) {
			t.Errorf("%+v, %v", done, err)
		}
	})

	t.Run("a flow that ran out", func(t *testing.T) {
		st := h.startLink(kim, "other")
		h.advance(11 * time.Minute)
		defer h.advance(-11 * time.Minute)
		want := app.Completed{Outcome: app.Expired, Link: true, ReturnTo: "/settings"}
		if done := h.linkAnswer(st, "other", "other-kim", kimUp.Session.Token); done != want {
			t.Errorf("%+v, want %+v", done, want)
		}
		// Without this browser's cookie, too.
		q := url.Values{"state": {st.State}, "subject": {"other-kim"}}
		done, err := h.svc.CompleteSignIn(t.Context(), app.CompleteSignIn{Provider: "other", Query: q})
		if err != nil || done != want {
			t.Errorf("without the cookie: %+v, %v", done, err)
		}
	})

	t.Run("two flows at once", func(t *testing.T) {
		first, second, third := h.startLink(kim, "other"), h.startLink(kim, "other"), h.startLink(kim, "other")
		if done := h.linkAnswer(first, "other", "other-kim", kimUp.Session.Token); done.Outcome != app.Linked {
			t.Fatalf("first: %+v", done)
		}
		// The same login again changes nothing; another one of the provider is refused.
		if done := h.linkAnswer(second, "other", "other-kim", kimUp.Session.Token); done.Outcome != app.Linked {
			t.Errorf("the same login: %+v", done)
		}
		if done := h.linkAnswer(third, "other", "other-kim-2", kimUp.Session.Token); done.Outcome != app.HasProvider {
			t.Errorf("another login: %+v", done)
		}
		if got, _ := h.methods(kim); !slices.Equal(got, []string{"other", "test"}) {
			t.Errorf("kim's methods %v", got)
		}
		// A flow is good for one answer.
		if done := h.linkAnswer(first, "other", "other-kim", kimUp.Session.Token); done.Outcome != app.Expired {
			t.Errorf("first again: %+v", done)
		}
	})
}

func TestUnlinkKeepsOneMethod(t *testing.T) {
	h := newHarness(t)
	admin := h.admin()
	up := h.signUp(h.invite(admin, 1), "test-kim", "kim")
	kim := h.actorOf(up)

	wantCode(t, h.svc.Unlink(t.Context(), kim, "test", up.Session.Token), apperr.Conflict, app.CodeLastMethod)
	wantFailure(t, h.svc.Unlink(t.Context(), kim, "other", up.Session.Token), apperr.NotFound, "")
	h.linkAnswer(h.startLink(kim, "other"), "other", "other-kim", up.Session.Token)
	// Removing a method signs the account out everywhere else, whoever used it included.
	elsewhere := h.linkAnswer(h.mustStart("other"), "other", "other-kim", "")
	if elsewhere.Outcome != app.SignedIn {
		t.Fatalf("signing in elsewhere: %+v", elsewhere)
	}
	if err := h.svc.Unlink(t.Context(), kim, "test", up.Session.Token); err != nil {
		t.Fatal(err)
	}
	if !h.signedIn(up.Session.Token) || h.signedIn(elsewhere.Session.Token) {
		t.Errorf("this session %v, the other %v: want only this one left",
			h.signedIn(up.Session.Token), h.signedIn(elsewhere.Session.Token))
	}
	if got, _ := h.methods(kim); !slices.Equal(got, []string{"other"}) {
		t.Errorf("methods %v", got)
	}
	wantCode(t, h.svc.Unlink(t.Context(), kim, "other", up.Session.Token), apperr.Conflict, app.CodeLastMethod)

	// A password counts as a way to sign in.
	set := h.passwordSignUp(h.invite(admin, 1), "pat", goodPassword)
	pat := h.actorOf(app.SignedUp{Session: set.Session})
	h.linkAnswer(h.startLink(pat, "test"), "test", "test-pat", set.Session.Token)
	if err := h.svc.Unlink(t.Context(), pat, "test", set.Session.Token); err != nil {
		t.Fatal(err)
	}
	if got, password := h.methods(pat); len(got) != 0 || !password {
		t.Errorf("pat's methods %v, password %v", got, password)
	}
}

// An operator can turn a provider off again: its logins then sign nobody in.
func TestUnlinkKeepsAMethodThatWorks(t *testing.T) {
	h := newHarness(t)
	admin := h.admin()
	up := h.signUp(h.invite(admin, 1), "test-kim", "kim")
	kim := h.actorOf(up)
	h.linkAnswer(h.startLink(kim, "other"), "other", "other-kim", up.Session.Token)

	registry, err := events.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	withoutOther, err := app.New(app.Options{
		Store: postgres.New(h.pool, events.NewPublisher(registry, nil)), Providers: []app.LoginProvider{fake{"test"}},
		PublicURL: publicURL, Now: func() time.Time { return h.now },
	})
	if err != nil {
		t.Fatal(err)
	}
	wantCode(t, withoutOther.Unlink(t.Context(), kim, "test", up.Session.Token), apperr.Conflict, app.CodeLastMethod)
	if err := withoutOther.Unlink(t.Context(), kim, "other", up.Session.Token); err != nil {
		t.Errorf("removing the login that doesn't work: %v", err)
	}
	if got, _ := h.methods(kim); !slices.Equal(got, []string{"test"}) {
		t.Errorf("methods %v", got)
	}
}

// pausingStore holds every LoginsOf, once it has read, until the other caller has read too, or a
// while has passed: two removals then both read before either writes, unless something makes them
// take turns.
type pausingStore struct {
	app.Store
	arrived *sync.WaitGroup
	on      *atomic.Bool
}

func (s pausingStore) InTx(ctx context.Context, fn func(app.Store) error) error {
	return s.Store.InTx(ctx, func(st app.Store) error { return fn(pausingStore{st, s.arrived, s.on}) })
}

func (s pausingStore) LoginsOf(ctx context.Context, account uuid.UUID) ([]app.Login, error) {
	logins, err := s.Store.LoginsOf(ctx, account)
	if s.on.Load() {
		s.arrived.Done()
		both := make(chan struct{})
		go func() { s.arrived.Wait(); close(both) }()
		select {
		case <-both:
		case <-time.After(500 * time.Millisecond):
		}
	}
	return logins, err
}

func TestParallelUnlinksLeaveOneMethod(t *testing.T) {
	var arrived sync.WaitGroup
	var on atomic.Bool
	h := newHarnessWith(t, func(st app.Store) app.Store { return pausingStore{st, &arrived, &on} })
	admin := h.admin()
	up := h.signUp(h.invite(admin, 1), "test-kim", "kim")
	kim := h.actorOf(up)
	h.linkAnswer(h.startLink(kim, "other"), "other", "other-kim", up.Session.Token)

	arrived.Add(2)
	on.Store(true)
	errs := make(chan error, 2)
	for _, provider := range []string{"test", "other"} {
		go func() { errs <- h.svc.Unlink(context.Background(), kim, provider, up.Session.Token) }()
	}
	var refused int
	for range 2 {
		if err := <-errs; err != nil {
			wantCode(t, err, apperr.Conflict, app.CodeLastMethod)
			refused++
		}
	}
	on.Store(false)
	if got, _ := h.methods(kim); len(got) != 1 || refused != 1 {
		t.Errorf("methods left %v, %d refused: want one of each", got, refused)
	}
}

// finder is a provider whose answers carry no name: it looks names up, as Steam does.
type finder struct {
	fake
	calls *atomic.Int32
	err   error
}

func (f finder) FindName(_ context.Context, subject string) (string, error) {
	f.calls.Add(1)
	if f.err != nil {
		return "", f.err
	}
	return "Found " + subject, nil
}

func TestNamesAreLookedUpForNewPeopleOnly(t *testing.T) {
	var calls, failing atomic.Int32
	h := newHarnessWith(t, nil,
		finder{fake: fake{"named"}, calls: &calls},
		finder{fake: fake{"broken"}, calls: &failing, err: errors.New("Web API down")})
	admin := h.admin()
	ctx := t.Context()
	answer := func(st app.Started, provider, subject string) app.Completed {
		q := url.Values{"state": {st.State}, "subject": {subject}} // no name: the provider has to find one
		done, err := h.svc.CompleteSignIn(ctx, app.CompleteSignIn{Provider: provider, CookieState: st.State, Query: q})
		if err != nil {
			t.Fatal(err)
		}
		return done
	}

	st, err := h.svc.StartSignIn(ctx, app.StartSignIn{Provider: "named", Invite: h.invite(admin, 1)})
	if err != nil {
		t.Fatal(err)
	}
	if done := answer(st, "named", "id-1"); done.Outcome != app.NeedsSignUp {
		t.Fatalf("%+v", done)
	}
	pending, err := h.svc.PendingSignUp(ctx, st.State)
	if err != nil || pending.Username != "Found_id-1" || pending.DisplayName != "Found id-1" || calls.Load() != 1 {
		t.Fatalf("PendingSignUp %+v, %v, %d lookups", pending, err, calls.Load())
	}
	if _, err := h.svc.SignUp(ctx, app.SignUp{State: st.State, Username: "found", DisplayName: "Found"}); err != nil {
		t.Fatal(err)
	}

	// Signing in, without an invite, and linking need no name.
	in, err := h.svc.StartSignIn(ctx, app.StartSignIn{Provider: "named", Invite: h.invite(admin, 1)})
	if err != nil {
		t.Fatal(err)
	}
	if done := answer(in, "named", "id-1"); done.Outcome != app.SignedIn {
		t.Fatalf("sign-in: %+v", done)
	}
	none, err := h.svc.StartSignIn(ctx, app.StartSignIn{Provider: "named"})
	if err != nil {
		t.Fatal(err)
	}
	if done := answer(none, "named", "id-2"); done.Outcome != app.NoAccount {
		t.Fatalf("without an invite: %+v", done)
	}
	kim := h.actorOf(h.signUp(h.invite(admin, 1), "test-kim", "kim"))
	if done := h.linkAnswer(h.startLink(kim, "named"), "named", "id-3", ""); done.Outcome != app.Expired {
		t.Fatalf("link: %+v", done)
	}
	if calls.Load() != 1 {
		t.Errorf("%d lookups, want 1", calls.Load())
	}

	// A failed lookup costs only the suggestion.
	broken, err := h.svc.StartSignIn(ctx, app.StartSignIn{Provider: "broken", Invite: h.invite(admin, 1)})
	if err != nil {
		t.Fatal(err)
	}
	if done := answer(broken, "broken", "id-4"); done.Outcome != app.NeedsSignUp {
		t.Fatalf("%+v", done)
	}
	if pending, err := h.svc.PendingSignUp(ctx, broken.State); err != nil || pending.Username != "" || failing.Load() != 1 {
		t.Errorf("after a failed lookup: %+v, %v, %d lookups", pending, err, failing.Load())
	}
}
