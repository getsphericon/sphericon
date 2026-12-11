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

// recordsInstanceActivity wants an event that tells a fact of the Instance activity, reading the
// event alone, as a consumer's filter must.
func recordsInstanceActivity(p events.Published) bool {
	switch e := p.Event.(type) {
	case *events.WorkspaceCreated, *events.SendingDomainVerified, *events.AutomationCreated,
		*events.AutomationPublished, *events.BroadcastCreated, *events.BroadcastSendingStarted,
		*events.UserEmailConfirmed:
		return true
	case *events.LinkRequested:
		// A Sign-up asks for the link of the User it created; a request for another link asks for it
		// again, and the fact is recorded once per User all the same.
		return e.Action == events.NameUserVerificationRequested && e.UserID != 0 && e.Deliver
	}
	return false
}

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
