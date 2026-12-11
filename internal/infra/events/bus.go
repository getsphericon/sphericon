package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/oklog/ulid/v2"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
)

// Publisher publishes a typed domain event. The implementation handed to Bus.WithinTx writes in
// the same transaction as the state change: the Event's row and its consumers' jobs, so the event
// is published iff the state commits.
type Publisher interface {
	Publish(_ context.Context, ev DomainEvent) error
}

// Bus is the producer-side entry point. It owns the database pool and opens a transaction per
// WithinTx call that carries the ent writes, the Event rows and the event jobs.
type Bus struct {
	db    *sql.DB
	hooks []ent.Hook
	// inters are the interceptors of every transaction client (Intercept).
	inters []ent.Interceptor
	jobs   JobQueue
	// consumers are the consumers every Publish inserts jobs for (UseConsumers).
	consumers   []Consumer
	subscribers []Subscriber
	// stored run for every Event newly stored, once its transaction committed (OnStored).
	stored []func(context.Context, DomainEvent)

	// newTxClient builds the ent client bound to a transaction, with the hooks every such client
	// carries (the wiring's internal/app/entclient, Clients.NewTx).
	newTxClient func(dialect.Driver) *ent.Client
	// now is the Instance clock an envelope is stamped by.
	now func() time.Time

	activityDestination ActivityDestination
	activityContact     func(context.Context, *ent.Client, *ent.Scoped, int64) (int64, error)
}

// New builds a Bus over the application's database pool. newTxClient builds the ent client of
// each transaction the bus opens; the wiring passes the one that carries the application's hooks.
// now is the Instance clock (app.Clock) that dates an envelope: when it is recorded, and when it
// occurred unless the event says.
func New(pool *sql.DB, newTxClient func(dialect.Driver) *ent.Client, now func() time.Time) *Bus {
	return &Bus{db: pool, newTxClient: newTxClient, now: now}
}

// Use registers ent hooks on the transaction client of every later WithinTx, the way
// Client.Use does for a long-lived client: for a test that injects a fault into a transaction
// the bus opens itself. The application's hooks are not registered here: the client newTxClient
// builds carries them (internal/app/entclient). Register before the bus is shared with
// concurrent callers.
func (b *Bus) Use(hooks ...ent.Hook) {
	b.hooks = append(b.hooks, hooks...)
}

// Intercept registers ent query interceptors on the transaction client of every later WithinTx, as
// Use does hooks: for a test that injects a fault into a read of a transaction the bus opens itself.
// Register before the bus is shared with concurrent callers.
func (b *Bus) Intercept(inters ...ent.Interceptor) {
	b.inters = append(b.inters, inters...)
}

// OnStored registers what runs for every Event newly stored, once the transaction that stored
// it committed: neither a repeat nor a rolled-back Event reaches it. It runs in the publisher's
// context, uncancelled, and cannot fail the publish, which is already committed. Register at
// composition time, before the bus is shared with concurrent callers.
func (b *Bus) OnStored(fs ...func(context.Context, DomainEvent)) {
	b.stored = append(b.stored, fs...)
}

// WithinTx runs fn inside a single SQL transaction. The *ent.Client handed to fn is bound to
// that transaction, and so is the Publisher: what an event published via pub writes, its Event
// row and its consumers' jobs, joins the transaction. The tx commits iff fn returns nil, so state
// and events commit (or roll back) together. Right before it commits, the transaction runs the
// work its writes registered with ent.Client.BeforeCommit, and a failure of it rolls it back.
//
// In tests this rides go-txdb's savepoint nesting, so the commit here is a
// RELEASE SAVEPOINT contained by the per-test rollback.
func (b *Bus) WithinTx(ctx context.Context, fn func(tx *ent.Client, pub Publisher) error) error {
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error { return fn(tx, pub) })
}

// Publish publishes ev in a transaction of its own, for a request that changes no state of its
// own and only asks for something to happen: a password reset, a verification link sent again.
// A change of state publishes its event in the transaction of the change instead (WithinTx and
// its scoped variants), so the event exists iff the change commits.
func (b *Bus) Publish(ctx context.Context, ev DomainEvent) error {
	return b.WithinTx(ctx, func(_ *ent.Client, pub Publisher) error { return pub.Publish(ctx, ev) })
}

