//go:build devlogin

package cli

import (
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/devlogin"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/steam"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/steam/steamfake"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/config"
)

// devSignIn turns on the dev sign-in, in binaries built with -tags devlogin (make dev-serve, make
// e2e), and with CSP_DEV_FAKE_STEAM points Steam at a fake one. This file is the only importer of
// devlogin and steamfake, so other builds don't contain them.
func devSignIn(cfg config.Config, steamOptions steam.Options) (signIn, error) {
	out := signIn{providers: []app.LoginProvider{devlogin.Provider{}}}
	if cfg.DevFakeSteam {
		fake := steamfake.New(cfg.PublicURL.String())
		steamOptions = steam.Options{Endpoint: fake.Endpoint(), APIBase: fake.APIBase(), Key: "fake", Client: fake.Client()}
		out.mount = fake.Mount
	}
	out.providers = append(out.providers, steam.New(steamOptions))
	return out, nil
}
