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

// InstanceActivityContactArgs is the job of a change of a User that their Contacts follow (ADR
// 0231). A delivery repeated writes the same.
type InstanceActivityContactArgs struct {
	events.EventJob
}

func (InstanceActivityContactArgs) Kind() string { return "event_instance_activity_contact" }

// InstanceActivityContactWorker writes the change an event tells to the User's Contacts.
type InstanceActivityContactWorker struct {
	river.WorkerDefaults[InstanceActivityContactArgs]

	activity *instanceactivity.UseCase
}

// NewInstanceActivityContactWorker is the worker of InstanceActivityContactArgs over the use case.
func NewInstanceActivityContactWorker(activity *instanceactivity.UseCase) *InstanceActivityContactWorker {
	return &InstanceActivityContactWorker{activity: activity}
}

func (w *InstanceActivityContactWorker) Work(ctx context.Context, job *river.Job[InstanceActivityContactArgs]) error {
	return w.activity.Follow(ctx, job.Args.Envelope)
}