// within is WithinTx over the concrete transaction publisher, which also implements
// QueuePurger (see WithinScopedPurgeTx).
func (b *Bus) within(ctx context.Context, fn func(tx *ent.Client, pub *txPublisher) error) (err error) {
	sqlTx, err := b.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = sqlTx.Rollback()
			panic(p)
		}
	}()

	// ent client bound to the *sql.Tx the event jobs are inserted on.
	drv := newTxDriver(sqlTx)
	txClient := b.newTxClient(drv)
	txClient.Use(b.hooks...)
	txClient.Intercept(b.inters...)

	pub := &txPublisher{bus: b, tx: sqlTx, client: txClient}
	drv.pub = pub
	err = fn(txClient, pub)
	if err == nil {
		err = pub.failed
	}
	if err == nil {
		err = drv.runPreCommit(ctx)
	}
	if err != nil {
		_ = sqlTx.Rollback()
		return err
	}
	if err := sqlTx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	for _, f := range pub.committed {
		f()
	}
	return nil
}

// newTxDriver builds an ent driver that runs on an already-open *sql.Tx. ent's
// default driver opens a real nested transaction for multi-statement mutations
// (UpdateNode etc.) by calling BeginTx on the underlying *sql.DB — which panics
// when the connection is a *sql.Tx. This driver instead returns a no-op nested
// transaction that reuses the same tx; the real commit/rollback is owned by
// Bus.WithinTx, which rolls the whole tx back on any error. (Canonical ent
// "bring-your-own-transaction" pattern.)
func newTxDriver(tx *sql.Tx) *txDriver {
	return &txDriver{conn: entsql.Conn{ExecQuerier: tx}}
}

type txDriver struct {
	conn entsql.Conn

	mu sync.Mutex
	// preCommit is the work registered by BeforeCommit, in order, and byKey the same work by key.
	preCommit []ent.PreCommit
	byKey     map[any]ent.PreCommit
	// pub is the publisher of the transaction, which PublishIn and EnqueueIn recover from a client
	// bound to it.
	pub *txPublisher
}

// BeforeCommit registers what mk makes to run right before the transaction commits, unless work
// is registered under key already, and returns the work under key (ent.PreCommitter).
func (d *txDriver) BeforeCommit(key any, mk func() ent.PreCommit) ent.PreCommit {
	d.mu.Lock()
	defer d.mu.Unlock()
	if w, ok := d.byKey[key]; ok {
		return w
	}
	if d.byKey == nil {
		d.byKey = map[any]ent.PreCommit{}
	}
	w := mk()
	d.byKey[key] = w
	d.preCommit = append(d.preCommit, w)
	return w
}

// runPreCommit runs the registered work in order, including what the work itself registers; the
// first error stops it and the transaction rolls back.
func (d *txDriver) runPreCommit(ctx context.Context) error {
	for i := 0; ; i++ {
		d.mu.Lock()
		if i >= len(d.preCommit) {
			d.mu.Unlock()
			return nil
		}
		w := d.preCommit[i]
		d.mu.Unlock()
		if err := w.Run(ctx); err != nil {
			return fmt.Errorf("before commit: %w", err)
		}
	}
}

func (d *txDriver) Exec(ctx context.Context, query string, args, v any) error {
	return d.conn.Exec(ctx, query, args, v)
}
func (d *txDriver) Query(ctx context.Context, query string, args, v any) error {
	return d.conn.Query(ctx, query, args, v)
}

// ExecContext lets the client's raw ExecContext (ent's sql/execquery) run on the
// transaction, as internal/domain/identity/workspacefeed needs.
func (d *txDriver) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	// raw sql: forwards the caller's statement to the transaction unchanged; it adds none of its own.
	return d.conn.ExecContext(ctx, query, args...)
}
func (d *txDriver) Tx(context.Context) (dialect.Tx, error) { return nopTx{d.conn}, nil }
func (d *txDriver) BeginTx(context.Context, *entsql.TxOptions) (dialect.Tx, error) {
	return nopTx{d.conn}, nil
}

