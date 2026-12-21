package condition

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/ordermovement"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/conditionbounds"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/workspacebounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

// The `order` test reads the Contact's Orders (ADR 0162): one correlated subquery on them, as the
// event test is on the Events, two-valued. An Order's placement time is the source time of its
// Order Completed, which its completed Movement keeps; a cancelled Order (it has a cancelled
// Movement) is in no measure; a refunded one is, in any currency.

// orderCountLeaf bounds the number of the Contact's Orders, over all time or within the last
// withinDays days of their placement (nil for all time).
type orderCountLeaf struct {
	count      eventCount
	times      int
	withinDays *int
	line       *Path
}

// orderRevenueLeaf bounds the net revenue of the Contact's Orders in one currency, in its minor unit,
// over all time or within the last withinDays days of their placement. Nothing is converted and no
// Workspace setting is read: the bound names its currency (ADR 0162).
type orderRevenueLeaf struct {
	count      eventCount
	amount     int64
	currency   string
	withinDays *int
	line       *Path
}

// orderLastLeaf places the placement time of the Contact's last Order by when: a moment test or a
// window. A Contact with no Order has no last one, so it fails every placing.
type orderLastLeaf struct {
	when test
	line *Path
}

func (l orderCountLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	return c.orderCount(l), nil
}

func (l orderRevenueLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	return c.orderRevenue(l), nil
}

func (l orderLastLeaf) compile(ctx context.Context, c *compiler) (predicate.Contact, error) {
	return c.orderLast(ctx, l)
}

// storedOrder is an order leaf's stored `test`, with the fields of every measure.
type storedOrder struct {
	Measure    conditiontree.OrderMeasure `json:"measure"`
	Operator   string                     `json:"operator"`
	Times      *int                       `json:"times"`
	Amount     *int64                     `json:"amount"`
	Currency   *string                    `json:"currency"`
	WithinDays *int                       `json:"withinDays"`
	When       json.RawMessage            `json:"when"`
	// Line narrows the Orders to those with a line that matches (ADR 0162, ADR 0180).
	Line *conditiontree.LineFilter `json:"line"`
}

// orderTestKinds are the tests that place the last Order.
var orderTestKinds = []conditiontree.TestKind{conditiontree.TestMoment, conditiontree.TestWithinLast}

// decodeOrder reads an `order` leaf.
func decodeOrder(l entry) (node, error) {
	var t storedOrder
	if err := json.Unmarshal(l.Test, &t); err != nil {
		return nil, fmt.Errorf("malformed order test: %w", err)
	}
	switch t.Measure {
	case conditiontree.MeasureCount:
		count, err := eventCountOf(t.Operator)
		if err != nil {
			return nil, err
		}
		if t.Times == nil {
			return nil, errors.New("order count times is required")
		}
		if err := validation.Min(fieldname.Times, *t.Times, conditionbounds.EventTimesMin); err != nil {
			return nil, boundError{err}
		}
		if err := checkWindow(t.WithinDays); err != nil {
			return nil, err
		}
		line, err := decodeLine(t.Line)
		if err != nil {
			return nil, err
		}
		return orderCountLeaf{count: count, times: *t.Times, withinDays: t.WithinDays, line: line}, nil
	case conditiontree.MeasureRevenue:
		return decodeOrderRevenue(t)
	case conditiontree.MeasureLast:
		when, err := decodeTest(t.When, orderTestKinds)
		if err != nil {
			return nil, fmt.Errorf("order last: %w", err)
		}
		line, err := decodeLine(t.Line)
		if err != nil {
			return nil, err
		}
		return orderLastLeaf{when: when, line: line}, nil
	}
	return nil, fmt.Errorf("unknown order measure %q", t.Measure)
}

