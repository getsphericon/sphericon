package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/usecase/messageobservation"
)

// MessageObservationArgs deliberately carries no personal envelope: accepted measurements
// survive Erasure and only update the anonymous delivery record's report stamps.
type MessageObservationArgs struct {
	jobkind.Workspace

	Observation outboundmessages.Observation `json:"observation"`
}

func (MessageObservationArgs) Kind() string { return "event_message_observation" }
func (MessageObservationArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: events.QueueEvents}
}

func observesMessage(p events.Published) bool {
	_, ok := outboundmessages.ObservationOf(p.Envelope, p.Event)
	return ok
}
func observeMessage(p events.Published) (river.JobArgs, error) {
	observation, _ := outboundmessages.ObservationOf(p.Envelope, p.Event)
	return MessageObservationArgs{WorkspaceID: p.Envelope.WorkspaceID, Observation: observation}, nil
}

type MessageObservationWorker struct {
	river.WorkerDefaults[MessageObservationArgs]

	ent          *ent.Client
	observations *messageobservation.UseCase
}

func NewMessageObservationWorker(client *ent.Client, observations *messageobservation.UseCase) *MessageObservationWorker {
	return &MessageObservationWorker{ent: client, observations: observations}
}
func (w *MessageObservationWorker) Work(ctx context.Context, job *river.Job[MessageObservationArgs]) error {
	return w.observations.Record(ctx, scoped.New(w.ent, job.Args.WorkspaceID), job.Args.Observation)
}
