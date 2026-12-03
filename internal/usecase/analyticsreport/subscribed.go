package analyticsreport

import (
	"context"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// SubscribedPeople is the Subscribed people report: the flow of subscriptions per Report day and
// the number of subscribed people now. There is no reconstructed running total, so the series
// never disagrees with Current after Contacts are deleted.
type SubscribedPeople struct {
	// Current is the Contacts that are not globally opted out, read from current state.
	Current int
	Series  []SubscribedPoint
}

// SubscribedPoint is one Report day: people who subscribed (marketing.confirmed Events), people
// who unsubscribed (email.unsubscribed Events) and their difference.
type SubscribedPoint struct {
	Date                          string
	Subscribed, Unsubscribed, Net int
}

// SubscribedPeople computes the report for the Workspace behind s over the window.
func (m *UseCase) SubscribedPeople(ctx context.Context, s *ent.Scoped, w Window) (*SubscribedPeople, error) {
	days, err := m.days(ctx, s, w)
	if err != nil {
		return nil, err
	}
	// GloballyOptedOut is an OR of EXISTS, which is never NULL, so its negation keeps every Contact
	// it does not match.
	current, err := s.Contact().Query().Where(contact.Not(eligibility.GloballyOptedOut(channels.Email))).Count(ctx)
	if err != nil {
		return nil, err
	}
	series, err := subscriptionSeries(ctx, s, days)
	if err != nil {
		return nil, err
	}
	return &SubscribedPeople{Current: current, Series: series}, nil
}

// subscriptionSeries buckets the subscription Events by the Report day they happened on
// (occurred_at, ADR 0044), zero-filled over the window.
// No machine filter applies: only opens and clicks are made by software (ADR 0053).
func subscriptionSeries(ctx context.Context, s *ent.Scoped, days reportday.Window) ([]SubscribedPoint, error) {
	var rows []struct {
		Day          string `sql:"day"`
		Subscribed   int    `sql:"subscribed"`
		Unsubscribed int    `sql:"unsubscribed"`
	}
	err := s.Event().Query().
		Where(event.OccurredAtGTE(days.Since), event.OccurredAtLT(days.Until)).
		Modify(func(sel *sql.Selector) {
			moment := sel.C(event.FieldOccurredAt)
			action := sel.C(event.FieldAction)
			sel.Select(
				aggregates.CountEQ(event.FieldAction, systemevent.MarketingConfirmed, "subscribed")(sel),
				aggregates.CountEQ(event.FieldAction, systemevent.EmailUnsubscribed, "unsubscribed")(sel),
			)
			sel.AppendSelectExprAs(reportday.Label(moment, days.Loc), "day").
				Where(sql.In(action, systemevent.MarketingConfirmed, systemevent.EmailUnsubscribed)).
				GroupBy("day")
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	byDay := make(map[string]SubscribedPoint, len(rows))
	for _, r := range rows {
		byDay[r.Day] = SubscribedPoint{Subscribed: r.Subscribed, Unsubscribed: r.Unsubscribed, Net: r.Subscribed - r.Unsubscribed}
	}
	return reportday.Fill(days, byDay, func(day string, p SubscribedPoint) SubscribedPoint {
		p.Date = day
		return p
	}), nil
}
