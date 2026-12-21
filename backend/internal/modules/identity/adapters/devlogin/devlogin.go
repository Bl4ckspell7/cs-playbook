// Package devlogin is a sign-in method for development and the end-to-end tests: whoever types a
// name is signed in as that name, no questions asked. Only a binary built with the devlogin tag
// contains it (backend/internal/cli/devlogin.go); never build a release with that tag.
package devlogin

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
)

// Name is the provider's name in URLs and the sign-in methods list.
const Name = "dev"

// Provider signs in whoever the hint names.
type Provider struct{}

var _ app.LoginProvider = Provider{}

// Name implements app.LoginProvider.
func (Provider) Name() string { return Name }

// Start implements app.LoginProvider: it goes straight back to the callback, on this site, with the
// name as the answer.
func (Provider) Start(_ context.Context, in app.StartInput) (string, error) {
	name := strings.TrimSpace(in.Hint)
	if name == "" {
		return "", apperr.New(apperr.Invalid, "Enter a name to sign in as.")
	}
	q := url.Values{"state": {in.State}, "name": {name}}
	return in.Callback.Path + "?" + q.Encode(), nil
}

// Verify implements app.LoginProvider. Names that differ only in case are one person.
func (Provider) Verify(_ context.Context, in app.VerifyInput) (app.External, error) {
	name := strings.TrimSpace(in.Query.Get("name"))
	if name == "" {
		return app.External{}, errors.New("devlogin: no name in the callback")
	}
	return app.External{Subject: strings.ToLower(name), Name: name}, nil
}
