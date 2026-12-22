package events_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/jobs"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/testutil/pgtest"
)

func TestMain(m *testing.M) { os.Exit(pgtest.Main(m)) }

func discard() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func noop(context.Context, events.Delivered) error { return nil }

func noopWithin(context.Context, pgx.Tx, events.Delivered) error { return nil }

func TestNewRegistryRejectsBadSubscribers(t *testing.T) {
	tests := map[string][]events.Subscriber{
		"no name":         {{Types: []string{"x"}, Handle: noop}},
		"no handle":       {{Name: "a", Types: []string{"x"}}},
		"both handles":    {{Name: "a", Types: []string{"x"}, Handle: noop, Within: noopWithin}},
		"no types":        {{Name: "a", Handle: noop}},
		"duplicate names": {{Name: "a", Types: []string{"x"}, Handle: noop}, {Name: "a", Types: []string{"y"}, Handle: noop}},
	}
	for name, subs := range tests {
		if _, err := events.NewRegistry(subs...); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func countJobs(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM river.river_job").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func countEvents(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM events.outbox").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPublishDeliversToEachInterestedSubscriber(t *testing.T) {
	pool := pgtest.New(t)
	got := make(chan events.Delivered, 4)
	record := func(_ context.Context, e events.Delivered) error { got <- e; return nil }
	registry, err := events.NewRegistry(
		events.Subscriber{Name: "feed", Types: []string{"member.joined"}, Handle: record},
		events.Subscriber{Name: "search", Types: []string{"lineup.saved"}, Handle: record},
	)
	if err != nil {
		t.Fatal(err)
	}

	workers := river.NewWorkers()
	events.Register(workers, registry, pool)
	runner, err := jobs.NewRunner(pool, discard(), workers, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := runner.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runner.Stop(context.Background()) })

	inserter, err := jobs.NewInserter(pool, discard())
	if err != nil {
		t.Fatal(err)
	}
	publisher := events.NewPublisher(registry, inserter)
	var id uuid.UUID
	err = pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		id, err = publisher.Publish(t.Context(), tx, events.Event{Type: "member.joined", Payload: map[string]string{"user": "kesh"}})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	select {
	case e := <-got:
		var payload map[string]string
		if err := json.Unmarshal(e.Payload, &payload); err != nil {
			t.Fatal(err)
		}
		if e.ID != id || e.Type != "member.joined" || payload["user"] != "kesh" || e.CreatedAt.IsZero() {
			t.Errorf("delivered %+v (payload %v), published %s", e, payload, id)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("event was not delivered")
	}
	select {
	case e := <-got:
		t.Errorf("unexpected second delivery: %+v", e)
	case <-time.After(500 * time.Millisecond):
	}
	if n := countJobs(t, pool); n != 1 {
		t.Errorf("%d jobs queued, want 1 (only one subscriber wants member.joined)", n)
	}
}

func TestPublishIsPartOfTheTransaction(t *testing.T) {
	pool := pgtest.New(t)
	registry, err := events.NewRegistry(events.Subscriber{Name: "feed", Types: []string{"x"}, Handle: noop})
	if err != nil {
		t.Fatal(err)
	}
	inserter, err := jobs.NewInserter(pool, discard())
	if err != nil {
		t.Fatal(err)
	}
	publisher := events.NewPublisher(registry, inserter)

	rollback := errors.New("the use case failed")
	err = pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		if _, err := publisher.Publish(t.Context(), tx, events.Event{Type: "x"}); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("got %v", err)
	}
	if n, m := countEvents(t, pool), countJobs(t, pool); n != 0 || m != 0 {
		t.Fatalf("rolled-back publish left %d events and %d jobs", n, m)
	}

	err = pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		_, err := publisher.Publish(t.Context(), tx, events.Event{Type: "nobody.listens"})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if n, m := countEvents(t, pool), countJobs(t, pool); n != 1 || m != 0 {
		t.Fatalf("event without subscribers: %d events, %d jobs; want 1 and 0", n, m)
	}
}

// A Within subscriber works in the publisher's transaction: it sees the change, no job is queued for
// it, and its error undoes the change, the event and the other subscribers' jobs.
func TestWithinRunsInTheTransaction(t *testing.T) {
	pool := pgtest.New(t)
	if _, err := pool.Exec(t.Context(), "CREATE TABLE note (text text)"); err != nil {
		t.Fatal(err)
	}
	notes := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM note").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	var got []events.Delivered
	var fail error
	registry, err := events.NewRegistry(
		events.Subscriber{Name: "feed", Types: []string{"x"}, Handle: noop},
		events.Subscriber{Name: "echo", Types: []string{"x"}, Within: func(ctx context.Context, tx pgx.Tx, e events.Delivered) error {
			got = append(got, e)
			if _, err := tx.Exec(ctx, "INSERT INTO note SELECT text || ' echoed' FROM note"); err != nil {
				return err
			}
			return fail
		}},
	)
	if err != nil {
		t.Fatal(err)
	}
	inserter, err := jobs.NewInserter(pool, discard())
	if err != nil {
		t.Fatal(err)
	}
	publisher := events.NewPublisher(registry, inserter)
	var id uuid.UUID
	publish := func() error {
		return pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(t.Context(), "INSERT INTO note VALUES ('hello')"); err != nil {
				return err
			}
			id, err = publisher.Publish(t.Context(), tx, events.Event{Type: "x", Payload: map[string]int{"n": 1}})
			return err
		})
	}

	fail = errors.New("no room")
	if err := publish(); !errors.Is(err, fail) {
		t.Fatalf("got %v, want the subscriber's error", err)
	}
	if n, e, j := notes(), countEvents(t, pool), countJobs(t, pool); n != 0 || e != 0 || j != 0 {
		t.Fatalf("the failed change left %d notes, %d events and %d jobs", n, e, j)
	}

	fail, got = nil, nil
	if err := publish(); err != nil {
		t.Fatal(err)
	}
	if n, e, j := notes(), countEvents(t, pool), countJobs(t, pool); n != 2 || e != 1 || j != 1 {
		t.Errorf("%d notes, %d events, %d jobs; want 2, 1 and 1 (the worker's subscriber)", n, e, j)
	}
	if len(got) != 1 || got[0].ID != id || got[0].Type != "x" || string(got[0].Payload) != `{"n":1}` || got[0].CreatedAt.IsZero() {
		t.Errorf("Within got %+v for event %s", got, id)
	}
}

