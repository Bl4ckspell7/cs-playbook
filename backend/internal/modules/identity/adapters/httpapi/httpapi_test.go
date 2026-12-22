package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/argon2id"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/devlogin"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/discord"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/discord/discordfake"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/httpapi"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/buildinfo"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/testutil/apitest"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/testutil/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

// site is the app as serve mounts it: the API, the providers' callback and the cross-site check.
type site struct {
	t       *testing.T
	svc     *app.Service
	handler http.Handler
	api     *apitest.Client
	base    *url.URL
	// ahead moves the service's clock past the real one, for what only time changes.
	ahead *time.Duration
}

func newSite(t *testing.T, origin string) *site {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	registry, err := events.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	ahead := new(time.Duration)
	fakeDiscord := discordfake.New(origin)
	svc, err := app.New(app.Options{
		Store:     postgres.New(pgtest.New(t), events.NewPublisher(registry, nil)),
		Providers: []app.LoginProvider{devlogin.Provider{}, discord.New(fakeDiscord.Options())},
		// Cheap parameters keep the tests fast; the adapter's own tests cover the real ones.
		Hasher:    argon2id.New(argon2id.Params{Memory: 64, Time: 1, Threads: 1, SaltLen: 16, KeyLen: 32}, 2),
		PublicURL: origin,
		Logger:    logger,
		Now:       func() time.Time { return time.Now().Add(*ahead) },
	})
	if err != nil {
		t.Fatal(err)
	}
	base, _ := url.Parse(origin)
	identity := httpapi.New(svc, httpapi.NewCookies(base.Scheme == "https"), logger)
	apiHandler, err := api.NewHandler(api.Deps{Logger: logger, Build: buildinfo.Info{}, Identity: identity})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", apiHandler)
	mux.HandleFunc(httpapi.CallbackPattern, identity.Callback)
	fakeDiscord.Mount(mux)
	h := httpx.Chain(mux, httpx.RequestID, httpx.ClientIP(nil), httpx.CrossOrigin)
	return &site{t: t, svc: svc, handler: h, api: apitest.New(t, h), base: base, ahead: ahead}
}

// browser keeps cookies like a browser on the site would.
type browser struct {
	s   *site
	jar *cookiejar.Jar
}

func (s *site) browser() *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{s: s, jar: jar}
}

// do sends a request as a same-site page would; API responses are checked against the spec.
func (b *browser) do(method, target string, body any, header ...string) *httptest.ResponseRecorder {
	b.s.t.Helper()
	var r io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			b.s.t.Fatal(err)
		}
		r = bytes.NewReader(data)
	}
	u := b.s.base.ResolveReference(&url.URL{Path: strings.Split(target, "?")[0]})
	if i := strings.Index(target, "?"); i >= 0 {
		u.RawQuery = target[i+1:]
	}
	req := httptest.NewRequestWithContext(b.s.t.Context(), method, u.String(), r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	for _, ck := range b.jar.Cookies(u) {
		req.AddCookie(ck)
	}
	var rec *httptest.ResponseRecorder
	if strings.HasPrefix(target, "/api/") {
		rec = b.s.api.Do(req)
	} else {
		rec = httptest.NewRecorder()
		b.s.handler.ServeHTTP(rec, req)
	}
	b.jar.SetCookies(u, rec.Result().Cookies())
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("body %q: %v", rec.Body, err)
	}
	return v
}

func expect(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status %d, want %d; body %s", rec.Code, status, rec.Body)
	}
}

// cookie returns the Set-Cookie of name in rec, or nil.
func cookie(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == name {
			return ck
		}
	}
	return nil
}

func checkCookie(t *testing.T, ck *http.Cookie, secure bool, maxAge time.Duration) {
	t.Helper()
	if ck == nil {
		t.Fatal("cookie not set")
	}
	if ck.Path != "/" || ck.Domain != "" || !ck.HttpOnly || ck.SameSite != http.SameSiteLaxMode || ck.Secure != secure {
		t.Errorf("cookie %s: %s", ck.Name, ck.String())
	}
	if got := time.Duration(ck.MaxAge) * time.Second; got <= maxAge-time.Minute || got > maxAge {
		t.Errorf("cookie %s: Max-Age %s, want about %s", ck.Name, got, maxAge)
	}
}

