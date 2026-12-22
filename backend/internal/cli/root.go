// Package cli implements the cs-playbook commands and wires the app together; cmd/cs-playbook only
// calls Execute.
package cli

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/cobra"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	spaces "github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/buildinfo"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/config"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/db"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/jobs"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/logging"
)

// Execute runs the command line and returns the process exit code.
func Execute(version, commit, date string) int {
	root := &cobra.Command{
		Use:           "cs-playbook",
		Short:         "Lineups, positions and strats for your CS2 team",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	build := buildinfo.Resolve(version, commit, date)
	root.AddCommand(newServeCmd(build), newWorkerCmd(), newMigrateCmd(), newBootstrapCmd(), newResetPasswordCmd(),
		newVersionCmd(build))

	// SIGTERM is how Quadlet, systemd and Docker stop the process; both signals start a graceful stop.
	// Once one arrived, the handler goes, so a second Ctrl-C kills a stop that takes too long.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)
	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "error: "+err.Error())
		return 1
	}
	return 0
}

// runtime is what every database command starts from.
type runtime struct {
	cfg    config.Config
	logger *slog.Logger
	pool   *pgxpool.Pool
}

// setup loads the configuration, builds the logger and connects to the database. Commands that build
// links or cookies need the public URL. The caller must call close when done.
func setup(cmd *cobra.Command, applicationName string, needsPublicURL bool) (rt *runtime, closeFn func(), err error) {
	cfg, err := config.Load(os.Environ())
	if err == nil && needsPublicURL {
		err = cfg.RequirePublicURL()
	}
	if err != nil {
		return nil, nil, fmt.Errorf("configuration:\n%w", err)
	}
	logger := logging.New(cmd.ErrOrStderr(), cfg.LogLevel, cfg.LogFormat)
	pool, err := db.Open(cmd.Context(), cfg.DatabaseURL.Reveal(), applicationName)
	if err != nil {
		return nil, nil, err
	}
	return &runtime{cfg: cfg, logger: logger, pool: pool}, pool.Close, nil
}

// eventRegistry lists every outbox subscriber. serve publishes and worker delivers with the same list.
func eventRegistry() (*events.Registry, error) {
	return events.NewRegistry(spaces.PersonalSpaces())
}

// newPublisher returns the publisher of the modules' events. Its job client only inserts: the worker
// delivers them.
func newPublisher(rt *runtime) (*events.Publisher, error) {
	registry, err := eventRegistry()
	if err != nil {
		return nil, err
	}
	inserter, err := jobs.NewInserter(rt.pool, rt.logger)
	if err != nil {
		return nil, err
	}
	return events.NewPublisher(registry, inserter), nil
}
