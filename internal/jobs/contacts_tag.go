package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
)

// TagBatchWorker writes one batch of a bulk application or removal of a Tag.
type TagBatchWorker struct {
	river.WorkerDefaults[contacts.TagBatchArgs]

	ent      *scoped.Unscoped
	contacts *contacts.Module
}

func NewTagBatchWorker(unscoped *scoped.Unscoped, module *contacts.Module) *TagBatchWorker {
	return &TagBatchWorker{ent: unscoped, contacts: module}
}

func (w *TagBatchWorker) Work(ctx context.Context, job *river.Job[contacts.TagBatchArgs]) error {
	return w.contacts.RunTagBatch(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args)
}
