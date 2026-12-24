package postgres_test

import (
	"io"
	"log/slog"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/adapters/postgres"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/modules/spaces/domain"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/migrate"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/policy"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/testutil/pgtest"
	"github.com/Bl4ckspell7/cs-playbook/backend/migrations"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

// down takes pool's schema back to version, for what a later migration does with existing rows.
func down(t *testing.T, pool *pgxpool.Pool, version int64) {
	t.Helper()
	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(t.Context(), version); err != nil {
		t.Fatalf("back to version %d: %v", version, err)
	}
}

func up(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if err := migrate.Up(t.Context(), pool, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatal(err)
	}
}

// A team from before the roster gets its five places from the migration, and a personal space none.
func TestTheMigrationMakesRosters(t *testing.T) {
	pool := pgtest.New(t)
	down(t, pool, 8)
	var space uuid.UUID
	err := pool.QueryRow(t.Context(), `
		WITH a AS (INSERT INTO identity.account (username, display_name) VALUES ('kim', 'Kim') RETURNING id),
			p AS (INSERT INTO spaces.space (kind, personal_of) SELECT 'personal', id FROM a),
			s AS (INSERT INTO spaces.space (kind) VALUES ('team') RETURNING id)
		INSERT INTO spaces.team (space_id, name) SELECT id, 'Rotfuchs' FROM s RETURNING space_id`).Scan(&space)
	if err != nil {
		t.Fatal(err)
	}
	up(t, pool)

	places, err := postgres.New(pool, nil, nil).RosterOf(t.Context(), space)
	if err != nil || len(places) != domain.Places {
		t.Fatalf("places %+v, %v", places, err)
	}
	for i, p := range places {
		if p.Number != i+1 || p.Colour != domain.Colours[i] || p.Account != uuid.Nil || p.Name != "" || len(p.Roles) != 0 {
			t.Errorf("place %+v, want an empty one in %s", p, domain.Colours[i])
		}
	}
	var others int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM spaces.roster_place WHERE space_id <> $1", space).Scan(&others); err != nil || others != 0 {
		t.Errorf("%d places elsewhere, %v", others, err)
	}
}

// Accounts from before this module get their personal space from its migration.
func TestTheMigrationMakesPersonalSpaces(t *testing.T) {
	pool := pgtest.New(t)
	down(t, pool, 6)
	accounts := make([]uuid.UUID, 2)
	for i, name := range []string{"kim", "joey"} {
		err := pool.QueryRow(t.Context(),
			"INSERT INTO identity.account (username, display_name) VALUES ($1, $1) RETURNING id", name).Scan(&accounts[i])
		if err != nil {
			t.Fatal(err)
		}
	}
	up(t, pool)

	store := postgres.New(pool, nil, nil)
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
