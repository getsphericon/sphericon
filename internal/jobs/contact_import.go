package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
)

// contactImportTry is how long a try of an import's job writes batches before it yields to the
// next, which resumes from its checkpoint: a large file takes hours, and a try must end well
// within its timeout, which must stay below river's rescue of a job it takes for stuck (an hour).
const contactImportTry = 20 * time.Minute

// RunContactImportWorker runs a CSV import of Contacts (ADR 0138): the module reads its file and
// writes its rows in batches, a try at a time.
type RunContactImportWorker struct {
	river.WorkerDefaults[contactimports.RunArgs]

	ent     *scoped.Unscoped
	imports *contactimports.Module
	now     func() time.Time
}

// NewRunContactImportWorker builds the worker that runs an import through imports, its tries
// timed by now.
func NewRunContactImportWorker(unscoped *scoped.Unscoped, imports *contactimports.Module, now func() time.Time) *RunContactImportWorker {
	return &RunContactImportWorker{ent: unscoped, imports: imports, now: now}
}

// Timeout leaves a try the batch it is writing when it yields.
func (w *RunContactImportWorker) Timeout(*river.Job[contactimports.RunArgs]) time.Duration {
	return contactImportTry + 10*time.Minute
}

// Work runs a try of the import in the scope of the Workspace the job names (ADR 0017). A try
// that yields runs again at once rather than being retried, and one that a shutdown interrupts
// river puts back, so that neither spends any of the job's attempts; the last attempt's failure
// fails the import. An import that is gone is refused (contactimports.ErrNotFound), which ends the
// job.
func (w *RunContactImportWorker) Work(ctx context.Context, job *river.Job[contactimports.RunArgs]) error {
	return riverResult(w.imports.Work(ctx, w.ent.Scoped(job.Args.WorkspaceID), contactimports.WorkInput{
		ImportID: job.Args.ImportID,
		Attempt:  attemptOf(job.JobRow),
		Until:    w.now().Add(contactImportTry),
	}))
}
