package cli

import (
	"net/http"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/argon2id"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/commonpw"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/steam"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/app"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/config"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/jobs"
)

// signIn is this binary's sign-in methods, and the pages some of them serve.
type signIn struct {
	providers []app.LoginProvider
	// mount adds those pages to the server's mux; nil when there are none.
	mount func(*http.ServeMux)
}

// newSignIn sets up the sign-in methods: Steam in every build, plus a development build's own.
func newSignIn(cfg config.Config) (signIn, error) {
	return devSignIn(cfg, steam.Options{Key: cfg.SteamAPIKey.Reveal()})
}

// parallelHashes is how many password hashes run at once; each holds argon2id.OWASP.Memory.
const parallelHashes = 4

// newIdentity builds the identity module. Its events go to the outbox through an insert-only job
// client: the worker delivers them.
func newIdentity(rt *runtime) (*app.Service, signIn, error) {
	registry, err := eventRegistry()
	if err != nil {
		return nil, signIn{}, err
	}
	inserter, err := jobs.NewInserter(rt.pool, rt.logger)
	if err != nil {
		return nil, signIn{}, err
	}
	common, err := commonpw.Load()
	if err != nil {
		return nil, signIn{}, err
	}
	si, err := newSignIn(rt.cfg)
	if err != nil {
		return nil, signIn{}, err
	}
	svc, err := app.New(app.Options{
		Store:     postgres.New(rt.pool, events.NewPublisher(registry, inserter)),
		Providers: si.providers,
		Hasher:    argon2id.New(argon2id.OWASP, parallelHashes),
		Common:    common,
		PublicURL: rt.cfg.PublicURL.String(),
		Logger:    rt.logger,
	})
	return svc, si, err
}
