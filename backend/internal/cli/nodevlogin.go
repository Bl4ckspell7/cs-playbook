//go:build !devlogin

package cli

import (
	"errors"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/config"
)

// devSignIn offers only the real methods: the dev sign-in and the fake providers are in development
// builds alone.
func devSignIn(cfg config.Config, o providerOptions) (signIn, error) {
	if cfg.DevFakeProviders {
		return signIn{}, errors.New("CSP_DEV_FAKE_PROVIDERS needs a development build (-tags devlogin)")
	}
	return signIn{providers: o.providers()}, nil
}