// signIn starts a dev sign-in as name and follows the provider back to the callback.
func (b *browser) signIn(name, invite, returnTo string) *httptest.ResponseRecorder {
	b.s.t.Helper()
	rec := b.do(http.MethodPost, "/api/v1/sign-in/dev", apigen.SignInRequest{Hint: &name, Invite: &invite, ReturnTo: &returnTo})
	expect(b.s.t, rec, http.StatusOK)
	return b.do(http.MethodGet, decode[apigen.SignInRedirect](b.s.t, rec).Url, nil)
}

// signUp signs name up through invite.
func (b *browser) signUp(name, invite string) apigen.SignedUp {
	b.s.t.Helper()
	if loc := b.signIn(name, invite, "/").Header().Get("Location"); loc != "/sign-up" {
		b.s.t.Fatalf("callback went to %q, want /sign-up", loc)
	}
	rec := b.do(http.MethodPost, "/api/v1/sign-up", apigen.SignUpRequest{Username: name, DisplayName: name})
	expect(b.s.t, rec, http.StatusCreated)
	return decode[apigen.SignedUp](b.s.t, rec)
}

func (s *site) bootstrap() string {
	s.t.Helper()
	link, _, err := s.svc.Bootstrap(s.t.Context(), false)
	if err != nil {
		s.t.Fatal(err)
	}
	return link[strings.LastIndex(link, "#")+1:]
}

func TestSignUpSignInAndOut(t *testing.T) {
	s := newSite(t, "https://cs.example.org")
	code := s.bootstrap()
	b := s.browser()

	check := b.do(http.MethodPost, "/api/v1/invites/check", apigen.InviteCode{Code: code})
	expect(t, check, http.StatusOK)
	if !decode[apigen.InviteCheck](t, check).GrantsAdmin {
		t.Error("the bootstrap link doesn't grant admin")
	}

	hint, back := "Boss Person", "/settings?tab=x"
	start := b.do(http.MethodPost, "/api/v1/sign-in/dev", apigen.SignInRequest{Hint: &hint, Invite: &code, ReturnTo: &back})
	expect(t, start, http.StatusOK)
	checkCookie(t, cookie(start, "__Host-csp_signin"), true, 10*time.Minute)

	cb := b.do(http.MethodGet, decode[apigen.SignInRedirect](t, start).Url, nil)
	expect(t, cb, http.StatusSeeOther)
	if cb.Header().Get("Location") != "/sign-up" || cb.Header().Get("Cache-Control") != "no-store" ||
		cb.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("callback headers %v", cb.Header())
	}
	checkCookie(t, cookie(cb, "__Host-csp_signin"), true, 30*time.Minute)

	pending := b.do(http.MethodGet, "/api/v1/sign-up", nil)
	expect(t, pending, http.StatusOK)
	if p := decode[apigen.PendingSignUp](t, pending); p != (apigen.PendingSignUp{Provider: "dev", Username: "Boss_Person", DisplayName: "Boss Person"}) {
		t.Errorf("pending %+v", p)
	}

	up := b.do(http.MethodPost, "/api/v1/sign-up", apigen.SignUpRequest{Username: "boss", DisplayName: "Boss"})
	expect(t, up, http.StatusCreated)
	if got := decode[apigen.SignedUp](t, up); !got.Account.Admin || got.ReturnTo != back {
		t.Errorf("signed up %+v", got)
	}
	checkCookie(t, cookie(up, "__Host-csp_session"), true, app.SessionLifetime)
	if ck := cookie(up, "__Host-csp_signin"); ck == nil || ck.MaxAge >= 0 {
		t.Errorf("the sign-in cookie isn't cleared: %v", ck)
	}

	me := b.do(http.MethodGet, "/api/v1/me", nil)
	expect(t, me, http.StatusOK)
	if a := decode[apigen.Account](t, me); a.Username != "boss" || !a.Admin {
		t.Errorf("me %+v", a)
	}

	out := b.do(http.MethodDelete, "/api/v1/session", nil)
	expect(t, out, http.StatusNoContent)
	if ck := cookie(out, "__Host-csp_session"); ck == nil || ck.MaxAge >= 0 {
		t.Errorf("the session cookie isn't cleared: %v", ck)
	}
	expect(t, b.do(http.MethodGet, "/api/v1/me", nil), http.StatusUnauthorized)

	// Signing in again: no invite needed, and back where it started.
	again := b.signIn("BOSS person", "", "/library?x=1#y")
	expect(t, again, http.StatusSeeOther)
	if loc := again.Header().Get("Location"); loc != "/library?x=1#y" {
		t.Errorf("signed in, went to %q", loc)
	}
	expect(t, b.do(http.MethodGet, "/api/v1/me", nil), http.StatusOK)
}

