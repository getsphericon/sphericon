package webhookendpoints

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/infra/db"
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

// RedeliverArgs is the sending again of a kept delivery (ADR 0345). It is one attempt at the
// receiver: the job follows no retry schedule of the receiver's failures, and its owner decides when
// to try again. It does retry an error of ours (the database, an unusable secret) that stopped it
// before an attempt was made, a few times. The args hold no body, which is read from the kept
// delivery.
type RedeliverArgs struct {
	jobkind.Workspace

	EndpointID int64  `json:"endpoint_id"`
	DeliveryID string `json:"delivery_id"`
}

// Kind identifies the job in River.
func (RedeliverArgs) Kind() string { return "redeliver_webhook" }

// redeliverMaxAttempts bounds the retries of an error of ours, which a receiver's answer never
// causes.
const redeliverMaxAttempts = 5

// InsertOpts queues the job with the deliveries.
func (RedeliverArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: jobkind.QueueWebhooks, MaxAttempts: redeliverMaxAttempts}
}

// RequestRedelivery queues the sending again of the kept delivery of the id to the endpoint of id.
// An unknown endpoint is ErrNotFound, a disabled one ErrEndpointDisabled, and a delivery not kept
// (past Retention, or erased with its Contact) ErrDeliveryNotFound. Any kept delivery can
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
	return m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		return m.bus.EnqueueIn(ctx, ts, RedeliverArgs{WorkspaceID: s.WorkspaceID(), EndpointID: id, DeliveryID: deliveryID}, nil)
	})
}

func (m *Module) keptDelivery(ctx context.Context, s *ent.Scoped, id int64, deliveryID string) (*ent.WebhookDelivery, error) {
	return s.WebhookDelivery().Query().Where(
		webhookdelivery.WebhookEndpointID(id), webhookdelivery.DeliveryID(deliveryID),
		webhookdelivery.CreatedAtGTE(m.now().Add(-Retention)),
	).Only(ctx)
}

// Redeliver makes the one attempt of a queued Redelivery: the kept body with the delivery's
// `webhook-id`, signed now, recorded as an attempt of origin redelivery. The attempt follows no
// retry schedule and leaves the endpoint's failure run as it is: whatever the receiver answers is
// the attempt, and returns nil. An error of ours before the attempt (not a delivery outcome, such as
// an unusable secret) is returned, so the job is retried. An endpoint deleted or disabled, or a
// delivery gone, since the request sends nothing.
func (m *Module) Redeliver(ctx context.Context, s *ent.Scoped, id int64, deliveryID string) error {
	sent, ok, err := m.sendKept(ctx, s, id, deliveryID)
	if err != nil || !ok {
		return err
	}
	if sent.err != nil && sent.result.Kind == "" {
		return sent.err
	}
	var attemptID int64
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped) error {
		var err error
		attemptID, err = m.saveAttempt(ctx, ts, saved{endpoint: id, deliveryID: sent.delivery.DeliveryID, eventType: sent.delivery.EventType, origin: webhookattemptorigin.Redelivery, result: sent.result})
		return err
	})
	if err != nil {
		return err
	}
	logFailure(ctx, sent.err, attemptID, sent.delivery.DeliveryID)
	return nil
}
