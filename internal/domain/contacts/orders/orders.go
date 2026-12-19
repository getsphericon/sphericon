package orders

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/heldorderevent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

// Module builds Orders and their Movements from stored order Events and credits each Order to
// the message last clicked (ADR 0064). Its functions take the Workspace-scoped client; the one
// place that scopes it is the event subscriber (docs/architecture/events-and-jobs.md).
type Module struct {
	bus        *events.Bus
	workspaces *workspaces.Module
	now        func() time.Time
}

// New builds Orders with the bus that reserves Event receipts, the Workspace settings owner
// and the clock that dates new financial inputs and credit withdrawals.
func New(ws *workspaces.Module, bus *events.Bus, now func() time.Time) *Module {
	return &Module{workspaces: ws, bus: bus, now: now}
}

// The unique keys deduplicate financial facts under the Workspace's orders lock (ADR 0106).
var _ = db.Declare(
	db.Fault("order_workspace_id_origin_key_order_id", "Record inserts the Order ON CONFLICT DO NOTHING"),
	db.Fault("heldorderevent_workspace_id_event_id", "hold inserts the held Event ON CONFLICT DO NOTHING"),
	db.Fault("orderfact_workspace_id_event_key", "restatement.retain inserts the Event ON CONFLICT DO NOTHING"),
	db.Fault("orderfact_workspace_id_order_key", "restatement.retain inserts the completion ON CONFLICT DO NOTHING"),
	db.Fault("orderfact_workspace_id_order_key_refund_key", "restatement.retain inserts the refund ON CONFLICT DO NOTHING"),
)

// Prepare runs before the transaction of Record, on its own: the first Order Completed a
// Workspace reads makes its currency the Reporting currency while none is set. A repeat finds one
// set and changes nothing.
func (m *Module) Prepare(ctx context.Context, s *ent.Scoped, in events.OrderEvent) error {
	if in.Action != ActionCompleted {
		return nil
	}
	parsed, err := Parse(in.Action, in.Properties, nil)
	if err != nil {
		return err
	}
	w, err := s.Workspace(ctx)
	if err != nil {
		return fmt.Errorf("read the Workspace: %w", err)
	}
	if w.ReportingCurrency != nil {
		return nil // set already: no transaction for every Order
	}
	if err := m.workspaces.AdoptReportingCurrency(ctx, s, parsed.Currency); err != nil {
		return fmt.Errorf("adopt the currency of order %q: %w", parsed.OrderID, err)
	}
	return nil
}

// Record applies one order Event to the Workspace behind s, which runs inside a transaction
// that serialises the order Events of the Workspace (the events package takes the lock). An
// Order Completed creates the Order and its first Movement (a repeat of the same order_id changes
// nothing), applies its credit and then applies the Events that were held for it. An
// Updated, Refunded or Cancelled restates the Order's Movements from its own time onward. It is
// held until the Order exists, and one that names no currency is in the Order's own.
func (m *Module) Record(ctx context.Context, s *ent.Scoped, in events.OrderEvent, credit *Credit) error {
	if in.Action != ActionCompleted {
		return m.adjust(ctx, s, in)
	}
	parsed, err := Parse(in.Action, in.Properties, nil)
	if err != nil {
		return err
	}
	return m.complete(ctx, s, in, parsed, credit)
}

func (m *Module) complete(ctx context.Context, s *ent.Scoped, in events.OrderEvent, parsed Parsed, credit *Credit) error {
	create := s.Order().Create().SetOrderID(parsed.OrderID).SetOriginKey(in.OriginKey).SetCurrency(parsed.Currency)
	if in.ContactID != 0 {
		// Delivery is asynchronous, so the Contact may be gone by now: the Order is kept
		// unlinked rather than violating the contact_id foreign key (contactlock.Referenced).
		linked, err := contactlock.New().Referenced(ctx, s, in.ContactID)
		if err != nil {
			return fmt.Errorf("resolve the Contact of order %q: %w", parsed.OrderID, err)
		}
		if linked != 0 {
			create.SetContactID(in.ContactID)
			credit.apply(create)
		}
	}
	id, err := create.OnConflictColumns(order.FieldWorkspaceID, order.FieldOriginKey, order.FieldOrderID).DoNothing().ID(ctx)
	inserted, err := db.Inserted(err)
	switch {
	case err != nil:
		return fmt.Errorf("create order %q: %w", parsed.OrderID, err)
	case !inserted:
		return nil // the same order_id again: nothing changes
	}
	ord, err := s.Order().Get(ctx, id)
	if err != nil {
		return fmt.Errorf("read the new order %q: %w", parsed.OrderID, err)
	}
	r := restatement{ord: ord}
	if err := r.retain(ctx, s, orderfactkind.Completed, parsed, in.EventID, in.OccurredAt); err != nil {
		return err
	}
	if err := m.drainHeld(ctx, s, &r); err != nil {
		return err
	}
	return r.run(ctx, s)
}

