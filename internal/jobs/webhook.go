package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

// DeliverWebhookWorker sends a kept Webhook delivery to its endpoint.
type DeliverWebhookWorker struct {
	hookRetries[webhookendpoints.DeliverArgs]

	ent *scoped.Unscoped
	// mod sends the delivery, keeps the endpoint's failure state and disables it, which tells the
	// owners.
	mod *webhookendpoints.Module
}

// NewDeliverWebhookWorker builds the worker that delivers a webhook through endpoints, spreading
// its retries by jitter; an endpoint the delivery turns off is published by the module, which
// tells the owners (ADR 0105).
func NewDeliverWebhookWorker(unscoped *scoped.Unscoped, endpoints *webhookendpoints.Module, jitter webhook.HookJitter) *DeliverWebhookWorker {
	return &DeliverWebhookWorker{
		jitter: jitter,
		ent:    unscoped,
		mod:    endpoints,
	}
}

func (w *DeliverWebhookWorker) Work(ctx context.Context, job *river.Job[webhookendpoints.DeliverArgs]) error {
	// An endpoint deleted since enqueue drops the delivery.
	return riverResult(w.mod.Deliver(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.EndpointID, webhookendpoints.DeliverInput{
		DeliveryID: job.Args.DeliveryID, Attempt: attemptOf(job.JobRow),
	}))
}

// RedeliverWebhookWorker sends a kept Webhook delivery again (ADR 0345): one attempt, which its job
// does not retry. While the receiver is held the job is put off.
type RedeliverWebhookWorker struct {
	river.WorkerDefaults[webhookendpoints.RedeliverArgs]

	ent *scoped.Unscoped
	mod *webhookendpoints.Module
}

// NewRedeliverWebhookWorker builds the worker that sends a Redelivery through endpoints.
func NewRedeliverWebhookWorker(unscoped *scoped.Unscoped, endpoints *webhookendpoints.Module) *RedeliverWebhookWorker {
	return &RedeliverWebhookWorker{ent: unscoped, mod: endpoints}
}

func (w *RedeliverWebhookWorker) Work(ctx context.Context, job *river.Job[webhookendpoints.RedeliverArgs]) error {
	// The horizon runs on the Instance clock, from when the Redelivery was asked for.
	attempt := attemptOf(job.JobRow)
	attempt.CreatedAt = job.Args.RequestedAt
	return riverResult(w.mod.Redeliver(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args.EndpointID, webhookendpoints.DeliverInput{
		DeliveryID: job.Args.DeliveryID, Attempt: attempt,
	}))
}

// RequeueWebhooksWorker queues again the deliveries that waited for an endpoint that was disabled or whose
// receiver was paused (ADR 0418).
type RequeueWebhooksWorker struct {
	river.WorkerDefaults[webhookendpoints.RequeueArgs]

	ent *scoped.Unscoped
	mod *webhookendpoints.Module
}

// NewRequeueWebhooksWorker builds the worker that queues what waits again through endpoints.
func NewRequeueWebhooksWorker(unscoped *scoped.Unscoped, endpoints *webhookendpoints.Module) *RequeueWebhooksWorker {
	return &RequeueWebhooksWorker{ent: unscoped, mod: endpoints}
}

func (w *RequeueWebhooksWorker) Work(ctx context.Context, job *river.Job[webhookendpoints.RequeueArgs]) error {
	return riverResult(w.mod.Requeue(ctx, w.ent.Scoped(job.Args.WorkspaceID), job.Args, webhookendpoints.RequeueBatch))
}

// NewWebhookDispatcher is the dispatcher that keeps the deliveries of an event and queues them through
// bus. The deliveries it keeps are dated by now, the Instance clock.
func NewWebhookDispatcher(bus *events.Bus, now func() time.Time) events.WebhookDispatcher {
	return webhookDispatcher{subscriptions: webhookendpoints.NewSubscriptions(bus, now)}
}

type webhookDispatcher struct {
	subscriptions *webhookendpoints.Subscriptions
}

// Dispatch fans a domain event out to every endpoint of the workspace that receives it
// (webhookendpoints.Subscriptions). The scope comes from the caller (the webhooks consumer, which scopes
// to the event's Workspace).
func (d webhookDispatcher) Dispatch(ctx context.Context, s *scoped.Scoped, delivery events.WebhookDelivery) error {
	return d.subscriptions.Keep(ctx, s, delivery)
}
