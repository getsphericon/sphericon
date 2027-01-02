package condition

import (
	"context"
	"errors"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// The Event set source is the port of ADR 0432: a source that keeps the Workspace's Events and
// Orders elsewhere may answer each Event or Order test of a Condition as the set of Contacts that
// pass it. A read that uses the port copies each set into a temporary table of its transaction and
// compiles the test to the Contact's id being in it; every other test compiles as it does without
// the port. The core's source answers none (CoreSets), so a read is the correlated subqueries.
//
// Only the tests that count Events or Orders are asked. The engagement count keeps its unknown
// wrapper (ADR 0123) around the set. An evaluation of one Contact (a Branch, a Rule, a Wait for
// event, an On-site form) never reads the port: it compiles through RulePredicate and the like,
// which hold no sets.

// EventSets answers the resolved Event and Order tests of one Workspace.
type EventSets interface {
	// Sets answers tests for the Workspace workspace. A source that cannot answer all of them
	// answers none: the zero SetAnswer, which leaves the read on Postgres.
	Sets(ctx context.Context, workspace int64, tests []SetTest) (SetAnswer, error)
}

// SetAnswer is a source's answer: Sets holds, for each test in the order asked, the sorted ids of
// the Contacts that pass it, nil when the source answers none; Watermark is the moment the answer
// is as of.
type SetAnswer struct {
	Sets      [][]int64
	Watermark time.Time
	// Complement marks the sets that hold the Contacts that fail their test (PROTOTYPE #4619): a store
	// without the Contacts can only name who has more than n Events, not who has at most n.
	Complement []bool
}

// answers reports whether a answers each of n tests.
func (a SetAnswer) answers(n int) bool { return a.Sets != nil && len(a.Sets) == n }

// CoreSets is the core's source: it answers nothing.
var CoreSets EventSets = coreSets{}

type coreSets struct{}

func (coreSets) Sets(context.Context, int64, []SetTest) (SetAnswer, error) { return SetAnswer{}, nil }

// SetTest is one resolved test: exactly one of Event and Order is set. Every relative window is
// already an absolute bound, counted back by the core's clock and the Workspace time zone, so the
// source and Postgres read one moment. The JSON is what the Analytics store's API carries.
type SetTest struct {
	Event *EventSetTest `json:"event,omitempty"`
	Order *OrderSetTest `json:"order,omitempty"`
}

// EventSetTest is an event leaf: the Contact has at least (or at most) Times Events of Action, at
// or after Since (nil for all time), whose properties pass Filter (nil for every one). Channels and
// InstanceActivity are the leaf's selection.
type EventSetTest struct {
	Action           string                           `json:"action"`
	Channels         []channels.Channel               `json:"channels,omitempty"`
	InstanceActivity bool                             `json:"instanceActivity,omitempty"`
	Operator         conditiontree.EventCountOperator `json:"operator"`
	Times            int                              `json:"times"`
	Since            *time.Time                       `json:"since,omitempty"`
	Filter           *conditiontree.EventFilter       `json:"filter,omitempty"`

	// path is Filter compiled, when the leaf already did.
	path *Path
}

// OrderSetTest is an order leaf, by Measure. A count has Operator and Times and a revenue Operator,
// Amount and Currency, over the Orders placed at or after PlacedSince (nil for all time) that have
// a line Line holds on (nil for any). The last Order has PlacedSince always: it is placed at or
// after it, or, with Before, no Order is while one exists.
type OrderSetTest struct {
	Measure     conditiontree.OrderMeasure       `json:"measure"`
	Operator    conditiontree.EventCountOperator `json:"operator,omitempty"`
	Times       int                              `json:"times,omitempty"`
	Amount      decimal.Decimal                  `json:"amount,omitzero"`
	Currency    string                           `json:"currency,omitempty"`
	PlacedSince *time.Time                       `json:"placedSince,omitempty"`
	Before      bool                             `json:"before,omitempty"`
	Line        *conditiontree.LineFilter        `json:"line,omitempty"`

	// line is Line compiled, when the leaf already did.
	line *Path
}

// setReads is what a compiler does with the port: it collects the tests of a tree (collect), or it
// reads the tables the answers were copied to, in the order the tests were collected (use).
type setReads struct {
	collected *[]SetTest
	tables    []setTable
	next      int
}

// setTable is one answer copied into the transaction (PROTOTYPE #4619).
type setTable struct {
	name string
	// failing is whether the table holds the Contacts that fail the test.
	failing bool
	// ids are the set itself, when it is given with each query (ByArray).
	ids []int64
}

// ByArray gives a set to each query that reads it as an argument, with no temporary table (PROTOTYPE #4619).
var ByArray bool

// NotIn writes the complement as NOT IN, not as NOT EXISTS, to measure the two (PROTOTYPE #4619).
var NotIn bool

// rewound is the same tables read from the first again.
func (r *setReads) rewound() *setReads {
	if r == nil {
		return nil
	}
	return &setReads{collected: r.collected, tables: r.tables}
}

// answered is the test the port answered t with: the Contact's id in its set. ok is false when t is
// not read from a set, because the compiler holds none or is collecting.
func (c *compiler) answered(t SetTest) (_ func(*sql.Selector) *sql.Predicate, ok bool, err error) {
	r := c.sets
	if r == nil {
		return nil, false, nil
	}
	if r.collected != nil {
		*r.collected = append(*r.collected, t)
		return nil, false, nil
	}
	if r.next >= len(r.tables) {
		return nil, false, errors.New("the sets answered do not belong to this Condition")
	}
	table := r.tables[r.next]
	r.next++
	return func(s *sql.Selector) *sql.Predicate {
		if ByArray {
			return sql.P(func(b *sql.Builder) {
				if table.failing {
					b.WriteString("NOT EXISTS (SELECT 1 FROM unnest(").Arg(table.ids).WriteString("::bigint[]) AS idset(id) WHERE idset.id = ").WriteString(s.C(contact.FieldID)).WriteString(")")
					return
				}
				b.WriteString(s.C(contact.FieldID)).WriteString(" IN (SELECT unnest(").Arg(table.ids).WriteString("::bigint[]))")
			})
		}
		rows := sql.Table(table.name)
		set := sql.Dialect(s.Dialect()).Select(postgres.IDSetColumn).From(rows)
		if !table.failing {
			return sql.In(s.C(contact.FieldID), set)
		}
		if NotIn {
			return sql.NotIn(s.C(contact.FieldID), set)
		}
		return sql.NotExists(set.Where(sql.ColumnsEQ(rows.C(postgres.IDSetColumn), s.C(contact.FieldID))))
	}, true, nil
}

// WithSetsOf is m reading the Event and Order tests of g from the sets its source answers for the
// Workspace of s, copied into temporary tables of the transaction s runs in; the module it returns
// compiles g (and nothing else) from them, at the moment it was made. The source answering none
// (CoreSets, a store that is behind or down) or g holding no such test gives m itself. s must run in
// a transaction, which drops the tables when it ends.
func (m *Module) WithSetsOf(ctx context.Context, s *scoped.Scoped, g conditiontree.Segment) (*Module, error) {
	if m.source == nil || m.source == CoreSets {
		return m, nil
	}
	tree, err := decode(g.Group, segmentPlace)
	if err != nil {
		return nil, invalid(err)
	}
	at := m.now()
	var tests []SetTest
	collect := &compiler{s: s, now: at, sets: &setReads{collected: &tests}}
	if _, err := collect.group(ctx, tree); err != nil {
		return nil, invalid(err)
	}
	if len(tests) == 0 {
		return m, nil
	}
	answer, err := m.source.Sets(ctx, s.WorkspaceID(), tests)
	if err != nil {
		return nil, fmt.Errorf("ask the event sets: %w", err)
	}
	if !answer.answers(len(tests)) {
		return m, nil
	}
	tx, ok := s.Underlying()
	if !ok {
		return nil, errors.New("a read from sets runs in a transaction")
	}
	exec, ok := tx.(postgres.Execer)
	if !ok {
		return nil, fmt.Errorf("the transaction is a %T, which runs no statement", tx)
	}
	tables := make([]setTable, len(answer.Sets))
	for i, ids := range answer.Sets {
		var name string
		if !ByArray {
			if name, err = postgres.CreateIDSet(ctx, exec, ids); err != nil {
				return nil, err
			}
		}
		tables[i] = setTable{name: name, ids: ids, failing: answer.Complement != nil && answer.Complement[i]}
	}
	n := *m
	n.now = func() time.Time { return at }
	n.tables = tables
	return &n, nil
}

// Contacts answers t from Postgres: the ids of the Workspace's Contacts that pass it, ascending, as
// the correlated subqueries read them. It is the reference a source's answer is held to.
func (m *Module) Contacts(ctx context.Context, s *scoped.Scoped, t SetTest) ([]int64, error) {
	c := &compiler{s: s, now: m.now()}
	var holds func(*sql.Selector) *sql.Predicate
	var err error
	switch {
	case t.Event != nil:
		holds, err = c.eventHolds(*t.Event)
	case t.Order != nil:
		holds, err = c.orderHolds(*t.Order)
	default:
		err = errors.New("a set test holds an Event test or an Order test")
	}
	if err != nil {
		return nil, err
	}
	p := predicate.Contact(func(sel *sql.Selector) { sel.Where(holds(sel)) })
	return s.Contact().Query().Where(p).Order(ent.Asc(contact.FieldID)).IDs(ctx)
}
