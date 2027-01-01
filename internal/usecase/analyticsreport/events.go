package analyticsreport

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
)

// EventAction is one action of the Events report: how often it happened in the window, for how
// many distinct Contacts (an anonymous Event counts as an occurrence, not as a Contact) and when
// it last happened.
type EventAction struct {
	Action   string    `sql:"action"`
	Count    int       `sql:"count"`
	Contacts int       `sql:"contacts"`
	LastAt   time.Time `sql:"last_at"`
}

// Events groups the Events of the window by action, most frequent first. The System events of
// every Channel (`email.*`, `telegram.*`, `sms.*`) and customer-tracked ones are all listed;
// machine opens and clicks are left out (ADR 0053). An Event is placed at its `occurred_at`
// (ADR 0044), so backfilled history lands on the day it happened.
func (m *UseCase) Events(ctx context.Context, s *scoped.Scoped, p reportday.Period) ([]EventAction, error) {
	return readOver(ctx, m, s, p, eventsIn)
}

func eventsIn(ctx context.Context, s *scoped.Scoped, days reportday.Window) ([]EventAction, error) {
	var out []EventAction
	err := s.Event().Query().
		Where(events.HumanOnly(), event.OccurredAtGTE(days.Since), event.OccurredAtLT(days.Until)).
		Modify(func(sel *sql.Selector) {
			action := sel.C(event.FieldAction)
			sel.Select(
				sql.As(action, "action"),
				sql.As(sql.Count("*"), "count"),
				sql.As(sql.Count(sql.Distinct(sel.C(event.FieldContactID))), "contacts"),
				sql.As(sql.Max(sel.C(event.FieldOccurredAt)), "last_at"),
			).GroupBy(action).
				OrderBy(sql.Desc("count"), action)
		}).
		Scan(ctx, &out)
	return out, err
}
