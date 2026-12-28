package workspaceresults

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
)

// The Results of the Control group's report (ADR 0404). The Orders' periods are the Orders
// module's, which sits below this one, so the whole report is composed here. A holdout has no
// clicks, so no credit is read: the Events are, when the report is.

// ControlGroupPeriod is one period of the Control group report: its Orders' figures and every
// Result of the list, in the list's order.
type ControlGroupPeriod struct {
	orders.ControlGroupPeriod

	Results []ControlGroupResult
}

// ControlGroupResult compares the share of the Contacts of each side with the Result.
type ControlGroupResult struct {
	ResultID     int64
	Name         string
	ContactShare orders.Comparison
}

// ControlGroupReport reads the Control group report of the Workspace behind s, in the periods'
// order of orders.Revenues.ControlGroupReport.
func (m *Module) ControlGroupReport(ctx context.Context, s *ent.Scoped) ([]ControlGroupPeriod, error) {
	periods, err := m.revenues.ControlGroupReport(ctx, s)
	if err != nil {
		return nil, err
	}
	listed, err := m.List(ctx, s)
	if err != nil {
		return nil, err
	}
	out := make([]ControlGroupPeriod, 0, len(periods))
	for _, p := range periods {
		results, err := controlGroupResults(ctx, s, p, listed)
		if err != nil {
			return nil, err
		}
		out = append(out, ControlGroupPeriod{ControlGroupPeriod: p, Results: results})
	}
	return out, nil
}

// controlGroupResults compares the two sides of the period p on each of the Results. A Contact
// counts once, with at least one Event of the Result from the period's start to its end by the
// Event's own time, on the side the period draws it, as long as the period counts it: created before
// its end.
func controlGroupResults(ctx context.Context, s *ent.Scoped, p orders.ControlGroupPeriod, listed []*ent.WorkspaceResult) ([]ControlGroupResult, error) {
	if len(listed) == 0 {
		return []ControlGroupResult{}, nil
	}
	matches := make([]predicate.Event, len(listed))
	for i, r := range listed {
		match, err := occurrenceOf(s.WorkspaceID(), r)
		if err != nil {
			return nil, err
		}
		matches[i] = match
	}
	during := []predicate.Event{event.ContactIDNotNil(), event.OccurredAtGTE(p.StartedAt), event.Or(matches...)}
	if p.EndedAt != nil {
		during = append(during, event.OccurredAtLT(*p.EndedAt), event.HasContactWith(contact.CreatedAtLT(*p.EndedAt)))
	}
	// One statement counts every Result of the period: a statement per Result takes seconds over
	// millions of Events. A row is one Contact with an Event of at least one Result; bit i of its
	// Results says it has one of listed[i].
	var contacts []struct {
		Control bool  `sql:"control"`
		Results int64 `sql:"results"`
	}
	err := s.Event().Query().Where(during...).Modify(func(sel *sql.Selector) {
		contactID := sel.C(event.FieldContactID)
		sel.Select().
			AppendSelectExprAs(eligibility.Drawn(p.Salt, p.Share, contactID), "control").
			AppendSelectExprAs(resultBits(sel, matches), "results").
			GroupBy(contactID)
	}).Scan(ctx, &contacts)
	if err != nil {
		return nil, fmt.Errorf("control group contacts with a Result: %w", err)
	}
	with := map[bool][]int{true: make([]int, len(listed)), false: make([]int, len(listed))}
	for _, c := range contacts {
		for i := range listed {
			if c.Results&(1<<i) != 0 {
				with[c.Control][i]++
			}
		}
	}
	out := make([]ControlGroupResult, len(listed))
	for i, r := range listed {
		out[i] = ControlGroupResult{
			ResultID: r.ID, Name: r.Name,
			ContactShare: orders.Compare(share(with[true][i], p.ControlGroupContacts), share(with[false][i], p.RestContacts)),
		}
	}
	return out, nil
}

// resultBits is the bits of a group of rows of sel: bit i is set when a row of the group matches
// matches[i]. The list holds few enough Results for a bigint
// (workspaceresultsbounds.WorkspaceResultsMaxItems).
func resultBits(sel *sql.Selector, matches []predicate.Event) sql.Querier {
	// Each predicate writes its condition onto a copy of sel with no WHERE of its own, so its columns
	// name sel's table (aggregates.CountMatching).
	conditions := make([]*sql.Predicate, len(matches))
	for i, match := range matches {
		probe := sel.Clone().SetP(nil)
		match(probe)
		conditions[i] = probe.P()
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

// share is the Sample of a side of n Contacts, with of them holding a value of 1 and the others 0.
func share(with, n int) orders.Sample {
	return orders.Sample{N: n, Sum: float64(with), Squares: float64(with)}
}
