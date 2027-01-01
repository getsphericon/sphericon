package webhookendpoints

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookwait"
)

// RequeueArgs is the queuing again of what waits for an endpoint whose pause ended or which was enabled
// (ADR 0418): the deliveries parked while it was disabled, and the jobs that sleep until the end of the
// pause. It runs in the default queue, where no backlog of deliveries stands before it.
type RequeueArgs struct {
	jobkind.Workspace

	EndpointID int64 `json:"endpoint_id"`
	// Retries is set by the endpoint's enable, which starts a new retry schedule: a delivery that waits
	// for its next try after a failure is queued again too. Anything else leaves it its time.
	Retries bool `json:"retries,omitempty"`
	// Running are the jobs of the endpoint that were under way at the first run, and may have read it as
	// it was before: what one of them is put off to is known only once it ends.
	Running []int64 `json:"running,omitempty"`
}

// Kind identifies the job in River.
func (RequeueArgs) Kind() string { return "requeue_webhook_deliveries" }

const (
	// RequeueBatch is how many deliveries a Requeue takes in one transaction.
	RequeueBatch = 500
	// requeueBatches is how many batches one run takes before it lets other jobs have the worker.
	requeueBatches = 20
	// runningWait is how long a Requeue leaves the jobs under way before it looks at them again: about as
	// long as one call to a receiver may take.
	runningWait = 10 * time.Second
)

// Requeue queues again what waits for the endpoint of args, batch of them in a transaction. It first takes
// back the jobs that sleep and parks their deliveries, and only then queues all that is parked, so that
// the oldest delivery goes first whatever it waited for. A parked one past the retry horizon is given up
// instead, with an attempt that says so. Each batch moves its deliveries and their jobs together, so
// that one that runs again, or beside another Requeue, sends nothing twice. An endpoint deleted or
// disabled since keeps what is left as it is.
//
// A job under way may have read the endpoint before it started anew, and be put off after the sleeping
// jobs were taken. So a second Requeue looks at those that were running until all of them have ended.
func (m *Module) Requeue(ctx context.Context, s *scoped.Scoped, args RequeueArgs, batch int) jobrun.Outcome {
	// Read first: a job that falls asleep from here on is either among these or found by takeBack.
	running, err := m.runningOf(ctx, s, args)
	if err != nil {
		return jobrun.Outcome{Err: err}
	}
	left := requeueBatches
	for _, take := range []func() (int, error){
		func() (int, error) { return m.takeBack(ctx, s, args, batch) },
		func() (int, error) { return m.queueParked(ctx, s, args.EndpointID, batch) },
	} {
		for taken := batch; taken == batch; left-- {
			if left == 0 {
				return jobrun.Outcome{Yield: true}
			}
			if taken, err = take(); err != nil {
				return jobrun.Outcome{Err: err}
			}
		}
	}
	if len(running) == 0 {
		return jobrun.Outcome{}
	}
	if len(args.Running) > 0 {
		return jobrun.Outcome{Wait: runningWait}
	}
	args.WorkspaceID, args.Running = s.WorkspaceID(), running
	return jobrun.Outcome{Err: m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return m.bus.EnqueueIn(ctx, ts, args, nil)
	})}
}

// senders are the kinds of the jobs that send a kept delivery.
func senders() []string { return []string{DeliverArgs{}.Kind(), RedeliverArgs{}.Kind()} }

// ofEndpoint is the match of the args of the senders of the endpoint of id.
func ofEndpoint(s *scoped.Scoped, id int64) (string, error) {
	match, err := json.Marshal(map[string]any{jobkind.WorkspaceArg: s.WorkspaceID(), "endpoint_id": id})
	return string(match), err
}

// runningOf is the jobs of the endpoint of args that are under way: any of them for the first run of a
// Requeue, and those of args.Running for a later one.
func (m *Module) runningOf(ctx context.Context, s *scoped.Scoped, args RequeueArgs) ([]int64, error) {
	match, err := ofEndpoint(s, args.EndpointID)
	if err != nil {
		return nil, err
	}
	// raw sql: the args matched by containment, which river's GIN index on args serves; river's list
	// filters stop at a job's own columns.
	params := river.NewJobListParams().Kinds(senders()...).States(rivertype.JobStateRunning).
		Where("args @> @match::jsonb", river.NamedArgs{"match": match}).First(RequeueBatch)
	if len(args.Running) > 0 {
		params = params.IDs(args.Running...)
	}
	var jobs []*rivertype.JobRow
	err = m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		jobs, err = m.bus.JobsIn(ctx, ts, params)
		return err
	})
	return lo.Map(jobs, func(job *rivertype.JobRow, _ int) int64 { return job.ID }), err
}

