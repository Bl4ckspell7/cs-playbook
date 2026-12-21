//go:build !devlogin

package cli

import "github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"

// devProviders is empty: only a build with the devlogin tag has the dev sign-in.
func devProviders() []app.LoginProvider { return nil }
