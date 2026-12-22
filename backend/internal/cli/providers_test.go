package cli

import (
	"slices"
	"testing"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/config"
)

func names(t *testing.T, cfg config.Config) ([]string, error) {
	t.Helper()
	si, err := newSignIn(cfg)
	var out []string
	for _, p := range si.providers {
		out = append(out, p.Name())
	}
	return out, err
}

// The dev sign-in lets anyone sign in as anyone: a build without the devlogin tag, as every release
// is, must not offer it. Steam is in every build.
func TestDevSignInOnlyWithItsTag(t *testing.T) {
	got, err := names(t, config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if dev := slices.Contains(got, "dev"); dev != devLoginTag || !slices.Contains(got, "steam") {
		t.Errorf("providers %v; dev sign-in %v, want %v, and Steam", got, dev, devLoginTag)
	}
}

// The fake Steam vouches for anyone too.
func TestFakeSteamOnlyWithTheDevTag(t *testing.T) {
	cfg := config.Config{DevFakeSteam: true, PublicURL: config.Origin{Scheme: "http", Host: "localhost:8080"}}
	si, err := newSignIn(cfg)
	if devLoginTag {
		if err != nil || si.mount == nil {
			t.Errorf("dev build: %v, pages %v", err, si.mount != nil)
		}
		return
	}
	if err == nil {
		t.Error("a release build took CSP_DEV_FAKE_STEAM")
	}
}
