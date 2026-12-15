package migrate_test

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/migrate"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/testutil/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

func discard() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// pgtest's template already ran Up once; running it again must change nothing.
func TestUpIsIdempotentAndLeavesNothingPending(t *testing.T) {
	pool := pgtest.New(t)
	if err := migrate.Up(t.Context(), pool, discard()); err != nil {
		t.Fatalf("second Up: %v", err)
	}
	missing, err := migrate.Pending(t.Context(), pool, discard())
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) > 0 {
		t.Fatalf("pending after Up: %v", missing)
	}
	if err := migrate.RequireCurrent(t.Context(), pool, discard()); err != nil {
		t.Fatal(err)
	}

	statuses, err := migrate.Status(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) == 0 {
		t.Fatal("no migrations found")
	}
	for _, s := range statuses {
		if s.State != goose.StateApplied {
			t.Errorf("%s: state %s", s.Source.Path, s.State)
		}
	}
}

// A database nobody migrated must be reported as behind, not crash the check.
func TestEmptyDatabaseIsBehind(t *testing.T) {
	pool := pgtest.New(t)
	for _, schema := range []string{"events", "river"} {
		if _, err := pool.Exec(t.Context(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(t.Context(), "DROP TABLE goose_db_version"); err != nil {
		t.Fatal(err)
	}

	if err := migrate.RequireCurrent(t.Context(), pool, discard()); err == nil {
		t.Fatal("RequireCurrent passed on an empty database")
	}
	var created bool
	if err := pool.QueryRow(t.Context(), "SELECT to_regclass('goose_db_version') IS NOT NULL").Scan(&created); err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("the read-only check created goose_db_version")
	}
	if err := migrate.Up(t.Context(), pool, discard()); err != nil {
		t.Fatalf("Up on an empty database: %v", err)
	}
	if err := migrate.RequireCurrent(t.Context(), pool, discard()); err != nil {
		t.Fatalf("after Up: %v", err)
	}
}

// A pool of one connection must not deadlock between the migration lock and the migrations.
func TestUpWithASingleConnectionPool(t *testing.T) {
	cfg := pgtest.New(t).Config()
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if err := migrate.Up(ctx, pool, discard()); err != nil {
		t.Fatalf("Up with MaxConns=1: %v", err)
	}
}

func TestPostgresVersion(t *testing.T) {
	pool := pgtest.New(t)
	var version int
	if err := pool.QueryRow(t.Context(), "SELECT current_setting('server_version_num')::int").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version < 190000 {
		t.Fatalf("tests run against Postgres %d, want 19", version)
	}
}
