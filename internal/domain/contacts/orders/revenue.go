package orders

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

// Every read of revenue is here (ADR 0064): it is summed from the Order Movements, each on the
// day of its own time, never stored on the Order, the Broadcast or the Automation. Only the
// Orders in the Reporting currency count; until the first Order sets it, or an Owner or Admin
// chooses it, every figure is zero.

// Credited is what a Broadcast or an Automation earned (ADR 0064): the Orders credited to it,
// completed, and the net sum of their Movements, both in the Reporting currency. Nothing of it
// is stored: a refund, an update or a cancellation moves Amount on the day of its Movement.
type Credited struct {
	Orders int
	Amount money.Amount
}

// Figures is the Credited of a set of Broadcasts or Automations by id, with the Reporting
// currency they are in. Currency is nil until the first Order sets it or an Owner or Admin
// chooses it; every figure is then zero.
type Figures struct {
	Currency *string
	// AttributionWindowDays is the Workspace's Attribution window in force now, which tells how long
	// a message can still earn a credit (HistoryFigures.PerRecipient).
	AttributionWindowDays int
	ByID                  map[int64]Credited
}

// Revenue is what one Broadcast or Automation earned, with the Reporting currency it is in: nil,
// and every figure zero, until the first Order sets it or an Owner or Admin chooses it.
type Revenue struct {
	Credited

	Currency *string
}

// Of is the Revenue of one id of the Figures: zero when nothing is credited to it.
func (f Figures) Of(id int64) Revenue {
	return Revenue{Credited: f.ByID[id], Currency: f.Currency}
}

// Revenues reads the revenue of a Workspace: every call takes the Workspace's scope. The bus opens
// the snapshot a report of several figures reads from.
type Revenues struct {
	bus *events.Bus
}

// NewRevenues builds the reads of revenue over the bus that opens their snapshots.
func NewRevenues(bus *events.Bus) *Revenues { return &Revenues{bus: bus} }

// CreditedToBroadcasts reads the figures of the given Broadcasts over their whole history, with
// what a Revenue per recipient counts of each.
func (r *Revenues) CreditedToBroadcasts(ctx context.Context, s *scoped.Scoped, ids ...int64) (HistoryFigures, error) {
	return history(ctx, s, ids, order.FieldBroadcastID, order.BroadcastIDIn(ids...))
}

// CreditedThrough reads the figures of those of the Orders credited to the Broadcast that through
// selects by the message credited, such as those of one Variant of a Split test (ADR 0152), keyed by
// the Broadcast.
func (r *Revenues) CreditedThrough(ctx context.Context, s *scoped.Scoped, broadcastID int64, through predicate.Order) (HistoryFigures, error) {
	return history(ctx, s, []int64{broadcastID}, order.FieldBroadcastID, order.And(order.BroadcastID(broadcastID), through))
}

// CreditedToAutomationsOver reads the figures of the given Automations from the Movements that
// fell in the window w, [w.Since, w.Until), only: the Orders completed then, and the net change of
// their revenue then. A late financial fact can revise the figures of a past period (ADR 0064).
func (r *Revenues) CreditedToAutomationsOver(ctx context.Context, s *scoped.Scoped, w reportday.Window, ids ...int64) (Figures, error) {
	return credited(ctx, s, ids, order.FieldAutomationID, order.AutomationIDIn(ids...), between(w.Since, w.Until)...)
}

func credited(ctx context.Context, s *scoped.Scoped, ids []int64, column string, ofThem predicate.Order, within ...predicate.OrderMovement) (Figures, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return Figures{}, err
	}
	selection := creditedSelection{ids: ids, column: column, orders: ofThem}
	out, _, err := selection.rows(ctx, s, ws, nil, within...)
	return out, err
}

// creditedSelection specifies the Orders to group by their credited source.
type creditedSelection struct {
	ids    []int64
	column string
	orders predicate.Order
}

