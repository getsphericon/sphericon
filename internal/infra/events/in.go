package events

import (
	"context"
	"errors"

	"entgo.io/ent/dialect"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
)

// ErrNotInBusTx is returned by PublishIn, RecordAuditIn, the ways of queuing (EnqueueIn) and the other methods that take a client for a client that is not bound to a
// transaction the bus opened: one on the pool, in ent's own Tx, or in another bus's transaction.
// The bus never opens a transaction for it.
var ErrNotInBusTx = errors.New("events: the client is not bound to a transaction of this bus")

// InTx is a client that may run in a transaction: the *ent.Client a Within… method hands out, and
// the *scoped.Scoped, *scoped.WorkspaceLocked and *scoped.DestinationLocked bound to it.
type InTx interface {
	Underlying() (dialect.Tx, bool)
}

// PublishIn publishes ev in the transaction in is bound to, so the event exists iff the
// transaction commits: the Event's row and its consumers' jobs are written there. It is how a
// domain type that took the bus in its constructor publishes in the transaction of the scope its
// operation is given (ADR 0167). Any publication error keeps the transaction from committing,
// even if the caller ignores it.
func (b *Bus) PublishIn(ctx context.Context, in InTx, ev DomainEvent) error {
	pub, err := b.publisherOf(in)
	if err != nil {
		return err
	}
	return pub.Publish(ctx, ev)
}

// LockIn takes the advisory lock key inside the transaction in is bound to and holds it to the end
// of that transaction: a module that serialises its own writes to shared rows takes the lock it
// needs itself (docs/design/domain-events.md). The key comes from postgres.WorkspaceKey.
func (b *Bus) LockIn(ctx context.Context, in InTx, key int64) error {
	pub, err := b.publisherOf(in)
	if err != nil {
		return err
	}
	return postgres.LockTx(ctx, pub.client, key)
}

// RecordAuditIn records the explicit Audit entry in the transaction in is bound to (ADR 0022). A
// missing or ingest actor is skipped: ingest traffic never reaches the log. The request id,
// address and user agent come from ctx. It is how a domain type that took the bus
// in its constructor records an entry in the transaction of the scope its operation is given.
func (b *Bus) RecordAuditIn(ctx context.Context, in InTx, entry *AuditEntry) error {
	pub, err := b.publisherOf(in)
	if err != nil {
		return err
	}
	return pub.recordAudit(ctx, entry)
}

// EnqueueIn queues a job in the transaction in is bound to, so a state change and the job it needs
// commit or roll back together: no claim is left behind by a job that was never queued, and no job
// runs for a claim that was never written.
func (b *Bus) EnqueueIn(ctx context.Context, in InTx, args river.JobArgs, opts *river.InsertOpts) error {
	pub, err := b.publisherOf(in)
	if err != nil {
		return err
	}
	return pub.Enqueue(ctx, args, opts)
}

// EnqueueNewIn is EnqueueIn for a job unique by its options: false when a job they match stands
// already, which is left as it is and none inserted.
func (b *Bus) EnqueueNewIn(ctx context.Context, in InTx, args river.JobArgs, opts *river.InsertOpts) (bool, error) {
	pub, err := b.publisherOf(in)
	if err != nil {
		return false, err
	}
	return pub.EnqueueNew(ctx, args, opts)
}

// EnqueueNowIn is EnqueueIn for a job unique by its options that must not wait: a job they match
// that was put off runs at once. A running one is left as it is.
func (b *Bus) EnqueueNowIn(ctx context.Context, in InTx, args river.JobArgs, opts *river.InsertOpts) error {
	pub, err := b.publisherOf(in)
	if err != nil {
		return err
	}
	return pub.EnqueueNow(ctx, args, opts)
}

