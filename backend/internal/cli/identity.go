package cli

import (
	"net/http"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/argon2id"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/commonpw"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/identity/adapters/discord"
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

// providerOptions sets up the providers that any build can offer.
type providerOptions struct {
	steam   steam.Options
	discord *discord.Options // nil without a Discord application
}

func (o providerOptions) providers() []app.LoginProvider {
	out := []app.LoginProvider{steam.New(o.steam)}
	if o.discord != nil {
		out = append(out, discord.New(*o.discord))
	}
	return out
}

// newSignIn sets up the sign-in methods: Steam always, Discord when it is configured, plus what a
// development build adds. version is this build's.
func newSignIn(cfg config.Config, version string) (signIn, error) {
	o := providerOptions{steam: steam.Options{Key: cfg.SteamAPIKey.Reveal()}}
	if cfg.DiscordClientID != "" {
		o.discord = &discord.Options{
			ClientID: cfg.DiscordClientID, ClientSecret: cfg.DiscordClientSecret.Reveal(), Version: version,
		}
	}
	return devSignIn(cfg, o)
}

// parallelHashes is how many password hashes run at once; each holds argon2id.OWASP.Memory.
const parallelHashes = 4

// newIdentity builds the identity module. Commands that sign nobody in need no providers. Its events
// go to the outbox through an insert-only job client: the worker delivers them.
func newIdentity(rt *runtime, providers []app.LoginProvider) (*app.Service, error) {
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
		Providers: providers,
		Hasher:    argon2id.New(argon2id.OWASP, parallelHashes),
		Common:    common,
		PublicURL: rt.cfg.PublicURL.String(),
		Logger:    rt.logger,
	})
}