// decodeOrderRevenue reads the revenue measure: its operator, its amount in the minor unit, its
// currency and its window.
func decodeOrderRevenue(t storedOrder) (node, error) {
	count, err := eventCountOf(t.Operator)
	if err != nil {
		return nil, err
	}
	if t.Amount == nil {
		return nil, errors.New("order revenue amount is required")
	}
	if err := validation.Min(fieldname.Amount, int(*t.Amount), conditionbounds.RevenueAmountMin); err != nil {
		return nil, boundError{err}
	}
	if t.Currency == nil {
		return nil, errors.New("order revenue currency is required")
	}
	if err := validation.Pattern(fieldname.Currency, *t.Currency, workspacebounds.CurrencyCodePattern); err != nil {
		return nil, boundError{err}
	}
	if err := checkWindow(t.WithinDays); err != nil {
		return nil, err
	}
	line, err := decodeLine(t.Line)
	if err != nil {
		return nil, err
	}
	return orderRevenueLeaf{
		count: count, amount: *t.Amount, currency: *t.Currency, withinDays: t.WithinDays,
		line: line,
	}, nil
}

// checkWindow refuses a window of fewer days than the contract takes; nil is all time.
func checkWindow(withinDays *int) error {
	if withinDays == nil {
		return nil
	}
	if err := validation.Min(fieldname.WithinDays, *withinDays, conditionbounds.WithinDaysMin); err != nil {
		return boundError{err}
	}
	return nil
}

// decodeLine compiles an order test's line filter to its path, nil when it has none.
func decodeLine(f *conditiontree.LineFilter) (*Path, error) {
	if f == nil {
		return nil, nil
	}
	path, err := CompileLineFilter(*f)
	if err != nil {
		return nil, fmt.Errorf("line: %w", err)
	}
	return &path, nil
}

// ordersOf selects from the Contact s's Orders in the Workspace ws that are not cancelled, whose
// placement passes placed (nil for any) and that have a line the path line holds on (nil for any),
// as the rows of columns. Each table is read by its Workspace as well, which leads its indexes.
func ordersOf(s *sql.Selector, ws int64, placed func(*sql.Selector) *sql.Predicate, line *Path, columns ...string) *sql.Selector {
	orders := sql.Dialect(s.Dialect()).Select(columns...).From(sql.Table(order.Table))
	orders.Where(sql.And(
		sql.EQ(orders.C(order.FieldWorkspaceID), ws),
		sql.ColumnsEQ(orders.C(order.FieldContactID), s.C(contact.FieldID)),
	))
	cancelled := sql.Dialect(s.Dialect()).Select(order.FieldID).From(sql.Table(ordermovement.Table))
	cancelled.Where(sql.And(
		sql.EQ(cancelled.C(ordermovement.FieldWorkspaceID), ws),
		sql.ColumnsEQ(cancelled.C(ordermovement.FieldOrderID), orders.C(order.FieldID)),
		sql.EQ(cancelled.C(ordermovement.FieldKind), orderfactkind.Cancelled),
	))
	orders.Where(sql.NotExists(cancelled))
	if line != nil {
		orders.Where(hasLine(orders, *line))
	}
	if placed != nil {
		completed := sql.Dialect(s.Dialect()).Select(order.FieldID).From(sql.Table(ordermovement.Table))
		completed.Where(sql.And(
			sql.EQ(completed.C(ordermovement.FieldWorkspaceID), ws),
			sql.ColumnsEQ(completed.C(ordermovement.FieldOrderID), orders.C(order.FieldID)),
			sql.EQ(completed.C(ordermovement.FieldKind), orderfactkind.Completed),
			placed(completed),
		))
		orders.Where(sql.Exists(completed))
	}
	return orders
}

