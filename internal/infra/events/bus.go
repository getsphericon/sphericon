package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
)

// Bus is the producer-side entry point. It opens a transaction of the application's client per
// WithinTx call that carries the ent writes, the Event rows and the event jobs.
type Bus struct {
	// client is the application's client, whose transactions are the application's (db.Tx).
	client *ent.Client
	jobs   JobQueue
	// consumers are the consumers every Publish inserts jobs for (UseConsumers).
	consumers   []Consumer
	subscribers []Subscriber
	// stored run for every Event newly stored, once its transaction committed (OnStored).
	stored []func(context.Context, DomainEvent)

	// now is the Instance clock an envelope is stamped by.
	now func() time.Time

	registry *Registry
}

// New builds a Bus over the application's client (internal/app/entclient), whose transactions
// carry its hooks. now is the Instance clock (app.Clock) that dates an envelope: when it is
// recorded, and when it occurred unless the event says. registry is the one the composition root
// built (ADR 0263); New panics when it is not sound (Validate), so a binary that registers a wrong
// set does not start.
func New(client *ent.Client, now func() time.Time, registry *Registry) *Bus {
	if err := registry.Validate(); err != nil {
		panic(err)
	}
	return &Bus{client: client, now: now, registry: registry}
}

// Registry is the registry of event types the Bus was built with: what decodes an envelope and
// answers what the bus reads of a type's policy.
func (b *Bus) Registry() *Registry { return b.registry }

// OnStored registers what runs for every Event newly stored, once the transaction that stored
// it committed: neither a repeat nor a rolled-back Event reaches it. It runs in the publisher's
// context, uncancelled, and cannot fail the publish, which is already committed. Register at
// composition time, before the bus is shared with concurrent callers.
func (b *Bus) OnStored(fs ...func(context.Context, DomainEvent)) {
	b.stored = append(b.stored, fs...)
}

// WithinTx runs fn inside a single SQL transaction. The *ent.Client handed to fn is bound to
// that transaction: what fn publishes and queues with it (PublishIn, EnqueueIn), an Event's row
// and its consumers' jobs, joins the transaction. The tx commits iff fn returns nil, so state
// and events commit (or roll back) together. Right before it commits, the transaction runs the
// work its writes registered with db.Tx.BeforeCommit, and a failure of it rolls it back.
//
// In tests this rides go-txdb's savepoint nesting, so the commit here is a
// RELEASE SAVEPOINT contained by the per-test rollback.
func (b *Bus) WithinTx(ctx context.Context, fn func(tx *ent.Client) error) error {
	return b.within(ctx, func(tx *ent.Client, _ *txPublisher) error { return fn(tx) })
}

// WithinUnscopedTx is WithinTx for an operation across Workspaces of a module that holds no raw
// client: fn reads and writes through the transaction's Unscoped (ADR 0242).
func (b *Bus) WithinUnscopedTx(ctx context.Context, fn func(u *scoped.Unscoped) error) error {
	return b.WithinTx(ctx, func(tx *ent.Client) error { return fn(scoped.NewUnscoped(tx)) })
}

// Publish publishes ev in a transaction of its own, for a request that changes no state of its
// own and only asks for something to happen: a password reset, a verification link sent again.
// A change of state publishes its event in the transaction of the change instead (PublishIn),
// so the event exists iff the change commits.
func (b *Bus) Publish(ctx context.Context, ev DomainEvent) error {
	return b.WithinTx(ctx, func(tx *ent.Client) error { return b.PublishIn(ctx, tx, ev) })
}

// within opens the transaction every Within… method runs in and binds its txPublisher to it,
// which PublishIn and the ways of queuing find through the client they are given.
func (b *Bus) within(ctx context.Context, fn func(tx *ent.Client, pub *txPublisher) error) (err error) {
	tx, err := b.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	// Every way out but the commit rolls back, a panic included; after the commit it does nothing.
	defer func() { _ = tx.Rollback() }()
	appTx, ok := tx.Underlying().(*db.Tx)
	if !ok {
		return errors.New("events: the bus's client runs over another driver than the application's (db.Driver)")
	}
	txClient := tx.Client()
	pub := &txPublisher{bus: b, tx: appTx, client: txClient}
	appTx.Bind(b, pub)
	tx.OnCommit(pub.afterCommit)
	err = fn(txClient, pub)
	if err == nil {
		err = pub.failed
	}
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

// txPublisher stamps a DomainEvent's Envelope and writes what publishing it means, all in one
// transaction, with the consumers, subscribers, job queue and clock of its bus.
type txPublisher struct {
	bus *Bus
	// tx is the application's transaction, on whose *sql.Tx River inserts and deletes jobs.
	tx *db.Tx
	// client is the ent client bound to tx, which the Event rows are written with.
	client *ent.Client
	failed error
	// purging says the transaction is the purge of a Workspace (WithinWorkspacePurgeTx).
	purging bool
	// committed runs once the transaction has committed, in order (afterCommit).
	committed []func()
}

// afterCommit is the transaction's commit hook (ent.Tx.OnCommit): once the commit succeeded, it
// runs what the transaction registered to run after it.
func (p *txPublisher) afterCommit(next ent.Committer) ent.Committer {
	return ent.CommitFunc(func(ctx context.Context, tx *ent.Tx) error {
		if err := next.Commit(ctx, tx); err != nil {
			return err
		}
		for _, f := range p.committed {
			f()
		}
		return nil
	})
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
	published, err := p.seal(ctx, ev)
	if err != nil {
		return err
	}
	env := published.Envelope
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
	if published.Projected {
		id, stored, err := storeEvent(ctx, scoped.NewUnscoped(p.client), env, published.Projection)
		if err != nil {
			return err
		}
		if !stored {
			if reserved {
				return &RejectedError{Reason: ReasonIdentityConflict}
			}
			trackingintake.Duplicate(ctx)
			return nil // a repeat: published when it first arrived
		}
		published.EventRowID = id
		for _, f := range p.bus.stored {
			p.committed = append(p.committed, func() { f(context.WithoutCancel(ctx), ev) })
		}
	}
	if err := p.react(ctx, env, ev); err != nil {
		return err
	}
	if err := p.journalAndQueueConsumers(Handling(ctx, env), published); err != nil {
		return fmt.Errorf("journal and queue the consumers of %q: %w", env.Name, err)
	}
	return nil
}

// seal stamps ev's envelope: its fresh id, its times and its chain in ctx, and computes its
// projection onto an Event row (ProjectionOf, whether it has one). No row is stored yet.
func (p *txPublisher) seal(ctx context.Context, ev DomainEvent) (Published, error) {
	if err := p.fillOrganization(ctx, ev); err != nil {
		return Published{}, err
	}
	data, err := json.Marshal(ev)
	if err != nil {
		return Published{}, fmt.Errorf("marshal event: %w", err)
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
		ID:           ulid.Make().String(),
		Name:         ev.EventName(),
		Version:      ev.EventVersion(),
		WorkspaceID:  workspaceOf(ev),
		OccurredAt:   occurred,
		RecordedAt:   recorded,
		Data:         data,
		DedupKey:     dedupKey,
		CausedBy:     causeOf(ctx),
		SendLocked:   IsSendLocked(ctx),
		NewContact:   isOfNewContact(ctx),
		Cause:        causeIn(ctx),
		ChangeSource: changeSourceIn(ctx),
	}
	stamp(ctx, &env)
	return Published{Envelope: env, Event: ev, Projection: projection, Projected: projected}, nil
}
