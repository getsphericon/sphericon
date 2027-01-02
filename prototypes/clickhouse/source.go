package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The ways to read only the newest version of a row.
const (
	final   = "final"   // SELECT … FINAL
	argMax  = "argmax"  // argMax(column, written_xid) GROUP BY id
	limitBy = "limitby" // ORDER BY id, written_xid DESC LIMIT 1 BY id
	plain   = "plain"   // every version: wrong, the floor of what reading can cost
)

// store answers the Event set port from ClickHouse.
type store struct {
	ch                                  driver.Conn
	events, orders, movements, messages string
	read                                string
	settings                            clickhouse.Settings
	// took is how long the last answer took, its queries and their ids read in full.
	took time.Duration
	// ids is how many ids it moved.
	ids int
	// queries are the query ids of the last answer.
	queries []string
}

var _ condition.EventSets = (*store)(nil)

type query struct {
	sql  string
	args []any
	// failing is whether it finds the Contacts that fail the test.
	failing bool
}

func (s *store) Sets(ctx context.Context, ws int64, tests []condition.SetTest) (condition.SetAnswer, error) {
	start := time.Now()
	s.ids, s.queries = 0, nil
	var a condition.SetAnswer
	for _, t := range tests {
		q, err := s.query(ws, t)
		if err != nil {
			return a, err
		}
		ids, err := s.run(ctx, q)
		if err != nil {
			return a, fmt.Errorf("%s: %w", q.sql, err)
		}
		s.ids += len(ids)
		a.Sets = append(a.Sets, ids)
		a.Complement = append(a.Complement, q.failing)
	}
	s.took = time.Since(start)
	return a, nil
}

var queryNumber int

