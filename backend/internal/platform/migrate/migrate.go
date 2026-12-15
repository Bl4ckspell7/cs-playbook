// Package migrate applies the schema: the app's goose migrations first, then River's own.
package migrate

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/jobs"
	"github.com/Bl4ckspell7/cs-playbook/backend/migrations"
)

// lockKey is the advisory lock that keeps two migrate runs (say a restarted unit and a manual run)
// from applying the same migration twice.
const lockKey int64 = 0x63735f706c6179 // "cs_play"

// Up applies every pending migration.
func Up(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) (err error) {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire connection for the migration lock: %w", err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", lockKey); err != nil {
		return fmt.Errorf("take the migration lock: %w", err)
	}
	defer func() {
		// The lock goes with the session anyway; unlock explicitly so a pooled connection doesn't keep it.
		if _, unlockErr := conn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", lockKey); unlockErr != nil {
			err = errors.Join(err, fmt.Errorf("release the migration lock: %w", unlockErr))
		}
	}()

	provider, closeDB, err := newProvider(pool)
	if err != nil {
		return err
	}
	defer closeDB()
	results, err := provider.Up(ctx)
	if partial, ok := errors.AsType[*goose.PartialError](err); ok {
		results = partial.Applied // committed before the failing one
	}
	for _, r := range results {
		logger.Info("migration applied", "version", r.Source.Version, "file", r.Source.Path, "duration", r.Duration)
	}
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return jobs.Migrate(ctx, pool, logger)
}

// Pending lists what is missing from the database schema; empty means it is current. It only reads.
func Pending(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) ([]string, error) {
	all, err := Status(ctx, pool)
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, s := range all {
		if s.State == goose.StatePending {
			missing = append(missing, "migration "+s.Source.Path+" is not applied")
		}
	}
	if len(missing) > 0 {
		// River's schema may not exist yet, so its check would fail rather than report.
		return missing, nil
	}
	return jobs.Pending(ctx, pool, logger)
}

// Status describes each app migration and whether it is applied. It only reads: goose's own Status
// would create its version table on a fresh database, which a least-privilege role can't do.
func Status(ctx context.Context, pool *pgxpool.Pool) ([]*goose.MigrationStatus, error) {
	provider, closeDB, err := newProvider(pool)
	if err != nil {
		return nil, err
	}
	defer closeDB()

	var tracked bool
	if err := pool.QueryRow(ctx, "SELECT to_regclass('goose_db_version') IS NOT NULL").Scan(&tracked); err != nil {
		return nil, fmt.Errorf("look for the migration table: %w", err)
	}
	if !tracked {
		var all []*goose.MigrationStatus
		for _, src := range provider.ListSources() {
			all = append(all, &goose.MigrationStatus{Source: src, State: goose.StatePending})
		}
		return all, nil
	}
	all, err := provider.Status(ctx)
	if err != nil {
		return nil, fmt.Errorf("read migration status: %w", err)
	}
	return all, nil
}

// RequireCurrent fails when the schema is behind, so serve and worker never run against an old schema.
func RequireCurrent(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) error {
	missing, err := Pending(ctx, pool, logger)
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		return fmt.Errorf("the database schema is behind, run `cs-playbook migrate up` first: %s", strings.Join(missing, "; "))
	}
	return nil
}

func newProvider(pool *pgxpool.Pool) (*goose.Provider, func(), error) {
	db := stdlib.OpenDBFromPool(pool)
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		_ = db.Close()
		return nil, nil, fmt.Errorf("load migrations: %w", err)
	}
	return provider, func() { _ = db.Close() }, nil
}
