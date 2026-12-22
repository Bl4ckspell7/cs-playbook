//go:build devlogin

package cli

import (
	"net/http"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/devlogin"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/discord/discordfake"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/steam"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/steam/steamfake"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/config"
)

// devSignIn turns on the dev sign-in, in binaries built with -tags devlogin (make dev-serve, make
// e2e), and with CSP_DEV_FAKE_PROVIDERS points Steam and Discord at fake ones. This file is the only
// importer of devlogin and the fakes, so other builds don't contain them.
func devSignIn(cfg config.Config, o providerOptions) (signIn, error) {
	var out signIn
	if cfg.DevFakeProviders {
		steamFake, discordFake := steamfake.New(cfg.PublicURL.String()), discordfake.New(cfg.PublicURL.String())
		discordOptions := discordFake.Options()
		o = providerOptions{
			steam: steam.Options{
				Endpoint: steamFake.Endpoint(), APIBase: steamFake.APIBase(), Key: "fake", Client: steamFake.Client(),
			},
			discord: &discordOptions,
		}
		out.mount = func(mux *http.ServeMux) {
			steamFake.Mount(mux)
			discordFake.Mount(mux)
		}
	}
	out.providers = append(o.providers(), devlogin.Provider{})
	return out, nil
}
