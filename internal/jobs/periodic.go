package jobs

import (
	"context"

	"github.com/riverqueue/river"
)

// periodicArgs are the args of an Instance's periodic job that makes one call over the workers'
// Deps and ends: a prune or purge of rows past their age, the erase of the Workspaces past their
// deletion window, a tick that reads the rows due and queues a job for each. Each args type holds
// its call, and NewPeriodicWorker is the one worker of them all.
type periodicArgs interface {
	river.JobArgs
	// run makes the job's one call over d.
	run(ctx context.Context, d *Deps) error
}

// NewPeriodicWorker is the worker of the periodic job A over d: it makes A's one call. A test hands
// it the Deps the call reaches and leaves the rest nil.
func NewPeriodicWorker[A periodicArgs](d *Deps) river.Worker[A] {
	return river.WorkFunc(func(ctx context.Context, job *river.Job[A]) error {
		return job.Args.run(ctx, d)
	})
}
