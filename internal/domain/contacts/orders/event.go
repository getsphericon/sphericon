// Package orders reads the order Events of a Workspace's shop into Orders (ADR 0064). An order
// Event keeps the names of the RudderStack E-Commerce Events spec; this package checks its
// amounts at ingest and builds the Order and its Movements from it once it is stored.
//
// It owns the Attribution window, the credit stored on an Order
// and every read of revenue (revenue.go): the overview, a Broadcast's and an Automation's figures
// read it here and never query the Movements themselves.
package orders

import (
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"slices"
	"strconv"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The actions of the four order Events, as the spec names them.
const (
	ActionCompleted = "Order Completed"
	ActionUpdated   = "Order Updated"
	ActionRefunded  = "Order Refunded"
	ActionCancelled = "Order Cancelled"
)

var actions = []string{ActionCompleted, ActionUpdated, ActionRefunded, ActionCancelled}

// IsOrderAction reports whether action names one of the four order Events.
func IsOrderAction(action string) bool { return slices.Contains(actions, action) }

// Reports reports whether ev is an order Event the Workspace's shop reported, which the Workspace's
// Orders are read from. One of the tracker is not (ADR 0355): the collect key is public, so it is an
// ordinary Event of the browser.
func Reports(ev *events.CollectedEvent) bool { return IsOrderAction(ev.Action) && !ev.FromTracker() }

// ReportsStored is Reports of a stored order Event: one of the tracker carries its Visitor and no
// Event source.
func ReportsStored(e *ent.Event) bool {
	return IsOrderAction(e.Action) && (e.VisitorID == nil || e.EventSourceID != nil)
}

// ReportedStored is ReportsStored as a predicate over the order Events.
func ReportedStored() predicate.Event {
	return event.Or(event.VisitorIDIsNil(), event.EventSourceIDNotNil())
}

// OrderIDProperty and CurrencyProperty name the required text properties of Order Completed.
const (
	OrderIDProperty  = "order_id"
	CurrencyProperty = "currency"
)

// Other Order Event properties read by this package.
const (
	propTotal    = "total"
	propRefundID = "refund_id"
	propProducts = "products"
)

// Parsed is what an order Event says, with its amount in its currency.
type Parsed struct {
	OrderID string
	// Currency is the currency the Event is in; "" when it named none and there is no Order
	// to take it from (Deferred).
	Currency string
	// Deferred is an Updated, Refunded or Cancelled that names no currency while its Order is not
	// known: its amount is a valid number in no currency yet, so Total is not set.
	Deferred bool
	// Decimal is the exact normalized amount, empty for a cancellation that sent none.
	// Total is that amount once the currency is known.
	Decimal string
	Total   money.Amount
	// RefundID is the optional `refund_id` of an Order Refunded, "" when it sent none.
	RefundID string
	// Lines are the lines of an Order Completed or Order Updated that sent its products: nil when
	// it sent none, never nil (maybe empty) when it did. Parse reads them with the rest.
	Lines []Line
}

// ErrInvalidEvent is an order Event whose properties are refused; With says why, worded
// for the one who sent it.
var ErrInvalidEvent = validation.Refuse("orders: invalid order event", i18n.ErrorsOrderEventInvalid)

// argAction names the order Event's action in a refusal's words.
const argAction = "Action"

func refuse(id i18n.ID, args map[string]any) error {
	return ErrInvalidEvent.With(i18n.Msg(id, args))
}

// IsRefusal reports whether err refuses an order Event's properties (ErrInvalidEvent).
func IsRefusal(err error) bool { return errors.Is(err, ErrInvalidEvent) }

// Parse checks an order Event's properties and reads them, and only what Sphericon reads: the
// order_id, the total, the currency and a refund's refund_id. Every other property is kept in the
// Event and ignored here. An Order Completed must name its currency. An Updated, Refunded or
// Cancelled may leave it out and is then in the currency of its Order, fallback (nil while the
// Order is not known): without one the Event is Deferred, its total must be a number, and it is
// read in its Order's currency once the Order exists.
func Parse(action string, props map[string]any, fallback *string) (Parsed, error) {
	var p Parsed
	id, ok := props[OrderIDProperty].(string)
	if !ok || id == "" {
		return p, refuse(i18n.ErrorsOrderIdRequired, map[string]any{argAction: action})
	}
	p.OrderID = id

	code, err := currencyOf(action, props, fallback)
	if err != nil {
		return p, err
	}
	p.Currency, p.Deferred = code, code == ""

	raw, has := props[propTotal]
	if has && raw != nil {
		p.Decimal, err = money.Canonical(raw)
		if err != nil {
			return p, refuse(i18n.ErrorsOrderTotal, map[string]any{argAction: action, "Reason": i18n.TextOf(err)})
		}
		if !p.Deferred {
			p.Total, err = money.Parse(raw, code)
			if err != nil {
				return p, refuse(i18n.ErrorsOrderTotal, map[string]any{argAction: action, "Reason": i18n.TextOf(err)})
			}
		}
	} else if action != ActionCancelled {
		return p, refuse(i18n.ErrorsOrderTotalRequired, map[string]any{argAction: action})
	}
	if action == ActionRefunded {
		refundID, err := refundIDOf(props)
		if err != nil {
			return p, err
		}
		p.RefundID = refundID
	}
	if action == ActionCompleted || action == ActionUpdated {
		p.Lines = LinesOf(props)
	}
	return p, nil
}

// Read is the properties Sphericon reads, for a held Event to keep: the products of an Order Updated
// as their lines, so nothing else of a product is kept.
func Read(props map[string]any) map[string]any {
	kept := make(map[string]any, 5)
	for _, name := range []string{OrderIDProperty, propTotal, CurrencyProperty, propRefundID} {
		if v, ok := props[name]; ok {
			kept[name] = v
		}
	}
	if lines := LinesOf(props); lines != nil {
		kept[propProducts] = productsOf(lines)
	}
	return kept
}

// refundIDOf reads the optional refund_id: text, or a whole number a shop keeps as one.
func refundIDOf(props map[string]any) (string, error) {
	switch id := props[propRefundID].(type) {
	case nil:
		return "", nil
	case string:
		if id == "" {
			return "", refuse(i18n.ErrorsOrderRefundIdEmpty, map[string]any{argAction: ActionRefunded})
		}
		return id, nil
	case float64:
		if id == math.Trunc(id) && math.Abs(id) < 1<<53 {
			return strconv.FormatInt(int64(id), 10), nil
		}
	case json.Number:
		whole, ok := new(big.Rat).SetString(id.String())
		if ok && whole.IsInt() {
			return whole.Num().String(), nil
		}
	}
	return "", refuse(i18n.ErrorsOrderRefundIdType, map[string]any{argAction: ActionRefunded})
}

func currencyOf(action string, props map[string]any, fallback *string) (string, error) {
	switch given := props[CurrencyProperty].(type) {
	case nil:
		if action == ActionCompleted {
			return "", refuse(i18n.ErrorsOrderCurrencyRequired, map[string]any{argAction: action})
		}
		if fallback == nil {
			return "", nil
		}
		return *fallback, nil
	case string:
		if !money.Known(given) {
			return "", refuse(i18n.ErrorsOrderCurrencyUnknown, map[string]any{argAction: action, "Currency": strconv.Quote(given)})
		}
		return given, nil
	default:
		return "", refuse(i18n.ErrorsOrderCurrencyCase, map[string]any{argAction: action})
	}
}
