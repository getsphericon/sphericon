package orders

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/capturedrevenue"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

// Captured is the net revenue following a Contact's Event. It changes no Order's credit.
type Captured struct {
	Event  *ent.Event
	Amount money.Amount
}

// CapturedAfter assigns each Order to the last matching Event before its completion, within
// the current Attribution window. Only the Events, not the refunds, are bounded by the report.
func (r *Revenues) CapturedAfter(ctx context.Context, s *ent.Scoped, w reportday.Window, matching predicate.Event) ([]Captured, error) {
	ws, err := s.Workspace(ctx)
	if err != nil || ws.ReportingCurrency == nil {
		return nil, err
	}
	inPeriod := event.And(matching, event.ContactIDNotNil(), event.OccurredAtGTE(w.Since), event.OccurredAtLT(w.Until))
	rows, err := s.Event().Query().Where(inPeriod).Order(event.ByOccurredAt(), event.ByID()).
		Select(event.FieldContactID, event.FieldOccurredAt, event.FieldProperties).All(ctx)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	byContact := make(map[int64][]*ent.Event)
	for _, row := range rows {
		byContact[*row.ContactID] = append(byContact[*row.ContactID], row)
	}
	var purchases []struct {
		ContactID int64           `sql:"contact_id"`
		Placed    time.Time       `sql:"placed"`
		Amount    decimal.Decimal `sql:"amount"`
	}
	err = s.OrderMovement().Query().Where(ordermovement.HasOrderWith(order.Currency(*ws.ReportingCurrency), order.HasContactWith(contact.HasEventsWith(inPeriod)))).
		Modify(func(sel *sql.Selector) {
			o := joinOrder(sel)
			completed := sql.Table(ordermovement.Table).As("completion")
			placed := completed.C(ordermovement.FieldOccurredAt)
			sel.Join(completed).On(completed.C(ordermovement.FieldOrderID), o.C(order.FieldID)).
				Where(sql.And(sql.EQ(completed.C(ordermovement.FieldKind), string(orderfactkind.Completed)), sql.GTE(placed, w.Since))).
				Select(o.C(order.FieldContactID)).
				AppendSelectAs(placed, "placed").
				AppendSelectAs(sql.Sum(sel.C(ordermovement.FieldChange)), "amount").
				GroupBy(o.C(order.FieldID), placed)
		}).Scan(ctx, &purchases)
	if err != nil {
		return nil, err
	}
	var out []Captured
	at := func(row *ent.Event) time.Time { return row.OccurredAt }
	for _, p := range purchases {
		submit, ok := capturedrevenue.LastSubmit(byContact[p.ContactID], at, p.Placed, ws.AttributionWindowDays)
		if ok {
			out = append(out, Captured{Event: submit, Amount: money.New(p.Amount, *ws.ReportingCurrency)})
		}
	}
	return out, nil
}
