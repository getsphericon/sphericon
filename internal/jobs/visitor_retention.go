package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/jobs/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/usecase/visitorretention"
)

// VisitorRetentionArgs is the daily tick that deletes the Visitors nobody identified past the period their
// Workspace keeps one (ADR 0215).
type VisitorRetentionArgs struct{}

func (VisitorRetentionArgs) Kind() string { return "visitor_retention" }

// VisitorRetentionWorker fans the tick out into one job per live Workspace (ADR 0144).
type VisitorRetentionWorker struct {
	river.WorkerDefaults[VisitorRetentionArgs]

	workspaces *workspaces.Module
}

// NewVisitorRetentionWorker builds the worker over the module that lists the live Workspaces.
func NewVisitorRetentionWorker(live *workspaces.Module) *VisitorRetentionWorker {
	return &VisitorRetentionWorker{workspaces: live}
}

func (w *VisitorRetentionWorker) Work(ctx context.Context, _ *river.Job[VisitorRetentionArgs]) error {
	live, err := w.workspaces.LiveIDs(ctx)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, live, func(ws int64) river.JobArgs {
		return WorkspaceVisitorRetentionArgs{WorkspaceID: ws}
	})
}

// WorkspaceVisitorRetentionArgs is the deletion in one Workspace.
type WorkspaceVisitorRetentionArgs struct {
	jobkind.Workspace
}

func (WorkspaceVisitorRetentionArgs) Kind() string { return "visitor_retention_workspace" }

// InsertOpts queues one run of a Workspace at a time (jobkind.QueuedOnce): a tick that comes round while a
// long first run still goes on queues none.
func (WorkspaceVisitorRetentionArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce()}
}

// visitorRetentionTry is how long a try deletes batches before it yields to the next, which goes on with
// what is left: the Workspaces waiting in the queue take turns.
const visitorRetentionTry = time.Minute

// WorkspaceVisitorRetentionWorker deletes the Visitors of one Workspace, a try at a time
// (visitorretention.UseCase.Run).
type WorkspaceVisitorRetentionWorker struct {
	river.WorkerDefaults[WorkspaceVisitorRetentionArgs]

	ent       *scoped.Unscoped
	retention *visitorretention.UseCase
	now       func() time.Time
}

// NewWorkspaceVisitorRetentionWorker builds the worker over the use case, its tries timed by now.
func NewWorkspaceVisitorRetentionWorker(unscoped *scoped.Unscoped, retention *visitorretention.UseCase, now func() time.Time) *WorkspaceVisitorRetentionWorker {
	return &WorkspaceVisitorRetentionWorker{ent: unscoped, retention: retention, now: now}
}

// Timeout leaves a try the batch it is at when its time is up.
func (w *WorkspaceVisitorRetentionWorker) Timeout(*river.Job[WorkspaceVisitorRetentionArgs]) time.Duration {
	return visitorRetentionTry + 9*time.Minute
}

func (w *WorkspaceVisitorRetentionWorker) Work(ctx context.Context, job *river.Job[WorkspaceVisitorRetentionArgs]) error {
	return riverResult(w.retention.Run(ctx, w.ent.Scoped(job.Args.WorkspaceID), w.now().Add(visitorRetentionTry)))
}

// VisitorRetentionRegistrations are the daily tick and the deletion it queues for each Workspace, which the
// composition root hands Registrations beside the Instance's ticks.
func VisitorRetentionRegistrations(unscoped *scoped.Unscoped, live *workspaces.Module, retention *visitorretention.UseCase, now func() time.Time) []jobextension.Registration {
	return []jobextension.Registration{
		jobextension.Scheduled(dailyUTC(2), NewVisitorRetentionWorker(live)),
		jobextension.OfWorkspace(NewWorkspaceVisitorRetentionWorker(unscoped, retention, now)),
	}
}
