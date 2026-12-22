package webhookendpoints

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// DeliveryRetention is how long a Webhook delivery is kept with its body (ADR 0345): a diagnostic
// record, not a fact, so its age limit does not conflict with ADR 0215.
const DeliveryRetention = 30 * 24 * time.Hour

// The unique key of a delivery (ADR 0106): Keep reads the kept ones first, so only two
// dispatches of one event at once could break it.
var _ = db.Declare(
	db.Fault("webhookdelivery_workspace_id_webhook_endpoint_id_delivery_id", "a delivery is kept once per endpoint, found first by Keep"),
)

// Keep keeps in the Workspace of s the delivery of an event to each endpoint that receives it, with
// its signed body, and returns those endpoints: the dispatcher then queues the job that sends each
// one. An endpoint that already has the delivery (a dispatch queued again) keeps the one it has. at
// is the Instance clock's now, from which the delivery's 30 days run. An event no endpoint receives
// builds no body.
func (sub *Subscriptions) Keep(ctx context.Context, s *ent.Scoped, delivery events.WebhookDelivery, at time.Time) ([]*ent.WebhookEndpoint, error) {
	endpoints, err := sub.Subscribed(ctx, s, delivery)
	if err != nil || len(endpoints) == 0 {
		return nil, err
	}
	body, err := delivery.Body(ctx)
	if err != nil {
		return nil, err
	}
	return endpoints, keep(ctx, s, endpoints, delivery, body, at)
}

func keep(ctx context.Context, s *ent.Scoped, endpoints []*ent.WebhookEndpoint, delivery events.WebhookDelivery, body []byte, at time.Time) error {
	ids := lo.Map(endpoints, func(e *ent.WebhookEndpoint, _ int) int64 { return e.ID })
	kept, err := s.WebhookDelivery().Query().
		Where(webhookdelivery.DeliveryID(delivery.ID), webhookdelivery.WebhookEndpointIDIn(ids...)).
		Select(webhookdelivery.FieldWebhookEndpointID).Ints(ctx)
	if err != nil {
		return fmt.Errorf("read the kept webhook deliveries: %w", err)
	}
	missing := lo.Reject(ids, func(id int64, _ int) bool { return lo.Contains(kept, int(id)) })
	builders := lo.Map(missing, func(id int64, _ int) *ent.WebhookDeliveryScopedCreate {
		c := s.WebhookDelivery().Create().SetWebhookEndpointID(id).SetDeliveryID(delivery.ID).
			SetEventType(delivery.Name).SetBody(body).SetCreatedAt(at).SetUpdatedAt(at)
		if delivery.ContactID != 0 {
			c.SetContactID(delivery.ContactID)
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
