package orders

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
)

// Revenue per recipient (ADR 0191) is a set of messages' attributed revenue in the Reporting
// currency over its tracked messages: always the same messages on both sides. The revenue is the
// Orders credited to clicks of the set's messages whose credit counts (countsPerRecipient), and the
// tracked messages are counted by the owner of the messages (a Tracked), which this module does not
// read. A message sent untracked counts on neither side, since no click of it can take a credit; one
// whose tracking was withdrawn since (ADR 0120) counts on neither either: a refusal deletes the
// credits of its clicks, and a default turned to `dont_track` marks them (MarkCreditsWithdrawn),
// which keeps them in the attributed revenue and out of every per-recipient amount. The amount is
// therefore at most the attributed revenue, and equal to it while no withdrawn message holds a
// credit.
//
// Every per-recipient amount is summed here, from the Orders countsPerRecipient selects, and only
// here a Counted, a PerRecipient or a MessageAmount is built (ast-grep
// per-recipient-from-counted-credits); the credit's mark is read nowhere else (ast-grep
// withdrawn-credit-through-the-predicate).

// countsPerRecipient selects the Orders whose credit a Revenue per recipient counts: credited to a
// click of a message whose tracking no default withdrew since (ADR 0120, ADR 0191). It is the one
// predicate of those credits: every per-recipient numerator, a Broadcast's, an Automation's, a
// message's, a send cohort's and a Step's, sums only the Orders it selects (perRecipientAmounts).
func countsPerRecipient() predicate.Order {
	return order.And(creditedToMessages(), order.CreditedTrackingWithdrawnAtIsNil())
}

// countedGroup is one group of a per-recipient sum (perRecipientAmounts): its amount and the
// credit's values it is grouped by, each scanned only when the grouping selects it.
type countedGroup struct {
	Amount    int64             `sql:"amount"`
	ID        int64             `sql:"id"`
	VersionID int64             `sql:"version_id"`
	StepID    automationstep.ID `sql:"step_id"`
}

// groupColumn is an Order column a per-recipient sum groups by, and the countedGroup field it is
// scanned into.
type groupColumn struct {
	column string
	as     string
}

// grouping is what a per-recipient sum groups the counted Orders by, chosen by its caller: the Order
// columns and the key a group's values make.
type grouping[K comparable] struct {
	columns []groupColumn
	key     func(countedGroup) K
}

// byColumn groups a per-recipient sum by one id column of the Order: a Broadcast, an Automation or
// the clicked message.
func byColumn(column string) grouping[int64] {
	return grouping[int64]{
		columns: []groupColumn{{column: column, as: "id"}},
		key:     func(g countedGroup) int64 { return g.ID },
	}
}

// byStep groups a per-recipient sum by the version and the Step of the clicked message, which every
// Automation credit names (Credit).
var byStep = grouping[VersionStep]{
	columns: []groupColumn{
		{column: order.FieldCreditedVersionID, as: "version_id"},
		{column: order.FieldCreditedStepID, as: "step_id"},
	},
	key: func(g countedGroup) VersionStep { return VersionStep{VersionID: g.VersionID, StepID: g.StepID} },
}

