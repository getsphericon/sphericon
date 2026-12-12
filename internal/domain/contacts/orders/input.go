package orders

import (
	"cmp"
	"encoding/json"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
)

// FinancialInput is the part of an accepted shop Event needed to project its Order.
// Its client-supplied Event and refund identities are opaque within the Workspace.
type FinancialInput struct {
	Action    string `json:"action"`
	OrderID   string `json:"orderId"`
	EventKey  string `json:"eventKey"`
	RefundKey string `json:"refundKey,omitempty"`
	// Decimal text survives the queue driver's JSON round trip without rounding a held amount.
	Total       string    `json:"total,omitempty"`
	Currency    string    `json:"currency,omitempty"`
	OccurredAt  time.Time `json:"occurredAt"`
	SourceRowID int64     `json:"sourceRowId,omitempty"`
	// Lines are the lines of the products of a Completed or Updated: null when it sent none, which
	// differs from an empty list that says the Order has no line. They hold no personal identifier.
	Lines []Line `json:"lines,omitzero"`
}

// FinancialInputOf selects the validated financial properties while the original Event and its
// exact decimal values are available. No personal identifier crosses the job boundary.
func FinancialInputOf(p events.Published) (FinancialInput, error) {
	action := p.Projection.Action
	parsed, err := Parse(action, p.Projection.Properties, nil)
	if err != nil {
		return FinancialInput{}, err
	}
	ws := p.Envelope.WorkspaceID
	in := FinancialInput{
		Action: action, OrderID: parsed.OrderID, Currency: parsed.Currency, Total: parsed.Decimal,
		RefundKey: parsed.refundKey(ws), OccurredAt: p.Envelope.OccurredAt, Lines: parsed.Lines,
	}
	switch {
	case action == ActionCompleted:
		in.EventKey = financialKey(ws, "order", parsed.OrderID)
	case in.RefundKey != "":
		in.EventKey = in.RefundKey
	default:
		in.EventKey = financialKey(ws, "event", cmp.Or(p.Envelope.DedupKey, p.Envelope.ID))
	}
	if CanAttribute(action, p.Projection.ContactID) {
		// An anonymous Event can later be stitched. Only consult the row of a completion
		// that already belonged to a Contact when the shop sent it.
		in.SourceRowID = p.EventRowID
	}
	return in, nil
}

// CanAttribute reports whether the Order may take credit from this Contact's clicks.
func CanAttribute(action string, contactID int64) bool {
	return action == ActionCompleted && contactID != 0
}

// OrderEvent supplies the recorder with the same financial properties whether the original
// analytical Event exists or has been erased.
func (in FinancialInput) OrderEvent() events.OrderEvent {
	props := map[string]any{propOrderID: in.OrderID}
	if in.Total != "" {
		props[propTotal] = json.Number(in.Total)
	}
	if in.Currency != "" {
		props[propCurrency] = in.Currency
	}
	if in.RefundKey != "" {
		props[propRefundID] = in.RefundKey
	}
	if in.Lines != nil {
		props[propProducts] = productsOf(in.Lines)
	}
	return events.OrderEvent{Action: in.Action, Properties: props, OccurredAt: in.OccurredAt, EventID: in.EventKey}
}