// TxBound marks the driver as bound to the bus's transaction (ent.TxBound), so a write that may be
// refused runs under a savepoint of it (ent.Client.Savepoint, ADR 0106).
func (*txDriver) TxBound() {}

func (*txDriver) Close() error    { return nil }
func (*txDriver) Dialect() string { return dialect.Postgres }

// nopTx is a transaction that reuses the borrowed connection; commit/rollback
// are no-ops because Bus.WithinTx owns the real transaction boundary.
type nopTx struct {
	entsql.Conn
}

func (nopTx) Commit() error   { return nil }
func (nopTx) Rollback() error { return nil }

// txPublisher stamps a DomainEvent's Envelope and writes what publishing it means, all on tx,
// with the consumers, subscribers, job queue and clock of its bus.
type txPublisher struct {
	bus *Bus
	tx  *sql.Tx
	// client is the ent client bound to tx, which the Event rows are written with.
	client *ent.Client
	failed error
	// committed runs once tx has committed, in order.
	committed []func()
	// purging marks the transaction of an Erasure (WithinScopedPurgeTx), the one PurgeJobsIn
	// purges in.
	purging bool
}

// Publish claims an external identity, writes the optional Event row, runs mandatory reactions
// and queues asynchronous consumers in one transaction. A duplicate reaches neither kind of
// handler. Any publication error prevents the transaction from committing, even if the caller
// ignores the returned error.
func (p *txPublisher) Publish(ctx context.Context, ev DomainEvent) error {
	return p.publish(ctx, ev, false)
}

// publish is Publish; reserved says the Event's external identity is claimed already
// (ReserveAndPublishIn), so it is not claimed again and a taken Event row is a conflict.
func (p *txPublisher) publish(ctx context.Context, ev DomainEvent, reserved bool) (err error) {
	defer func() {
		if err != nil {
			p.failed = err
		}
	}()
	data, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	recorded := p.bus.now().UTC()
	projection, projected := ProjectionOf(ev)
	occurred := projection.OccurredAt
	if observation, ok := ev.(observed); ok {
		occurred = observation.ObservationTime()
	}
	if occurred.IsZero() {
		occurred = recorded
	}
	// The envelope id is always a fresh ULID. An event with a natural upstream id supplies a
	// DedupKey besides, which its Event row is stored under (source_id), so a redelivery is
	// told from a new event.
	var dedupKey string
	if idv, ok := ev.(identifiable); ok {
		dedupKey = idv.EventID()
	}
	env := Envelope{
		ID:          ulid.Make().String(),
		Name:        ev.EventName(),
		Version:     ev.EventVersion(),
		WorkspaceID: workspaceOf(ev),
		OccurredAt:  occurred,
		RecordedAt:  recorded,
		Data:        data,
		DedupKey:    dedupKey,
		CausedBy:    causeOf(ctx),
		SendLocked:  IsSendLocked(ctx),
		Cause:       causeIn(ctx),
	}
	stamp(ctx, &env)
	if !reserved {
		first, err := p.claimExternal(ctx, env)
		if err != nil {
			return err
		}
		if !first {
			trackingintake.Duplicate(ctx)
			return nil
		}
	}
	var rowID int64
	if projected {
		rowID, err = storeEvent(ctx, p.client, env, projection)
		if err != nil {
			return err
		}
		if rowID == 0 {
			if reserved {
				return Reject("event conflicts with an accepted Event identity")
			}
			trackingintake.Duplicate(ctx)
			return nil // a repeat: published when it first arrived
		}
		for _, f := range p.bus.stored {
			p.committed = append(p.committed, func() { f(context.WithoutCancel(ctx), ev) })
		}
	}
	if err := p.react(ctx, env, ev); err != nil {
		return err
	}
	published := Published{Envelope: env, Event: ev, Projection: projection, Projected: projected, EventRowID: rowID}
	if err := p.journalAndQueueConsumers(Handling(ctx, env), published); err != nil {
		return fmt.Errorf("journal and queue the consumers of %q: %w", env.Name, err)
	}
	return nil
}
