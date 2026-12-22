package discordfake_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/discord"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/discord/discordfake"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
)

const (
	publicURL = "http://localhost:8080"
	verifier  = "a-verifier-of-43-characters-is-the-shortest"
)

type site struct {
	t        *testing.T
	mux      *http.ServeMux
	provider *discord.Provider
	callback *url.URL
}

func newSite(t *testing.T) *site {
	t.Helper()
	f := discordfake.New(publicURL)
	s := &site{t: t, mux: http.NewServeMux(), provider: discord.New(f.Options())}
	f.Mount(s.mux)
	s.callback, _ = url.Parse(publicURL + "/auth/discord/callback")
	return s
}

func (s *site) get(target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	s.mux.ServeHTTP(rec, httptest.NewRequestWithContext(s.t.Context(), http.MethodGet, target, nil))
	return rec
}

// authorize walks the browser's part: the start URL, the consent page, and its answer.
func (s *site) authorize(form url.Values) url.Values {
	s.t.Helper()
	target, err := s.provider.Start(s.t.Context(), app.StartInput{State: "s1", Verifier: verifier, Callback: s.callback})
	if err != nil {
		s.t.Fatal(err)
	}
	page := s.get(target)
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), `name="username"`) ||
		!strings.Contains(page.Header().Get("Content-Security-Policy"), "default-src 'none'") {
		s.t.Fatalf("page: %d %s", page.Code, page.Body)
	}
	start, _ := url.Parse(target)
	for _, k := range []string{"redirect_uri", "state", "code_challenge"} {
		form.Set(k, start.Query().Get(k))
	}
	back := s.get(discordfake.Prefix + "/answer?" + form.Encode())
	if back.Code != http.StatusSeeOther {
		s.t.Fatalf("answer: %d %s", back.Code, back.Body)
	}
	loc, _ := url.Parse(back.Header().Get("Location"))
	if !strings.HasPrefix(loc.String(), s.callback.String()+"?") || loc.Query().Get("state") != "s1" {
		s.t.Fatalf("back to %s", loc)
	}
	return loc.Query()
}

func (s *site) verify(q url.Values, verifier string) (app.External, error) {
	return s.provider.Verify(s.t.Context(), app.VerifyInput{State: "s1", Verifier: verifier, Callback: s.callback, Query: q})
}

func robin() url.Values {
	return url.Values{"id": {"80351110224678912"}, "username": {"robin.cs"}, "global_name": {"Robin"}}
}

func TestSignInThroughTheRealAdapter(t *testing.T) {
	s := newSite(t)
	q := s.authorize(robin())
	who, err := s.verify(q, verifier)
	if err != nil || who != (app.External{Subject: "80351110224678912", Name: "Robin", Handle: "robin.cs"}) {
		t.Fatalf("Verify: %+v, %v", who, err)
	}
	if who, err := s.verify(q, verifier); err == nil {
		t.Errorf("the same code worked twice: %+v", who)
	}
}

func TestOnlyTheVerifiersHolderGetsAToken(t *testing.T) {
	s := newSite(t)
	for _, other := range []string{"", "another-verifier-of-43-characters-or-longer"} {
		if who, err := s.verify(s.authorize(robin()), other); err == nil {
			t.Errorf("verifier %q: %+v", other, who)
		}
	}
}

func TestSayingNo(t *testing.T) {
	s := newSite(t)
	q := s.authorize(url.Values{"deny": {"1"}})
	if q.Get("error") != "access_denied" || q.Has("code") {
		t.Fatalf("answer %v", q)
	}
	if who, err := s.verify(q, verifier); err == nil {
		t.Errorf("%+v", who)
	}
}

func TestOnlyRequestsOfThisSite(t *testing.T) {
	s := newSite(t)
	target, err := s.provider.Start(t.Context(), app.StartInput{State: "s1", Verifier: verifier, Callback: s.callback})
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(q url.Values){
		"another site":      func(q url.Values) { q.Set("redirect_uri", "https://evil.example/cb") },
		"no challenge":      func(q url.Values) { q.Del("code_challenge") },
		"a wider scope":     func(q url.Values) { q.Set("scope", "identify email") },
		"an unknown client": func(q url.Values) { q.Set("client_id", "1") },
	} {
		u, _ := url.Parse(target)
		q := u.Query()
		change(q)
		u.RawQuery = q.Encode()
		if rec := s.get(u.String()); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
	form := robin()
	form.Set("redirect_uri", "https://evil.example/cb")
	if rec := s.get(discordfake.Prefix + "/answer?" + form.Encode()); rec.Code != http.StatusBadRequest {
		t.Errorf("an answer for another site: %d", rec.Code)
	}
}
