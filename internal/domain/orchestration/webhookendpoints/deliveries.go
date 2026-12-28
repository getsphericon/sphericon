package webhookendpoints

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// Retention is how long a Webhook attempt and a Webhook delivery are kept (ADR 0345): a diagnostic
// record, not a fact, so its age limit does not conflict with ADR 0215.
const Retention = 30 * 24 * time.Hour

// The unique key of a delivery (ADR 0106): Keep inserts with ON CONFLICT DO NOTHING, so a dispatch
// queued again never violates it.
var _ = db.Declare(
	db.Fault("webhookdelivery_workspace_id_webhook_endpoint_id_delivery_id", "a delivery is kept once per endpoint, by an insert that does nothing on a conflict"),
)

// Keep keeps in the Workspace of s the delivery of an event to each endpoint that receives it, with
// its signed body, and returns those endpoints: the dispatcher then queues the job that sends each
// one. An endpoint that already has the delivery (a dispatch queued again) keeps the one it has. The
// delivery is dated by the Instance clock, from which its 30 days run. An event no endpoint
// receives builds no body.
//
// Nothing about an erased Contact leaves (ADR 0021): an event that names a Contact gone since it was
// published keeps no delivery. The Contact is read only once an endpoint is found, as most events
// reach none. An event that names only a Destination, an Audit entry and contact.erased name no
// Contact.
func (sub *Subscriptions) Keep(ctx context.Context, s *ent.Scoped, delivery events.WebhookDelivery) ([]*ent.WebhookEndpoint, error) {
	endpoints, err := sub.Subscribed(ctx, s, delivery)
	if err != nil || len(endpoints) == 0 {
		return nil, err
	}
	if delivery.ContactID != 0 {
		there, err := s.Contact().Query().Where(contact.ID(delivery.ContactID)).Exist(ctx)
		if err != nil || !there {
			return nil, err
		}
	}
	body, err := delivery.Body(ctx)
	if err != nil {
		return nil, err
	}
	at := sub.now()
	builders := lo.Map(endpoints, func(e *ent.WebhookEndpoint, _ int) *ent.WebhookDeliveryScopedCreate {
		c := s.WebhookDelivery().Create().SetWebhookEndpointID(e.ID).SetDeliveryID(delivery.ID).
			SetEventType(delivery.Name).SetBody(body).SetCreatedAt(at).SetUpdatedAt(at)
		if delivery.ContactID != 0 {
			c.SetContactID(delivery.ContactID)
		}
		return c
	})
	err = s.WebhookDelivery().CreateBulk(builders...).
		OnConflictColumns(webhookdelivery.FieldWorkspaceID, webhookdelivery.FieldWebhookEndpointID, webhookdelivery.FieldDeliveryID).
		DoNothing().Exec(ctx)
	if _, err := db.Inserted(err); err != nil {
		return nil, fmt.Errorf("keep the webhook deliveries: %w", err)
	}
	return endpoints, nil
}

// PruneDeliveries deletes the Webhook deliveries of every Workspace kept past Retention, a batch at
// a time, and returns how many it deleted.
func (m *Module) PruneDeliveries(ctx context.Context, unscoped *ent.Unscoped, batchSize int) (int, error) {
	old := webhookdelivery.CreatedAtLT(m.now().Add(-Retention))
	batch := db.BatchBy(batchSize, webhookdelivery.FieldCreatedAt, old)
	deleted, err := drain.Batches(batchSize, func() (int, error) {
		return unscoped.WebhookDelivery.Delete().Where(batch).Exec(ctx)
	})
	if err != nil {
		return deleted, fmt.Errorf("delete webhook deliveries batch: %w", err)
	}
	return deleted, nil
}