// rows is credited for the Workspace ws the caller has read. orders must select credited
// Orders only, which every id column of an Order does. extra adds a column to the one aggregate
// (the per-recipient amount, countedColumn) and the amounts it sums come back by id, nil without it.
func (c creditedSelection) rows(ctx context.Context, s *scoped.Scoped, ws *ent.Workspace, extra func(sel *sql.Selector, o *sql.SelectTable), within ...predicate.OrderMovement) (Figures, map[int64]decimal.Decimal, error) {
	out := Figures{Currency: ws.ReportingCurrency, AttributionWindowDays: ws.AttributionWindowDays, ByID: make(map[int64]Credited, len(c.ids))}
	for _, id := range c.ids {
		out.ByID[id] = Credited{Amount: inCurrency(decimal.Zero, out.Currency)}
	}
	var summed map[int64]decimal.Decimal
	if extra != nil {
		summed = map[int64]decimal.Decimal{}
	}
	if out.Currency == nil || len(c.ids) == 0 {
		return out, summed, nil
	}
	var rows []struct {
		ID      int64           `sql:"credited_id"`
		Orders  int             `sql:"orders"`
		Amount  decimal.Decimal `sql:"amount"`
		Counted decimal.Decimal `sql:"counted"`
	}
	err := s.OrderMovement().Query().
		Where(ordermovement.HasOrderWith(c.orders, order.Currency(*out.Currency))).
		Where(within...).
		Modify(func(sel *sql.Selector) {
			o := joinOrder(sel)
			netAndCompleted(sel)
			if extra != nil {
				extra(sel, o)
			}
			sel.AppendSelectAs(o.C(c.column), "credited_id").GroupBy(o.C(c.column))
		}).Scan(ctx, &rows)
	if err != nil {
		return Figures{}, nil, err
	}
	for _, r := range rows {
		out.ByID[r.ID] = Credited{Orders: r.Orders, Amount: inCurrency(r.Amount, out.Currency)}
		if !r.Counted.IsZero() {
			summed[r.ID] = r.Counted
		}
	}
	return out, summed, nil
}

// WorkspaceRevenue is the revenue of the Orders a Workspace sent to Sphericon over a window of
// Report days and over the period just before it, in its Reporting currency: the sum of Order
// Movements, each on the Report day of its own time.
type WorkspaceRevenue struct {
	// Currency is the Reporting currency, nil until the first Order sets it or an Owner or Admin
	// chooses it; every figure is then zero.
	Currency *string
	// FirstOrderAt is when the Workspace's first Order was completed, in any currency and outside
	// the window too: nil while it has sent none, whatever Currency is.
	FirstOrderAt *time.Time
	// Current is the window; Previous is as many Report days just before it
	// (reportday.Window.Previous, the rule of the Automation report), both in Currency.
	Current, Previous RevenuePeriod
	// Series is the current period by the steps asked for.
	Series []RevenuePoint
}

// RevenuePeriod is the revenue of one period of Report days.
type RevenuePeriod struct {
	// From and To are its first and last Report day, YYYY-MM-DD.
	From, To string
	// Total is the sum of the Movements.
	Total money.Amount
	// Credited is the part of Total in the Movements of the Orders credited to a Broadcast or an
	// Automation.
	Credited money.Amount
	// Orders is the Orders completed in the period, in the Reporting currency.
	Orders int
	// CreditedOrders is the Orders completed in the period that are credited to one of them.
	CreditedOrders int
	// CreditedByChannel splits Credited and CreditedOrders by the Channel of the click each Order
	// is credited to (ADR 0211): one entry per Channel, in the order channels.All lists them, at
	// zero for a Channel nothing was credited through.
	CreditedByChannel []ChannelCredit
	// OtherCurrencyOrders is the Orders completed in the period in another currency, one entry
	// per currency ordered by its code: stored and listed, counted in no sum.
	OtherCurrencyOrders []CurrencyOrders
}

// ChannelCredit is the part of a period's credited revenue whose credited click was on one
// Channel.
type ChannelCredit struct {
	Channel        channels.Channel
	Credited       money.Amount
	CreditedOrders int
}

// CurrencyOrders is the Orders completed in one currency.
type CurrencyOrders struct {
	Currency string
	Orders   int
}

// RevenuePoint is one step of the series of WorkspaceRevenue, From its first Report day To its last.
type RevenuePoint struct {
	From, To string
	Amount   money.Amount
	Orders   int
	// Credited and CreditedOrders are the part of Amount and Orders credited to a Broadcast or an
	// Automation.
	Credited       money.Amount
	CreditedOrders int
}

func (p RevenuePoint) plus(o RevenuePoint) RevenuePoint {
	return RevenuePoint{
		Amount: p.Amount.Plus(o.Amount), Orders: p.Orders + o.Orders,
		Credited: p.Credited.Plus(o.Credited), CreditedOrders: p.CreditedOrders + o.CreditedOrders,
	}
}

