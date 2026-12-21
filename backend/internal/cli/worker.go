package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/riverqueue/river"
	"github.com/spf13/cobra"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/jobs"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/migrate"
)

// workerConcurrency is how many jobs run at once. Media jobs will get their own queue of one (DESIGN §6).
const workerConcurrency = 4

func newWorkerCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "worker",
		Short: "Run background jobs: event delivery, and later media processing and exports",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			rt, closeRT, err := setup(cmd, "cs-playbook worker", false)
			if err != nil {
				return err
			}
			runner, err := startWorker(ctx, rt)
			if err != nil {
				closeRT()
				return err
			}
			rt.logger.Info("worker started", "concurrency", workerConcurrency)

			// The signal cancels ctx, which starts River's soft stop; after jobs.SoftStopTimeout River
			// cancels the jobs still running.
			<-ctx.Done()
			rt.logger.Info("worker stopping")
			select {
			case <-runner.Stopped():
				closeRT()
				return nil
			case <-time.After(jobs.SoftStopTimeout + 15*time.Second):
				// Jobs that ignore cancellation still hold connections, and closing the pool would wait
				// for them; exit instead.
				return errors.New("worker: jobs did not stop in time")
			}
		},
	}
}

func startWorker(ctx context.Context, rt *runtime) (*jobs.Client, error) {
	if err := migrate.RequireCurrent(ctx, rt.pool, rt.logger); err != nil {
		return nil, err
	}
	registry, err := eventRegistry()
	if err != nil {
		return nil, err
	}
	workers := river.NewWorkers()
	events.Register(workers, registry, rt.pool)
	runner, err := jobs.NewRunner(rt.pool, rt.logger, workers, workerConcurrency)
	if err != nil {
		return nil, err
	}
	if err := runner.Start(ctx); err != nil {
		return nil, fmt.Errorf("start worker: %w", err)
	}
	return runner, nil
}
