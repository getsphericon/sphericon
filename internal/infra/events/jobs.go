package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// ErrNoJobQueue is returned by a transactional enqueue on a Bus that was given no job queue.
var ErrNoJobQueue = errors.New("events: the bus has no job queue")

// JobQueue is the queue inside the caller's transaction: the river client over database/sql
// satisfies it. A job inserted joins the transaction, so it exists iff that transaction
// commits; a delete (the purge of a Workspace's erase, PurgeWorkspaceJobsIn, and TakeBackIn) commits or
// rolls back with it too.
type JobQueue interface {
	InsertTx(ctx context.Context, tx *sql.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error)
	InsertManyTx(ctx context.Context, tx *sql.Tx, params []river.InsertManyParams) ([]*rivertype.JobInsertResult, error)
	JobRetryTx(ctx context.Context, tx *sql.Tx, jobID int64) (*rivertype.JobRow, error)
	JobListTx(ctx context.Context, tx *sql.Tx, params *river.JobListParams) (*river.JobListResult, error)
	JobDeleteManyTx(ctx context.Context, tx *sql.Tx, params *river.JobDeleteManyParams) (*river.JobDeleteManyResult, error)
}

// UseJobs gives the Bus the queue its transactional enqueues insert into and its purges
// delete from. Register it at composition time, before the bus is shared with concurrent
// callers.
func (b *Bus) UseJobs(q JobQueue) {
	b.jobs = q
}

// Enqueue inserts a job on the publisher's transaction (EnqueueIn).
func (p *txPublisher) Enqueue(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error {
	_, err := p.EnqueueNew(ctx, args, opts)
	return err
}

// EnqueueNew inserts a job on the publisher's transaction unless its unique options match one
// that stands (EnqueueNewIn).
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

// EnqueueNow inserts a job, or makes the one standing for it run now (EnqueueNowIn).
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

// EnqueueMany inserts the jobs on the publisher's transaction (EnqueueManyIn).
func (p *txPublisher) EnqueueMany(ctx context.Context, args []river.JobArgs) error {
	_, err := p.EnqueueManyNew(ctx, args)
	return err
}

// EnqueueManyNew inserts the jobs on the publisher's transaction but those that stand, which it
// returns (EnqueueManyNewIn).
func (p *txPublisher) EnqueueManyNew(ctx context.Context, args []river.JobArgs) ([]*rivertype.JobRow, error) {
	inserted, err := p.insertResults(ctx, lo.Map(args, func(a river.JobArgs, _ int) river.InsertManyParams { return river.InsertManyParams{Args: a} }))
	return lo.FilterMap(inserted, func(r *rivertype.JobInsertResult, _ int) (*rivertype.JobRow, bool) {
		return r.Job, r.UniqueSkippedAsDuplicate
	}), err
}

// Unfinished looks for a job that stands, by its kind and args (UnfinishedIn).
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
	_, err := p.insertResults(ctx, params)
	return err
}

// insertResults is insertMany with what river did for each job.
func (p *txPublisher) insertResults(ctx context.Context, params []river.InsertManyParams) ([]*rivertype.JobInsertResult, error) {
	if len(params) == 0 {
		return nil, nil // river refuses an empty insert
	}
	if p.bus.jobs == nil {
		return nil, ErrNoJobQueue
	}
	return p.bus.jobs.InsertManyTx(ctx, p.tx.SQL(), params)
}
