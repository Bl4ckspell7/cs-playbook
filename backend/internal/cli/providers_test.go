package cli

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/config"
)

func providerNames(si signIn) []string {
	var out []string
	for _, p := range si.providers {
		out = append(out, p.Name())
	}
	slices.Sort(out)
	return out
}

// The dev sign-in lets anyone sign in as anyone: a build without the devlogin tag, as every release
// is, must not offer it. Steam is in every build, Discord only with an application of its own.
func TestSignInMethods(t *testing.T) {
	withDiscord := config.Config{DiscordClientID: "1", DiscordClientSecret: config.NewSecret("s")}
	for name, tt := range map[string]struct {
		cfg  config.Config
		want []string
	}{
		"nothing configured":    {config.Config{}, []string{"steam"}},
		"a Discord application": {withDiscord, []string{"discord", "steam"}},
	} {
		si, err := newSignIn(tt.cfg, "1.2.3")
		if err != nil {
			t.Fatal(err)
		}
		if devLoginTag {
			tt.want = append([]string{"dev"}, tt.want...)
		}
		if got := providerNames(si); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %v, want %v", name, got, tt.want)
		}
		if si.mount != nil {
			t.Errorf("%s: serves the fakes' pages", name)
		}
	}
}

// The fake providers vouch for anyone too.
func TestFakeProvidersOnlyWithTheDevTag(t *testing.T) {
	cfg := config.Config{DevFakeProviders: true, PublicURL: config.Origin{Scheme: "http", Host: "localhost:8080"}}
	si, err := newSignIn(cfg, "1.2.3")
	if !devLoginTag {
		if err == nil {
			t.Error("a release build took CSP_DEV_FAKE_PROVIDERS")
		}
		return
	}
	if err != nil || !slices.Equal(providerNames(si), []string{"dev", "discord", "steam"}) {
		t.Fatalf("%v, %v", providerNames(si), err)
	}
	mux := http.NewServeMux()
	si.mount(mux)
	for _, path := range []string{"/auth/fake-steam/login", "/auth/fake-discord/authorize"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		if rec.Code != http.StatusBadRequest { // there, and refusing a request without parameters
			t.Errorf("%s: %d", path, rec.Code)
		}
	}
}
