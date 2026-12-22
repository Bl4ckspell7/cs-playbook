package cli

import (
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/app"
)

// newSpaces builds the spaces module.
func newSpaces(rt *runtime) (*app.Service, error) {
	publisher, err := newPublisher(rt)
	if err != nil {
		return nil, err
	}
	return app.New(app.Options{Store: postgres.New(rt.pool, publisher), Logger: rt.logger}), nil
}
