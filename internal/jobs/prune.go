package jobs

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"
)

// pruneArgs are the args of an Instance's periodic job that makes one call over the workers' Deps
// and ends: a prune or purge of rows past their age, the erase of the Workspaces past their
// deletion window. Each args type holds its call, and NewPruneWorker is the one worker of them all.
type pruneArgs interface {
	river.JobArgs
	// prune makes the job's one call over d.
	prune(ctx context.Context, d Deps) error
}

// NewPruneWorker is the worker of the periodic job A over d: it makes A's one call. A test hands
// it the Deps the call reaches and leaves the rest nil.
func NewPruneWorker[A pruneArgs](d Deps) river.Worker[A] {
	return river.WorkFunc(func(ctx context.Context, job *river.Job[A]) error {
		return job.Args.prune(ctx, d)
	})
}

// logPruned is the end of a prune job: its error, or else what it pruned, logged when it pruned
// any rows.
func logPruned[N int | int64](ctx context.Context, msg string, deleted N, err error) error {
	if err != nil {
		return err
	}
	logDeleted(ctx, msg, deleted)
	return nil
}

// logDeleted logs what a prune deleted, when it deleted any rows.
func logDeleted[N int | int64](ctx context.Context, msg string, deleted N) {
	if deleted > 0 {
		slog.InfoContext(ctx, msg, "deleted", deleted)
	}
}
