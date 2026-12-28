// Package aggregates holds the ent aggregate functions, the filtered counts and the other
// conditional aggregates of the report modules.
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
	condition := conditionOf(sel, where)
	// raw sql: ent has no filtered aggregate (COUNT(*) FILTER (WHERE ...)); the condition is ent's
	// own predicate.
	return sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("COUNT(*) FILTER (WHERE ").Join(condition).WriteString(")")
	})
}

// MatchingBits is the bits of a group of rows of sel: bit i is set when a row of the group matches
// where[i], each as CountMatching reads its predicate, so one statement tells which of several cuts
// each group is in. The result is a bigint, so where holds at most 63 predicates.
func MatchingBits[P ~func(*sql.Selector)](sel *sql.Selector, where []P) sql.Querier {
	conditions := make([]*sql.Predicate, len(where))
	for i, w := range where {
		conditions[i] = conditionOf(sel, w)
	}
	// raw sql: ent has no bit_or and no CASE; each condition is ent's own predicate.
	return sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("bit_or(")
		for i, condition := range conditions {
			if i > 0 {
				b.WriteString(" | ")
			}
			b.WriteString("CASE WHEN ").Join(condition).WriteString(" THEN ").Arg(int64(1) << i).WriteString("::bigint ELSE 0 END")
		}
		b.WriteString(")")
	})
}

// conditionOf is the condition where writes: onto a copy of sel with no WHERE of its own, so its
// columns name sel's table as they would in sel's WHERE.
func conditionOf(sel *sql.Selector, where func(*sql.Selector)) *sql.Predicate {
	probe := sel.Clone().SetP(nil)
	where(probe)
	return probe.P()
}

func countWhere(condition, alias string) string {
	// raw sql: ent has no filtered aggregate (COUNT(*) FILTER (WHERE ...)), and an ent.AggregateFunc
	// is text, so its condition cannot bind an argument (CountMatching's can).
	return sql.As("COUNT(*) FILTER (WHERE "+condition+")", alias)
}