func TestCallbackProblems(t *testing.T) {
	s := newSite(t, "https://cs.example.org")

	// The provider's answer without this browser's sign-in cookie.
	b := s.browser()
	name := "x"
	start := b.do(http.MethodPost, "/api/v1/sign-in/dev", apigen.SignInRequest{Hint: &name})
	stranger := s.browser()
	rec := stranger.do(http.MethodGet, decode[apigen.SignInRedirect](t, start).Url, nil)
	expect(t, rec, http.StatusSeeOther)
	if loc := rec.Header().Get("Location"); loc != "/sign-in?problem=expired&returnTo=%2F" {
		t.Errorf("Location %q", loc)
	}

	// A person without an account or invite.
	rec = s.browser().signIn("nobody", "", "/library")
	if loc := rec.Header().Get("Location"); loc != "/sign-in?problem=no-account&returnTo=%2Flibrary" {
		t.Errorf("Location %q", loc)
	}
	if ck := cookie(rec, "__Host-csp_signin"); ck == nil || ck.MaxAge >= 0 {
		t.Errorf("the sign-in cookie isn't cleared: %v", ck)
	}
}

func TestErrors(t *testing.T) {
	s := newSite(t, "https://cs.example.org")
	admin := s.browser()
	admin.signUp("boss", s.bootstrap())

	invite := func(uses int) string {
		t.Helper()
		rec := admin.do(http.MethodPost, "/api/v1/admin/invites", apigen.InviteRequest{ExpiresInDays: 7, MaxUses: uses})
		expect(t, rec, http.StatusCreated)
		u := decode[apigen.CreatedInvite](t, rec).Url
		if !strings.HasPrefix(u, "https://cs.example.org/join#") {
			t.Fatalf("invite URL %q", u)
		}
		return u[strings.LastIndex(u, "#")+1:]
	}

	name := "kim"
	for _, tc := range []struct {
		name   string
		rec    *httptest.ResponseRecorder
		status int
	}{
		{"an unknown method", s.browser().do(http.MethodPost, "/api/v1/sign-in/steam", apigen.SignInRequest{}), http.StatusNotFound},
		{"a dev sign-in without a name", s.browser().do(http.MethodPost, "/api/v1/sign-in/dev", apigen.SignInRequest{}), http.StatusBadRequest},
		{"an unknown invite", s.browser().do(http.MethodPost, "/api/v1/sign-in/dev", apigen.SignInRequest{Hint: &name, Invite: &name}), http.StatusGone},
		{"checking an unknown invite", s.browser().do(http.MethodPost, "/api/v1/invites/check", apigen.InviteCode{Code: "nope"}), http.StatusGone},
		{"the sign-up form without a sign-in", s.browser().do(http.MethodGet, "/api/v1/sign-up", nil), http.StatusUnauthorized},
		{"signing up without a sign-in", s.browser().do(http.MethodPost, "/api/v1/sign-up", apigen.SignUpRequest{Username: "x", DisplayName: "x"}), http.StatusUnauthorized},
		{"a stale sign-in cookie", s.browser().do(http.MethodGet, "/api/v1/sign-up", nil, "Cookie", "__Host-csp_signin=gone"), http.StatusGone},
	} {
		if tc.rec.Code != tc.status {
			t.Errorf("%s: status %d, want %d; %s", tc.name, tc.rec.Code, tc.status, tc.rec.Body)
		}
	}

	// A taken username, in another case, and an invalid one.
	b := s.browser()
	if loc := b.signIn("other", invite(1), "/").Header().Get("Location"); loc != "/sign-up" {
		t.Fatalf("callback to %q", loc)
	}
	expect(t, b.do(http.MethodPost, "/api/v1/sign-up", apigen.SignUpRequest{Username: "BOSS", DisplayName: "x"}), http.StatusConflict)
	expect(t, b.do(http.MethodPost, "/api/v1/sign-up", apigen.SignUpRequest{Username: "a b", DisplayName: "x"}), http.StatusBadRequest)

	// A session cookie that no longer works is cleared.
	stale := s.browser().do(http.MethodGet, "/api/v1/me", nil, "Cookie", "__Host-csp_session=gone")
	expect(t, stale, http.StatusUnauthorized)
	if ck := cookie(stale, "__Host-csp_session"); ck == nil || ck.MaxAge >= 0 {
		t.Errorf("the stale session cookie isn't cleared: %v", ck)
	}
}

