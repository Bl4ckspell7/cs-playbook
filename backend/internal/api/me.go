package api

import (
	"context"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/api/apigen"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/apperr"
)

// identityStub stands in for the identity module, which brings accounts and sessions. Until then
// nobody can sign in, so there is never a current account.
type identityStub struct{}

func (identityStub) GetMe(context.Context, apigen.GetMeRequestObject) (apigen.GetMeResponseObject, error) {
	return nil, apperr.New(apperr.Unauthenticated, "Not signed in.")
}
