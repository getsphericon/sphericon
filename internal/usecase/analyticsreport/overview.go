package analyticsreport

import (
	"context"

	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Overview is what the dashboard shows of one Workspace and period (ADR 0211): the snapshots, which
// have no earlier period, and a row per Channel of the figures every Channel has, with their totals.
type Overview struct {
	Contacts    Contacts
	Automations Automations
	// Current is the period asked for; Previous is as many Report days just before it
	// (reportday.Window.Previous, the rule of the Automation report).
	Current, Previous Period
	// Channels is a row per Channel the Workspace has a live Integration of or sent through in the
	// window or in the period just before it, in the order channels.All lists them.
	Channels []OverviewChannel
	Totals   Totals
}

// Period is the figures of one period of Report days that belong to no Channel.
type Period struct {
	// From and To are its first and last Report day, YYYY-MM-DD.
	From, To    string
	NewContacts int
}

// Contacts is the number of Contacts now. Whether one is subscribed is a Channel's: Subscribed
// people counts it per Channel.
type Contacts struct {
	Total int
}

// Automations is a point-in-time snapshot.
type Automations struct {
	Total, Active, RunsActive, RunsCompleted int
}

// OverviewChannel is one Channel's row: its figures of the window and of the period before it, and
// the window by step (reportday.Window.Steps). Each figure is the one the Channel's own report has.
type OverviewChannel struct {
	Channel           channels.Channel
	Current, Previous ChannelFigures
	Series            []ChannelPoint
}

// ChannelFigures is what every Channel has of a period: Sent, every message sent through a
// surface; Tracked and Clicked, its send cohort (ADR 0120) with ClickRate clicked over tracked;
// Unsubscribed, the Channel's <channel>.unsubscribed Events; and RevenuePerRecipient, what the send
// cohort earned over its tracked messages (ADR 0191).
type ChannelFigures struct {
	Sent, Tracked, Clicked int
	ClickRate              float32
	Unsubscribed           int
	RevenuePerRecipient    orders.PerRecipient
}

// ChannelPoint is one step (reportday.Series) of a Channel's row: every message sent on it and the cohort's
// clicked, so each sums to its row's figure.
type ChannelPoint struct {
	From, To      string
	Sent, Clicked int
}

// Totals is the sum of the rows' counts of each period. It has no rate: a rate over several
// Channels moves with their mix, not with how the messages did (ADR 0211).
type Totals struct {
	Current, Previous TotalFigures
}

// TotalFigures is the counts of ChannelFigures summed over the rows.
type TotalFigures struct {
	Sent, Tracked, Clicked, Unsubscribed int
}

// Overview computes the dashboard for the Workspace behind s over the window.
func (m *UseCase) Overview(ctx context.Context, s *scoped.Scoped, p reportday.Period) (*Overview, error) {
	return readOver(ctx, m, s, p, m.overviewIn)
}

func (m *UseCase) overviewIn(ctx context.Context, s *scoped.Scoped, days reportday.Window) (*Overview, error) {
	total, err := s.Contact().Query().Count(ctx)
	if err != nil {
		return nil, err
	}
	automationsNow, err := automationCounts(ctx, s)
	if err != nil {
		return nil, err
	}
	current, err := periodOf(ctx, s, days)
	if err != nil {
		return nil, err
	}
	prev := days.Previous()
	previous, err := periodOf(ctx, s, prev)
	if err != nil {
		return nil, err
	}
	rows, err := m.channelRows(ctx, s, days)
	if err != nil {
		return nil, err
	}
	return &Overview{
		Contacts: Contacts{Total: total}, Automations: automationsNow, Current: current, Previous: previous,
		Channels: rows, Totals: totalsOf(rows),
	}, nil
}

func periodOf(ctx context.Context, s *scoped.Scoped, w reportday.Window) (Period, error) {
	newContacts, err := s.Contact().Query().Where(contact.CreatedAtGTE(w.Since), contact.CreatedAtLT(w.Until)).Count(ctx)
	if err != nil {
		return Period{}, err
	}
	return Period{From: w.First(), To: w.Last(), NewContacts: newContacts}, nil
}

// channelRows is the row of each Channel that has a live Integration or sent in the window days or
// in the period just before it. A Channel with none of them has no row, so the table is not padded
// with zeros; one that stopped sending, or whose Integrations are gone, keeps its row while what it
// sent is in either period, so the previous totals count its sends.
func (m *UseCase) channelRows(ctx context.Context, s *scoped.Scoped, days reportday.Window) ([]OverviewChannel, error) {
	live, err := liveChannels(ctx, s)
	if err != nil {
		return nil, err
	}
	all := channels.All()
	// Each Channel's own unsubscribe action, from the exhaustive switch Subscribed people reads too.
	unsubscribes := lo.Map(all, func(ch channels.Channel, _ int) string {
		_, unsubscribed := subscriptionActions(ch)
		return unsubscribed
	})
	left, err := actionCounts(ctx, s, days, unsubscribes...)
	if err != nil {
		return nil, err
	}
	counts, err := channelCounts[ChannelRow](ctx, s, all, days.WithPrevious())
	if err != nil {
		return nil, err
	}
	byChannel := lo.GroupBy(counts, func(r ChannelRow) channels.Channel { return r.Channel })
	rows := make([]OverviewChannel, 0, len(all))
	for i, ch := range all {
		split := splitByDay(days, byChannel[ch], func(r ChannelRow) string { return r.Day })
		now, then := sendsOf(split.Current), sendsOf(split.Previous)
		if now.sent == 0 && then.sent == 0 && !lo.Contains(live, ch) {
			continue
		}
		earnedNow, err := m.cohortPerRecipient(ctx, s, ch, days)
		if err != nil {
			return nil, err
		}
		earnedThen, err := m.cohortPerRecipient(ctx, s, ch, days.Previous())
		if err != nil {
			return nil, err
		}
		rows = append(rows, OverviewChannel{
			Channel:  ch,
			Current:  figuresOf(now, left.Current[unsubscribes[i]], earnedNow),
			Previous: figuresOf(then, left.Previous[unsubscribes[i]], earnedThen),
			Series:   seriesOf(days, split.Current, channelPoint),
		})
	}
	return rows, nil
}

// liveChannels is the Channels the Workspace has a live Integration of, each once per Integration.
func liveChannels(ctx context.Context, s *scoped.Scoped) ([]channels.Channel, error) {
	var live []channels.Channel
	err := s.Integration().Query().Where(integrations.Live()).Select(integration.FieldChannel).Scan(ctx, &live)
	return live, err
}

// cohortPerRecipient is the Revenue per recipient of the Channel ch's send cohort of the window w:
// the revenue credited to clicks of its tracked Broadcast and Automation messages sent
// in w, whenever its Movements are dated, over the same messages, both sides selected by the one
// list of predicates, as an Automation's period is (ADR 0191). The tracked messages are the row's
// Tracked; their last send time closes the credit.
func (m *UseCase) cohortPerRecipient(ctx context.Context, s *scoped.Scoped, ch channels.Channel, w reportday.Window) (orders.PerRecipient, error) {
	cohort := []predicate.OutboundMessage{marketingOn(ch), outboundmessage.SentAtGTE(w.Since), outboundmessage.SentAtLT(w.Until)}
	var rows []struct {
		Count  int        `json:"count"`
		SentAt *time.Time `json:"sent_at"`
	}
	err := s.OutboundMessage().Query().
		Where(outboundmessages.SentTracked()).
		Where(cohort...).
		Aggregate(ent.Count(), ent.As(ent.Max(outboundmessage.FieldSentAt), "sent_at")).
		Scan(ctx, &rows)
	if err != nil {
		return orders.PerRecipient{}, err
	}
	var tracked orders.Tracked
	if len(rows) > 0 {
		tracked = orders.Tracked{Messages: rows[0].Count, LastSentAt: rows[0].SentAt}
	}
	return m.revenues.CohortPerRecipient(ctx, s, outboundmessages.CreditedToSentTracked(cohort...), tracked)
}

func figuresOf(shared sends, unsubscribed int, earned orders.PerRecipient) ChannelFigures {
	return ChannelFigures{
		Sent: shared.sent, Tracked: shared.cohort.Tracked, Clicked: shared.cohort.Clicked,
		ClickRate: shared.cohort.ClickRate, Unsubscribed: unsubscribed, RevenuePerRecipient: earned,
	}
}

func channelPoint(step reportday.Window, rows []ChannelRow) ChannelPoint {
	shared := sendsOf(rows)
	return ChannelPoint{From: step.First(), To: step.Last(), Sent: shared.sent, Clicked: shared.cohort.Clicked}
}

// totalsOf sums the rows' counts, so the totals row adds up to the rows the table shows.
func totalsOf(rows []OverviewChannel) Totals {
	var out Totals
	for i := range rows {
		out.Current = out.Current.plus(rows[i].Current)
		out.Previous = out.Previous.plus(rows[i].Previous)
	}
	return out
}

func (t TotalFigures) plus(f ChannelFigures) TotalFigures {
	return TotalFigures{
		Sent: t.Sent + f.Sent, Tracked: t.Tracked + f.Tracked, Clicked: t.Clicked + f.Clicked,
		Unsubscribed: t.Unsubscribed + f.Unsubscribed,
	}
}
