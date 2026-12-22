package webhookendpoints

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// DeliveryRetention is how long a Webhook delivery is kept with its body (ADR 0345): a diagnostic
// record, not a fact, so its age limit does not conflict with ADR 0215.
const DeliveryRetention = 30 * 24 * time.Hour

// RecordInput is one event to keep for each of the endpoints it goes to: the id a receiver drops a
// repeat by, the event's type, the Contact it concerns (0 for none) and its signed body.
type RecordInput struct {
	DeliveryID, EventType string
	ContactID             int64
	Body                  []byte
	// At is when the delivery is kept, by the Instance clock: its 30 days run from it.
	At time.Time
}

// The unique key of a delivery (ADR 0106): RecordDeliveries reads the kept ones first, so only two
// dispatches of one event at once could break it.
var _ = db.Declare(
	db.Fault("webhookdelivery_workspace_id_webhook_endpoint_id_delivery_id", "a delivery is kept once per endpoint, found first by RecordDeliveries"),
)

// RecordDeliveries keeps in the Workspace of s the delivery of an event to each of endpoints, with
// its signed body, before the job that sends it is queued. An endpoint that already has the
// delivery (a dispatch queued again) keeps the one it has.
func (*Subscriptions) RecordDeliveries(ctx context.Context, s *ent.Scoped, endpoints []*ent.WebhookEndpoint, in RecordInput) error {
	ids := lo.Map(endpoints, func(e *ent.WebhookEndpoint, _ int) int64 { return e.ID })
	kept, err := s.WebhookDelivery().Query().
		Where(webhookdelivery.DeliveryID(in.DeliveryID), webhookdelivery.WebhookEndpointIDIn(ids...)).
		Select(webhookdelivery.FieldWebhookEndpointID).Ints(ctx)
	if err != nil {
		return fmt.Errorf("read the kept webhook deliveries: %w", err)
	}
	missing := lo.Reject(ids, func(id int64, _ int) bool { return lo.Contains(kept, int(id)) })
	builders := lo.Map(missing, func(id int64, _ int) *ent.WebhookDeliveryScopedCreate {
		c := s.WebhookDelivery().Create().SetWebhookEndpointID(id).SetDeliveryID(in.DeliveryID).
			SetEventType(in.EventType).SetBody(in.Body).SetCreatedAt(in.At).SetUpdatedAt(in.At)
		if in.ContactID != 0 {
			c.SetContactID(in.ContactID)
		}
		return c
	})
	if len(builders) == 0 {
		return nil
	}
	if _, err := s.WebhookDelivery().CreateBulk(builders...).Save(ctx); err != nil {
		return fmt.Errorf("keep the webhook deliveries: %w", err)
	}
	return nil
}

// PruneDeliveries deletes the Webhook deliveries of every Workspace kept past DeliveryRetention, a
// batch at a time.
func (m *Module) PruneDeliveries(ctx context.Context, unscoped *ent.Unscoped, batchSize int) error {
	old := webhookdelivery.CreatedAtLT(m.now().Add(-DeliveryRetention))
	batch := db.BatchBy(batchSize, webhookdelivery.FieldCreatedAt, old)
	_, err := drain.Batches(batchSize, func() (int, error) {
		return unscoped.WebhookDelivery.Delete().Where(batch).Exec(ctx)
	})
	if err != nil {
		return fmt.Errorf("delete webhook deliveries batch: %w", err)
	}
	return nil
}