func TestInviteAdmin(t *testing.T) {
	s := newSite(t, "https://cs.example.org")
	admin := s.browser()
	admin.signUp("boss", s.bootstrap())

	note := "for Kim"
	created := admin.do(http.MethodPost, "/api/v1/admin/invites", apigen.InviteRequest{Note: &note, ExpiresInDays: 30, MaxUses: 2})
	expect(t, created, http.StatusCreated)
	inv := decode[apigen.CreatedInvite](t, created)
	if inv.Invite.Note != note || inv.Invite.Status != apigen.InviteStatusActive || *inv.Invite.CreatedBy != "boss" {
		t.Errorf("created %+v", inv.Invite)
	}
	expect(t, admin.do(http.MethodPost, "/api/v1/admin/invites", apigen.InviteRequest{ExpiresInDays: 2, MaxUses: 1}), http.StatusBadRequest)

	member := s.browser()
	member.signUp("member", inv.Url[strings.LastIndex(inv.Url, "#")+1:])
	visitor := s.browser()
	for who, tc := range map[string]struct {
		b      *browser
		status int
	}{"a visitor": {visitor, http.StatusUnauthorized}, "a member": {member, http.StatusForbidden}} {
		for _, rec := range []*httptest.ResponseRecorder{
			tc.b.do(http.MethodGet, "/api/v1/admin/invites", nil),
			tc.b.do(http.MethodPost, "/api/v1/admin/invites", apigen.InviteRequest{ExpiresInDays: 7, MaxUses: 1}),
			tc.b.do(http.MethodDelete, "/api/v1/admin/invites/"+inv.Invite.Id.String(), nil),
		} {
			if rec.Code != tc.status {
				t.Errorf("%s: status %d, want %d", who, rec.Code, tc.status)
			}
		}
	}

	list := admin.do(http.MethodGet, "/api/v1/admin/invites", nil)
	expect(t, list, http.StatusOK)
	invites := decode[apigen.InviteList](t, list).Invites
	if len(invites) != 2 || invites[0].Id != inv.Invite.Id || invites[0].Uses != 1 || invites[1].CreatedBy != nil ||
		invites[1].Status != apigen.InviteStatusUsed || !invites[1].GrantsAdmin {
		t.Errorf("invites %+v", invites)
	}
	expect(t, admin.do(http.MethodDelete, "/api/v1/admin/invites/"+inv.Invite.Id.String(), nil), http.StatusNoContent)
	expect(t, admin.do(http.MethodDelete, "/api/v1/admin/invites/0190a3f2-0000-7000-8000-000000000000", nil), http.StatusNotFound)
	if got := decode[apigen.InviteList](t, admin.do(http.MethodGet, "/api/v1/admin/invites", nil)).Invites[0]; got.Status != apigen.InviteStatusRevoked || got.RevokedAt == nil {
		t.Errorf("revoked invite %+v", got)
	}
}

func TestCookiesOverPlainHTTP(t *testing.T) {
	s := newSite(t, "http://localhost:5173")
	b := s.browser()
	up := b.signUp("boss", s.bootstrap())
	if !up.Account.Admin {
		t.Error("not admin")
	}
	expect(t, b.do(http.MethodGet, "/api/v1/me", nil), http.StatusOK)

	name := "x"
	start := b.do(http.MethodPost, "/api/v1/sign-in/dev", apigen.SignInRequest{Hint: &name})
	checkCookie(t, cookie(start, "csp_signin"), false, 10*time.Minute)
	if cookie(start, "__Host-csp_signin") != nil {
		t.Error("a __Host- cookie over plain HTTP")
	}
}

func TestCrossSiteRequestsAreRefused(t *testing.T) {
	s := newSite(t, "https://cs.example.org")
	name := "x"
	body := apigen.SignInRequest{Hint: &name}
	for _, tc := range []struct {
		header []string
		status int
	}{
		{[]string{"Sec-Fetch-Site", "cross-site"}, http.StatusForbidden},
		{[]string{"Sec-Fetch-Site", "", "Origin", "https://evil.example"}, http.StatusForbidden},
		{[]string{"Sec-Fetch-Site", "same-origin"}, http.StatusOK},
	} {
		rec := s.browser().do(http.MethodPost, "/api/v1/sign-in/dev", body, tc.header...)
		if rec.Code != tc.status {
			t.Errorf("%v: status %d, want %d", tc.header, rec.Code, tc.status)
		}
		if rec.Code == http.StatusForbidden && cookie(rec, "__Host-csp_signin") != nil {
			t.Errorf("%v: a refused request set a cookie", tc.header)
		}
	}
}
