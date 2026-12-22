// Package events is the outbox. A use case records its domain events in the same transaction as the
// change itself; each subscriber that wants an event then gets it in its own River job, worked by the
// worker process, or right away inside that transaction. Rows stay in events.outbox as the event log.
package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/Bl4ckspell7/cs-playbook/backend/internal/events/eventsdb"
	"github.com/Bl4ckspell7/cs-playbook/backend/internal/platform/jobs"
)

// Event is what a use case publishes.
type Event struct {
	Type    string
	Payload any // stored as JSON
}

// Delivered is an event as a subscriber receives it.
type Delivered struct {
	ID        uuid.UUID
	Type      string
	Payload   json.RawMessage
	CreatedAt time.Time
}

// Subscriber reacts to events of the listed types, with either Handle or Within.
type Subscriber struct {
	Name  string
	Types []string
	// Handle runs in the worker, after the change is committed. It can run more than once for the same
	// event, for example when the worker dies halfway through, so it must be idempotent.
	Handle func(ctx context.Context, e Delivered) error
	// Within runs inside the publishing transaction, for what must exist as soon as the change does.
	// Its error undoes the change, so it does nothing slow and nothing outside the database.
	Within func(ctx context.Context, tx pgx.Tx, e Delivered) error
}

// Registry knows every subscriber. The publishing and the working process must build it from the same
// list: an event only reaches the subscribers registered when it was published.
type Registry struct {
	byName map[string]Subscriber
	byType map[string][]string
}

// NewRegistry checks the subscribers and indexes them by name and event type.
func NewRegistry(subs ...Subscriber) (*Registry, error) {
	r := &Registry{byName: map[string]Subscriber{}, byType: map[string][]string{}}
	for _, s := range subs {
		switch {
		case s.Name == "":
			return nil, errors.New("events: subscriber without a name")
		case (s.Handle == nil) == (s.Within == nil):
			return nil, fmt.Errorf("events: subscriber %q needs either Handle or Within", s.Name)
		case len(s.Types) == 0:
			return nil, fmt.Errorf("events: subscriber %q lists no event types", s.Name)
		}
		if _, dup := r.byName[s.Name]; dup {
			return nil, fmt.Errorf("events: two subscribers named %q", s.Name)
		}
		r.byName[s.Name] = s
		for _, t := range s.Types {
			if !slices.Contains(r.byType[t], s.Name) {
				r.byType[t] = append(r.byType[t], s.Name)
			}
		}
	}
	return r, nil
}

// Publisher writes events into the outbox.
type Publisher struct {
	registry *Registry
	jobs     *jobs.Client
}

// NewPublisher returns a publisher that queues deliveries through client, which may be insert-only.
func NewPublisher(registry *Registry, client *jobs.Client) *Publisher {
	return &Publisher{registry: registry, jobs: client}
}

// Publish records e in tx, runs the interested Within subscribers, and queues one delivery for each of
// the others, all in the same transaction: a rolled-back change publishes nothing.
func (p *Publisher) Publish(ctx context.Context, tx pgx.Tx, e Event) (uuid.UUID, error) {
	if e.Type == "" {
		return uuid.Nil, errors.New("events: event without a type")
	}
	payload, err := json.Marshal(e.Payload)
	if err != nil {
		return uuid.Nil, fmt.Errorf("events: encode %s payload: %w", e.Type, err)
	}
	if string(payload) == "null" { // no payload, typed nils included
		payload = json.RawMessage("{}")
	}
	row, err := eventsdb.New(tx).InsertEvent(ctx, eventsdb.InsertEventParams{Type: e.Type, Payload: payload})
	if err != nil {
		return uuid.Nil, fmt.Errorf("events: insert %s: %w", e.Type, err)
	}

	var deliveries []river.InsertManyParams
	for _, name := range p.registry.byType[e.Type] {
		sub := p.registry.byName[name]
		if sub.Within == nil {
			deliveries = append(deliveries, river.InsertManyParams{Args: DeliverArgs{Subscriber: name, EventID: row.ID}})
			continue
		}
		if err := sub.Within(ctx, tx, Delivered{ID: row.ID, Type: e.Type, Payload: payload, CreatedAt: row.CreatedAt}); err != nil {
			return uuid.Nil, fmt.Errorf("events: %s on %s: %w", name, e.Type, err)
		}
	}
	if len(deliveries) == 0 {
		return row.ID, nil
	}
	if _, err := p.jobs.InsertManyTx(ctx, tx, deliveries); err != nil {
		return uuid.Nil, fmt.Errorf("events: queue %s deliveries: %w", e.Type, err)
	}
	return row.ID, nil
}

// DeliverArgs is the job that hands one event to one subscriber.
type DeliverArgs struct {
	Subscriber string    `json:"subscriber"`
	EventID    uuid.UUID `json:"event_id"`
}

// Kind names the job in River.
func (DeliverArgs) Kind() string { return "events.deliver" }

// DeliverWorker works DeliverArgs jobs.
type DeliverWorker struct {
	river.WorkerDefaults[DeliverArgs]
	registry *Registry
	db       eventsdb.DBTX
}

// NewDeliverWorker returns the worker that delivers events to the subscribers in registry.
func NewDeliverWorker(registry *Registry, db eventsdb.DBTX) *DeliverWorker {
	return &DeliverWorker{registry: registry, db: db}
}

// Register adds the delivery worker to workers.
func Register(workers *river.Workers, registry *Registry, db eventsdb.DBTX) {
	river.AddWorker(workers, NewDeliverWorker(registry, db))
}

// Work loads the event and calls the subscriber. An event that no longer exists cancels the job.
func (w *DeliverWorker) Work(ctx context.Context, job *river.Job[DeliverArgs]) error {
	sub, ok := w.registry.byName[job.Args.Subscriber]
	if !ok || sub.Handle == nil {
		// During an upgrade a new serve can publish to a subscriber the old worker doesn't know yet.
		// A plain error makes River retry with backoff until the new worker runs it.
		return fmt.Errorf("events: no subscriber named %q in this worker", job.Args.Subscriber)
	}
	row, err := eventsdb.New(w.db).GetEvent(ctx, job.Args.EventID)
	if errors.Is(err, pgx.ErrNoRows) {
		return river.JobCancel(fmt.Errorf("events: event %s is gone", job.Args.EventID))
	}
	if err != nil {
		return fmt.Errorf("events: load event %s: %w", job.Args.EventID, err)
	}
	return sub.Handle(ctx, Delivered{ID: row.ID, Type: row.Type, Payload: row.Payload, CreatedAt: row.CreatedAt})
}
