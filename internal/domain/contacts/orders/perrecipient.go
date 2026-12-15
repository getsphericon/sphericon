package orders

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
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

// countedColumn selects, of the Movements of sel joined to their Orders o, the amount of those
// whose credit counts (countsPerRecipient) as `counted`, for the read that sums it with the
// attributed revenue in one aggregate (creditedRows). The filter is countsPerRecipient itself,
// applied to o, never a second statement of it.
func countedColumn(sel *sql.Selector, o *sql.SelectTable) {
	counts := sql.Select().From(o)
	countsPerRecipient()(counts)
	// raw sql: ent has no sum over a filter of the joined Order.
	sel.AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("COALESCE(SUM(").WriteString(sel.C(ordermovement.FieldAmount)).WriteString(") FILTER (WHERE ").
			Join(counts.P()).WriteString("), 0)")
	}), "counted")
}

// countedGroup is one group of a per-recipient sum (perRecipientAmounts): its amount and the
// credit's values it is grouped by, each scanned only when the grouping selects it.
type countedGroup struct {
	Amount    int64             `sql:"amount"`
	Orders    int               `sql:"orders"`
	ID        int64             `sql:"id"`
	MessageID int64             `sql:"message_id"`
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
var byStep = grouping[automationstep.VersionStep]{
	columns: []groupColumn{
		{column: order.FieldCreditedVersionID, as: "version_id"},
		{column: order.FieldCreditedStepID, as: "step_id"},
	},
	key: func(g countedGroup) automationstep.VersionStep {
		return automationstep.VersionStep{VersionID: g.VersionID, StepID: g.StepID}
	},
}

// byStepMessage groups a per-recipient sum by the version, the Step and the clicked message: the
// samples of a Step's per-message revenue (Spread).
var byStepMessage = grouping[stepMessage]{
	columns: []groupColumn{
		{column: order.FieldCreditedVersionID, as: "version_id"},
		{column: order.FieldCreditedStepID, as: "step_id"},
		{column: order.FieldCreditedMessageID, as: "message_id"},
	},
	key: func(g countedGroup) stepMessage {
		return stepMessage{Step: automationstep.VersionStep{VersionID: g.VersionID, StepID: g.StepID}, MessageID: g.MessageID}
	},
}

// stepMessage is one message of a Step of a version.
type stepMessage struct {
	Step      automationstep.VersionStep
	MessageID int64
}

// summed is what a per-recipient sum finds of one group: the net revenue, and how many Orders it
// is the revenue of.
type summed struct {
	amount int64
	orders int
}

// perRecipientAmounts is the one per-recipient sum: the net revenue in the Reporting currency cur
// of the Orders that of selects and whose credit a Revenue per recipient counts
// (countsPerRecipient), refunds included, whenever their Movements are dated, grouped as by says,
// with the number of those Orders. A key that earned nothing is absent; with no currency nothing is
// summed.
func perRecipientAmounts[K comparable](ctx context.Context, s *ent.Scoped, cur *string, of predicate.Order, by grouping[K]) (map[K]summed, error) {
	out := map[K]summed{}
	if cur == nil {
		return out, nil
	}
	var rows []countedGroup
	err := s.OrderMovement().Query().
		Where(ordermovement.HasOrderWith(of, order.Currency(*cur), countsPerRecipient())).
		Modify(func(sel *sql.Selector) {
			o := sql.Table(order.Table)
			sel.Join(o).On(sel.C(ordermovement.FieldOrderID), o.C(order.FieldID))
			sel.Select(sql.As(sql.Sum(sel.C(ordermovement.FieldAmount)), "amount"), sql.As(sql.Count(sql.Distinct(o.C(order.FieldID))), "orders"))
			for _, c := range by.columns {
				sel.AppendSelectAs(o.C(c.column), c.as).GroupBy(o.C(c.column))
			}
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("sum the revenue a per-recipient figure counts: %w", err)
	}
	for _, r := range rows {
		out[by.key(r)] = summed{amount: r.Amount, orders: r.Orders}
	}
	return out, nil
}

// HistoryFigures is the Figures of a set of Broadcasts or Automations over their whole history,
// with the part of each one's revenue that a Revenue per recipient counts (PerRecipient). Of keeps
// every credited Order: the attributed revenue keeps what was recorded (ADR 0120).
type HistoryFigures struct {
	Figures

	// counted is the per-recipient amount of each id, filled only by history.
	counted Amounts[int64]
}

// history reads the Figures of the ids, whose Orders of selects by the Order column column, and the
// part of each that a Revenue per recipient counts.
func history(ctx context.Context, s *ent.Scoped, ids []int64, column string, of predicate.Order) (HistoryFigures, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return HistoryFigures{}, err
	}
	return historyIn(ctx, s, ws, ids, column, of)
}

// historyIn is history for the Workspace ws the caller has read.
func historyIn(ctx context.Context, s *ent.Scoped, ws *ent.Workspace, ids []int64, column string, of predicate.Order) (HistoryFigures, error) {
	f, counted, err := creditedRows(ctx, s, ws, ids, column, of, countedColumn)
	if err != nil {
		return HistoryFigures{}, err
	}
	return HistoryFigures{Figures: f, counted: Amounts[int64]{currency: f.Currency, windowDays: f.AttributionWindowDays, counted: counted}}, nil
}

// PerRecipient is the Revenue per recipient of the set of messages credited to id, over its tracked
// messages t: the one computation every report of the figure reads.
func (h HistoryFigures) PerRecipient(t Tracked, id int64) PerRecipient {
	return h.counted.PerRecipient(t, id)
}

// Amounts is what a Revenue per recipient counts of a set of credits (countsPerRecipient), by the
// key K its reader groups them by: an Automation, or the version and the Step of the clicked
// message. It is read only from perRecipientAmounts, in the Reporting currency, with the
// Attribution window in force now.
type Amounts[K comparable] struct {
	currency   *string
	windowDays int
	counted    map[K]int64
}

// amounts reads what a Revenue per recipient counts of the Orders of selects, grouped as by says.
func amounts[K comparable](ctx context.Context, s *ent.Scoped, of predicate.Order, by grouping[K]) (Amounts[K], error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return Amounts[K]{}, err
	}
	return amountsIn(ctx, s, ws, of, by)
}