// hasLine holds for an Order of orders with a line the path holds on. Postgres runs the path on each
// element of the Order's lines; an Order with none (NULL, or no list) has no row there, so it fails.
func hasLine(orders *sql.Selector, line Path) *sql.Predicate {
	const alias = "order_line"
	// raw sql: a lateral expansion of a jsonb list, which an ent predicate does not write. The lines
	// are read as the empty list unless they are a list.
	return sql.P(func(b *sql.Builder) {
		lines := orders.C(order.FieldLines)
		b.WriteString("EXISTS (SELECT 1 FROM jsonb_array_elements(CASE WHEN jsonb_typeof(").WriteString(lines).
			WriteString(") = 'array' THEN ").WriteString(lines).WriteString(" ELSE '[]'::jsonb END) AS ").
			WriteString(alias).WriteString(" WHERE ")
		b.Join(line.On(func(b *sql.Builder) { b.WriteString(alias) }))
		b.WriteString(")")
	})
}

// placedSince holds for a completed Movement at or after at.
func placedSince(at time.Time) func(*sql.Selector) *sql.Predicate {
	return func(m *sql.Selector) *sql.Predicate { return sql.GTE(m.C(ordermovement.FieldOccurredAt), at) }
}

// placedIn is the placement test of the window of withinDays days, nil for all time.
func (c *compiler) placedIn(withinDays *int) func(*sql.Selector) *sql.Predicate {
	if withinDays == nil {
		return nil
	}
	return placedSince(c.since(*withinDays))
}

// orderCount is: the Contact has at least (or at most) times Orders placed in the window.
func (c *compiler) orderCount(l orderCountLeaf) predicate.Contact {
	placed, ws := c.placedIn(l.withinDays), c.s.WorkspaceID()
	return predicate.Contact(func(s *sql.Selector) {
		s.Where(l.count.holds(ordersOf(s, ws, placed, l.line, order.FieldID), l.times))
	})
}

// orderRevenue is: the net revenue of the Contact's Orders in the currency, placed in the window, is
// at least (or at most) the amount. It is the sum of all their Movements, which already floor at
// zero and take a cancellation to zero, so a refund made after the window lowers an Order placed in
// it; no Order is a sum of zero.
func (c *compiler) orderRevenue(l orderRevenueLeaf) predicate.Contact {
	placed, ws := c.placedIn(l.withinDays), c.s.WorkspaceID()
	return predicate.Contact(func(s *sql.Selector) {
		orders := ordersOf(s, ws, placed, l.line, order.FieldID)
		orders.Where(sql.EQ(orders.C(order.FieldCurrency), l.currency))
		movements := sql.Dialect(s.Dialect()).Select(sql.Sum(ordermovement.FieldAmount)).From(sql.Table(ordermovement.Table))
		movements.Where(sql.And(
			sql.EQ(movements.C(ordermovement.FieldWorkspaceID), ws),
			sql.In(movements.C(ordermovement.FieldOrderID), orders),
		))
		net := "COALESCE(" + sql.Sum(movements.C(ordermovement.FieldAmount)) + ", 0)"
		s.Where(l.count.sum(movements, net, l.amount))
	})
}

// orderLast is: the Contact's last Order was placed as when says. The last one is the latest
// placed, so "after" and "within" hold when an Order was placed in their range, and "before" when
// there is an Order and none was placed at or after the start of the day.
func (c *compiler) orderLast(ctx context.Context, l orderLastLeaf) (predicate.Contact, error) {
	var since time.Time
	var before bool
	switch t := l.when.(type) {
	case withinLastTest:
		since = c.since(t.days)
	case momentTest:
		at, err := c.startOf(ctx, t.bound)
		if err != nil {
			return nil, err
		}
		since, before = at, t.op == conditiontree.MomentBefore
	default:
		return nil, fmt.Errorf("unsupported test %T for the last Order", l.when)
	}
	ws := c.s.WorkspaceID()
	return predicate.Contact(func(s *sql.Selector) {
		recent := sql.Exists(ordersOf(s, ws, placedSince(since), l.line, order.FieldID))
		if !before {
			s.Where(recent)
			return
		}
		s.Where(sql.And(sql.Exists(ordersOf(s, ws, nil, l.line, order.FieldID)), sql.Not(recent)))
	}), nil
}
