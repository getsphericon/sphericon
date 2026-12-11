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
	"github.com/getsphericon/sphericon/internal/kernel/bounds"
	"github.com/getsphericon/sphericon/internal/kernel/conditiontree"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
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
}

// orderLastLeaf places the placement time of the Contact's last Order by when: a moment test or a
// window. A Contact with no Order has no last one, so it fails every placing.
type orderLastLeaf struct {
	when test
}

func (l orderCountLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	return c.orderCount(l), nil
}

func (l orderLastLeaf) compile(_ context.Context, c *compiler) (predicate.Contact, error) {
	return c.orderLast(l)
}

// storedOrder is an order leaf's stored `test`, with the fields of every measure.
type storedOrder struct {
	Measure    string          `json:"measure"`
	Operator   string          `json:"operator"`
	Times      *int            `json:"times"`
	WithinDays *int            `json:"withinDays"`
	When       json.RawMessage `json:"when"`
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
	case "count":
		count, err := eventCountOf(conditiontree.EventCountOperator(t.Operator))
		if err != nil {
			return nil, err
		}
		if t.Times == nil {
			return nil, errors.New("order count times is required")
		}
		if err := validation.Min(fieldname.Times, *t.Times, bounds.ConditionEventTimesMin); err != nil {
			return nil, boundError{err}
		}
		if t.WithinDays != nil {
			if err := validation.Min(fieldname.WithinDays, *t.WithinDays, bounds.ConditionWithinDaysMin); err != nil {
				return nil, boundError{err}
			}
		}
		return orderCountLeaf{count: count, times: *t.Times, withinDays: t.WithinDays}, nil
	case "last":
		when, err := decodeTest(t.When, orderTestKinds)
		if err != nil {
			return nil, fmt.Errorf("order last: %w", err)
		}
		return orderLastLeaf{when: when}, nil
	}
	return nil, fmt.Errorf("unknown order measure %q", t.Measure)
}

// ordersOf selects from the Contact s's Orders that are not cancelled and whose placement passes
// placed (nil for any), as the rows of columns.
func ordersOf(s *sql.Selector, placed func(*sql.Selector) *sql.Predicate, columns ...string) *sql.Selector {
	orders := sql.Dialect(s.Dialect()).Select(columns...).From(sql.Table(order.Table))
	orders.Where(sql.ColumnsEQ(orders.C(order.FieldContactID), s.C(contact.FieldID)))
	cancelled := sql.Dialect(s.Dialect()).Select(order.FieldID).From(sql.Table(ordermovement.Table))
	cancelled.Where(sql.And(
		sql.ColumnsEQ(cancelled.C(ordermovement.FieldOrderID), orders.C(order.FieldID)),
		sql.EQ(cancelled.C(ordermovement.FieldKind), ordermovement.KindCancelled),
	))
	orders.Where(sql.NotExists(cancelled))
	if placed != nil {
		completed := sql.Dialect(s.Dialect()).Select(order.FieldID).From(sql.Table(ordermovement.Table))
		completed.Where(sql.And(
			sql.ColumnsEQ(completed.C(ordermovement.FieldOrderID), orders.C(order.FieldID)),
			sql.EQ(completed.C(ordermovement.FieldKind), ordermovement.KindCompleted),
			placed(completed),
		))
		orders.Where(sql.Exists(completed))
	}
	return orders
}

// placedSince holds for a completed Movement at or after at.
func placedSince(at time.Time) func(*sql.Selector) *sql.Predicate {
	return func(m *sql.Selector) *sql.Predicate { return sql.GTE(m.C(ordermovement.FieldOccurredAt), at) }
}

// orderCount is: the Contact has at least (or at most) times Orders placed in the window.
func (c *compiler) orderCount(l orderCountLeaf) predicate.Contact {
	var placed func(*sql.Selector) *sql.Predicate
	if l.withinDays != nil {
		placed = placedSince(c.since(*l.withinDays))
	}
	return predicate.Contact(func(s *sql.Selector) {
		count := ordersOf(s, placed, sql.Count("*"))
		s.Where(l.count.holds(count, l.times))
	})
}

// orderLast is: the Contact's last Order was placed as when says. The last one is the latest
// placed, so "after" and "within" hold when an Order was placed in their range, and "before" when
// there is an Order and none was placed at or after the moment.
func (c *compiler) orderLast(l orderLastLeaf) (predicate.Contact, error) {
	var since time.Time
	var before bool
	switch t := l.when.(type) {
	case withinLastTest:
		since = c.since(t.days)
	case momentTest:
		since, before = t.at, t.op == conditiontree.MomentBefore
	default:
		return nil, fmt.Errorf("unsupported test %T for the last Order", l.when)
	}
	return predicate.Contact(func(s *sql.Selector) {
		recent := sql.Exists(ordersOf(s, placedSince(since), order.FieldID))
		if !before {
			s.Where(recent)
			return
		}
		s.Where(sql.And(sql.Exists(ordersOf(s, nil, order.FieldID)), sql.Not(recent)))
	}), nil
}
