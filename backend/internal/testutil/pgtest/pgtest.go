// Package pgtest gives integration tests a real, migrated Postgres: one container per test binary and
// one fresh database per test, cloned from a template that ran every migration once.
//
// Use it from TestMain:
//
//	func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }
//
// With -short no container starts and tests calling New are skipped. testcontainers finds the engine
// through DOCKER_HOST; for podman that is its API socket, which `make test` sets.
package pgtest

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/db"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/migrate"
)

// Image is the Postgres the tests run against; keep it equal to deploy/compose.dev.yml.
//
// renovate: datasource=docker depName=docker.io/library/postgres
const Image = "docker.io/library/postgres:19.0-alpine@sha256:5ff02674c0b20dbb699e58729e56619dec69c9f3f691f303b629c0326f552c89"

// Label marks the containers this package starts, so `make test-clean` can remove leftovers.
const Label = "cs-playbook.test"

const templateDB = "csp_template"

var (
	mu       sync.Mutex
	admin    *pgxpool.Pool // the container's maintenance database
	adminURL *url.URL
	counter  int
)

// Main starts the container, migrates the template database, runs the tests and removes the container.
func Main(m *testing.M) int {
	flag.Parse()
	if testing.Short() {
		return m.Run()
	}
	// Ryuk, testcontainers' cleanup sidecar, ships an image we can't pin by digest; the deferred
	// Terminate below removes the container instead.
	if err := os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true"); err != nil {
		return fail(err)
	}

	ctx := context.Background()
	ctr, err := postgres.Run(ctx, Image,
		postgres.BasicWaitStrategies(),
		testcontainers.WithLabels(map[string]string{Label: "true"}),
	)
	if ctr != nil {
		defer func() { _ = ctr.Terminate(context.Background()) }()
	}
	if err != nil {
		return fail(fmt.Errorf("start %s (is the container engine running? `make test` points podman's socket at testcontainers): %w", Image, err))
	}

	conn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return fail(err)
	}
	if adminURL, err = url.Parse(conn); err != nil {
		return fail(err)
	}
	if admin, err = db.Open(ctx, conn, "pgtest"); err != nil {
		return fail(err)
	}
	defer admin.Close()
	if err := prepareTemplate(ctx); err != nil {
		return fail(err)
	}
	return m.Run()
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, "pgtest:", err)
	return 1
}

func prepareTemplate(ctx context.Context) error {
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{templateDB}.Sanitize()); err != nil {
		return fmt.Errorf("create template database: %w", err)
	}
	pool, err := db.Open(ctx, urlFor(templateDB), "pgtest")
	if err != nil {
		return err
	}
	// Nothing may stay connected to a template while databases are cloned from it.
	defer pool.Close()
	if err := migrate.Up(ctx, pool, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		return fmt.Errorf("migrate template database: %w", err)
	}
	return nil
}

// New returns a pool on a fresh, fully migrated database of its own, dropped when the test ends.
func New(t testing.TB) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		t.Skip("needs Postgres in Docker; runs without -short")
	}
	if admin == nil {
		t.Fatal("pgtest: the package's TestMain must call pgtest.Main")
	}

	mu.Lock()
	counter++
	name := fmt.Sprintf("test_%d", counter)
	_, err := admin.Exec(t.Context(),
		"CREATE DATABASE "+pgx.Identifier{name}.Sanitize()+" TEMPLATE "+pgx.Identifier{templateDB}.Sanitize())
	mu.Unlock()
	if err != nil {
		t.Fatalf("pgtest: create database: %v", err)
	}

	pool, err := db.Open(t.Context(), urlFor(name), "pgtest")
	if err != nil {
		t.Fatalf("pgtest: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		// t.Context is already cancelled when cleanups run.
		if _, err := admin.Exec(context.Background(),
			"DROP DATABASE "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)"); err != nil {
			t.Errorf("pgtest: drop database: %v", err)
		}
	})
	return pool
}

func urlFor(database string) string {
	u := *adminURL
	u.Path = "/" + database
	return u.String()
}
