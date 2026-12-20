package jobs

import (
	"context"
	"encoding/json"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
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
	// Job entry point: the Workspace is the endpoint's, read by its id (ADR 0017). An endpoint
	// deleted since enqueue drops the delivery.
	s, err := endpointScope(ctx, w.ent, job.Args.EndpointID)
	if err != nil || s == nil {
		return err
	}
	x, err := w.mod.Deliver(ctx, s, job.Args.EndpointID, webhookendpoints.DeliverInput{
		EventName: job.Args.EventName, DeliveryID: job.Args.DeliveryID, Body: job.Args.Body,
		Attempt: attemptOf(job.JobRow),
	})
	if err != nil {
		return err
	}
	return riverResult(x)
}

// NewWebhookDispatcher is the dispatcher that queues the deliveries of an event in a transaction of
// the bus, held on the Contact the event names (contactlock.Queueing.WhilePresent).
func NewWebhookDispatcher(bus *events.Bus) events.WebhookDispatcher {
	return webhookDispatcher{subscriptions: webhookendpoints.NewSubscriptions(), queueing: contactlock.NewQueueing(bus)}
}

type webhookDispatcher struct {
	subscriptions *webhookendpoints.Subscriptions
	queueing      *contactlock.Queueing
}

// Dispatch fans a domain event out to every endpoint of the workspace that receives it
// (webhookendpoints.Subscriptions), queueing one delivery job each in one transaction, and none for
// an event whose Contact is gone. The scope comes from the caller (the webhooks consumer, which
// scopes to the event's Workspace).
func (d webhookDispatcher) Dispatch(ctx context.Context, s *ent.Scoped, delivery events.WebhookDelivery) error {
	return d.queueing.WhilePresent(ctx, s, delivery.ContactID, func(ts *ent.Scoped, q events.Enqueuer) error {
		endpoints, err := d.subscriptions.Subscribed(ctx, ts, delivery)
		if err != nil || len(endpoints) == 0 {
			return err
		}
		body, err := delivery.Body(ctx)
		if err != nil {
			return err
		}
		for _, e := range endpoints {
			err := q.Enqueue(ctx, DeliverWebhookArgs{
				WorkspaceID: e.WorkspaceID,
				EndpointID:  e.ID,
				EventName:   delivery.Name,
				DeliveryID:  delivery.ID,
				Body:        body,
			}, nil)
			if err != nil {
				return err
			}
		}
		return nil
	})
}
