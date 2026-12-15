package jobs

import (
	"context"
	"encoding/json"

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

	EndpointID int64  `json:"endpoint_id" river:"unique"`
	EventName  string `json:"event_name"`
	DeliveryID string `json:"delivery_id" river:"unique"`
	// Body is the signed JSON payload, kept as JSON in the args, where Erasure matches inside it.
	Body json.RawMessage `json:"body"`
}

func (DeliverWebhookArgs) Kind() string { return jobkind.DeliverWebhook.Kind }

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
	// Job entry point: the args carry only the endpoint id, so the Workspace is not
	// known up front and this one read uses the Unscoped (ADR 0017).
	e, err := w.ent.WebhookEndpoint.Get(ctx, job.Args.EndpointID)
	if ent.IsNotFound(err) {
		return nil // endpoint deleted since enqueue; drop the delivery
	}
	if err != nil {
		return err
	}
	x, err := w.mod.Deliver(ctx, w.ent.Scoped(e.WorkspaceID), e, webhookendpoints.DeliverInput{
		EventName: job.Args.EventName, DeliveryID: job.Args.DeliveryID, Body: job.Args.Body,
		Attempt: attemptOf(job.JobRow),
	})
	if err != nil {
		return err
	}
	return riverResult(x)
}

// NewWebhookDispatcher is the dispatcher that queues the deliveries of an event through the river
// client of the job it runs in.
func NewWebhookDispatcher(registry *events.Registry) events.WebhookDispatcher {
	return webhookDispatcher{subscriptions: webhookendpoints.NewSubscriptions(registry)}
}

type webhookDispatcher struct {
	subscriptions *webhookendpoints.Subscriptions
}

// Dispatch fans a domain event out to every endpoint of the workspace that receives it
// (webhookendpoints.Subscriptions), enqueuing one delivery job each, all in one insert. The scope
// comes from the caller (the webhooks consumer, which scopes to the event's Workspace).
func (d webhookDispatcher) Dispatch(ctx context.Context, s *ent.Scoped, delivery events.WebhookDelivery) error {
	endpoints, err := d.subscriptions.Subscribed(ctx, s, delivery.Name)
	if err != nil || len(endpoints) == 0 {
		return err
	}
	body, err := delivery.Body(ctx)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, endpoints, func(e *ent.WebhookEndpoint) river.JobArgs {
		return DeliverWebhookArgs{
			WorkspaceID: e.WorkspaceID,
			EndpointID:  e.ID,
			EventName:   delivery.Name,
			DeliveryID:  delivery.ID,
			Body:        body,
		}
	})
}
