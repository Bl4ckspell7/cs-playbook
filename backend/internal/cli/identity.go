package cli

import (
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/argon2id"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/commonpw"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/jobs"
)

// loginProviders lists the sign-in methods this binary offers.
func loginProviders() []app.LoginProvider {
	return devProviders()
}

// parallelHashes is how many password hashes run at once; each holds argon2id.OWASP.Memory.
const parallelHashes = 4

// newIdentity builds the identity module. Its events go to the outbox through an insert-only job
// client: the worker delivers them.
func newIdentity(rt *runtime) (*app.Service, error) {
	registry, err := eventRegistry()
	if err != nil {
		return nil, err
	}
	inserter, err := jobs.NewInserter(rt.pool, rt.logger)
	if err != nil {
		return nil, err
	}
	common, err := commonpw.Load()
	if err != nil {
		return nil, err
	}
	return app.New(app.Options{
		Store:     postgres.New(rt.pool, events.NewPublisher(registry, inserter)),
		Providers: loginProviders(),
		Hasher:    argon2id.New(argon2id.OWASP, parallelHashes),
		Common:    common,
		PublicURL: rt.cfg.PublicURL.String(),
		Logger:    rt.logger,
	})
}
