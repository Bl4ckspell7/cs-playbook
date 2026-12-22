//go:build !devlogin

package cli

import (
	"errors"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/steam"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/config"
)

// devSignIn offers only the real methods: the dev sign-in and the fake Steam are in development
// builds alone.
func devSignIn(cfg config.Config, steamOptions steam.Options) (signIn, error) {
	if cfg.DevFakeSteam {
		return signIn{}, errors.New("CSP_DEV_FAKE_STEAM needs a development build (-tags devlogin)")
	}
	return signIn{providers: []app.LoginProvider{steam.New(steamOptions)}}, nil
}
