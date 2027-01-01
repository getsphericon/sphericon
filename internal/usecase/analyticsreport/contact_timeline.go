package analyticsreport

import (
	"context"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
)

type ContactTimeline struct {
	Days   []string
	Points []ContactTimelinePoint
}

type ContactTimelinePoint struct {
	Day    string
	Action string
	Count  int
}

// ContactTimeline reads all matching Events in the window independently of the paged log.
func (m *UseCase) ContactTimeline(ctx context.Context, s *scoped.Scoped, contactID int64, includeMachine bool) (*ContactTimeline, error) {
	days, err := m.days(ctx, s, reportday.Last(30))
	if err != nil {
		return nil, err
	}
	query := s.Event().Query().Where(event.ContactID(contactID), event.OccurredAtGTE(days.Since), event.OccurredAtLT(days.Until))
	if !includeMachine {
		query = query.Where(events.HumanOnly())
	}
	report := &ContactTimeline{Days: days.Dates, Points: []ContactTimelinePoint{}}
	err = query.Modify(func(sel *sql.Selector) {
		action := sel.C(event.FieldAction)
		sel.Select(action, sql.As(sql.Count("*"), "count")).
			AppendSelectExprAs(reportday.Label(sel.C(event.FieldOccurredAt), days.Loc), "day").
			GroupBy(action, "day").OrderBy(action, "day")
	}).Scan(ctx, &report.Points)
	if err != nil {
		return nil, err
	}
	return report, nil
}
