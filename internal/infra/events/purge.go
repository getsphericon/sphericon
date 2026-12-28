package events

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/internal/kernel/drain"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventjournalentry"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// purgeBatch is how many jobs one delete of a purge removes. river deletes at most a batch per
// call (10000 at most), so a purge deletes again until a batch comes back short.
const purgeBatch = 1000

// deleteJobs deletes the jobs params selects through river, on the purge's transaction, a batch
// at a time until a batch comes back short. river never deletes a running job, nor one that is
// locked (a fetch about to start it): either is left to finish, and what its worker does then is
// for the purge to say (PurgeWorkspaceJobsIn).
func (p *txPublisher) deleteJobs(ctx context.Context, params *river.JobDeleteManyParams) error {
	if p.bus.jobs == nil {
		return ErrNoJobQueue
	}
	params = params.First(purgeBatch)
	_, err := drain.Batches(purgeBatch, func() (int, error) {
		res, err := p.bus.jobs.JobDeleteManyTx(ctx, p.tx.SQL(), params)
		if err != nil {
			return 0, err
		}
		return len(res.Jobs), nil
	})
	return err
}

// ErrNotInPurgeTx is returned by PurgeWorkspaceJobsIn for a bus transaction that
// WithinWorkspacePurgeTx did not open.
var ErrNotInPurgeTx = errors.New("events: the transaction is not the purge of a Workspace")

// WithinWorkspacePurgeTx is WithinTx for the last transaction of a deleted Workspace's erase
// (workspacedeletion), which removes the Workspace's jobs with the rest of what is left of it
// (PurgeWorkspaceJobsIn), so the purge commits (or rolls back) with the tombstone.
func (b *Bus) WithinWorkspacePurgeTx(ctx context.Context, fn func(tx *ent.Client) error) error {
	return b.within(ctx, func(tx *ent.Client, pub *txPublisher) error {
		pub.purging = true
		return fn(tx)
	})
}

// PurgeWorkspaceJobsIn deletes every job of the Workspace, whatever its kind or queue, in any state
// but running: available, scheduled, retryable, completed, cancelled and discarded alike. Only the
// transaction of WithinWorkspacePurgeTx takes it: the erase of a deleted Workspace is its one
// caller, so no producer can reach it. A Contact's Erasure purges nothing: its queued work is left
// to its workers (ADR 0021). A job's Workspace is the args' top-level jobkind.WorkspaceArg, which
// every job of a Workspace carries (jobkind.Workspace, an event job's envelope); a job of the
// Instance names none and stays. A running (or locked) job is left to finish, and one that runs
// again later (a retry) is cancelled before its worker starts, its Workspace being erased (the job
// runner's worker middleware, jobs.WorkerConfig). Only a job already inside its worker when the
// tombstone commits can still write a row: a consumer that writes into the envelope's Workspace
// without loading a row of it (the suppression, the orders, the Audit log, the Erasures stream).
func (b *Bus) PurgeWorkspaceJobsIn(ctx context.Context, in InTx, workspaceID int64) error {
	p, err := b.publisherOf(in)
	if err != nil {
		return err
	}
	if !p.purging {
		return ErrNotInPurgeTx
	}
	// Fence publications and replays before deleting their history and jobs. Once this
	// lock is acquired, earlier publishers committed and the following delete sees them;
	// later ones wait for the tombstone and cannot recreate journal history afterwards.
	if _, err := p.client.Workspace.Query().Where(workspace.ID(workspaceID)).ForUpdate().All(ctx); err != nil {
		return err
	}
	if _, err := p.client.EventJournalEntry.Delete().Where(eventjournalentry.WorkspaceID(workspaceID)).Exec(ctx); err != nil {
		return err
	}
	return p.deleteJobs(ctx, ofWorkspace(river.NewJobDeleteManyParams(), workspaceID))
}

// ofWorkspace narrows params to the jobs of the Workspace: the args' top-level
// jobkind.WorkspaceArg names it.
func ofWorkspace(params *river.JobDeleteManyParams, workspaceID int64) *river.JobDeleteManyParams {
	// raw sql: a field of the args matched by containment, which river's GIN index on args serves;
	// river's delete filters stop at a job's own columns.
	return params.Where("args @> jsonb_build_object(@purge_workspace_arg::text, @purge_workspace_id::bigint)",
		river.NamedArgs{"purge_workspace_arg": jobkind.WorkspaceArg, "purge_workspace_id": workspaceID})
}