// amountsIn is amounts for the Workspace ws the caller has read.
func amountsIn[K comparable](ctx context.Context, s *ent.Scoped, ws *ent.Workspace, of predicate.Order, by grouping[K]) (Amounts[K], error) {
	sums, err := perRecipientAmounts(ctx, s, ws.ReportingCurrency, of, by)
	if err != nil {
		return Amounts[K]{}, err
	}
	counted := make(map[K]int64, len(sums))
	for k, v := range sums {
		counted[k] = v.amount
	}
	return Amounts[K]{currency: ws.ReportingCurrency, windowDays: ws.AttributionWindowDays, counted: counted}, nil
}

// PerRecipient is the Revenue per recipient of the credits of the given keys together, over their
// tracked messages t.
func (a Amounts[K]) PerRecipient(t Tracked, keys ...K) PerRecipient {
	var amount int64
	for _, k := range keys {
		amount += a.counted[k]
	}
	return Counted{Currency: a.currency, Amount: amount}.PerRecipient(t, a.windowDays)
}

// Tracked is the denominator of a Revenue per recipient, counted by the owner of the messages: the
// set's messages that went out tracked and were not withdrawn since, and when the last of them was
// sent, nil when none is tracked.
type Tracked struct {
	Messages   int
	LastSentAt *time.Time
}

// Plus is the tracked messages of t and o together: their counts added, sent last when the later
// of the two was. It is the one place that keeps the later send time.
func (t Tracked) Plus(o Tracked) Tracked {
	out := Tracked{Messages: t.Messages + o.Messages, LastSentAt: t.LastSentAt}
	if o.LastSentAt != nil && (out.LastSentAt == nil || o.LastSentAt.After(*out.LastSentAt)) {
		out.LastSentAt = o.LastSentAt
	}
	return out
}

// TrackedBy is the tracked messages of a set by the key K their owner counts them by (an Automation's
// version and Step), each key's folded with Plus as they are added.
type TrackedBy[K comparable] map[K]Tracked

// Add adds t to the tracked messages of the key k.
func (ts TrackedBy[K]) Add(k K, t Tracked) {
	ts[k] = ts[k].Plus(t)
}

// Of is the tracked messages of the given keys together, each named once.
func (ts TrackedBy[K]) Of(keys ...K) Tracked {
	var out Tracked
	for _, k := range keys {
		out = out.Plus(ts[k])
	}
	return out
}