// perRecipientAmounts is the one per-recipient sum: the net revenue in the Reporting currency cur
// of the Orders that of selects and whose credit a Revenue per recipient counts
// (countsPerRecipient), refunds included, whenever their Movements are dated, grouped as by says. A
// key that earned nothing is absent; with no currency nothing is summed.
func perRecipientAmounts[K comparable](ctx context.Context, s *ent.Scoped, cur *string, of predicate.Order, by grouping[K]) (map[K]int64, error) {
	out := map[K]int64{}
	if cur == nil {
		return out, nil
	}
	var rows []countedGroup
	err := s.OrderMovement().Query().
		Where(ordermovement.HasOrderWith(of, order.Currency(*cur), countsPerRecipient())).
		Modify(func(sel *sql.Selector) {
			o := sql.Table(order.Table)
			sel.Join(o).On(sel.C(ordermovement.FieldOrderID), o.C(order.FieldID))
			sel.Select(sql.As(sql.Sum(sel.C(ordermovement.FieldAmount)), "amount"))
			for _, c := range by.columns {
				sel.AppendSelectAs(o.C(c.column), c.as).GroupBy(o.C(c.column))
			}
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("sum the revenue a per-recipient figure counts: %w", err)
	}
	for _, r := range rows {
		out[by.key(r)] = r.Amount
	}
	return out, nil
}

// HistoryFigures is the Figures of a set of Broadcasts or Automations over their whole history,
// with the part of each one's revenue that a Revenue per recipient counts (PerRecipient). Of keeps
// every credited Order: the attributed revenue keeps what was recorded (ADR 0120).
type HistoryFigures struct {
	Figures

	// counted is the per-recipient amount of each id (perRecipientAmounts), filled only by history.
	counted map[int64]int64
}

// history reads the Figures of the ids, whose Orders of selects by the Order column column, and the
// part of each that a Revenue per recipient counts.
func history(ctx context.Context, s *ent.Scoped, ids []int64, column string, of predicate.Order) (HistoryFigures, error) {
	f, err := credited(ctx, s, ids, column, of)
	if err != nil {
		return HistoryFigures{}, err
	}
	counted := map[int64]int64{}
	if len(ids) > 0 {
		counted, err = perRecipientAmounts(ctx, s, f.Currency, of, byColumn(column))
		if err != nil {
			return HistoryFigures{}, err
		}
	}
	return HistoryFigures{Figures: f, counted: counted}, nil
}

// PerRecipient is the Revenue per recipient of the set of messages credited to id, over its tracked
// messages t: the one computation every report of the figure reads.
func (h HistoryFigures) PerRecipient(id int64, t Tracked) PerRecipient {
	return Counted{Currency: h.Currency, Amount: h.counted[id]}.PerRecipient(t, h.AttributionWindowDays)
}

// Tracked is the denominator of a Revenue per recipient, counted by the owner of the messages: the
// set's messages that went out tracked and were not withdrawn since, those message retention has
// folded into stored figures included (ADR 0143), and when the last of them was sent, nil when none
// is tracked.
type Tracked struct {
	Messages   int
	LastSentAt *time.Time
}

// Counted is the numerator of a Revenue per recipient: the net revenue of a set's Orders whose
// credit counts (countsPerRecipient), in the minor unit of the Reporting currency Currency, nil
// until the first Order sets it or an Owner or Admin chooses it. It is built only from
// perRecipientAmounts.
type Counted struct {
	Currency *string
	Amount   int64
}

// PerRecipient is the Revenue per recipient of the counted revenue c over the tracked messages t,
// whose credit closes the windowDays of the Attribution window after the last of them.
func (c Counted) PerRecipient(t Tracked, windowDays int) PerRecipient {
	out := PerRecipient{Currency: c.Currency, Amount: c.Amount, TrackedMessages: t.Messages}
	if c.Currency != nil && t.Messages > 0 {
		out.Value = new(float64(c.Amount) / float64(t.Messages))
	}
	if t.Messages > 0 && t.LastSentAt != nil {
		out.CreditClosesAt = new(t.LastSentAt.AddDate(0, 0, windowDays))
	}
	return out
}

// PerRecipient is the Revenue per recipient of a set of messages, with the figures it is computed
// from, so a reader can check it and quote its basis.
type PerRecipient struct {
	// Currency is the Reporting currency, nil until the first Order sets it or an Owner or Admin
	// chooses it.
	Currency *string
	// Amount is the net revenue of the Orders credited to clicks of the set's messages whose credit
	// counts (countsPerRecipient), refunds included, in the minor unit of the Reporting currency.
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

// MessageAmount is the net revenue, in the minor unit of the Reporting currency, of the Orders
// credited to clicks of one Outbound message.
type MessageAmount struct {
	MessageID int64
	Amount    int64
}

// ByMessage reads the revenue of each of the given messages, in their order: the net revenue of the
// Orders credited to its clicks whose credit counts (countsPerRecipient), in the Reporting currency,
// refunds included, and zero for a message that earned nothing, which a test of significance counts
// as it counts an earning one. Given a set's tracked messages, the amounts add up to the set's
// per-recipient amount while its messages are kept; message retention deletes them, and the credit
// names a message it no longer finds.
func (r *Revenues) ByMessage(ctx context.Context, s *ent.Scoped, messageIDs []int64) ([]MessageAmount, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	earned := map[int64]int64{}
	if len(messageIDs) > 0 {
		earned, err = perRecipientAmounts(ctx, s, ws.ReportingCurrency, order.CreditedMessageIDIn(messageIDs...), byColumn(order.FieldCreditedMessageID))
		if err != nil {
			return nil, err
		}
	}
	out := make([]MessageAmount, 0, len(messageIDs))
	for _, id := range messageIDs {
		out = append(out, MessageAmount{MessageID: id, Amount: earned[id]})
	}
	return out, nil
}

// VersionStep names a send Step of one version of an Automation: the version's row id and the Step's
// id, as an Automation credit names the clicked message's (Credit) and as Step figures are keyed
// (ADR 0122).
type VersionStep struct {
	VersionID int64
	StepID    automationstep.ID
}

// StepAmounts is what a Revenue per recipient counts of the Orders credited to one Automation, by
// the version and the Step of the message whose click earned each credit (ADR 0191). Every
// Automation credit names its Step, so the Steps' amounts add up to the Automation's
// (HistoryFigures.PerRecipient).
type StepAmounts struct {
	currency   *string
	windowDays int
	counted    map[VersionStep]int64
}

// CreditedToAutomationSteps reads what a Revenue per recipient counts of the Orders credited to the
// Automation id, by version and Step.
func (r *Revenues) CreditedToAutomationSteps(ctx context.Context, s *ent.Scoped, id int64) (StepAmounts, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return StepAmounts{}, err
	}
	counted, err := perRecipientAmounts(ctx, s, ws.ReportingCurrency, order.AutomationID(id), byStep)
	if err != nil {
		return StepAmounts{}, err
	}
	return StepAmounts{currency: ws.ReportingCurrency, windowDays: ws.AttributionWindowDays, counted: counted}, nil
}

// PerRecipient is the Revenue per recipient of the messages of the given Steps, one version's Step
// or every version of one Step, over their tracked messages t.
func (f StepAmounts) PerRecipient(t Tracked, steps ...VersionStep) PerRecipient {
	var amount int64
	for _, k := range steps {
		amount += f.counted[k]
	}
	return Counted{Currency: f.currency, Amount: amount}.PerRecipient(t, f.windowDays)
}

// CohortCredits is what a Revenue per recipient counts of an Automation's credits
// (countsPerRecipient), by the message whose click earned each, for its send cohorts: the messages
// it sent in a period of Report days (ADR 0191). Orders does not read the messages, so their owner
// tells which of Messages were sent in a period, and PerRecipient sums those alone, whenever their
// Movements are dated.
type CohortCredits struct {
	currency   *string
	windowDays int
	// byMessage is the counted amount of each credited message (perRecipientAmounts).
	byMessage map[int64]int64
}

// CohortCreditedToAutomation reads what a Revenue per recipient counts of the Automation id's
// credits earned by its messages sent at since or later: a message is clicked after it was sent, so
// only the credits of clicks from since on are read.
func (r *Revenues) CohortCreditedToAutomation(ctx context.Context, s *ent.Scoped, id int64, since time.Time) (CohortCredits, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return CohortCredits{}, err
	}
	byMessage, err := perRecipientAmounts(ctx, s, ws.ReportingCurrency,
		order.And(order.AutomationID(id), order.CreditedClickAtGTE(since)), byColumn(order.FieldCreditedMessageID))
	if err != nil {
		return CohortCredits{}, err
	}
	return CohortCredits{currency: ws.ReportingCurrency, windowDays: ws.AttributionWindowDays, byMessage: byMessage}, nil
}

// Messages is the messages whose clicks earned a counted credit, in ascending order.
func (c CohortCredits) Messages() []int64 {
	out := slices.Collect(maps.Keys(c.byMessage))
	slices.Sort(out)
	return out
}

// PerRecipient is the Revenue per recipient of a send cohort: the counted credits of the messages
// sent, which the owner found sent in the period (each once), over its tracked messages t.
func (c CohortCredits) PerRecipient(sent []int64, t Tracked) PerRecipient {
	var amount int64
	for _, id := range sent {
		amount += c.byMessage[id]
	}
	return Counted{Currency: c.currency, Amount: amount}.PerRecipient(t, c.windowDays)
}
