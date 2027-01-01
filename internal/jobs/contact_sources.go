package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// findSources is the job for one published event (contactsources.FromEvents).
func findSources(p events.Published) (river.JobArgs, error) {
	return contactsources.FromEvents([]events.Published{p})
}

// ContactSourcesWorker finds the Sources of some Contacts again (contactsources.FindEach).
type ContactSourcesWorker struct {
	river.WorkerDefaults[contactsources.FindArgs]

	ent     *ent.Client
	sources *contactsources.Module
}

// NewContactSourcesWorker is the worker over the raw client, which it scopes to the job's Workspace.
func NewContactSourcesWorker(client *ent.Client, sources *contactsources.Module) *ContactSourcesWorker {
	return &ContactSourcesWorker{ent: client, sources: sources}
}

func (w *ContactSourcesWorker) Work(ctx context.Context, job *river.Job[contactsources.FindArgs]) error {
	return w.sources.FindEach(ctx, scoped.New(w.ent, job.Args.WorkspaceID), job.Args)
}

// allContactSourcesTry is how long a try over all of a Workspace's Contacts goes on before it queues the
// next, which goes on after the last Contact done: the Workspaces waiting in the queue take turns.
const allContactSourcesTry = time.Minute

// AllContactSourcesWorker finds the Sources of all of a Workspace's Contacts again, a try at a time
// (contactsources.FindAll).
type AllContactSourcesWorker struct {
	river.WorkerDefaults[contactsources.FindAllArgs]

	ent     *ent.Client
	sources *contactsources.Module
	now     func() time.Time
}

// NewAllContactSourcesWorker is the worker over the raw client, which it scopes to the job's Workspace, its
// tries timed by now.
func NewAllContactSourcesWorker(client *ent.Client, sources *contactsources.Module, now func() time.Time) *AllContactSourcesWorker {
	return &AllContactSourcesWorker{ent: client, sources: sources, now: now}
}

// Timeout leaves a try the Contact it is at when its time is up.
func (w *AllContactSourcesWorker) Timeout(*river.Job[contactsources.FindAllArgs]) time.Duration {
	return allContactSourcesTry + 9*time.Minute
}

func (w *AllContactSourcesWorker) Work(ctx context.Context, job *river.Job[contactsources.FindAllArgs]) error {
	return w.sources.FindAll(ctx, scoped.New(w.ent, job.Args.WorkspaceID), job.Args, w.now().Add(allContactSourcesTry))
}
