package webhookendpoints

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"
)

var (
	// ErrDeliveryNotFound: no such delivery is kept for the endpoint, as one aged out or erased with
	// its Contact is not (a 404).
	ErrDeliveryNotFound = validation.NotFound("webhooks: webhook delivery not found", i18n.ErrorsWebhookDeliveryNotFound)
	// ErrEndpointDisabled: a Redelivery to a disabled endpoint; it is enabled first, on purpose.
	ErrEndpointDisabled = validation.Conflict("webhooks: the webhook endpoint is disabled", i18n.ErrorsWebhookEndpointDisabled).Coded(validation.CodeWebhookEndpointDisabled)
)

// RedeliverArgs is the one attempt at sending a kept delivery again (ADR 0345). The job is not
// retried: the attempt is the whole Redelivery, and its owner decides when to try again. The args
// hold no body, which is read from the kept delivery.
type RedeliverArgs struct {
	jobkind.Workspace

	EndpointID int64  `json:"endpoint_id"`
	DeliveryID string `json:"delivery_id"`
}

// Kind identifies the job in River.
func (RedeliverArgs) Kind() string { return "redeliver_webhook" }

// InsertOpts queues the job with the deliveries, for one attempt.
func (RedeliverArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: jobkind.QueueWebhooks, MaxAttempts: 1}
}

// RequestRedelivery queues the sending again of the kept delivery of the id to the endpoint of id.
// An unknown endpoint is ErrNotFound, a disabled one ErrEndpointDisabled, and a delivery not kept
// (past DeliveryRetention, or erased with its Contact) ErrDeliveryNotFound. Any kept delivery can
// be sent again, whether it was delivered or given up.
func (m *Module) RequestRedelivery(ctx context.Context, s *ent.Scoped, id int64, deliveryID string) error {
	e, err := s.WebhookEndpoint().Query().Where(webhookendpoint.ID(id)).Only(ctx)
	if err != nil {
		return db.NotFoundAs(err, ErrNotFound)
	}
	if e.DisabledAt != nil {
		return ErrEndpointDisabled
	}
	if _, err := m.keptDelivery(ctx, s, id, deliveryID); err != nil {
		return db.NotFoundAs(err, ErrDeliveryNotFound)
	}
	return m.bus.WithinScopedEnqueueTx(ctx, s, func(_ *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		return q.Enqueue(ctx, RedeliverArgs{WorkspaceID: s.WorkspaceID(), EndpointID: id, DeliveryID: deliveryID}, nil)
	})
}

func (m *Module) keptDelivery(ctx context.Context, s *ent.Scoped, id int64, deliveryID string) (*ent.WebhookDelivery, error) {
	return s.WebhookDelivery().Query().Where(
		webhookdelivery.WebhookEndpointID(id), webhookdelivery.DeliveryID(deliveryID),
		webhookdelivery.CreatedAtGTE(m.now().Add(-DeliveryRetention)),
	).Only(ctx)
}

// Redeliver makes the one attempt of a queued Redelivery: the kept body with the delivery's
// `webhook-id`, signed now, recorded as an attempt of origin redelivery. The attempt follows no
// retry schedule and leaves the endpoint's failure run as it is. An endpoint deleted or disabled,
// or a delivery gone, since the request sends nothing.
func (m *Module) Redeliver(ctx context.Context, s *ent.Scoped, id int64, deliveryID string) error {
	e, err := s.WebhookEndpoint().Query().Where(webhookendpoint.ID(id)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	kept, err := m.keptDelivery(ctx, s, id, deliveryID)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if IsSuppressionAction(kept.EventType) && !receives(e.EventTypes, events.WebhookDelivery{Name: kept.EventType, Explicit: true}) {
		return nil
	}
	to, ok, err := m.DeliveryTo(e)
	if err != nil || !ok {
		return err
	}
	res, err := m.send(ctx, e, to.Secret, to.PreviousSecret, kept.DeliveryID, kept.Body)
	if err != nil && res.Kind == "" {
		return err // not a delivery outcome (for example, an unusable secret)
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return m.saveAttempt(ctx, ts, id, kept.DeliveryID, kept.EventType, webhookattemptorigin.Redelivery, res)
	})
}
