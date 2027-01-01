package webhookendpoints

import (
	"context"
	"fmt"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookdelivery"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookwait"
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
// its signed body. The job that sends each one is queued in the same transaction, so a delivery that
// waits has its job. An endpoint that already has the delivery (a dispatch queued again) keeps the one it
// has, and its job. The delivery is dated by the Instance clock,
// from which its 30 days and its retry horizon run. An event no endpoint receives builds no body.
//
// Nothing about an erased Contact leaves (ADR 0021): an event that names a Contact gone since it was
// published keeps no delivery. The Contact is read only once an endpoint is found, as most events
// reach none. An event that names only a Destination, an Audit entry and contact.erased name no
// Contact.
func (sub *Subscriptions) Keep(ctx context.Context, s *scoped.Scoped, delivery events.WebhookDelivery) error {
	endpoints, err := sub.Subscribed(ctx, s, delivery)
	if err != nil || len(endpoints) == 0 {
		return err
	}
	if delivery.ContactID != 0 {
		there, err := s.Contact().Query().Where(contact.ID(delivery.ContactID)).Exist(ctx)
		if err != nil || !there {
			return err
		}
	}
	body, err := delivery.Body(ctx)
	if err != nil {
		return err
	}
	return sub.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		if err := sub.keep(ctx, ts, endpoints, delivery, body); err != nil {
			return err
		}
		return sub.bus.EnqueueManyIn(ctx, ts, lo.Map(endpoints, func(e *ent.WebhookEndpoint, _ int) river.JobArgs {
			return DeliverArgs{WorkspaceID: e.WorkspaceID, EndpointID: e.ID, DeliveryID: delivery.ID}
		}))
	})
}

// keep stores the delivery of the event to each of the endpoints, unless it is stored already.
func (sub *Subscriptions) keep(ctx context.Context, ts *scoped.Scoped, endpoints []*ent.WebhookEndpoint, delivery events.WebhookDelivery, body []byte) error {
	at := sub.now()
	builders := lo.Map(endpoints, func(e *ent.WebhookEndpoint, _ int) *scoped.WebhookDeliveryScopedCreate {
		c := ts.WebhookDelivery().Create().SetWebhookEndpointID(e.ID).SetDeliveryID(delivery.ID).
			SetEventType(delivery.Name).SetBody(body).SetWaitState(webhookwait.Waiting).SetCreatedAt(at).SetUpdatedAt(at)
		if delivery.ContactID != 0 {
			c.SetContactID(delivery.ContactID)
		}
		return c
	})
	err := ts.WebhookDelivery().CreateBulk(builders...).
		OnConflictColumns(webhookdelivery.FieldWorkspaceID, webhookdelivery.FieldWebhookEndpointID, webhookdelivery.FieldDeliveryID).
		DoNothing().Exec(ctx)
	if _, err := db.Inserted(err); err != nil {
		return fmt.Errorf("keep the webhook deliveries: %w", err)
	}
	return nil
}

// PruneDeliveries deletes the Webhook deliveries of every Workspace kept past Retention, a batch at
// a time, and returns how many it deleted.
func (m *Module) PruneDeliveries(ctx context.Context, unscoped *scoped.Unscoped, batchSize int) (int, error) {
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
