package app_test

import (
	"context"
	"errors"
	"maps"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/testutil/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

const publicURL = "https://cs.example.org"

// fake signs in whoever the callback's subject parameter names, and fails when it says fail=1.
// With barrier=<name>, Verify waits until every caller of that barrier has arrived.
type fake struct{ name string }

var barriers sync.Map // name → *sync.WaitGroup

func (f fake) Name() string { return f.name }

func (f fake) Start(_ context.Context, in app.StartInput) (string, error) {
	return in.Callback.String() + "?state=" + in.State, nil
}

func (f fake) Verify(_ context.Context, in app.VerifyInput) (app.External, error) {
	if in.Query.Get("fail") == "1" {
		return app.External{}, errors.New("bad answer")
	}
	if b, ok := barriers.Load(in.Query.Get("barrier")); ok {
		wg := b.(*sync.WaitGroup)
		wg.Done()
		wg.Wait()
	}
	return app.External{Subject: in.Query.Get("subject"), Name: in.Query.Get("name"), Handle: in.Query.Get("handle")}, nil
}

type harness struct {
	t      *testing.T
	pool   *pgxpool.Pool
	svc    *app.Service
	hasher *fakeHasher
	now    time.Time
}

func newHarness(t *testing.T) *harness { return newHarnessWith(t, nil) }

// newHarnessWith also offers the extra providers, and gives the service the store wrap returns.
func newHarnessWith(t *testing.T, wrap func(app.Store) app.Store, extra ...app.LoginProvider) *harness {
	t.Helper()
	h := &harness{t: t, pool: pgtest.New(t), hasher: &fakeHasher{}, now: time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)}
	registry, err := events.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	// No subscribers: Publish writes the outbox row and queues nothing, so no job client is needed.
	var store app.Store = postgres.New(h.pool, events.NewPublisher(registry, nil))
	if wrap != nil {
		store = wrap(store)
	}
	h.svc, err = app.New(app.Options{
		Store: store, Providers: append([]app.LoginProvider{fake{"test"}, fake{"other"}}, extra...),
		Hasher: h.hasher, Common: commonList{"qwerty123456": true},
		PublicURL: publicURL, Now: func() time.Time { return h.now },
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func (h *harness) advance(d time.Duration) { h.now = h.now.Add(d) }

func kind(err error) apperr.Kind {
	if ae := apperr.As(err); ae != nil {
		return ae.Kind
	}
	return 0
}

func codeOf(t *testing.T, link string) string {
	t.Helper()
	code, ok := strings.CutPrefix(link, publicURL+"/join#")
	if !ok || code == "" {
		t.Fatalf("link %q is not a join link", link)
	}
	return code
}

// start begins a sign-in with the test provider.
func (h *harness) start(invite, returnTo string) app.Started {
	h.t.Helper()
	st, err := h.svc.StartSignIn(h.t.Context(), app.StartSignIn{Provider: "test", Invite: invite, ReturnTo: returnTo})
	if err != nil {
		h.t.Fatalf("StartSignIn: %v", err)
	}
	if want := publicURL + "/auth/test/callback?state=" + st.State; st.URL != want {
		h.t.Fatalf("start URL %q, want %q", st.URL, want)
	}
	return st
}

// answer is the provider's answer for subject, as the callback receives it.
func (h *harness) answer(st app.Started, subject string) app.Completed {
	h.t.Helper()
	q := url.Values{"state": {st.State}, "subject": {subject}, "name": {"Name of " + subject}}
	done, err := h.svc.CompleteSignIn(h.t.Context(), app.CompleteSignIn{Provider: "test", CookieState: st.State, Query: q})
	if err != nil {
		h.t.Fatalf("CompleteSignIn: %v", err)
	}
	return done
}

// signUp signs up subject as username through invite.
func (h *harness) signUp(invite, subject, username string) app.SignedUp {
	h.t.Helper()
	st := h.start(invite, "/library")
	if done := h.answer(st, subject); done.Outcome != app.NeedsSignUp {
		h.t.Fatalf("outcome %v, want NeedsSignUp", done.Outcome)
	}
	up, err := h.svc.SignUp(h.t.Context(), app.SignUp{State: st.State, Username: username, DisplayName: "Display " + username})
	if err != nil {
		h.t.Fatalf("SignUp %s: %v", username, err)
	}
	return up
}

func (h *harness) actorOf(up app.SignedUp) actor.Actor {
	h.t.Helper()
	auth, ok, err := h.svc.Authenticate(h.t.Context(), up.Session.Token)
	if err != nil || !ok {
		h.t.Fatalf("Authenticate: ok %v, %v", ok, err)
	}
	return auth.Actor
}

// admin bootstraps the first admin.
func (h *harness) admin() actor.Actor {
	h.t.Helper()
	link, _, err := h.svc.Bootstrap(h.t.Context(), false)
	if err != nil {
		h.t.Fatal(err)
	}
	return h.actorOf(h.signUp(codeOf(h.t, link), "admin-subject", "boss"))
}

// invite has admin create an invite and returns its code.
func (h *harness) invite(admin actor.Actor, uses int) string {
	h.t.Helper()
	created, err := h.svc.CreateInvite(h.t.Context(), admin, app.InviteRequest{Days: 7, MaxUses: uses})
	if err != nil {
		h.t.Fatal(err)
	}
	return codeOf(h.t, created.URL)
}

func TestNewRejectsTwoProvidersWithOneName(t *testing.T) {
	_, err := app.New(app.Options{PublicURL: publicURL, Providers: []app.LoginProvider{fake{"x"}, fake{"x"}}})
	if err == nil {
		t.Fatal("no error")
	}
}

func TestBootstrapMakesTheFirstAdmin(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	link, expires, err := h.svc.Bootstrap(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if !expires.Equal(h.now.Add(time.Hour)) {
		t.Errorf("expires %v, want in an hour", expires)
	}
	code := codeOf(t, link)
	inv, err := h.svc.CheckInvite(ctx, code)
	if err != nil || !inv.GrantsAdmin {
		t.Fatalf("CheckInvite: %+v, %v", inv, err)
	}

	st := h.start(code, "/settings")
	if done := h.answer(st, "steam-1"); done.Outcome != app.NeedsSignUp {
		t.Fatalf("outcome %v", done.Outcome)
	}
	pending, err := h.svc.PendingSignUp(ctx, st.State)
	if err != nil || pending != (app.PendingSignUp{Provider: "test", Username: "Name_of_steam-1", DisplayName: "Name of steam-1"}) {
		t.Fatalf("PendingSignUp: %+v, %v", pending, err)
	}
	up, err := h.svc.SignUp(ctx, app.SignUp{State: st.State, Username: "Boss", DisplayName: "  The Boss "})
	if err != nil {
		t.Fatal(err)
	}
	if !up.Account.Admin || up.Account.DisplayName != "The Boss" || up.ReturnTo != "/settings" {
		t.Errorf("signed up %+v", up)
	}
	if a := h.actorOf(up); !a.Admin || a.AccountID != up.Account.ID {
		t.Errorf("actor %+v", a)
	}
	var events int
	if err := h.pool.QueryRow(ctx, "SELECT count(*) FROM events.outbox WHERE type = $1 AND payload->>'accountId' = $2",
		app.AccountCreatedEvent, up.Account.ID.String()).Scan(&events); err != nil || events != 1 {
		t.Errorf("%d account_created events, %v; want 1", events, err)
	}

	// The link worked once.
	if _, err := h.svc.CheckInvite(ctx, code); kind(err) != apperr.Gone {
		t.Errorf("used link: %v", err)
	}
	if _, _, err := h.svc.Bootstrap(ctx, false); !errors.Is(err, app.ErrAdminExists) {
		t.Errorf("second bootstrap: %v, want ErrAdminExists", err)
	}

	// --force issues a link anyway, and each one revokes the one before.
	first, _, err := h.svc.Bootstrap(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := h.svc.Bootstrap(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.CheckInvite(ctx, codeOf(t, first)); kind(err) != apperr.Gone {
		t.Errorf("an earlier forced link still works: %v", err)
	}
	if _, err := h.svc.CheckInvite(ctx, codeOf(t, second)); err != nil {
		t.Errorf("the latest forced link: %v", err)
	}
}

func TestBootstrapLinkExpires(t *testing.T) {
	h := newHarness(t)
	link, _, err := h.svc.Bootstrap(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}
	h.advance(time.Hour)
	_, err = h.svc.StartSignIn(t.Context(), app.StartSignIn{Provider: "test", Invite: codeOf(t, link)})
	if kind(err) != apperr.Gone {
		t.Errorf("start with an expired link: %v, want Gone", err)
	}
}

func TestSignInOutcomes(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	admin := h.admin()
	member := h.signUp(h.invite(admin, 1), "member-subject", "member")

	t.Run("a known login signs in and ends the browser's old session", func(t *testing.T) {
		st := h.start("", "/library?x=1#y")
		q := url.Values{"state": {st.State}, "subject": {"member-subject"}}
		done, err := h.svc.CompleteSignIn(ctx, app.CompleteSignIn{
			Provider: "test", CookieState: st.State, Query: q, OldSession: member.Session.Token,
		})
		if err != nil || done.Outcome != app.SignedIn || done.ReturnTo != "/library?x=1#y" {
			t.Fatalf("%+v, %v", done, err)
		}
		if a := h.actorOf(app.SignedUp{Session: done.Session}); a.AccountID != member.Account.ID || a.Admin {
			t.Errorf("actor %+v", a)
		}
		if _, ok, _ := h.svc.Authenticate(ctx, member.Session.Token); ok {
			t.Error("the old session still works")
		}
	})

	t.Run("an unknown login without an invite has no account", func(t *testing.T) {
		st := h.start("", "/maps")
		if done := h.answer(st, "stranger"); done.Outcome != app.NoAccount || done.ReturnTo != "/maps" {
			t.Errorf("%+v", done)
		}
		if done := h.answer(st, "stranger"); done.Outcome != app.Expired {
			t.Errorf("the flow outlived its answer: %+v", done)
		}
	})

	t.Run("the state must match this browser's cookie", func(t *testing.T) {
		st := h.start("", "/")
		other := h.start("", "/")
		q := url.Values{"state": {st.State}, "subject": {"member-subject"}}
		for _, cookie := range []string{"", other.State} {
			done, err := h.svc.CompleteSignIn(ctx, app.CompleteSignIn{Provider: "test", CookieState: cookie, Query: q})
			if err != nil || done.Outcome != app.Expired {
				t.Errorf("cookie %q: %+v, %v", cookie, done, err)
			}
		}
	})

	t.Run("another provider's callback", func(t *testing.T) {
		st := h.start("", "/")
		q := url.Values{"state": {st.State}, "subject": {"member-subject"}}
		done, err := h.svc.CompleteSignIn(ctx, app.CompleteSignIn{Provider: "other", CookieState: st.State, Query: q})
		if err != nil || done.Outcome != app.Expired {
			t.Errorf("%+v, %v", done, err)
		}
	})

	t.Run("an answer the provider rejects", func(t *testing.T) {
		st := h.start("", "/")
		q := url.Values{"state": {st.State}, "subject": {"member-subject"}, "fail": {"1"}}
		done, err := h.svc.CompleteSignIn(ctx, app.CompleteSignIn{Provider: "test", CookieState: st.State, Query: q})
		if err != nil || done.Outcome != app.Failed {
			t.Errorf("%+v, %v", done, err)
		}
	})

	t.Run("a flow that ran out", func(t *testing.T) {
		st := h.start("", "/")
		h.advance(10 * time.Minute)
		if done := h.answer(st, "member-subject"); done.Outcome != app.Expired {
			t.Errorf("%+v", done)
		}
	})

	t.Run("an invite revoked between start and answer", func(t *testing.T) {
		code := h.invite(admin, 1)
		st := h.start(code, "/")
		list, err := h.svc.ListInvites(ctx, admin)
		if err != nil {
			t.Fatal(err)
		}
		if err := h.svc.RevokeInvite(ctx, admin, list[0].ID); err != nil {
			t.Fatal(err)
		}
		if done := h.answer(st, "late"); done.Outcome != app.InviteGone {
			t.Errorf("%+v", done)
		}
	})

	t.Run("a replayed answer after the sign-up form opened", func(t *testing.T) {
		st := h.start(h.invite(admin, 1), "/")
		if done := h.answer(st, "replay"); done.Outcome != app.NeedsSignUp {
			t.Fatalf("%+v", done)
		}
		if done := h.answer(st, "replay"); done.Outcome != app.Expired {
			t.Errorf("replay: %+v", done)
		}
	})

	t.Run("an unknown provider", func(t *testing.T) {
		_, err := h.svc.StartSignIn(ctx, app.StartSignIn{Provider: "nope"})
		if kind(err) != apperr.NotFound {
			t.Errorf("%v", err)
		}
	})

	t.Run("a return path that leaves the site", func(t *testing.T) {
		st := h.start("", "//evil.example/x")
		if done := h.answer(st, "member-subject"); done.ReturnTo != "/" {
			t.Errorf("return to %q", done.ReturnTo)
		}
	})
}

func TestSignUp(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	admin := h.admin()
	h.signUp(h.invite(admin, 1), "kim-subject", "Kim")

	usesOf := func(code string) int {
		t.Helper()
		inv, err := h.svc.CheckInvite(ctx, code)
		if err != nil {
			t.Fatal(err)
		}
		return inv.Uses
	}

	t.Run("a username taken in another case uses up nothing", func(t *testing.T) {
		code := h.invite(admin, 2)
		st := h.start(code, "/")
		h.answer(st, "kim-twin")
		_, err := h.svc.SignUp(ctx, app.SignUp{State: st.State, Username: "KIM", DisplayName: "Kim"})
		if kind(err) != apperr.Conflict {
			t.Fatalf("%v, want Conflict", err)
		}
		if n := usesOf(code); n != 0 {
			t.Errorf("the invite counts %d uses", n)
		}
		// The form can be sent again with another name.
		if _, err := h.svc.SignUp(ctx, app.SignUp{State: st.State, Username: "kim2", DisplayName: "Kim"}); err != nil {
			t.Errorf("second try: %v", err)
		}
	})

	t.Run("invalid names", func(t *testing.T) {
		st := h.start(h.invite(admin, 1), "/")
		h.answer(st, "bad-names")
		for _, names := range [][2]string{{"no spaces", "x"}, {"ok_name", "   "}, {"Admin", "x"}} {
			if _, err := h.svc.SignUp(ctx, app.SignUp{State: st.State, Username: names[0], DisplayName: names[1]}); kind(err) != apperr.Invalid {
				t.Errorf("%q / %q: %v, want Invalid", names[0], names[1], err)
			}
		}
	})

	t.Run("the sign-up form runs out", func(t *testing.T) {
		st := h.start(h.invite(admin, 1), "/")
		h.answer(st, "slow")
		h.advance(30 * time.Minute)
		if _, err := h.svc.SignUp(ctx, app.SignUp{State: st.State, Username: "slow", DisplayName: "Slow"}); kind(err) != apperr.Gone {
			t.Errorf("%v, want Gone", err)
		}
		if _, err := h.svc.PendingSignUp(ctx, st.State); kind(err) != apperr.Gone {
			t.Errorf("pending: %v, want Gone", err)
		}
	})

	t.Run("a flow without the provider's answer is no sign-up", func(t *testing.T) {
		st := h.start(h.invite(admin, 1), "/")
		if _, err := h.svc.SignUp(ctx, app.SignUp{State: st.State, Username: "early", DisplayName: "Early"}); kind(err) != apperr.Gone {
			t.Errorf("%v, want Gone", err)
		}
	})

	t.Run("the state works once", func(t *testing.T) {
		st := h.start(h.invite(admin, 1), "/")
		h.answer(st, "once")
		if _, err := h.svc.SignUp(ctx, app.SignUp{State: st.State, Username: "once", DisplayName: "Once"}); err != nil {
			t.Fatal(err)
		}
		if _, err := h.svc.SignUp(ctx, app.SignUp{State: st.State, Username: "twice", DisplayName: "Twice"}); kind(err) != apperr.Gone {
			t.Errorf("%v, want Gone", err)
		}
	})

	t.Run("an invite used up meanwhile", func(t *testing.T) {
		code := h.invite(admin, 1)
		first, second := h.start(code, "/"), h.start(code, "/")
		h.answer(first, "first")
		h.answer(second, "second")
		if _, err := h.svc.SignUp(ctx, app.SignUp{State: first.State, Username: "first", DisplayName: "First"}); err != nil {
			t.Fatal(err)
		}
		if _, err := h.svc.SignUp(ctx, app.SignUp{State: second.State, Username: "second", DisplayName: "Second"}); kind(err) != apperr.Gone {
			t.Errorf("%v, want Gone", err)
		}
	})

	t.Run("the account records who invited it", func(t *testing.T) {
		up := h.signUp(h.invite(admin, 1), "invited", "invited")
		var by uuid.UUID
		if err := h.pool.QueryRow(ctx, "SELECT invited_by FROM identity.account WHERE id = $1", up.Account.ID).
			Scan(&by); err != nil || by != admin.AccountID {
			t.Errorf("invited_by %v, %v; want %v", by, err, admin.AccountID)
		}
		if up.Account.Admin {
			t.Error("an instance invite made an admin")
		}
	})
}

func TestOneUseInviteTakesOneSignUp(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	code := h.invite(h.admin(), 1)
	const n = 4
	states := make([]app.Started, n)
	for i := range n {
		states[i] = h.start(code, "/")
		h.answer(states[i], "racer-"+string(rune('a'+i)))
	}
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			_, errs[i] = h.svc.SignUp(ctx, app.SignUp{State: states[i].State, Username: "racer_" + string(rune('a'+i)), DisplayName: "Racer"})
		})
	}
	wg.Wait()
	won := 0
	for _, err := range errs {
		switch {
		case err == nil:
			won++
		case kind(err) != apperr.Gone:
			t.Errorf("a losing sign-up: %v, want Gone", err)
		}
	}
	if won != 1 {
		t.Errorf("%d sign-ups on a one-use invite, want 1", won)
	}
}

func TestPeople(t *testing.T) {
	h := newHarness(t)
	admin := h.admin()
	kim := h.signUp(h.invite(admin, 1), "kim-subject", "kim").Account.ID
	h.signUp(h.invite(admin, 1), "joey-subject", "joey")

	got, err := h.svc.People(t.Context(), []uuid.UUID{kim, admin.AccountID, kim, uuid.New()})
	want := map[uuid.UUID]app.Person{
		kim:             {Username: "kim", DisplayName: "Display kim"},
		admin.AccountID: {Username: "boss", DisplayName: "Display boss"},
	}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("people %+v, %v; want %+v", got, err, want)
	}
	if got, err := h.svc.People(t.Context(), nil); err != nil || got == nil || len(got) != 0 {
		t.Errorf("nobody asked for: %+v, %v", got, err)
	}
}

func TestSessions(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	admin := h.admin()
	up := h.signUp(h.invite(admin, 1), "s", "sessions")
	tok := up.Session.Token

	if _, ok, err := h.svc.Authenticate(ctx, "not-a-session"); ok || err != nil {
		t.Errorf("an unknown token: ok %v, %v", ok, err)
	}
	h.advance(time.Hour)
	auth, ok, err := h.svc.Authenticate(ctx, tok)
	if !ok || err != nil || auth.Extended {
		t.Fatalf("after an hour: %+v, ok %v, %v; want valid and not extended", auth, ok, err)
	}

	h.advance(24 * time.Hour)
	auth, ok, _ = h.svc.Authenticate(ctx, tok)
	if !ok || !auth.Extended || !auth.ExpiresAt.Equal(h.now.Add(app.SessionLifetime)) {
		t.Fatalf("after a day: %+v, want extended to 30 days from now", auth)
	}

	h.advance(app.SessionLifetime - time.Minute)
	if _, ok, _ := h.svc.Authenticate(ctx, tok); !ok {
		t.Error("the session ran out before its extended expiry")
	}
	h.advance(app.SessionLifetime)
	if _, ok, _ := h.svc.Authenticate(ctx, tok); ok {
		t.Error("an idle session still works after 30 days")
	}

	again := h.answer(h.start("", "/"), "s")
	if err := h.svc.SignOut(ctx, again.Session.Token); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := h.svc.Authenticate(ctx, again.Session.Token); ok {
		t.Error("a session works after signing out")
	}
	if _, err := h.svc.Me(ctx, actor.Actor{}); kind(err) != apperr.Unauthenticated {
		t.Errorf("Me as a visitor: %v", err)
	}
}

func TestInviteRules(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	admin := h.admin()
	member := h.actorOf(h.signUp(h.invite(admin, 1), "m", "member"))
	req := app.InviteRequest{Note: "for the new AWP", Days: 30, MaxUses: 5}

	for name, tc := range map[string]struct {
		who  actor.Actor
		want apperr.Kind
	}{
		"visitor": {actor.Actor{}, apperr.Unauthenticated},
		"member":  {member, apperr.Forbidden},
	} {
		if _, err := h.svc.CreateInvite(ctx, tc.who, req); kind(err) != tc.want {
			t.Errorf("%s creates: %v", name, err)
		}
		if _, err := h.svc.ListInvites(ctx, tc.who); kind(err) != tc.want {
			t.Errorf("%s lists: %v", name, err)
		}
		if err := h.svc.RevokeInvite(ctx, tc.who, uuid.New()); kind(err) != tc.want {
			t.Errorf("%s revokes: %v", name, err)
		}
	}

	created, err := h.svc.CreateInvite(ctx, admin, req)
	if err != nil {
		t.Fatal(err)
	}
	if created.Invite.CreatedByUsername != "boss" || created.Invite.Status(h.now) != domain.InviteActive {
		t.Errorf("created %+v", created.Invite)
	}
	list, err := h.svc.ListInvites(ctx, admin)
	if err != nil || len(list) < 2 || list[0].ID != created.Invite.ID || list[0].Note != req.Note ||
		list[0].MaxUses != 5 || !list[0].ExpiresAt.Equal(h.now.Add(30*24*time.Hour)) {
		t.Fatalf("list %+v, %v", list, err)
	}
	if err := h.svc.RevokeInvite(ctx, admin, created.Invite.ID); err != nil {
		t.Fatal(err)
	}
	if err := h.svc.RevokeInvite(ctx, admin, created.Invite.ID); err != nil {
		t.Errorf("revoking twice: %v", err)
	}
	list, _ = h.svc.ListInvites(ctx, admin)
	if list[0].Status(h.now) != domain.InviteRevoked {
		t.Errorf("status %s, want revoked", list[0].Status(h.now))
	}
	if _, err := h.svc.CheckInvite(ctx, codeOf(t, created.URL)); kind(err) != apperr.Gone {
		t.Errorf("a revoked invite checks out: %v", err)
	}
	if err := h.svc.RevokeInvite(ctx, admin, uuid.New()); kind(err) != apperr.NotFound {
		t.Errorf("revoking an unknown invite: %v", err)
	}
	if _, err := h.svc.CreateInvite(ctx, admin, app.InviteRequest{Days: 3, MaxUses: 1}); kind(err) != apperr.Invalid {
		t.Errorf("3 days: %v, want Invalid", err)
	}
	if _, err := h.svc.CheckInvite(ctx, "no-such-code"); kind(err) != apperr.Gone {
		t.Errorf("an unknown code: %v", err)
	}
}

func TestTheSameLoginOnTwoDevices(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	admin := h.admin()
	first, second := h.invite(admin, 1), h.invite(admin, 1)
	a, b := h.start(first, "/a"), h.start(second, "/b")
	h.answer(a, "twin")
	h.answer(b, "twin")
	upA, err := h.svc.SignUp(ctx, app.SignUp{State: a.State, Username: "twin", DisplayName: "Twin"})
	if err != nil {
		t.Fatal(err)
	}
	// The second device signs in to the account the first made, and its invite stays unused.
	upB, err := h.svc.SignUp(ctx, app.SignUp{State: b.State, Username: "twin2", DisplayName: "Twin"})
	if err != nil || upB.Account.ID != upA.Account.ID || upB.ReturnTo != "/b" {
		t.Fatalf("second device: %+v, %v; want account %v", upB.Account, err, upA.Account.ID)
	}
	if inv, err := h.svc.CheckInvite(ctx, second); err != nil || inv.Uses != 0 {
		t.Errorf("the second invite: %+v, %v; want unused", inv, err)
	}
	if a := h.actorOf(upB); a.AccountID != upA.Account.ID {
		t.Errorf("signed in as %v", a.AccountID)
	}
}

func TestSigningUpEndsTheBrowsersOldSession(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	admin := h.admin()
	old := h.signUp(h.invite(admin, 1), "old", "old")
	st := h.start(h.invite(admin, 1), "/")
	h.answer(st, "new")
	if _, err := h.svc.SignUp(ctx, app.SignUp{State: st.State, OldSession: old.Session.Token, Username: "new",
		DisplayName: "New"}); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := h.svc.Authenticate(ctx, old.Session.Token); ok {
		t.Error("the browser's old session still works")
	}
}

func TestAnAnswerArrivingTwiceSignsInOnce(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	h.signUp(h.invite(h.admin(), 1), "double", "double")
	st := h.start("", "/")
	const n = 4
	// Every call gets past the provider before any of them goes on.
	var arrived sync.WaitGroup
	arrived.Add(n)
	barriers.Store(t.Name(), &arrived)
	q := url.Values{"state": {st.State}, "subject": {"double"}, "barrier": {t.Name()}}
	outcomes := make([]app.Outcome, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			done, err := h.svc.CompleteSignIn(ctx, app.CompleteSignIn{Provider: "test", CookieState: st.State, Query: q})
			if err != nil {
				t.Error(err)
			}
			outcomes[i] = done.Outcome
		})
	}
	wg.Wait()
	signedIn := 0
	for _, o := range outcomes {
		if o == app.SignedIn {
			signedIn++
		} else if o != app.Expired {
			t.Errorf("outcome %v", o)
		}
	}
	if signedIn != 1 {
		t.Errorf("%d sign-ins from one answer, want 1", signedIn)
	}
}

