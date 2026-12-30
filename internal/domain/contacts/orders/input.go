package orders

import (
	"bytes"
	"cmp"
	"encoding/json"
	"time"

	"github.com/getsphericon/sphericon/internal/infra/events"
)

// OrderEvent is the accepted financial input for the recording. EventID and any refund_id are
// opaque financial keys. The worker resolves ContactID only for an originally identified completion.
type OrderEvent struct {
	Action     string
	Properties map[string]any
	ContactID  int64
	OccurredAt time.Time
	EventID    string
	OriginKey  string
	// Anonymous is a completion sent with no Contact, whose Order takes no credit.
	Anonymous bool
}

// FinancialInput is the part of an accepted shop Event needed to project its Order.
// Its client-supplied Event and refund identities are opaque within the Workspace.
type FinancialInput struct {
	Action    string `json:"action"`
	OrderID   string `json:"orderId"`
	OriginKey string `json:"originKey,omitempty"`
	EventKey  string `json:"eventKey"`
	RefundKey string `json:"refundKey,omitempty"`
	// Decimal text survives the queue driver's JSON round trip without rounding a held amount.
	Total       string    `json:"total,omitempty"`
	Currency    string    `json:"currency,omitempty"`
	OccurredAt  time.Time `json:"occurredAt"`
	SourceRowID int64     `json:"sourceRowId,omitempty"`
	// Anonymous is a Completed sent with no Contact: its Order takes the Contact an Identify stitched
	// its Event onto by the time it is recorded, but no credit (CanAttribute).
	Anonymous bool `json:"anonymous,omitempty"`
	// Lines are the lines of the products of a Completed or Updated: null when it sent none, which
	// differs from an empty list that says the Order has no line. They hold no personal identifier.
	Lines InputLines `json:"lines,omitzero"`
}

// InputLines are the lines of a FinancialInput.
type InputLines []Line

// UnmarshalJSON keeps each number of a line as it was sent: the queue's own decoder would make it a
// float64, and the Order would keep a price rounded.
func (l *InputLines) UnmarshalJSON(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	return decoder.Decode((*[]Line)(l))
}

// FinancialInputOf selects the validated financial properties while the original Event and its
// exact decimal values are available. No personal identifier crosses the job boundary.
func FinancialInputOf(p events.Published) (FinancialInput, error) {
	action := p.Projection.Action
	parsed, err := Parse(action, p.Projection.Properties, nil)
	if err != nil {
		return FinancialInput{}, err
	}
	origin, err := originOf(p.Projection.Properties)
	if err != nil {
		return FinancialInput{}, err
	}
	ws := p.Envelope.WorkspaceID
	originID := originKey(ws, origin)
	in := FinancialInput{
		Action: action, OrderID: parsed.OrderID, OriginKey: originID, Currency: parsed.Currency, Total: parsed.Decimal,
		RefundKey: parsed.refundKey(ws, originID), OccurredAt: p.Envelope.OccurredAt, Lines: parsed.Lines,
	}
	switch {
	case action == ActionCompleted:
		in.EventKey = orderKey(ws, parsed.OrderID, originID)
	case in.RefundKey != "":
		in.EventKey = in.RefundKey
	default:
		in.EventKey = eventIdentityKey(ws, cmp.Or(p.Envelope.DedupKey, p.Envelope.ID))
	}
	if action == ActionCompleted {
		// The recorder reads the Contact off the Event's row: an anonymous one may have been
		// stitched onto a Contact by an Identify since it was sent.
		in.SourceRowID = p.EventRowID
		in.Anonymous = p.Projection.ContactID == 0
	}
	return in, nil
}

// CanAttribute reports whether the Order of the Event may take credit from its Contact's clicks:
// only a completion whose Contact the shop's Event named when it was sent. A guest's Order
// that an Identify gives to a Contact takes none, recorded before the Identify or after it.
func CanAttribute(in OrderEvent) bool {
	return in.Action == ActionCompleted && in.ContactID != 0 && !in.Anonymous
}

// OrderEvent supplies the recorder with the same financial properties whether the original
// analytical Event exists or has been erased.
func (in FinancialInput) OrderEvent() OrderEvent {
	props := map[string]any{OrderIDProperty: in.OrderID}
	if in.Total != "" {
		props[propTotal] = json.Number(in.Total)
	}
	if in.Currency != "" {
		props[CurrencyProperty] = in.Currency
	}
	if in.RefundKey != "" {
		props[propRefundID] = in.RefundKey
	}
	if in.Lines != nil {
		props[propProducts] = productsOf(in.Lines)
	}
	return OrderEvent{Action: in.Action, Properties: props, OccurredAt: in.OccurredAt, EventID: in.EventKey, OriginKey: in.OriginKey, Anonymous: in.Anonymous}
}