// WorkspaceRevenueOver reads the revenue of the Workspace behind s over the window w and the period
// just before it, with a point of its series per step. Until the Reporting currency is set it
// answers with the currency unset and zeros.
// Its figures are read from one snapshot, so an Order that commits during the read is in all of
// them or in none: the credited part never exceeds the total it is part of. s already in a
// transaction is read in it.
func (r *Revenues) WorkspaceRevenueOver(ctx context.Context, s *scoped.Scoped, w reportday.Window, steps []reportday.Window) (*WorkspaceRevenue, error) {
	if db.IsInTx(s) {
		return workspaceRevenueOver(ctx, s, w, steps)
	}
	var report *WorkspaceRevenue
	err := r.bus.WithinSnapshotTx(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		report, err = workspaceRevenueOver(ctx, ts, w, steps)
		return err
	})
	return report, err
}

func workspaceRevenueOver(ctx context.Context, s *scoped.Scoped, w reportday.Window, steps []reportday.Window) (*WorkspaceRevenue, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	firstOrderAt, err := firstOrderAt(ctx, s)
	if err != nil {
		return nil, err
	}
	current, byDay, err := revenuePeriodOf(ctx, s, ws.ReportingCurrency, w)
	if err != nil {
		return nil, err
	}
	prev := w.Previous()
	previous, _, err := revenuePeriodOf(ctx, s, ws.ReportingCurrency, prev)
	if err != nil {
		return nil, err
	}
	report := &WorkspaceRevenue{Currency: ws.ReportingCurrency, FirstOrderAt: firstOrderAt, Current: current, Previous: previous}
	report.Series = reportday.Series(steps, byDay, RevenuePoint.plus, func(step reportday.Window, p RevenuePoint) RevenuePoint {
		p.From, p.To = step.First(), step.Last()
		// A step with no Movement is zero in the same currency.
		zero := inCurrency(decimal.Zero, ws.ReportingCurrency)
		p.Amount, p.Credited = zero.Plus(p.Amount), zero.Plus(p.Credited)
		return p
	})
	return report, nil
}

// revenuePeriodOf sums the Movements of the period w in the Reporting currency cur, and returns
// them by Report day too. With no currency every figure is zero.
func revenuePeriodOf(ctx context.Context, s *scoped.Scoped, cur *string, w reportday.Window) (RevenuePeriod, map[string]RevenuePoint, error) {
	zero := inCurrency(decimal.Zero, cur)
	out := RevenuePeriod{From: w.First(), To: w.Last(), Total: zero, Credited: zero, CreditedByChannel: byChannel(nil, zero)}
	byDay := map[string]RevenuePoint{}
	if cur == nil {
		return out, byDay, nil
	}
	inWindow := between(w.Since, w.Until)
	var days []struct {
		Day    string          `sql:"day"`
		Amount decimal.Decimal `sql:"amount"`
		Orders int             `sql:"orders"`
	}
	err := s.OrderMovement().Query().
		Where(inWindow...).
		Where(ordermovement.Currency(*cur)).
		Modify(func(sel *sql.Selector) {
			netAndCompleted(sel)
			sel.AppendSelectExprAs(reportday.Label(sel.C(ordermovement.FieldOccurredAt), w.Loc), "day").GroupBy("day")
		}).Scan(ctx, &days)
	if err != nil {
		return RevenuePeriod{}, nil, err
	}
	for _, r := range days {
		amount := inCurrency(r.Amount, cur)
		byDay[r.Day] = RevenuePoint{Amount: amount, Orders: r.Orders}
		out.Total = out.Total.Plus(amount)
		out.Orders += r.Orders
	}
	var credited []struct {
		Channel *channels.Channel `sql:"channel"`
		Day     string            `sql:"day"`
		Amount  decimal.Decimal   `sql:"amount"`
		Orders  int               `sql:"orders"`
	}
	err = s.OrderMovement().Query().
		Where(inWindow...).
		Where(ordermovement.HasOrderWith(order.Currency(*cur), creditedToMessages())).
		Modify(func(sel *sql.Selector) {
			o := joinOrder(sel)
			netAndCompleted(sel)
			sel.AppendSelectAs(o.C(order.FieldCreditedChannel), "channel").
				AppendSelectExprAs(reportday.Label(sel.C(ordermovement.FieldOccurredAt), w.Loc), "day").
				GroupBy(o.C(order.FieldCreditedChannel), "day")
		}).Scan(ctx, &credited)
	if err != nil {
		return RevenuePeriod{}, nil, err
	}
	parts := map[channels.Channel]ChannelCredit{}
	for _, r := range credited {
		amount := inCurrency(r.Amount, cur)
		out.Credited = out.Credited.Plus(amount)
		out.CreditedOrders += r.Orders
		// A credited Movement is one of its day's, which the query above read.
		day := byDay[r.Day]
		day.Credited = day.Credited.Plus(amount)
		day.CreditedOrders += r.Orders
		byDay[r.Day] = day
		// A credit set before the Channel was stored has none (nothing is backfilled): it counts
		// in Credited, and in no Channel's part.
		if r.Channel != nil {
			ch := *r.Channel
			part := parts[ch]
			parts[ch] = ChannelCredit{Channel: ch, Credited: part.Credited.Plus(amount), CreditedOrders: part.CreditedOrders + r.Orders}
		}
	}
	out.CreditedByChannel = byChannel(parts, zero)
	out.OtherCurrencyOrders, err = otherCurrencyOrders(ctx, s, *cur, inWindow)
	if err != nil {
		return RevenuePeriod{}, nil, err
	}
	return out, byDay, nil
}

