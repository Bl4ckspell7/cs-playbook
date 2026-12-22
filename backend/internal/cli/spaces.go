package cli

import (
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
)

// newSpaces builds the spaces module; people knows the names behind the accounts.
func newSpaces(rt *runtime, people app.People) (*app.Service, error) {
	publisher, err := newPublisher(rt)
	if err != nil {
		return nil, err
	}
	return app.New(app.Options{
		Store: postgres.New(rt.pool, publisher), People: people, PublicURL: rt.cfg.PublicURL.String(), Logger: rt.logger,
	}), nil
}
