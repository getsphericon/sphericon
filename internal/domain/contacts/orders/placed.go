package orders

import (
	"context"
	"fmt"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

// Placed is an Order by the moment it was completed, with all that became of it since.
type Placed struct {
	// ContactID is 0 for an Order of nobody known.
	ContactID int64
	At        time.Time
	// Net is what the Order comes to now: its refunds and its cancellation count, whenever they were.
	Net money.Amount
	// First tells the first Order the Contact ever placed, in any currency. An Order of nobody is none.
	First bool
}

// PlacedOver reads the Orders completed in the window w, in every currency, the earliest first.
func (*Revenues) PlacedOver(ctx context.Context, s *scoped.Scoped, w reportday.Window) ([]Placed, error) {
	var rows []struct {
		ContactID *int64          `sql:"contact_id"`
		Currency  string          `sql:"currency"`
		At        time.Time       `sql:"placed"`
		Net       decimal.Decimal `sql:"net"`
	}
	completed := append(between(w.Since, w.Until), ordermovement.KindEQ(orderfactkind.Completed))
	err := s.OrderMovement().Query().Where(completed...).
		Modify(func(sel *sql.Selector) {
			o := joinOrder(sel)
			each := sql.Table(ordermovement.Table).As("each_movement")
			placed := sel.C(ordermovement.FieldOccurredAt)
			// The Movements of an Order are found by the index of both columns.
			sel.Join(each).On(each.C(ordermovement.FieldOrderID), o.C(order.FieldID)).
				OnP(sql.ColumnsEQ(each.C(ordermovement.FieldWorkspaceID), sel.C(ordermovement.FieldWorkspaceID))).
				Select(o.C(order.FieldContactID), o.C(order.FieldCurrency)).
				AppendSelectAs(placed, "placed").
				AppendSelectAs(sql.Sum(each.C(ordermovement.FieldChange)), "net").
				GroupBy(o.C(order.FieldID), placed).
				OrderBy(placed, o.C(order.FieldID))
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("read the Orders placed: %w", err)
	}
	buyers, err := buyersBefore(ctx, s, w)
	if err != nil {
		return nil, err
	}
	out := make([]Placed, len(rows))
	for i, r := range rows {
		buyer := lo.FromPtr(r.ContactID)
		out[i] = Placed{ContactID: buyer, At: r.At, Net: money.New(r.Net, r.Currency), First: buyer != 0 && !buyers[buyer]}
		buyers[buyer] = true
	}
	return out, nil
}

// buyersBefore are the Contacts with an Order in the window w who had placed one before it.
func buyersBefore(ctx context.Context, s *scoped.Scoped, w reportday.Window) (map[int64]bool, error) {
	placed := func(when ...predicate.OrderMovement) predicate.Contact {
		completed := slices.Concat(when, []predicate.OrderMovement{ordermovement.WorkspaceID(s.WorkspaceID()), ordermovement.KindEQ(orderfactkind.Completed)})
		return contact.HasOrdersWith(order.WorkspaceID(s.WorkspaceID()), order.HasMovementsWith(completed...))
	}
	ids, err := s.Contact().Query().Where(placed(between(w.Since, w.Until)...), placed(ordermovement.OccurredAtLT(w.Since))).IDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("find the buyers of before: %w", err)
	}
	return lo.SliceToMap(ids, func(id int64) (int64, bool) { return id, true }), nil
}
