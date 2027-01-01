package events

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// MatchEach reports which of tests the stored Event that row selects passes, in their order, in one
// statement whatever their number: every definition an Event may start is judged on one read of it.
// row selects one Event at most; none passes when it selects none.
func MatchEach(ctx context.Context, s *scoped.Scoped, row predicate.Event, tests []predicate.Event) ([]bool, error) {
	passed := make([]bool, len(tests))
	if len(tests) == 0 {
		return passed, nil
	}
	var rows []struct {
		Passed string `sql:"passed"`
	}
	err := s.Event().Query().
		Where(row).
		Modify(func(sel *sql.Selector) {
			// raw sql: ent has no CASE and no select expression of a predicate. Each test is one
			// letter of the column: t, or f for a false or a NULL, as WHERE reads them.
			sel.Select().AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) {
				b.WriteString("CONCAT(")
				for i, test := range tests {
					if i > 0 {
						b.WriteString(", ")
					}
					probe := sel.Clone().SetP(nil)
					test(probe)
					b.WriteString("CASE WHEN ").Join(probe.P()).WriteString(" THEN 't' ELSE 'f' END")
				}
				b.WriteString(")")
			}), "passed")
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("match stored event: %w", err)
	}
	if len(rows) == 0 {
		return passed, nil
	}
	if len(rows) > 1 || len(rows[0].Passed) != len(tests) {
		return nil, fmt.Errorf("match stored event: %d rows for %d tests of one event", len(rows), len(tests))
	}
	for i, letter := range rows[0].Passed {
		passed[i] = letter == 't'
	}
	return passed, nil
}
