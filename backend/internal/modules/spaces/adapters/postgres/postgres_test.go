package postgres_test

import (
	"io"
	"log/slog"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/migrate"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/testutil/pgtest"
	"github.com/Bl4ckspell7/cs-playbook/backend/migrations"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

// Accounts from before this module get their personal space from its migration.
func TestTheMigrationMakesPersonalSpaces(t *testing.T) {
	pool := pgtest.New(t)
	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(t.Context(), 6); err != nil {
		t.Fatalf("back to before the module: %v", err)
	}
	accounts := make([]uuid.UUID, 2)
	for i, name := range []string{"kim", "joey"} {
		err := pool.QueryRow(t.Context(),
			"INSERT INTO identity.account (username, display_name) VALUES ($1, $1) RETURNING id", name).Scan(&accounts[i])
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := migrate.Up(t.Context(), pool, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}

	store := postgres.New(pool, nil)
	for _, account := range accounts {
		space, err := store.PersonalSpace(t.Context(), account)
		if err != nil {
			t.Fatalf("personal space: %v", err)
		}
		if role, err := store.Role(t.Context(), space, account); err != nil || role != policy.Owner {
			t.Errorf("role %q, %v; want owner", role, err)
		}
	}
}
