package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
)

// ChangeContactsTagWorker writes one batch of a change of a Tag of many Contacts.
type ChangeContactsTagWorker struct {
	river.WorkerDefaults[contacts.ChangeContactsTagArgs]

	ent      *ent.Unscoped
	contacts *contacts.Module
}

func NewChangeContactsTagWorker(unscoped *ent.Unscoped, module *contacts.Module) *ChangeContactsTagWorker {
	return &ChangeContactsTagWorker{ent: unscoped, contacts: module}
}

func (w *ChangeContactsTagWorker) Work(ctx context.Context, job *river.Job[contacts.ChangeContactsTagArgs]) error {
	return w.contacts.ChangeContactsTag(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args)
}
