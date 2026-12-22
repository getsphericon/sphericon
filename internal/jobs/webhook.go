package jobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
)

// DeliverWebhookArgs is one delivery attempt of an event to one endpoint. river
// retries on error, so a receiver may see duplicates — DeliveryID lets it dedupe. It is unique on
// the endpoint and the delivery, so the deliveries a retried dispatch queues again are the ones
// already queued.
type DeliverWebhookArgs struct {
	jobkind.Workspace

	EndpointID int64 `json:"endpoint_id" river:"unique"`
	// DeliveryID names the kept Webhook delivery (ADR 0345): the event type and the signed body
	// are read from it, so the args hold no personal data.
	DeliveryID string `json:"delivery_id" river:"unique"`
}

func (DeliverWebhookArgs) Kind() string { return "deliver_webhook" }

func (DeliverWebhookArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{
		Queue:       QueueWebhooks,
		MaxAttempts: webhook.HookMaxAttempts(),
		UniqueOpts:  river.UniqueOpts{ByArgs: true},
	}
}

type DeliverWebhookWorker struct {
	hookRetries[DeliverWebhookArgs]

	ent *ent.Unscoped
	// mod sends the delivery, keeps the endpoint's failure state and disables it, which tells the
	// owners.
	mod *webhookendpoints.Module
}

// NewDeliverWebhookWorker builds the worker that delivers a webhook through endpoints, spreading
// its retries by jitter; an endpoint the delivery turns off is published by the module, which
// tells the owners (ADR 0105).
func NewDeliverWebhookWorker(unscoped *ent.Unscoped, endpoints *webhookendpoints.Module, jitter webhook.HookJitter) *DeliverWebhookWorker {
	return &DeliverWebhookWorker{
		jitter: jitter,
		ent:    unscoped,
		mod:    endpoints,
	}
}

func (w *DeliverWebhookWorker) Work(ctx context.Context, job *river.Job[DeliverWebhookArgs]) error {
	// Job entry point: the Workspace is the endpoint's, read by its id (ADR 0017). An endpoint
	// deleted since enqueue drops the delivery.
	s, err := endpointScope(ctx, w.ent, job.Args.EndpointID)
	if err != nil || s == nil {
		return err
	}
	x, err := w.mod.Deliver(ctx, s, job.Args.EndpointID, webhookendpoints.DeliverInput{
		DeliveryID: job.Args.DeliveryID, Attempt: attemptOf(job.JobRow),
	})
	if err != nil {
		return err
	}
	return riverResult(x)
}

// RedeliverWebhookWorker sends a kept Webhook delivery again (ADR 0345): one attempt, which its job
// does not retry.
type RedeliverWebhookWorker struct {
	river.WorkerDefaults[webhookendpoints.RedeliverArgs]

	ent *ent.Unscoped
	mod *webhookendpoints.Module
}

// NewRedeliverWebhookWorker builds the worker that sends a Redelivery through endpoints.
func NewRedeliverWebhookWorker(unscoped *ent.Unscoped, endpoints *webhookendpoints.Module) *RedeliverWebhookWorker {
	return &RedeliverWebhookWorker{ent: unscoped, mod: endpoints}
}

func (w *RedeliverWebhookWorker) Work(ctx context.Context, job *river.Job[webhookendpoints.RedeliverArgs]) error {
	s, err := endpointScope(ctx, w.ent, job.Args.EndpointID)
	if err != nil || s == nil {
		return err
	}
	return w.mod.Redeliver(ctx, s, job.Args.EndpointID, job.Args.DeliveryID)
}

// NewWebhookDispatcher is the dispatcher that queues the deliveries of an event through the river
// client of the job it runs in.
// The deliveries it keeps are dated by now, the Instance clock.
func NewWebhookDispatcher(now func() time.Time) events.WebhookDispatcher {
	return webhookDispatcher{subscriptions: webhookendpoints.NewSubscriptions(), now: now}
}

type webhookDispatcher struct {
	subscriptions *webhookendpoints.Subscriptions
	now           func() time.Time
}

// Dispatch fans a domain event out to every endpoint of the workspace that receives it
// (webhookendpoints.Subscriptions), enqueuing one delivery job each, all in one insert. The scope
// comes from the caller (the webhooks consumer, which scopes to the event's Workspace).
func (d webhookDispatcher) Dispatch(ctx context.Context, s *ent.Scoped, delivery events.WebhookDelivery) error {
	endpoints, err := d.subscriptions.Keep(ctx, s, delivery, d.now())
	if err != nil || len(endpoints) == 0 {
		return err
	}
	return jobextension.QueueEach(ctx, endpoints, func(e *ent.WebhookEndpoint) river.JobArgs {
		return DeliverWebhookArgs{WorkspaceID: e.WorkspaceID, EndpointID: e.ID, DeliveryID: delivery.ID}
	})
}
