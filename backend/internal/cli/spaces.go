package cli

import (
	"fmt"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
)

// newSpaces builds the spaces module; people knows the names behind the accounts.
func newSpaces(rt *runtime, people app.People) (*app.Service, error) {
	box, err := rt.cfg.FieldBox()
	if err != nil {
		return nil, fmt.Errorf("configuration:\n%w", err)
	}
	publisher, err := newPublisher(rt)
	if err != nil {
		return nil, err
	}
	return app.New(app.Options{
		Store: postgres.New(rt.pool, publisher, box), People: people, PublicURL: rt.cfg.PublicURL.String(), Logger: rt.logger,
	}), nil
}