// TakeBackIn deletes the jobs params selects, as many as one batch of params holds, in the transaction
// in is bound to, and returns them: the caller queues what they were to do anew, or records that it
// waits. A running job is not taken, nor one another transaction holds, as river does to start it; one
// that started or ended before the delete reached it is not selected any more.
func (b *Bus) TakeBackIn(ctx context.Context, in InTx, params *river.JobDeleteManyParams) ([]*rivertype.JobRow, error) {
	pub, err := b.publisherOf(in)
	if err != nil {
		return nil, err
	}
	if b.jobs == nil {
		return nil, ErrNoJobQueue
	}
	res, err := b.jobs.JobDeleteManyTx(ctx, pub.tx.SQL(), params)
	if err != nil {
		return nil, err
	}
	return res.Jobs, nil
}

// EnqueueManyIn is EnqueueIn of several jobs in one statement, each with the options of its kind.
func (b *Bus) EnqueueManyIn(ctx context.Context, in InTx, args []river.JobArgs) error {
	pub, err := b.publisherOf(in)
	if err != nil {
		return err
	}
	return pub.EnqueueMany(ctx, args)
}

// EnqueueManyNewIn is EnqueueManyIn for jobs unique by their options: a job that stands already for one
// of args is left as it is, and returned.
func (b *Bus) EnqueueManyNewIn(ctx context.Context, in InTx, args []river.JobArgs) (standing []*rivertype.JobRow, err error) {
	pub, err := b.publisherOf(in)
	if err != nil {
		return nil, err
	}
	return pub.EnqueueManyNew(ctx, args)
}

// UnfinishedIn reports whether a job of the kind whose args hold match waits, runs or is to be
// tried again, as the transaction in is bound to sees it.
func (b *Bus) UnfinishedIn(ctx context.Context, in InTx, kind string, match map[string]any) (bool, error) {
	pub, err := b.publisherOf(in)
	if err != nil {
		return false, err
	}
	return pub.Unfinished(ctx, kind, match)
}

// UnscopedIn is the access across Workspaces in the bus transaction tx is bound to, for an operation
// that runs in a bus transaction a caller opened and reaches Workspace-owned rows of no Workspace
// up front (ADR 0242): a lookup of a User's Memberships, of the Invitation a pending sign-up names.
// Only the bus builds the Unscoped of a transaction, so a module asks it here and builds none
// itself; the client of a pool, of a plain ent.Tx or of another bus's transaction finds none
// (ErrNotInBusTx), as PublishIn's does.
func (b *Bus) UnscopedIn(in InTx) (*scoped.Unscoped, error) {
	pub, err := b.publisherOf(in)
	if err != nil {
		return nil, err
	}
	return scoped.NewUnscoped(pub.client), nil
}

// JoinIn is the scope s bound to the bus transaction tx, for an operation that writes in several
// Workspaces in one transaction: an audited write through it publishes its entry there.
func (b *Bus) JoinIn(tx InTx, s *scoped.Scoped) (*scoped.Scoped, error) {
	pub, err := b.publisherOf(tx)
	if err != nil {
		return nil, err
	}
	return s.InTx(pub.client, pub), nil
}

// JobsIn is the jobs params selects, as the transaction in is bound to sees them.
func (b *Bus) JobsIn(ctx context.Context, in InTx, params *river.JobListParams) ([]*rivertype.JobRow, error) {
	pub, err := b.publisherOf(in)
	if err != nil {
		return nil, err
	}
	if b.jobs == nil {
		return nil, ErrNoJobQueue
	}
	res, err := b.jobs.JobListTx(ctx, pub.tx.SQL(), params)
	if err != nil {
		return nil, err
	}
	return res.Jobs, nil
}

// publisherOf recovers the publisher Bus.within bound to the transaction in runs in, under the bus
// itself: a client on the pool, in a plain ent.Tx or in another bus's transaction finds none.
func (b *Bus) publisherOf(in InTx) (*txPublisher, error) {
	u, ok := in.Underlying()
	if !ok {
		return nil, ErrNotInBusTx
	}
	tx, ok := u.(*db.Tx)
	if !ok {
		return nil, ErrNotInBusTx
	}
	v, _ := tx.Bound(b)
	p, ok := v.(*txPublisher)
	if !ok {
		return nil, ErrNotInBusTx
	}
	return p, nil
}