func TestWorkCancelsOnlyWhatCanNeverSucceed(t *testing.T) {
	pool := pgtest.New(t)
	registry, err := events.NewRegistry(
		events.Subscriber{Name: "feed", Types: []string{"x"}, Handle: noop},
		events.Subscriber{Name: "echo", Types: []string{"x"}, Within: noopWithin},
	)
	if err != nil {
		t.Fatal(err)
	}
	w := events.NewDeliverWorker(registry, pool)
	work := func(args events.DeliverArgs) error {
		return w.Work(t.Context(), &river.Job[events.DeliverArgs]{JobRow: &rivertype.JobRow{}, Args: args})
	}

	// The event is gone: nothing can ever deliver it.
	err = work(events.DeliverArgs{Subscriber: "feed", EventID: uuid.New()})
	if _, ok := errors.AsType[*river.JobCancelError](err); !ok {
		t.Errorf("unknown event: got %v, want a cancel", err)
	}
	// An older worker may not know a new subscriber yet: retry, don't cancel.
	err = work(events.DeliverArgs{Subscriber: "search", EventID: uuid.New()})
	if _, ok := errors.AsType[*river.JobCancelError](err); err == nil || ok {
		t.Errorf("unknown subscriber: got %v, want a plain error that River retries", err)
	}
	// Nor may it know yet that a subscriber moved from Within to the worker.
	err = work(events.DeliverArgs{Subscriber: "echo", EventID: uuid.New()})
	if _, ok := errors.AsType[*river.JobCancelError](err); err == nil || ok {
		t.Errorf("a Within subscriber: got %v, want a plain error that River retries", err)
	}
}

func TestPublishStoresMissingPayloadsAsEmptyObject(t *testing.T) {
	pool := pgtest.New(t)
	registry, err := events.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	inserter, err := jobs.NewInserter(pool, discard())
	if err != nil {
		t.Fatal(err)
	}
	publisher := events.NewPublisher(registry, inserter)

	var nilMap map[string]string
	for _, payload := range []any{nil, nilMap, (*struct{})(nil)} {
		err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			_, err := publisher.Publish(t.Context(), tx, events.Event{Type: "x", Payload: payload})
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	var odd int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM events.outbox WHERE payload <> '{}'").Scan(&odd); err != nil {
		t.Fatal(err)
	}
	if odd != 0 {
		t.Errorf("%d payloads stored as something other than {}", odd)
	}
}
