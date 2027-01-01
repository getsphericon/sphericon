package workspaceresults

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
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
func (m *Module) ControlGroupReport(ctx context.Context, s *scoped.Scoped) ([]ControlGroupPeriod, error) {
	periods, err := m.revenues.ControlGroupReport(ctx, s)
	if err != nil {
		return nil, err
	}
	listed, err := m.Events(ctx, s)
	if err != nil {
		return nil, err
	}
	out := make([]ControlGroupPeriod, 0, len(periods))
	for i := range periods {
		results, err := controlGroupResults(ctx, s, periods[i], listed)
		if err != nil {
			return nil, err
		}
		out = append(out, ControlGroupPeriod{ControlGroupPeriod: periods[i], Results: results})
	}
	return out, nil
}

// controlGroupResults compares the two sides of the period p on each of the Results. A Contact
// counts once, with at least one Event of the Result from the period's start to its end by the
// Event's own time, on the side the period draws it, as long as the period counts it: created before
// its end.
func controlGroupResults(ctx context.Context, s *scoped.Scoped, p orders.ControlGroupPeriod, listed []ResultEvents) ([]ControlGroupResult, error) {
	if len(listed) == 0 {
		return []ControlGroupResult{}, nil
	}
	matches := make([]predicate.Event, len(listed))
	for i, r := range listed {
		matches[i] = r.Events
	}
	during := []predicate.Event{event.ContactIDNotNil(), event.OccurredAtGTE(p.StartedAt), event.Or(matches...)}
	if p.EndedAt != nil {
		during = append(during, event.OccurredAtLT(*p.EndedAt), event.HasContactWith(contact.CreatedAtLT(*p.EndedAt)))
	}
	// One statement counts every Result of the period: a statement per Result takes seconds over
	// millions of Events. A row is one Contact with an Event of at least one Result; bit i of its
	// Results says it has one of listed[i] (the list holds few enough for a bigint,
	// workspaceresultsbounds.WorkspaceResultsMaxItems).
	var contacts []struct {
		Control bool  `sql:"control"`
		Results int64 `sql:"results"`
	}
	err := s.Event().Query().Where(during...).Modify(func(sel *sql.Selector) {
		contactID := sel.C(event.FieldContactID)
		sel.Select().
			AppendSelectExprAs(eligibility.Drawn(p.Salt, p.Share, contactID), "control").
			AppendSelectExprAs(aggregates.MatchingBits(sel, matches), "results").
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
			ResultID: r.ResultID, Name: r.Name,
			ContactShare: orders.Compare(share(with[true][i], p.ControlGroupContacts), share(with[false][i], p.RestContacts)),
		}
	}
	return out, nil
}

// share is the Sample of a side of n Contacts, with of them holding a value of 1 and the others 0.
func share(with, n int) orders.Sample {
	return orders.Sample{N: n, Sum: float64(with), Squares: float64(with)}
}
