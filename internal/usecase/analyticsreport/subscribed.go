package analyticsreport

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// SubscribedPeople is the Subscribed people report, per Channel (ADR 0211): for each one the number
// of subscribed people now and the flow of subscriptions by step. There is no reconstructed
// running total, so a series never disagrees with its Current after Contacts are deleted, and no
// number of the people reachable on any Channel.
type SubscribedPeople struct {
	// Channels is one part per Channel, in the order channels.All lists them.
	Channels []ChannelSubscribers
}

// ChannelSubscribers is the Subscribed people of one Channel.
type ChannelSubscribers struct {
	Channel channels.Channel
	// Current is the Contacts a marketing Broadcast on the Channel would reach now (ADR 0149),
	// read from current state.
	Current int
	Series  []SubscribedPoint
}

// SubscribedPoint is one step of a Channel (reportday.Series), From its first Report day To its
// last: people who subscribed, people who unsubscribed and their difference, each counted from the Channel's own Events (subscriptionActions).
type SubscribedPoint struct {
	From, To                      string
	Subscribed, Unsubscribed, Net int
}

func (p SubscribedPoint) plus(o SubscribedPoint) SubscribedPoint {
	return SubscribedPoint{Subscribed: p.Subscribed + o.Subscribed, Unsubscribed: p.Unsubscribed + o.Unsubscribed, Net: p.Net + o.Net}
}

// SubscribedPeople computes the report for the Workspace behind s over the window.
func (m *UseCase) SubscribedPeople(ctx context.Context, s *scoped.Scoped, p reportday.Period) (*SubscribedPeople, error) {
	return readOver(ctx, m, s, p, subscribedPeopleIn)
}

func subscribedPeopleIn(ctx context.Context, s *scoped.Scoped, days reportday.Window) (*SubscribedPeople, error) {
	all := channels.All()
	out := &SubscribedPeople{Channels: make([]ChannelSubscribers, 0, len(all))}
	for _, ch := range all {
		dest, err := subscribersDestination(ctx, s, ch)
		if err != nil {
			return nil, err
		}
		current, err := subscribedNow(ctx, s, dest)
		if err != nil {
			return nil, err
		}
		byDay, err := subscriptionsByDay(ctx, s, days, ch)
		if err != nil {
			return nil, err
		}
		series := reportday.Series(days.Steps(), byDay, SubscribedPoint.plus, func(step reportday.Window, p SubscribedPoint) SubscribedPoint {
			p.From, p.To = step.First(), step.Last()
			return p
		})
		out.Channels = append(out.Channels, ChannelSubscribers{Channel: ch, Current: current, Series: series})
	}
	return out, nil
}

// subscribedNow counts the Contacts a marketing Broadcast to dest would reach now (ADR 0149).
func subscribedNow(ctx context.Context, s *scoped.Scoped, dest eligibility.Destination) (int, error) {
	return s.Contact().Query().Where(eligibility.Audience(dest, eligibility.Marketing(sendingsource.Broadcasts()))).Count(ctx)
}

// subscribersDestination is where a marketing Broadcast on ch reaches a Contact, as Subscribed
// people counts it: on email its address, on SMS its phone, the Broadcast audience's own
// Destinations (eligibility.BroadcastAudience); on WhatsApp the phone with WhatsApp's own consent. A Telegram Broadcast reaches the Bindings of the
// one bot it goes through; the Channel's audience is a Binding on any bot of the Workspace that can
// send, kept and enabled, a Contact counting once.
func subscribersDestination(ctx context.Context, s *scoped.Scoped, ch channels.Channel) (eligibility.Destination, error) {
	switch ch {
	case channels.Email:
		return eligibility.EmailDestination(), nil
	case channels.SMS:
		return eligibility.PhoneDestination(), nil
	case channels.WhatsApp:
		return eligibility.WhatsAppDestination(), nil
	case channels.Telegram:
		bots, err := s.Integration().Query().Where(integration.ChannelEQ(ch), integrations.Live()).IDs(ctx)
		if err != nil {
			return nil, err
		}
		return eligibility.AnyBindingDestination(ch, bots), nil
	}
	return nil, fmt.Errorf("channel %q has no destination", ch)
}

// subscriptionActions is the Events that count a person in and out of ch's flow (ADR 0211): on
// email a confirmed subscription (email.confirmed, so a Contact added without one is in the
// current number but not in the flow); on SMS and WhatsApp a Confirmation, a START included; on
// Telegram a chat bound and a return by /start. Who leaves is the Channel's unsubscribe.
func subscriptionActions(ch channels.Channel) (subscribed []string, unsubscribed string) {
	switch ch {
	case channels.Email:
		subscribed = []string{systemevent.EmailConfirmed}
	case channels.SMS:
		subscribed = []string{systemevent.SmsConfirmed}
	case channels.Telegram:
		subscribed = []string{systemevent.TelegramBound, systemevent.TelegramResubscribed}
	case channels.WhatsApp:
		subscribed = []string{systemevent.WhatsappConfirmed}
	}
	return subscribed, systemevent.UnsubscribedActions[ch]
}

// subscriptionsByDay counts a Channel's subscription Events by the Report day they happened on
// (occurred_at, ADR 0044). No Event is deleted by age (ADR 0215), so the flow is as long as the
// window.
// No machine filter applies: only opens and clicks are made by software (ADR 0053).
func subscriptionsByDay(ctx context.Context, s *scoped.Scoped, days reportday.Window, ch channels.Channel) (map[string]SubscribedPoint, error) {
	subscribed, unsubscribed := subscriptionActions(ch)
	var rows []struct {
		Day          string `sql:"day"`
		Subscribed   int    `sql:"subscribed"`
		Unsubscribed int    `sql:"unsubscribed"`
	}
	actions := append([]string{unsubscribed}, subscribed...)
	err := s.Event().Query().
		Where(event.OccurredAtGTE(days.Since), event.OccurredAtLT(days.Until), event.ActionIn(actions...),
			// Consent given through a Captured message's link subscribed nobody (ADR 0058).
			events.NotCaptured()).
		Modify(func(sel *sql.Selector) {
			moment := sel.C(event.FieldOccurredAt)
			sel.Select(aggregates.CountEQ(event.FieldAction, unsubscribed, "unsubscribed")(sel))
			subscribedOnChannel := event.And(event.ActionIn(subscribed...), event.Or(
				event.ActionNEQ(systemevent.TelegramResubscribed),
				func(s *sql.Selector) {
					s.Where(sqljson.ValueEQ(s.C(event.FieldProperties), sendingsource.KindEverything, sqljson.Path("source")))
				},
			))
			sel.AppendSelectExprAs(aggregates.CountMatching(sel, subscribedOnChannel), "subscribed").
				AppendSelectExprAs(reportday.Label(moment, days.Loc), "day").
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
	return byDay, nil
}