// drainHeld retains the Events that arrived before the Order Completed into r and drops them; the
// caller restates the Order once for all of them. One that names no currency is in the Order's;
// one that can no longer be read is dropped with a log line.
func (m *Module) drainHeld(ctx context.Context, s *ent.Scoped, r *restatement) error {
	ord := r.ord
	held, err := s.HeldOrderEvent().Query().Where(heldorderevent.OriginKey(ord.OriginKey), heldorderevent.OrderID(ord.OrderID)).
		Order(ent.Asc(heldorderevent.FieldOccurredAt, heldorderevent.FieldSubmicroNanos, heldorderevent.FieldEventID)).All(ctx)
	if err != nil {
		return fmt.Errorf("read the Events held for order %q: %w", ord.OrderID, err)
	}
	for _, h := range held {
		action := actionOf(h.Kind)
		occurredAt := h.OccurredAt.Add(time.Duration(h.SubmicroNanos))
		// A held amount is decimal text so decoding its JSON properties never rounds it.
		if text, ok := h.Properties[propTotal].(string); ok {
			h.Properties[propTotal] = json.Number(text)
		}
		p, err := Parse(action, h.Properties, &ord.Currency)
		if IsRefusal(err) {
			slog.WarnContext(ctx, "held order event not read", "reason", err.Error(), "event_id", h.EventID)
		} else if err != nil {
			return err
		} else if err := r.adjust(ctx, s, factKindOf(h.Kind), p, h.EventID, occurredAt); err != nil {
			return err
		}
		if err := s.HeldOrderEvent().DeleteOneID(h.ID).Exec(ctx); err != nil {
			return fmt.Errorf("drop a held Event of order %q: %w", ord.OrderID, err)
		}
	}
	return nil
}

func (m *Module) adjust(ctx context.Context, s *ent.Scoped, in events.OrderEvent) error {
	orderID, _ := in.Properties[OrderIDProperty].(string)
	found, err := s.Order().Query().Where(order.OriginKey(in.OriginKey), order.OrderID(orderID)).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return m.hold(ctx, s, in)
	}
	if err != nil {
		return fmt.Errorf("read order %q: %w", orderID, err)
	}
	parsed, err := Parse(in.Action, in.Properties, &found.Currency)
	if IsRefusal(err) {
		// Ingest checked an Event without a currency only as a number while its Order was not
		// known; the Order recorded since may have fewer places. It is not read, as a held one
		// is not (drainHeld).
		slog.WarnContext(ctx, "order event not read", "reason", err.Error(), "event_id", in.EventID)
		return nil
	}
	if err != nil {
		return err
	}
	r := restatement{ord: found}
	if err := r.adjust(ctx, s, kindOf(in.Action), parsed, in.EventID, in.OccurredAt); err != nil {
		return err
	}
	return r.run(ctx, s)
}

// hold keeps an Updated, Refunded or Cancelled as sent, to be read when its Order Completed
// arrives.
func (m *Module) hold(ctx context.Context, s *ent.Scoped, in events.OrderEvent) error {
	orderID, _ := in.Properties[OrderIDProperty].(string)
	micro, nanos := sourceTime(in.OccurredAt)
	props := Read(in.Properties)
	if amount := props[propTotal]; amount != nil {
		text, err := money.TextOf(amount)
		if err != nil {
			return err
		}
		props[propTotal] = text
	}
	err := s.HeldOrderEvent().Create().
		SetOrderID(orderID).SetOriginKey(in.OriginKey).
		SetKind(heldKindOf(kindOf(in.Action))).
		SetProperties(props).
		SetEventID(in.EventID).
		SetOccurredAt(micro).
		SetSubmicroNanos(nanos).
		OnConflictColumns(heldorderevent.FieldWorkspaceID, heldorderevent.FieldEventID).DoNothing().Exec(ctx)
	_, err = db.Inserted(err)
	if err != nil {
		return fmt.Errorf("hold an Event of order %q: %w", orderID, err)
	}
	return nil
}

func actionOf(k heldorderevent.Kind) string {
	switch k {
	case heldorderevent.KindUpdated:
		return ActionUpdated
	case heldorderevent.KindRefunded:
		return ActionRefunded
	case heldorderevent.KindCancelled:
		return ActionCancelled
	}
	panic("orders: unknown held Event kind " + string(k))
}

// kindOf is the kind of the financial fact an Updated, Refunded or Cancelled Event retains: the
// one decision per action, which heldKindOf reads again for a held Event. The purchase is the
// Order's own and is never read from an Event here.
func kindOf(action string) orderfactkind.Kind {
	switch action {
	case ActionUpdated:
		return orderfactkind.Updated
	case ActionRefunded:
		return orderfactkind.Refunded
	case ActionCancelled:
		return orderfactkind.Cancelled
	}
	panic("orders: no retained kind for the action " + action)
}

// heldKindOf is the kind a fact of the given kind is held as while its Order is unknown; the
// purchase is never held.
func heldKindOf(k orderfactkind.Kind) heldorderevent.Kind {
	switch k {
	case orderfactkind.Updated:
		return heldorderevent.KindUpdated
	case orderfactkind.Refunded:
		return heldorderevent.KindRefunded
	case orderfactkind.Cancelled:
		return heldorderevent.KindCancelled
	case orderfactkind.Completed:
		panic("orders: the purchase is never held")
	}
	panic("orders: unknown fact kind " + string(k))
}

// factKindOf is the kind of the financial fact a held Event becomes once its Order exists: a held
// Event is never the purchase, which is the Order's own.
func factKindOf(k heldorderevent.Kind) orderfactkind.Kind {
	switch k {
	case heldorderevent.KindUpdated:
		return orderfactkind.Updated
	case heldorderevent.KindRefunded:
		return orderfactkind.Refunded
	case heldorderevent.KindCancelled:
		return orderfactkind.Cancelled
	}
	panic("orders: unknown held Event kind " + string(k))
}

// adjust retains an Updated, Refunded or Cancelled, unless it is in another currency than its Order.
func (r *restatement) adjust(ctx context.Context, s *ent.Scoped, kind orderfactkind.Kind, p Parsed, eventKey string, at time.Time) error {
	if p.Currency != r.ord.Currency {
		slog.WarnContext(ctx, "order event in another currency than its order not read", "event_key", eventKey)
		return nil
	}
	return r.retain(ctx, s, kind, p, eventKey, at)
}