// takeBack takes the next batch of the sleeping jobs of the endpoint of args from the queue and says how
// many they were. The delivery of each is parked. A Redelivery has a job again at once: it goes before
// what waits, and its horizon runs on from when it was asked for.
//
// river deletes a job only while it still sleeps, under the lock of its row, so one that came due, ran
// or was taken by another Requeue is left to that. A job queued by a Requeue since the endpoint started
// anew is not taken again: it sleeps for a pause or a failure that came later.
func (m *Module) takeBack(ctx context.Context, s *scoped.Scoped, args RequeueArgs, batch int) (int, error) {
	match, err := ofEndpoint(s, args.EndpointID)
	if err != nil {
		return 0, err
	}
	asleep := []rivertype.JobState{rivertype.JobStateScheduled}
	if args.Retries {
		asleep = append(asleep, rivertype.JobStateRetryable)
	}
	taken := 0
	_, err = m.holding(ctx, s, args.EndpointID, webhookendpoint.DisabledAtIsNil(), func(ts *scoped.Scoped, e *ent.WebhookEndpoint) error {
		requeued, err := json.Marshal(map[string]any{"generation": generation(e)})
		if err != nil {
			return err
		}
		// raw sql: the args matched by containment, which river's GIN index on args serves; river's delete
		// filters stop at a job's own columns.
		jobs, err := m.bus.TakeBackIn(ctx, ts, river.NewJobDeleteManyParams().Kinds(senders()...).States(asleep...).
			Where("args @> @match::jsonb AND NOT args @> @requeued::jsonb", river.NamedArgs{"match": match, "requeued": string(requeued)}).
			First(batch))
		if err != nil || len(jobs) == 0 {
			return err
		}
		taken = len(jobs)
		return m.parkTaken(ctx, ts, e, jobs)
	})
	return taken, err
}

// parkTaken parks the deliveries of the jobs taken back from the queue, and queues the Redeliveries among
// them again.
func (m *Module) parkTaken(ctx context.Context, ts *scoped.Scoped, e *ent.WebhookEndpoint, jobs []*rivertype.JobRow) error {
	var redeliveries []river.JobArgs
	var deliveries []*rivertype.JobRow
	for _, job := range jobs {
		if job.Kind != (RedeliverArgs{}).Kind() {
			deliveries = append(deliveries, job)
			continue
		}
		var args RedeliverArgs
		if err := json.Unmarshal(job.EncodedArgs, &args); err != nil {
			return fmt.Errorf("read the args of the Redelivery job %d: %w", job.ID, err)
		}
		args.Generation = generation(e)
		redeliveries = append(redeliveries, args)
	}
	if err := moveJobs(ctx, ts, e.ID, park, deliveries); err != nil {
		return err
	}
	return m.bus.EnqueueManyIn(ctx, ts, redeliveries)
}

// moveJobs is moveKept for the deliveries the jobs send.
func moveJobs(ctx context.Context, ts *scoped.Scoped, id int64, on waitTrigger, jobs []*rivertype.JobRow) error {
	if len(jobs) == 0 {
		return nil
	}
	ids := make([]string, 0, len(jobs))
	for _, job := range jobs {
		var args DeliverArgs
		if err := json.Unmarshal(job.EncodedArgs, &args); err != nil {
			return fmt.Errorf("read the args of the delivery job %d: %w", job.ID, err)
		}
		ids = append(ids, args.DeliveryID)
	}
	return moveKept(ctx, ts, id, on, ids...)
}

// queueParked gives the next batch of the parked deliveries of the endpoint of id their jobs, the oldest
// first, and says how many they were. Those past the retry horizon are given up.
func (m *Module) queueParked(ctx context.Context, s *scoped.Scoped, id int64, batch int) (int, error) {
	taken := 0
	_, err := m.holding(ctx, s, id, webhookendpoint.DisabledAtIsNil(), func(ts *scoped.Scoped, e *ent.WebhookEndpoint) error {
		parked, err := ts.WebhookDelivery().Query().
			Where(webhookdelivery.WebhookEndpointID(id), inWait(webhookwait.Parked)).
			Order(ent.Asc(webhookdelivery.FieldCreatedAt, webhookdelivery.FieldID)).Limit(batch).
			Select(webhookdelivery.FieldID, webhookdelivery.FieldDeliveryID, webhookdelivery.FieldEventType, webhookdelivery.FieldCreatedAt).
			ForUpdate().All(ctx)
		if err != nil {
			return err
		}
		taken = len(parked)
		expired, live := lo.FilterReject(parked, func(d *ent.WebhookDelivery, _ int) bool { return m.pastHorizon(d) })
		if err := m.expireParked(ctx, ts, id, expired); err != nil {
			return err
		}
		return m.queueLive(ctx, ts, e, live)
	})
	return taken, err
}

// queueLive gives each parked delivery a job. One whose job of this generation has ended had its turn since
// the endpoint started anew, by an older job that ran beside it, and waits for nothing.
func (m *Module) queueLive(ctx context.Context, ts *scoped.Scoped, e *ent.WebhookEndpoint, parked []*ent.WebhookDelivery) error {
	if len(parked) == 0 {
		return nil
	}
	if err := moveWait(ctx, ts, webhookwait.Parked, requeue, idsOf(parked)...); err != nil {
		return err
	}
	standing, err := m.bus.EnqueueManyNewIn(ctx, ts, lo.Map(parked, func(d *ent.WebhookDelivery, _ int) river.JobArgs {
		return DeliverArgs{WorkspaceID: e.WorkspaceID, EndpointID: e.ID, DeliveryID: d.DeliveryID, Generation: generation(e)}
	}))
	if err != nil {
		return err
	}
	ended := lo.Filter(standing, func(job *rivertype.JobRow, _ int) bool { return job.FinalizedAt != nil })
	return moveJobs(ctx, ts, e.ID, settle, ended)
}

// expireParked gives up the parked deliveries.
func (m *Module) expireParked(ctx context.Context, ts *scoped.Scoped, id int64, parked []*ent.WebhookDelivery) error {
	if len(parked) == 0 {
		return nil
	}
	if err := moveWait(ctx, ts, webhookwait.Parked, settle, idsOf(parked)...); err != nil {
		return err
	}
	return m.saveAttempts(ctx, ts, lo.Map(parked, func(d *ent.WebhookDelivery, _ int) saved {
		return expiredAttempt(id, d, webhookattemptorigin.Schedule)
	})...)
}