// run reads the ids as one array, which the client library decodes as a column; row by row costs more than the query.
func (s *store) run(ctx context.Context, q query) ([]int64, error) {
	queryNumber++
	id := fmt.Sprintf("proto-%d-%d", time.Now().UnixNano(), queryNumber)
	s.queries = append(s.queries, id)
	ctx = clickhouse.Context(ctx, clickhouse.WithSettings(s.settings), clickhouse.WithQueryID(id))
	rows, err := s.ch.Query(ctx, "SELECT groupArray(contact_id) FROM ("+q.sql+")", q.args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	ids := []int64{}
	for rows.Next() {
		if err := rows.Scan(&ids); err != nil {
			return nil, err
		}
	}
	return ids, rows.Err()
}

// query is the query that answers t.
func (s *store) query(ws int64, t condition.SetTest) (query, error) {
	if t.Event != nil {
		return s.eventSet(ws, *t.Event)
	}
	return s.orderSet(ws, *t.Order)
}

// where is conditions joined by AND with their arguments.
type where struct {
	parts []string
	args  []any
}

func (w *where) and(part string, args ...any) {
	w.parts = append(w.parts, part)
	w.args = append(w.args, args...)
}

func (w *where) String() string {
	if len(w.parts) == 0 {
		return "true"
	}
	return strings.Join(w.parts, " AND ")
}

func (s *store) json() bool { return strings.HasSuffix(s.events, "_json") }

// eventSet: fixed holds the tests of what never changes, which may be read from any version, and current those
// of what may (the Contact, the properties an Erasure empties), which only the newest version answers.
func (s *store) eventSet(ws int64, e condition.EventSetTest) (query, error) {
	var fixed, current where
	fixed.and("workspace_id = ?", ws)
	fixed.and("action = ?", e.Action)
	if e.Since != nil {
		fixed.and("occurred_at >= fromUnixTimestamp64Micro(?)", e.Since.UnixMicro())
	}
	if events.IsEngagement(e.Action) {
		fixed.and("NOT machine")
	}
	if e.InstanceActivity {
		fixed.and("startsWith(source_id, ?)", events.InstanceSourceIDPrefix(ws))
	}
	current.and("contact_id != 0")
	if capability, _ := systemevent.ForAction(e.Action); len(capability.ChannelUses) > 1 {
		names := make([]string, len(e.Channels))
		for i, c := range e.Channels {
			names[i] = string(c)
		}
		channel := "JSONExtractString(properties, 'channel')"
		if s.json() {
			channel = "ifNull(properties.channel.:String, '')"
		}
		current.and(channel+" IN ?", names)
	}
	if e.Filter != nil {
		path, err := condition.CompileSelectedEventFilter(e.Action, e.Channels, *e.Filter)
		if err != nil {
			return query{}, err
		}
		holds, args := path.ClickHouseText("properties")
		if s.json() {
			var ok bool
			if holds, args, ok = path.ClickHouseJSON("properties"); !ok {
				return query{}, errors.New("the JSON type cannot answer this filter")
			}
		}
		current.and("("+holds+")", args...)
	}
	atMost := e.Operator == conditiontree.AtMost
	least := e.Times
	if atMost {
		least++
	}
	if least <= 0 {
		// Every Contact has at least none: the empty set of those that fail.
		return query{sql: "SELECT toInt64(0) AS contact_id WHERE false", failing: true}, nil
	}
	rows, args := s.newest(s.events, "contact_id", fixed, current)
	return query{sql: fmt.Sprintf("SELECT contact_id FROM (%s) GROUP BY contact_id HAVING count() >= %d", rows, least), args: args, failing: atMost}, nil
}

// newest selects column of the newest version of each row of table that passes fixed and current.
func (s *store) newest(table, column string, fixed, current where) (string, []any) {
	switch s.read {
	case argMax:
		// The tests run on each version and the newest one's answer is taken.
		return fmt.Sprintf("SELECT argMax(%[2]s, written_xid) AS %[2]s FROM (SELECT id, written_xid, %[2]s, (%[4]s) AS holds FROM %[1]s WHERE %[3]s) GROUP BY id HAVING argMax(holds, written_xid)",
			table, column, fixed.String(), current.String()), append(append([]any{}, current.args...), fixed.args...)
	case limitBy:
		return fmt.Sprintf("SELECT %[2]s FROM (SELECT %[2]s, (%[4]s) AS holds FROM %[1]s WHERE %[3]s ORDER BY id, written_xid DESC LIMIT 1 BY id) WHERE holds",
			table, column, fixed.String(), current.String()), append(append([]any{}, current.args...), fixed.args...)
	}
	from := table
	if s.read == final {
		from += " FINAL"
	}
	return fmt.Sprintf("SELECT %s FROM %s WHERE %s AND %s", column, from, fixed.String(), current.String()), append(append([]any{}, fixed.args...), current.args...)
}

func (s *store) f(table string) string {
	if s.read == plain {
		return table
	}
	return table + " FINAL"
}

// orderSet answers an Order test over the Orders that are not cancelled, were placed in the window and have the line.
func (s *store) orderSet(ws int64, t condition.OrderSetTest) (query, error) {
	qualifying := func(placed *time.Time) (string, []any, error) {
		var w where
		w.and("workspace_id = ?", ws)
		w.and("contact_id != 0")
		if t.Currency != "" {
			w.and("currency = ?", t.Currency)
		}
		if t.Line != nil {
			path, err := condition.CompileLineFilter(*t.Line)
			if err != nil {
				return "", nil, err
			}
			holds, args := path.ClickHouseText("line")
			w.and("arrayExists(line -> ("+holds+"), JSONExtractArrayRaw(lines))", args...)
		}
		w.and("id NOT IN (SELECT order_id FROM "+s.f(s.movements)+" WHERE workspace_id = ? AND kind = 'cancelled')", ws)
		if placed != nil {
			w.and("id IN (SELECT order_id FROM "+s.f(s.movements)+" WHERE workspace_id = ? AND kind = 'completed' AND occurred_at >= fromUnixTimestamp64Micro(?))", ws, placed.UnixMicro())
		}
		return "SELECT id, contact_id FROM " + s.f(s.orders) + " WHERE " + w.String(), w.args, nil
	}
	rows, args, err := qualifying(t.PlacedSince)
	if err != nil {
		return query{}, err
	}
	atMost := t.Operator == conditiontree.AtMost
	switch t.Measure {
	case conditiontree.MeasureCount:
		least := t.Times
		if atMost {
			least++
		}
		if least <= 0 {
			return query{sql: "SELECT toInt64(0) AS contact_id WHERE false", failing: true}, nil
		}
		return query{sql: fmt.Sprintf("SELECT contact_id FROM (%s) GROUP BY contact_id HAVING count() >= %d", rows, least), args: args, failing: atMost}, nil
	case conditiontree.MeasureRevenue:
		// A Contact with no Order that counts has a net of zero: when zero passes, the set is those that fail.
		pass, fail := ">=", "<"
		zeroPasses := t.Amount.Sign() <= 0
		if atMost {
			pass, fail = "<=", ">"
			zeroPasses = t.Amount.Sign() >= 0
		}
		op := pass
		if zeroPasses {
			op = fail
		}
		return query{sql: fmt.Sprintf(`SELECT q.contact_id AS contact_id FROM (SELECT order_id, sum(change) AS net FROM %s WHERE workspace_id = ? GROUP BY order_id) AS m
			INNER JOIN (%s) AS q ON m.order_id = q.id GROUP BY q.contact_id HAVING sum(m.net) %s toDecimal128(?, 9)`, s.f(s.movements), rows, op),
			args: append(append([]any{ws}, args...), t.Amount.String()), failing: zeroPasses}, nil
	case conditiontree.MeasureLast:
		if !t.Before {
			return query{sql: "SELECT DISTINCT contact_id FROM (" + rows + ")", args: args}, nil
		}
		any, anyArgs, err := qualifying(nil)
		if err != nil {
			return query{}, err
		}
		return query{sql: "SELECT DISTINCT contact_id FROM (" + any + ") WHERE contact_id NOT IN (SELECT contact_id FROM (" + rows + "))", args: append(anyArgs, args...)}, nil
	}
	return query{}, fmt.Errorf("unknown order measure %q", t.Measure)
}
