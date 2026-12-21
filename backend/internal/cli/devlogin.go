//go:build devlogin

package cli

import (
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/devlogin"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
)

// devProviders turns on the dev sign-in, in binaries built with -tags devlogin (make dev-serve,
// make e2e). This file is the only importer of devlogin, so other builds don't contain it.
func devProviders() []app.LoginProvider {
	return []app.LoginProvider{devlogin.Provider{}}
}
