package steamfake_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/steam"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/steam/steamfake"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
)

const publicURL = "http://localhost:8080"

func setup(t *testing.T) (*steamfake.Fake, *steam.Provider, *http.ServeMux, *url.URL) {
	t.Helper()
	f := steamfake.New(publicURL)
	p := steam.New(steam.Options{Endpoint: f.Endpoint(), APIBase: f.APIBase(), Key: "fake", Client: f.Client()})
	mux := http.NewServeMux()
	f.Mount(mux)
	cb, _ := url.Parse(publicURL + "/auth/steam/callback")
	return f, p, mux, cb
}

func get(t *testing.T, mux *http.ServeMux, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))
	return rec
}

// signIn walks the browser's part: the start URL, the fake's page, and its answer.
func signIn(t *testing.T, p *steam.Provider, mux *http.ServeMux, cb *url.URL, id, name string) url.Values {
	t.Helper()
	target, err := p.Start(t.Context(), app.StartInput{State: "s1", Callback: cb})
	if err != nil {
		t.Fatal(err)
	}
	page := get(t, mux, target)
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), `name="steamid"`) ||
		!strings.Contains(page.Header().Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatalf("page: %d %s", page.Code, page.Body)
	}
	start, _ := url.Parse(target)
	approve := url.Values{"return_to": {start.Query().Get("openid.return_to")}, "steamid": {id}, "name": {name}}
	back := get(t, mux, steamfake.Prefix+"/approve?"+approve.Encode())
	if back.Code != http.StatusSeeOther {
		t.Fatalf("approve: %d %s", back.Code, back.Body)
	}
	loc, _ := url.Parse(back.Header().Get("Location"))
	if !strings.HasPrefix(loc.String(), cb.String()+"?") {
		t.Fatalf("back to %s", loc)
	}
	return loc.Query()
}

func TestSignInThroughTheRealAdapter(t *testing.T) {
	_, p, mux, cb := setup(t)
	q := signIn(t, p, mux, cb, "76561198000000042", "Robin")
	ext, err := p.Verify(t.Context(), app.VerifyInput{State: "s1", Callback: cb, Query: q})
	if err != nil || ext.Subject != "76561198000000042" {
		t.Fatalf("Verify: %+v, %v", ext, err)
	}
	if name, err := p.FindName(t.Context(), ext.Subject); err != nil || name != "Robin" {
		t.Errorf("FindName: %q, %v", name, err)
	}
}

func TestForgedAnswersFail(t *testing.T) {
	_, p, mux, cb := setup(t)
	q := signIn(t, p, mux, cb, "76561198000000042", "Robin")
	forged := url.Values{}
	for k, v := range q {
		forged[k] = v
	}
	forged.Set("openid.claimed_id", "https://steamcommunity.com/openid/id/76561198000000043")
	forged.Set("openid.identity", "https://steamcommunity.com/openid/id/76561198000000043")
	if ext, err := p.Verify(t.Context(), app.VerifyInput{State: "s1", Callback: cb, Query: forged}); err == nil {
		t.Errorf("a forged SteamID passed: %+v", ext)
	}

	// Another fake's signature means nothing to this one.
	_, _, otherMux, _ := setup(t)
	q2 := signIn(t, p, otherMux, cb, "76561198000000044", "Kim")
	if ext, err := p.Verify(t.Context(), app.VerifyInput{State: "s1", Callback: cb, Query: q2}); err == nil {
		t.Errorf("another fake's answer passed: %+v", ext)
	}
}

func TestOnlyRequestsForThisSite(t *testing.T) {
	_, _, mux, _ := setup(t)
	bad := url.Values{"openid.mode": {"checkid_setup"}, "openid.return_to": {"https://evil.example/cb"}}
	if rec := get(t, mux, steamfake.Prefix+"/login?"+bad.Encode()); rec.Code != http.StatusBadRequest {
		t.Errorf("a request for another site: %d", rec.Code)
	}
	approve := url.Values{"return_to": {"https://evil.example/cb"}, "steamid": {"76561198000000042"}}
	if rec := get(t, mux, steamfake.Prefix+"/approve?"+approve.Encode()); rec.Code != http.StatusBadRequest {
		t.Errorf("an answer for another site: %d", rec.Code)
	}
}
