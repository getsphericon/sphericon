package eventrecording

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

// ProviderOrder is the normalized order of a directly connected store.
type ProviderOrder struct {
	Origin    orderorigin.Origin
	Order     *v1.Order
	Backfill  bool
	LiveSince *time.Time
}

// RecordProviderOrderIn accepts a completed order and enqueues its effects in the caller's
// collection transaction. Live deliveries and backfills share financial identity and properties.
func (m *Module) RecordProviderOrderIn(ctx context.Context, ts *ent.Scoped, in ProviderOrder) error {
	at, err := time.Parse(time.RFC3339Nano, in.Order.GetOccurredAt())
	if err != nil {
		return eventintake.Reject("order requires a valid occurrence time")
	}
	products := make([]any, 0, len(in.Order.GetLines()))
	for _, line := range in.Order.GetLines() {
		products = append(products, map[string]any{
			string(conditiontree.LineKeyProductID): line.GetProductId(), string(conditiontree.LineKeyVariant): line.GetVariantId(),
			string(conditiontree.LineKeyName): line.GetName(), string(conditiontree.LineKeySku): line.GetSku(),
			string(conditiontree.LineKeyQuantity): line.GetQuantity(), string(conditiontree.LineKeyPrice): json.Number(line.GetUnitPrice()),
		})
	}
	input := m.settled(Input{
		Action: orders.ActionCompleted, OccurredAt: at, Backfill: in.Backfill || (in.LiveSince != nil && at.Before(*in.LiveSince)), ClientEventID: in.Order.GetExternalId(),
		Door: &Door{Namespace: fmt.Sprintf("orders:%q:%q", in.Origin.System, in.Origin.Store), LateAsBackfill: true},
		Properties: map[string]any{
			"order_system": in.Origin.System, "order_store": in.Origin.Store, "order_id": in.Order.GetExternalId(),
			"currency": in.Order.GetCurrency(), "total": json.Number(in.Order.GetTotal()), "products": products,
		},
	})
	if err := m.validateEvent(input); err != nil {
		return err
	}
	// Hold the order intake lock before referencing a Contact, as the other order intake paths do.
	if err := m.orders.LockIntake(ctx, ts); err != nil {
		return err
	}
	collected := m.collected(ts, input, input.Door.namespace())
	collected.OrderFeed = orderorigin.Direct
	if email := in.Order.GetEmail(); email != "" {
		collected.ContactID, err = m.contacts.ResolveID(ctx, ts, contacts.AliasKeys{Email: &email})
		if err != nil {
			return err
		}
	}
	return m.accept(ctx, ts, input, collected, nil)
}