// firstOrderAt is the time of the Workspace's first completed Order, in any currency: nil while
// there is none.
func firstOrderAt(ctx context.Context, s *scoped.Scoped) (*time.Time, error) {
	first, err := s.OrderMovement().Query().
		Where(ordermovement.KindEQ(orderfactkind.Completed)).
		Order(ent.Asc(ordermovement.FieldOccurredAt)).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &first.OccurredAt, nil
}

// otherCurrencyOrders counts the Orders completed in the window in a currency other than cur,
// per currency, ordered by its code.
func otherCurrencyOrders(ctx context.Context, s *scoped.Scoped, cur string, inWindow []predicate.OrderMovement) ([]CurrencyOrders, error) {
	rows := []CurrencyOrders{}
	err := s.OrderMovement().Query().
		Where(inWindow...).
		Where(ordermovement.KindEQ(orderfactkind.Completed), ordermovement.CurrencyNEQ(cur)).
		Order(ent.Asc(ordermovement.FieldCurrency)).
		GroupBy(ordermovement.FieldCurrency).
		Aggregate(ent.As(ent.Count(), "orders")).
		Scan(ctx, &rows)
	return rows, err
}

// byChannel is the part of every Channel, in the order channels.All lists them: the
// one parts holds, or zero.
func byChannel(parts map[channels.Channel]ChannelCredit, zero money.Amount) []ChannelCredit {
	out := make([]ChannelCredit, 0, len(channels.All()))
	for _, ch := range channels.All() {
		part := parts[ch]
		part.Channel, part.Credited = ch, zero.Plus(part.Credited)
		out = append(out, part)
	}
	return out
}

// inCurrency is the value in the Reporting currency cur: no money in no currency while it is nil.
func inCurrency(value decimal.Decimal, cur *string) money.Amount {
	return money.New(value, lo.FromPtr(cur))
}

// creditedToMessages is an Order credited to a Broadcast or an Automation: the one definition of
// credited (see credit).
func creditedToMessages() predicate.Order {
	return order.Or(order.BroadcastIDNotNil(), order.AutomationIDNotNil())
}

// between is the Movements that fell in [since, until).
func between(since, until time.Time) []predicate.OrderMovement {
	return []predicate.OrderMovement{ordermovement.OccurredAtGTE(since), ordermovement.OccurredAtLT(until)}
}

// joinOrder joins the Movements of sel to their Orders and returns the joined table.
func joinOrder(sel *sql.Selector) *sql.SelectTable {
	o := sql.Table(order.Table)
	sel.Join(o).On(sel.C(ordermovement.FieldOrderID), o.C(order.FieldID))
	return o
}

// netAndCompleted selects, of the Movements of sel, their net amount as `amount` and the Orders
// completed among them as `orders`: a Movement of kind completed is one Order.
func netAndCompleted(sel *sql.Selector) {
	sel.Select(
		sql.As(sql.Sum(sel.C(ordermovement.FieldChange)), "amount"),
		aggregates.CountEQ(ordermovement.FieldKind, string(orderfactkind.Completed), "orders")(sel),
	)
}
