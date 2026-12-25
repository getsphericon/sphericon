package eventrecording

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

// ProviderOrder is the normalized order of a directly connected store.
type ProviderOrder struct {
	Origin     orderorigin.Origin
	Order      *v1.Order
	Historical bool
	LiveSince  *time.Time
	Delivery   BusinessEvent
}

// RecordProviderOrderIn accepts a completed order and enqueues its effects in the caller's
// collection transaction. Live deliveries and backfills share financial identity and properties.
func (m *Module) RecordProviderOrderIn(ctx context.Context, ts *ent.Scoped, fact ProviderOrder) (bool, error) {
	at, err := time.Parse(time.RFC3339Nano, fact.Order.GetOccurredAt())
	if err != nil {
		return false, eventintake.Reject("order requires a valid occurrence time")
	}
	products := make([]any, 0, len(fact.Order.GetLines()))
	for _, line := range fact.Order.GetLines() {
		products = append(products, map[string]any{
			string(conditiontree.LineKeyProductID): line.GetProductId(), string(conditiontree.LineKeyVariant): line.GetVariantId(),
			string(conditiontree.LineKeyName): line.GetName(), string(conditiontree.LineKeySku): line.GetSku(),
			string(conditiontree.LineKeyQuantity): json.Number(line.GetQuantity()), string(conditiontree.LineKeyPrice): json.Number(line.GetUnitPrice()),
		})
	}
	in := m.settled(Input{
		Action: orders.ActionCompleted, OccurredAt: at, Backfill: fact.Historical || (fact.LiveSince != nil && at.Before(*fact.LiveSince)), ClientEventID: fact.Order.GetExternalId(),
		Door: &Door{Namespace: fmt.Sprintf("orders:%q:%q", fact.Origin.System, fact.Origin.Store), LateAsBackfill: true, ReceivedAt: fact.Delivery.ReceivedAt},
		Properties: map[string]any{
			"order_system": fact.Origin.System, "order_store": fact.Origin.Store, "order_id": fact.Order.GetExternalId(),
			"currency": fact.Order.GetCurrency(), "total": json.Number(fact.Order.GetTotal()), "products": products,
		},
	})
	if err := m.validateEvent(in); err != nil {
		return false, err
	}
	// Hold the order intake lock before referencing a Contact, as the other order intake paths do.
	if err := m.orders.LockIntake(ctx, ts); err != nil {
		return false, err
	}
	collected := m.collected(ts, in, in.Door.namespace())
	collected.OrderFeed = orderorigin.Direct
	keys := contacts.AliasKeys{
		SubjectID: lo.EmptyableToPtr(fact.Delivery.Operation.GetUserId()),
		Email:     lo.EmptyableToPtr(cmp.Or(fact.Order.GetEmail(), fact.Delivery.Operation.GetEmail())),
		Phone:     lo.EmptyableToPtr(fact.Delivery.Operation.GetPhone()),
	}
	collected.ContactID, err = m.businessContactReference(ctx, ts, keys, fact.Delivery)
	if err != nil {
		return false, err
	}
	if collected.ContactID == 0 {
		if !namesBusinessPerson(keys) && fact.Delivery.Operation != nil {
			// Erasure strips the customer from a durable delivery. Its financial fact still applies.
			return true, m.accept(ctx, ts, in, collected, nil)
		}
		if in.Backfill || !namesBusinessPerson(keys) {
			return false, nil
		}
	}
	return true, m.acceptBusinessClaim(ctx, ts, in, collected, keys, nil)
}
