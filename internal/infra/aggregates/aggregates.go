// Package aggregates holds the ent aggregate functions and the filtered counts the report modules
// share.
package aggregates

import (
	"strings"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
)

// CountSet counts the rows whose column is set (not NULL), under alias.
func CountSet(column, alias string) ent.AggregateFunc {
	return func(sel *sql.Selector) string {
		return sql.As(sql.Count(sel.C(column)), alias)
	}
}

// CountTrue counts the rows whose boolean column is true, under alias.
func CountTrue(column, alias string) ent.AggregateFunc {
	return func(sel *sql.Selector) string {
		return countWhere(sel.C(column), alias)
	}
}

// CountEQ counts the rows whose column holds value, under alias. value is a constant of the code
// (an enum's value, an event's name), written into the statement as a quoted literal.
func CountEQ(column, value, alias string) ent.AggregateFunc {
	return func(sel *sql.Selector) string {
		return countWhere(sel.C(column)+" = '"+strings.ReplaceAll(value, "'", "''")+"'", alias)
	}
}

// CountMatching counts the rows of sel that where matches: an ent predicate of sel's table, such as
// the rule of the module that owns it, so one statement counts several cuts of the same rows. A
// row where leaves NULL is not counted, as WHERE leaves it out. The predicate's values are bound
// arguments, so it is a select expression and not an ent.AggregateFunc: append it with
// sel.AppendSelectExprAs, after any sel.Select, which replaces the selection.
func CountMatching(sel *sql.Selector, where func(*sql.Selector)) sql.Querier {
	// The predicate writes its condition onto a copy of sel with no WHERE of its own, so its columns
	// name sel's table as they would in sel's WHERE.
	probe := sel.Clone().SetP(nil)
	where(probe)
	condition := probe.P()
	// raw sql: ent has no filtered aggregate (COUNT(*) FILTER (WHERE ...)); the condition is ent's
	// own predicate.
	return sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("COUNT(*) FILTER (WHERE ").Join(condition).WriteString(")")
	})
}

func countWhere(condition, alias string) string {
	// raw sql: ent has no filtered aggregate (COUNT(*) FILTER (WHERE ...)), and an ent.AggregateFunc
	// is text, so its condition cannot bind an argument (CountMatching's can).
	return sql.As("COUNT(*) FILTER (WHERE "+condition+")", alias)
}
