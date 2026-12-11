package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/usecase/instanceactivity"
)

// The Instance activity (ADR 0225, ADR 0231) is one consumer of the domain events, as the Notices
// are: the facts that Users and Workspaces adopt the app are ordinary events their owners publish,
// and its job records the Event of one in the Activity Workspace as it is selected when the job runs.

// InstanceActivityEventArgs is the Instance activity consumer's job: an event that tells a fact of
// it. A delivery repeated records the same Event once.
type InstanceActivityEventArgs struct {
	events.EventJob
}

func (InstanceActivityEventArgs) Kind() string { return "event_instance_activity" }

// InstanceActivityEventWorker records the fact an event tells.
type InstanceActivityEventWorker struct {
	river.WorkerDefaults[InstanceActivityEventArgs]

	activity *instanceactivity.UseCase
}

// NewInstanceActivityEventWorker is the Instance activity consumer's worker over its use case.
func NewInstanceActivityEventWorker(activity *instanceactivity.UseCase) *InstanceActivityEventWorker {
	return &InstanceActivityEventWorker{activity: activity}
}

func (w *InstanceActivityEventWorker) Work(ctx context.Context, job *river.Job[InstanceActivityEventArgs]) error {
	return w.activity.Record(ctx, job.Args.Envelope)
}
