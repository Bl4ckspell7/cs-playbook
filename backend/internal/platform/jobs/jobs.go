// Package jobs sets up River, the Postgres job queue behind the worker and the event outbox.
package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

// Schema is where River keeps its tables; migration 00001 creates it.
const Schema = "river"

// SoftStopTimeout is how long running jobs get to finish when the worker stops; after that their
// contexts are cancelled and River retries them later.
const SoftStopTimeout = 30 * time.Second

// Client is the River client type used throughout the app.
type Client = river.Client[pgx.Tx]

// NewInserter returns a client that only inserts jobs, for processes that don't run them.
func NewInserter(pool *pgxpool.Pool, logger *slog.Logger) (*Client, error) {
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{Logger: logger, Schema: Schema})
	if err != nil {
		return nil, fmt.Errorf("river insert client: %w", err)
	}
	return client, nil
}

// NewRunner returns a client that works jobs from the default queue with up to maxWorkers at once.
func NewRunner(pool *pgxpool.Pool, logger *slog.Logger, workers *river.Workers, maxWorkers int) (*Client, error) {
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Logger:          logger,
		Schema:          Schema,
		Queues:          map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: maxWorkers}},
		Workers:         workers,
		SoftStopTimeout: SoftStopTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("river client: %w", err)
	}
	return client, nil
}

func newMigrator(pool *pgxpool.Pool, logger *slog.Logger) (*rivermigrate.Migrator[pgx.Tx], error) {
	m, err := rivermigrate.New(riverpgxv5.New(pool), &rivermigrate.Config{Logger: logger, Schema: Schema})
	if err != nil {
		return nil, fmt.Errorf("river migrator: %w", err)
	}
	return m, nil
}

// Migrate applies River's pending migrations.
func Migrate(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) error {
	m, err := newMigrator(pool, logger)
	if err != nil {
		return err
	}
	if _, err := m.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("river migrations: %w", err)
	}
	return nil
}

// Pending reports why River's schema is not current, or nothing when it is.
func Pending(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) ([]string, error) {
	m, err := newMigrator(pool, logger)
	if err != nil {
		return nil, err
	}
	res, err := m.Validate(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("check river migrations: %w", err)
	}
	return res.Messages, nil
}