// Where is the tracked messages of every key match selects together.
func (ts TrackedBy[K]) Where(match func(K) bool) Tracked {
	var out Tracked
	for k, t := range ts {
		if match(k) {
			out = out.Plus(t)
		}
	}
	return out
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
// per-recipient amount.
func (r *Revenues) ByMessage(ctx context.Context, s *ent.Scoped, messageIDs []int64) ([]MessageAmount, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	earned := map[int64]summed{}
	if len(messageIDs) > 0 {
		earned, err = perRecipientAmounts(ctx, s, ws.ReportingCurrency, order.CreditedMessageIDIn(messageIDs...), byColumn(order.FieldCreditedMessageID))
		if err != nil {
			return nil, err
		}
	}
	out := make([]MessageAmount, 0, len(messageIDs))
	for _, id := range messageIDs {
		out = append(out, MessageAmount{MessageID: id, Amount: earned[id].amount})
	}
	return out, nil
}

// Spread is what a test of significance needs of a Step's per-message revenue beside its
// per-recipient amount (PerRecipient): how many Orders the amount is the net revenue of, and the sum
// of the squares of each message's revenue. With the Step's tracked messages and its amount, the two
// give the mean and the sample variance of the revenue of a tracked message, zero for one that
// earned nothing (statistics.Moments).
type Spread struct {
	// Orders is the credited Orders the per-recipient amount counts.
	Orders int
	// SumSquares is the sum over the Step's messages of the square of their revenue, in the minor
	// unit of the Reporting currency.
	SumSquares float64
}

// AutomationRevenue is what an Automation earned over its whole history, as its report shows it.
type AutomationRevenue struct {
	// Figures is the Automation's figures, whose PerRecipient is the sum of Steps' amounts.
	Figures HistoryFigures
	// Steps is what a Revenue per recipient counts by the version and the Step of the message whose
	// click earned each credit.
	Steps Amounts[automationstep.VersionStep]
	// Spreads is the Orders and the spread of the revenue per message, by the same key.
	Spreads map[automationstep.VersionStep]Spread
}

// CreditedToAutomation reads what the Automation id earned over its whole history, as its report
// shows it (ADR 0191): its figures in one aggregate with the per-recipient amount they count, and the
// same credits by Step, which every Automation credit names, so the Steps' amounts add up to the
// Automation's; the Workspace is read once.
func (r *Revenues) CreditedToAutomation(ctx context.Context, s *ent.Scoped, id int64) (AutomationRevenue, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return AutomationRevenue{}, err
	}
	h, err := historyIn(ctx, s, ws, []int64{id}, order.FieldAutomationID, order.AutomationID(id))
	if err != nil {
		return AutomationRevenue{}, err
	}
	steps, err := amountsIn(ctx, s, ws, order.AutomationID(id), byStep)
	if err != nil {
		return AutomationRevenue{}, err
	}
	messages, err := perRecipientAmounts(ctx, s, ws.ReportingCurrency, order.AutomationID(id), byStepMessage)
	if err != nil {
		return AutomationRevenue{}, err
	}
	spreads := map[automationstep.VersionStep]Spread{}
	for k, v := range messages {
		sp := spreads[k.Step]
		sp.Orders += v.orders
		sp.SumSquares += float64(v.amount) * float64(v.amount)
		spreads[k.Step] = sp
	}
	return AutomationRevenue{Figures: h, Steps: steps, Spreads: spreads}, nil
}

// CohortCreditedToAutomation reads what a Revenue per recipient counts of the Automation id's
// credits earned by clicks of a period's send cohort (ADR 0191), whenever their Movements are dated.
// The owner of the messages selects the cohort (cohort): the tracked messages sent in the period,
// the ones its tracked messages count. The amount is keyed by id.
func (r *Revenues) CohortCreditedToAutomation(ctx context.Context, s *ent.Scoped, id int64, cohort predicate.Order) (Amounts[int64], error) {
	return amounts(ctx, s, order.And(order.AutomationID(id), cohort), byColumn(order.FieldAutomationID))
}

// CohortPerRecipient is the Revenue per recipient of a send cohort that is no Broadcast's or
// Automation's, a Channel's on the overview (ADR 0262): what a Revenue per recipient counts of the
// credits earned by clicks of the cohort (cohort, selected by the owner of the messages), whenever
// their Movements are dated, over its tracked messages t. The cohort's credits are summed as one
// group: every Order a Scoped read selects is its Workspace's.
func (r *Revenues) CohortPerRecipient(ctx context.Context, s *ent.Scoped, cohort predicate.Order, t Tracked) (PerRecipient, error) {
	a, err := amounts(ctx, s, cohort, byColumn(order.FieldWorkspaceID))
	if err != nil {
		return PerRecipient{}, err
	}
	return a.PerRecipient(t, s.WorkspaceID()), nil
}
