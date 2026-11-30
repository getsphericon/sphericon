package orders

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/ordermovement"
)

// Revenue per recipient (ADR 0191) is a set of messages' attributed revenue in the Reporting
// currency over its tracked messages: always the same messages on both sides. The revenue is the
// Orders credited to clicks of the set's messages (Figures), and the tracked messages are counted
// by the owner of the messages (a Tracked), which this module does not read: a message sent
// untracked, or whose tracking was withdrawn since (ADR 0120), counts on neither side, since no
// click of it can keep a credit.

// Tracked is the denominator of a Revenue per recipient, counted by the owner of the messages: the
// set's messages that went out tracked and were not withdrawn since, those message retention has
// folded into stored figures included (ADR 0143), and when the last of them was sent, nil when none
// is tracked.
type Tracked struct {
	Messages   int
	LastSentAt *time.Time
}

// PerRecipient is the Revenue per recipient of a set of messages, with the figures it is computed
// from, so a reader can check it and quote its basis.
type PerRecipient struct {
	// Currency is the Reporting currency, nil until the first Order sets it or an Owner or Admin
	// chooses it.
	Currency *string
	// Amount is the net revenue of the Orders credited to clicks of the set's messages, refunds
	// included, in the minor unit of the Reporting currency.
	Amount int64
	// TrackedMessages is the denominator (Tracked.Messages).
	TrackedMessages int
	// Value is Amount over TrackedMessages, in the minor unit, unrounded: nil with no Reporting
	// currency or no tracked message, an undefined figure rather than a zero.
	Value *float64
	// CreditClosesAt is when the Attribution window in force now closes after the last tracked
	// message: until then an Order can still be credited to the set. Nil when none is tracked.
	CreditClosesAt *time.Time
}

// PerRecipient is the Revenue per recipient of the set of messages credited to id, over its tracked
// messages t: the one computation every report of the figure reads.
func (f Figures) PerRecipient(id int64, t Tracked) PerRecipient {
	r := f.Of(id)
	out := PerRecipient{Currency: r.Currency, Amount: r.Amount, TrackedMessages: t.Messages}
	if r.Currency != nil && t.Messages > 0 {
		out.Value = new(float64(r.Amount) / float64(t.Messages))
	}
	if t.Messages > 0 && t.LastSentAt != nil {
		out.CreditClosesAt = new(t.LastSentAt.AddDate(0, 0, f.AttributionWindowDays))
	}
	return out
}

// MessageAmount is the net revenue, in the minor unit of the Reporting currency, of the Orders
// credited to clicks of one Outbound message.
type MessageAmount struct {
	MessageID int64
	Amount    int64
}

// ByMessage reads the revenue of each of the given messages, in their order: the net revenue of the
// Orders credited to its clicks, in the Reporting currency, refunds included, and zero for a
// message that earned nothing, which a test of significance counts as it counts an earning one.
// Given a set's tracked messages, the amounts add up to the set's Revenue while its messages are
// kept; message retention deletes them, and the credit names a message it no longer finds.
func (r *Revenues) ByMessage(ctx context.Context, s *ent.Scoped, messageIDs []int64) ([]MessageAmount, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	earned := map[int64]int64{}
	if ws.ReportingCurrency != nil && len(messageIDs) > 0 {
		var rows []struct {
			MessageID int64 `sql:"credited_message_id"`
			Amount    int64 `sql:"amount"`
		}
		err = s.OrderMovement().Query().
			Where(ordermovement.HasOrderWith(order.CreditedMessageIDIn(messageIDs...), order.Currency(*ws.ReportingCurrency))).
			Modify(func(sel *sql.Selector) {
				o := sql.Table(order.Table)
				sel.Join(o).On(sel.C(ordermovement.FieldOrderID), o.C(order.FieldID))
				sel.Select(sql.As(sql.Sum(sel.C(ordermovement.FieldAmount)), "amount")).
					AppendSelectAs(o.C(order.FieldCreditedMessageID), "credited_message_id").
					GroupBy(o.C(order.FieldCreditedMessageID))
			}).Scan(ctx, &rows)
		if err != nil {
			return nil, fmt.Errorf("read the revenue of messages: %w", err)
		}
		for _, row := range rows {
			earned[row.MessageID] = row.Amount
		}
	}
	out := make([]MessageAmount, 0, len(messageIDs))
	for _, id := range messageIDs {
		out = append(out, MessageAmount{MessageID: id, Amount: earned[id]})
	}
	return out, nil
}