func TestBootstrapRunsOneAtATime(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	// Another bootstrap holds the lock: this one must wait for it, so it sees that one's link.
	other, err := h.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = other.Rollback(context.Background()) }()
	if _, err := other.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext('identity.bootstrap'))"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, _, err := h.svc.Bootstrap(ctx, true)
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("bootstrap ran while another one held the lock (err %v)", err)
	case <-time.After(300 * time.Millisecond):
	}
	if err := other.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestInvitesThatWorkComeFirst(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	admin := h.admin()
	older, err := h.svc.CreateInvite(ctx, admin, app.InviteRequest{Note: "older", Days: 7, MaxUses: 1})
	if err != nil {
		t.Fatal(err)
	}
	h.advance(time.Minute)
	newer, err := h.svc.CreateInvite(ctx, admin, app.InviteRequest{Note: "newer", Days: 7, MaxUses: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := h.svc.RevokeInvite(ctx, admin, newer.Invite.ID); err != nil {
		t.Fatal(err)
	}
	list, err := h.svc.ListInvites(ctx, admin)
	if err != nil || len(list) != 3 || list[0].ID != older.Invite.ID || list[1].ID != newer.Invite.ID {
		t.Errorf("order %+v, %v; want the working invite, then the newest", list, err)
	}
}
