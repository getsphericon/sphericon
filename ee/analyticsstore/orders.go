package analyticsstore

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

// answerOrder is the sorted Contact ids that pass the Order test t over the Workspace's file, as the
// correlated subqueries of the core's compiler read them (ADR 0162): the Orders of a Contact that are
// not cancelled, placed in the window by a completed Movement, with a line the filter holds on, and
// for a revenue in the currency.
func (s *Store) answerOrder(ctx context.Context, ws int64, t condition.OrderSetTest) ([]int64, error) {
	switch t.Measure {
	case conditiontree.MeasureCount:
		return s.orderCount(ctx, ws, t)
	case conditiontree.MeasureRevenue:
		return s.orderRevenue(ctx, ws, t)
	case conditiontree.MeasureLast:
		return s.orderLast(ctx, ws, t)
	}
	return nil, errUnsupported
}

// qualifying is the Orders of a Contact that count, as rows (id, contact_id): placed is the start of
// the window (nil for any), currency the one a revenue names ("" for any).
func qualifying(a string, placed *time.Time, line *conditiontree.LineFilter, currency string) (string, []any, error) {
	var args []any
	where := []string{
		"o.contact_id IS NOT NULL",
		fmt.Sprintf("NOT EXISTS (SELECT 1 FROM %s.order_movements m WHERE m.order_id = o.id AND m.kind = '%s')", a, orderfactkind.Cancelled),
	}
	if placed != nil {
		where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM %s.order_movements m WHERE m.order_id = o.id AND m.kind = '%s' AND m.occurred_at >= CAST(? AS TIMESTAMPTZ))",
			a, orderfactkind.Completed))
		args = append(args, placed.UTC().Truncate(time.Microsecond).Format(time.RFC3339Nano))
	}
	if line != nil {
		holds, lineArgs, err := lineHolds(*line)
		if err != nil {
			return "", nil, err
		}
		where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM %s.order_lines l WHERE l.order_id = o.id AND %s)", a, holds))
		args = append(args, lineArgs...)
	}
	if currency != "" {
		where = append(where, "o.currency = ?")
		args = append(args, currency)
	}
	return fmt.Sprintf("SELECT o.id, o.contact_id FROM %s.orders o WHERE %s", a, strings.Join(where, " AND ")), args, nil
}

// orderCount: the Contact has at least (or at most) Times Orders. Those that fail "at most n" have
// more than n, so it is the Workspace's Contacts less those.
func (s *Store) orderCount(ctx context.Context, ws int64, t condition.OrderSetTest) ([]int64, error) {
	atMost := t.Operator == conditiontree.AtMost
	if !atMost && t.Times <= 0 {
		return s.contacts(ctx, ws)
	}
	q, args, err := qualifying(alias(ws), t.PlacedSince, t.Line, "")
	if err != nil {
		return nil, err
	}
	op := ">="
	if atMost {
		op = ">"
	}
	ids, err := s.ids(ctx, fmt.Sprintf("SELECT contact_id FROM (%s) GROUP BY contact_id HAVING count(*) %s ? ORDER BY contact_id", q, op),
		append(args, t.Times)...)
	if err != nil || !atMost {
		return ids, err
	}
	return s.allWithout(ctx, ws, ids)
}

// orderRevenue: the net revenue of the Contact's Orders, the sum of all their Movements, is at least
// (or at most) Amount. A Contact with no Order that counts has net zero: when zero passes, the
// answer is the Workspace's Contacts less those whose net fails, else those whose net passes.
func (s *Store) orderRevenue(ctx context.Context, ws int64, t condition.OrderSetTest) ([]int64, error) {
	q, args, err := qualifying(alias(ws), t.PlacedSince, t.Line, t.Currency)
	if err != nil {
		return nil, err
	}
	pass, fail := ">=", "<"
	zeroPasses := 0 >= t.Amount
	if t.Operator == conditiontree.AtMost {
		pass, fail = "<=", ">"
		zeroPasses = 0 <= t.Amount
	}
	op := pass
	if zeroPasses {
		op = fail
	}
	ids, err := s.ids(ctx, fmt.Sprintf(`SELECT q.contact_id FROM (%s) q LEFT JOIN %s.order_movements m ON m.order_id = q.id
		GROUP BY q.contact_id HAVING COALESCE(sum(m.amount), 0) %s ? ORDER BY q.contact_id`, q, alias(ws), op), append(args, t.Amount)...)
	if err != nil || !zeroPasses {
		return ids, err
	}
	return s.allWithout(ctx, ws, ids)
}

// orderLast: the Contact's last Order was placed at or after PlacedSince; with Before, there is an
// Order and none was.
func (s *Store) orderLast(ctx context.Context, ws int64, t condition.OrderSetTest) ([]int64, error) {
	recent, recentArgs, err := qualifying(alias(ws), t.PlacedSince, t.Line, "")
	if err != nil {
		return nil, err
	}
	if !t.Before {
		return s.ids(ctx, fmt.Sprintf("SELECT DISTINCT contact_id FROM (%s) ORDER BY contact_id", recent), recentArgs...)
	}
	anyOrder, anyArgs, err := qualifying(alias(ws), nil, t.Line, "")
	if err != nil {
		return nil, err
	}
	return s.ids(ctx, fmt.Sprintf("SELECT contact_id FROM ((SELECT DISTINCT contact_id FROM (%s)) EXCEPT (SELECT DISTINCT contact_id FROM (%s))) ORDER BY contact_id", anyOrder, recent),
		append(anyArgs, recentArgs...)...)
}

// allWithout is the Workspace's Contact ids, ascending, less drop.
func (s *Store) allWithout(ctx context.Context, ws int64, drop []int64) ([]int64, error) {
	all, err := s.contacts(ctx, ws)
	if err != nil {
		return nil, err
	}
	return without(all, drop), nil
}

// lineHolds is the predicate that the line filter holds on the JSON line l.line, with its arguments:
// the core's own rendering of the filter for DuckDB, the one an Event's property filter uses. A filter
// the core cannot compile is one the store does not answer.
func lineHolds(f conditiontree.LineFilter) (string, []any, error) {
	path, err := condition.CompileLineFilter(f)
	if err != nil {
		return "", nil, errUnsupported
	}
	holds, args := path.JSONSQL("CAST(l.line AS JSON)")
	return holds, args, nil
}
