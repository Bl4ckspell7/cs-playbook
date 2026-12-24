package httpapi_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/argon2id"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/devlogin"
	identityhttp "github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/httpapi"
	identitydb "github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/postgres"
	identity "github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/httpapi"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/actor"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/httpx"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/seal"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/testutil/apitest"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/testutil/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

const origin = "https://cs.example.org"

// site is the API with both modules on one database, wired as serve does it.
type site struct {
	t        *testing.T
	identity *identity.Service
	callback http.HandlerFunc
	api      *apitest.Client
	// ahead moves both modules' clocks past the real one.
	ahead time.Duration
	box   *seal.Box
}

func newSite(t *testing.T) *site {
	t.Helper()
	box, err := seal.New("AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
	if err != nil {
		t.Fatal(err)
	}
	s := &site{t: t, box: box}
	logger := slog.New(slog.DiscardHandler)
	registry, err := events.NewRegistry(postgres.PersonalSpaces())
	if err != nil {
		t.Fatal(err)
	}
	pool, publisher := pgtest.New(t), events.NewPublisher(registry, nil)
	now := func() time.Time { return time.Now().Add(s.ahead) }
	s.identity, err = identity.New(identity.Options{
		Store:     identitydb.New(pool, publisher),
		Providers: []identity.LoginProvider{devlogin.Provider{}},
		Hasher:    argon2id.New(argon2id.Params{Memory: 64, Time: 1, Threads: 1, SaltLen: 16, KeyLen: 32}, 2),
		PublicURL: origin, Now: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	accounts := identityhttp.New(s.identity, identityhttp.NewCookies(true), logger)
	h, err := api.NewHandler(api.Deps{
		Logger: logger, Identity: accounts,
		Spaces: httpapi.New(app.New(app.Options{
			Store: postgres.New(pool, publisher, s.box), People: s.identity, PublicURL: origin, Now: now,
		})),
	})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc(identityhttp.CallbackPattern, accounts.Callback)
	s.callback = mux.ServeHTTP
	s.api = apitest.New(t, httpx.Chain(h, httpx.RequestID, httpx.ClientIP(nil)))
	return s
}

// browser keeps the cookies it is given.
type browser struct {
	s       *site
	cookies map[string]*http.Cookie
}

func (s *site) browser() *browser { return &browser{s: s, cookies: map[string]*http.Cookie{}} }

func (b *browser) do(method, target string, body any) *httptest.ResponseRecorder {
	b.s.t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		b.s.t.Fatal(err)
	}
	if body == nil {
		data = nil
	}
	req := httptest.NewRequestWithContext(b.s.t.Context(), method, target, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	for _, ck := range b.cookies {
		req.AddCookie(ck)
	}
	var rec *httptest.ResponseRecorder
	if strings.HasPrefix(target, "/api/") {
		rec = b.s.api.Do(req)
	} else {
		rec = httptest.NewRecorder()
		b.s.callback(rec, req)
	}
	for _, ck := range rec.Result().Cookies() {
		b.cookies[ck.Name] = ck
	}
	return rec
}

func expect(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var p httpx.Problem
	if rec.Code >= 400 {
		if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
	}
	if rec.Code != status || p.Code != code {
		t.Fatalf("status %d with code %q, want %d with %q; body %s", rec.Code, p.Code, status, code, rec.Body)
	}
}

func get[T any](b *browser, target string) T {
	b.s.t.Helper()
	rec := b.do(http.MethodGet, target, nil)
	expect(b.s.t, rec, http.StatusOK, "")
	return decode[T](b.s.t, rec)
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("body %q: %v", rec.Body, err)
	}
	return v
}

// people signs up the first admin through a provider and a second account with a password: the two
// ways an account comes to be.
func (s *site) people() (boss, kim *browser) {
	s.t.Helper()
	link, _, err := s.identity.Bootstrap(s.t.Context(), false)
	if err != nil {
		s.t.Fatal(err)
	}
	code := link[strings.LastIndex(link, "#")+1:]
	boss, kim = s.browser(), s.browser()
	name := "boss"
	start := boss.do(http.MethodPost, "/api/v1/sign-in/dev", apigen.SignInRequest{Hint: &name, Invite: &code})
	expect(s.t, start, http.StatusOK, "")
	if loc := boss.do(http.MethodGet, decode[apigen.SignInRedirect](s.t, start).Url, nil).Header().Get("Location"); loc != "/sign-up" {
		s.t.Fatalf("the callback went to %q", loc)
	}
	expect(s.t, boss.do(http.MethodPost, "/api/v1/sign-up", apigen.SignUpRequest{Username: name, DisplayName: name}), http.StatusCreated, "")

	invite := boss.do(http.MethodPost, "/api/v1/admin/invites", apigen.InviteRequest{ExpiresInDays: 7, MaxUses: 1})
	expect(s.t, invite, http.StatusCreated, "")
	link = decode[apigen.CreatedInvite](s.t, invite).Url
	expect(s.t, kim.do(http.MethodPost, "/api/v1/accounts", apigen.PasswordSignUpRequest{
		Invite: link[strings.LastIndex(link, "#")+1:], Username: "kim", DisplayName: "Kim", Password: "correct horse battery",
	}), http.StatusCreated, "")
	return boss, kim
}

func ptr[T any](v T) *T { return &v }

func TestEverySignUpMakesAPersonalSpace(t *testing.T) {
	boss, kim := newSite(t).people()
	a, b := get[apigen.MySpaces](boss, "/api/v1/me/spaces"), get[apigen.MySpaces](kim, "/api/v1/me/spaces")
	if a.Personal.Id == uuid.Nil || b.Personal.Id == uuid.Nil || a.Personal.Id == b.Personal.Id {
		t.Errorf("personal spaces %s and %s", a.Personal.Id, b.Personal.Id)
	}
	if a.Teams == nil || len(a.Teams) != 0 {
		t.Errorf("teams %v, want an empty list", a.Teams)
	}
}

func TestTeams(t *testing.T) {
	s := newSite(t)
	boss, kim := s.people()
	visitor := s.browser()
	expect(t, visitor.do(http.MethodGet, "/api/v1/me/spaces", nil), http.StatusUnauthorized, "")
	expect(t, visitor.do(http.MethodPost, "/api/v1/teams", apigen.TeamRequest{Name: "Rotfuchs", Slug: "rotfuchs"}), http.StatusUnauthorized, "")

	rec := kim.do(http.MethodPost, "/api/v1/teams", apigen.TeamRequest{Name: "Rotfuchs", Slug: "rotfuchs", Tag: ptr("rfx")})
	expect(t, rec, http.StatusCreated, "")
	team := decode[apigen.Team](t, rec)
	if team.Public || team.Tag != "RFX" || team.Links == nil || team.Role == nil || *team.Role != apigen.TeamRoleOwner || team.Members != 1 {
		t.Errorf("created %+v", team)
	}
	mine := get[apigen.MySpaces](kim, "/api/v1/me/spaces")
	want := apigen.TeamSummary{Id: team.Id, Slug: "rotfuchs", Name: "Rotfuchs", Tag: "RFX", Role: apigen.TeamRoleOwner, Members: 1}
	if len(mine.Teams) != 1 || mine.Teams[0] != want {
		t.Errorf("kim's teams %+v, want %+v", mine.Teams, want)
	}

	// Private: the admin of the instance and a visitor get what they get for an unknown address.
	const at = "/api/v1/teams/rotfuchs"
	for name, b := range map[string]*browser{"boss": boss, "visitor": visitor} {
		answer := func(target string) string {
			rec := b.do(http.MethodGet, target, nil)
			expect(t, rec, http.StatusNotFound, "")
			p := decode[httpx.Problem](t, rec)
			p.RequestID = ""
			return fmt.Sprintf("%+v %v", p, rec.Header()["Content-Type"])
		}
		if private, unknown := answer(at), answer("/api/v1/teams/nobody-has-this"); private != unknown {
			t.Errorf("%s: a private team answers %s, an unknown one %s", name, private, unknown)
		}
	}

	rec = kim.do(http.MethodPatch, at, apigen.TeamChange{
		Public: ptr(true), About: ptr("We play Mirage."), Slug: ptr("red-foxes"),
		Links: &[]apigen.TeamLink{{Label: "Site", Url: "https://example.org"}}, DiscordInvite: ptr("discord.gg/abc123"),
	})
	expect(t, rec, http.StatusOK, "")
	// Now anyone sees it, also under the old address.
	seen := get[apigen.Team](visitor, at)
	if seen.Slug != "red-foxes" || seen.About != "We play Mirage." || len(seen.Links) != 1 ||
		seen.DiscordInvite != "https://discord.gg/abc123" || seen.Role != nil || seen.Members != 1 || seen.OpenRequests != nil {
		t.Errorf("a visitor sees %+v", seen)
	}
	expect(t, boss.do(http.MethodPatch, at, apigen.TeamChange{Name: ptr("Mine")}), http.StatusForbidden, "")
	expect(t, boss.do(http.MethodDelete, at, nil), http.StatusForbidden, "")
	expect(t, visitor.do(http.MethodPatch, at, apigen.TeamChange{Name: ptr("Mine")}), http.StatusUnauthorized, "")
	expect(t, visitor.do(http.MethodDelete, at, nil), http.StatusUnauthorized, "")

	expect(t, boss.do(http.MethodPost, "/api/v1/teams", apigen.TeamRequest{Name: "Copy", Slug: "rotfuchs"}), http.StatusConflict, app.CodeSlugTaken)
	expect(t, boss.do(http.MethodPost, "/api/v1/teams", apigen.TeamRequest{Name: "Copy", Slug: "admin"}), http.StatusBadRequest, domain.CodeSlugReserved)
	expect(t, kim.do(http.MethodPatch, at, apigen.TeamChange{Links: &[]apigen.TeamLink{{Label: "x", Url: "javascript:alert(1)"}}}), http.StatusBadRequest, "")

	s.ahead = actor.RecentSignIn + time.Minute
	expect(t, kim.do(http.MethodDelete, at, nil), http.StatusForbidden, actor.CodeSignInAgain)
	s.ahead = 0
	expect(t, kim.do(http.MethodDelete, at, nil), http.StatusNoContent, "")
	expect(t, kim.do(http.MethodGet, at, nil), http.StatusNotFound, "")
}

func TestTooManyTeams(t *testing.T) {
	_, kim := newSite(t).people()
	for i := range domain.OwnedTeamsMax {
		expect(t, kim.do(http.MethodPost, "/api/v1/teams", apigen.TeamRequest{Name: "Team", Slug: fmt.Sprintf("team-%d", i)}), http.StatusCreated, "")
	}
	expect(t, kim.do(http.MethodPost, "/api/v1/teams", apigen.TeamRequest{Name: "Team", Slug: "one-more"}), http.StatusConflict, app.CodeTooManyTeams)
}
