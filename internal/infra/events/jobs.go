package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// ErrNoJobQueue is returned by a transactional enqueue on a Bus that was given no job queue.
var ErrNoJobQueue = errors.New("events: the bus has no job queue")

// JobQueue is the queue inside the caller's transaction: the river client over database/sql
// satisfies it. A job inserted joins the transaction, so it exists iff that transaction
// commits; a delete (the purge of a Workspace's erase, WorkspacePurger) commits or rolls back
// with it too.
type JobQueue interface {
	InsertTx(ctx context.Context, tx *sql.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error)
	InsertManyTx(ctx context.Context, tx *sql.Tx, params []river.InsertManyParams) ([]*rivertype.JobInsertResult, error)
	JobRetryTx(ctx context.Context, tx *sql.Tx, jobID int64) (*rivertype.JobRow, error)
	JobListTx(ctx context.Context, tx *sql.Tx, params *river.JobListParams) (*river.JobListResult, error)
	JobDeleteManyTx(ctx context.Context, tx *sql.Tx, params *river.JobDeleteManyParams) (*river.JobDeleteManyResult, error)
}

// Enqueuer puts a job on the queue inside the open transaction, and says whether one still stands
// there. Only WithinScopedEnqueueTx hands one out, so a state change and the job it needs commit or roll
// back together: no claim is left behind by a job that was never queued, and no job runs for a claim
// that was never written.
type Enqueuer interface {
	Enqueue(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error
	// EnqueueNew is Enqueue for a job unique by its options: false when a job they match stands
	// already, which is left as it is and none inserted.
	EnqueueNew(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) (bool, error)
	// EnqueueNow is Enqueue for a job unique by its options that must not wait: a job they match
	// that was put off runs at once. A running one is left as it is.
	EnqueueNow(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error
	// EnqueueMany is Enqueue of several jobs in one statement, each with the options of its kind.
	EnqueueMany(ctx context.Context, args []river.JobArgs) error
	// Unfinished reports whether a job of the kind whose args hold match waits, runs or is to be
	// tried again.
	Unfinished(ctx context.Context, kind string, match map[string]any) (bool, error)
}

// UseJobs gives the Bus the queue its transactional enqueues insert into and its purges
// delete from. Register it at composition time, before the bus is shared with concurrent
// callers.
func (b *Bus) UseJobs(q JobQueue) {
	b.jobs = q
}

// WithinScopedEnqueueTx is WithinScopedTx for a caller that also queues a job in the
// same transaction: a Broadcast's claim and its send job, an Enrollment's move and its next step.
func (b *Bus) WithinScopedEnqueueTx(ctx context.Context, s *ent.Scoped, fn func(ts *ent.Scoped, pub Publisher, q Enqueuer) error) error {
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error {
		return fn(s.InTx(tx, pub), pub, pub)
	})
}

// Enqueue inserts a job on the publisher's transaction (Enqueuer).
func (p *txPublisher) Enqueue(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error {
	_, err := p.EnqueueNew(ctx, args, opts)
	return err
}

// EnqueueNew inserts a job on the publisher's transaction unless its unique options match one
// that stands (Enqueuer).
func (p *txPublisher) EnqueueNew(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) (bool, error) {
	if p.bus.jobs == nil {
		return false, ErrNoJobQueue
	}
	res, err := p.bus.jobs.InsertTx(ctx, p.tx.SQL(), args, opts)
	if err != nil {
		return false, err
	}
	return !res.UniqueSkippedAsDuplicate, nil
}

// EnqueueNow inserts a job, or makes the one standing for it run now (Enqueuer).
func (p *txPublisher) EnqueueNow(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error {
	if p.bus.jobs == nil {
		return ErrNoJobQueue
	}
	res, err := p.bus.jobs.InsertTx(ctx, p.tx.SQL(), args, opts)
	if err != nil || !res.UniqueSkippedAsDuplicate {
		return err
	}
	_, err = p.bus.jobs.JobRetryTx(ctx, p.tx.SQL(), res.Job.ID)
	return err
}

// EnqueueMany inserts the jobs on the publisher's transaction (Enqueuer).
func (p *txPublisher) EnqueueMany(ctx context.Context, args []river.JobArgs) error {
	return p.insertMany(ctx, lo.Map(args, func(a river.JobArgs, _ int) river.InsertManyParams { return river.InsertManyParams{Args: a} }))
}

// Unfinished looks for a job that stands, by its kind and args (Enqueuer).
func (p *txPublisher) Unfinished(ctx context.Context, kind string, match map[string]any) (bool, error) {
	if p.bus.jobs == nil {
		return false, ErrNoJobQueue
	}
	args, err := json.Marshal(match)
	if err != nil {
		return false, err
	}
	// raw sql: fields of the args matched by containment, which river's GIN index on args serves; river's
	// list filters stop at a job's own columns.
	found, err := p.bus.jobs.JobListTx(ctx, p.tx.SQL(), river.NewJobListParams().
		Kinds(kind).States(jobkind.Unfinished()...).First(1).
		Where("args @> @match::jsonb", river.NamedArgs{"match": string(args)}))
	if err != nil {
		return false, err
	}
	return len(found.Jobs) > 0, nil
}

// insertMany inserts the jobs of params on the publisher's transaction, none when params is empty.
func (p *txPublisher) insertMany(ctx context.Context, params []river.InsertManyParams) error {
	if len(params) == 0 {
		return nil // river refuses an empty insert
	}
	if p.bus.jobs == nil {
		return ErrNoJobQueue
	}
	_, err := p.bus.jobs.InsertManyTx(ctx, p.tx.SQL(), params)
	return err
}
