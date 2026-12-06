package analyticsreport

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
)

// Overview is what the dashboard shows of one Workspace and window (ADR 0211): the snapshots, which
// have no earlier period, and a row per Channel of the figures every Channel has, with their totals.
type Overview struct {
	Contacts    Contacts
	Automations Automations
	// Current is the window ending today; Previous is as many Report days just before it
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
// the window by Report day. Each figure is the one the Channel's own report has.
type OverviewChannel struct {
	Channel           channels.Channel
	Current, Previous ChannelFigures
	Series            []ChannelPoint
}

// ChannelFigures is what every Channel has of a period: Sent, every message sent through a
// surface; Tracked and Clicked, its send cohort (ADR 0120) with ClickRate clicked over tracked; and
// Unsubscribed, the Channel's <channel>.unsubscribed Events.
type ChannelFigures struct {
	Sent, Tracked, Clicked int
	ClickRate              float32
	Unsubscribed           int
}

// ChannelPoint is one Report day of a Channel's row: every message sent on it and the cohort's
// clicked, so each sums to its row's figure.
type ChannelPoint struct {
	Date          string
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
func (m *UseCase) Overview(ctx context.Context, s *ent.Scoped, w Window) (*Overview, error) {
	days, err := m.days(ctx, s, w)
	if err != nil {
		return nil, err
	}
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
	rows, err := channelRows(ctx, s, days)
	if err != nil {
		return nil, err
	}
	return &Overview{
		Contacts: Contacts{Total: total}, Automations: automationsNow, Current: current, Previous: previous,
		Channels: rows, Totals: totalsOf(rows),
	}, nil
}

func periodOf(ctx context.Context, s *ent.Scoped, w reportday.Window) (Period, error) {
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
func channelRows(ctx context.Context, s *ent.Scoped, days reportday.Window) ([]OverviewChannel, error) {
	var live []channels.Channel
	err := s.Integration().Query().Where(integrations.Live()).Select(integration.FieldChannel).Scan(ctx, &live)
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
	prev := days.Previous()
	leftBefore, err := actionCounts(ctx, s, prev, unsubscribes...)
	if err != nil {
		return nil, err
	}
	rows := make([]OverviewChannel, 0, len(all))
	for i, ch := range all {
		byDay, err := channelCounts[ChannelRow](ctx, s, ch, days, true)
		if err != nil {
			return nil, err
		}
		before, err := channelCounts[ChannelRow](ctx, s, ch, prev, false)
		if err != nil {
			return nil, err
		}
		now, then := sendsOf(byDay), sendsOf(before)
		if now.sent == 0 && then.sent == 0 && !lo.Contains(live, ch) {
			continue
		}
		rows = append(rows, OverviewChannel{
			Channel:  ch,
			Current:  figuresOf(now, left[unsubscribes[i]]),
			Previous: figuresOf(then, leftBefore[unsubscribes[i]]),
			Series:   dailySeries(days, byDay, channelPoint),
		})
	}
	return rows, nil
}

func figuresOf(shared sends, unsubscribed int) ChannelFigures {
	return ChannelFigures{
		Sent: shared.sent, Tracked: shared.cohort.Tracked, Clicked: shared.cohort.Clicked,
		ClickRate: shared.cohort.ClickRate, Unsubscribed: unsubscribed,
	}
}

func channelPoint(day string, rows []ChannelRow) ChannelPoint {
	shared := sendsOf(rows)
	return ChannelPoint{Date: day, Sent: shared.sent, Clicked: shared.cohort.Clicked}
}

// totalsOf sums the rows' counts, so the totals row adds up to the rows the table shows.
func totalsOf(rows []OverviewChannel) Totals {
	var out Totals
	for _, r := range rows {
		out.Current = out.Current.plus(r.Current)
		out.Previous = out.Previous.plus(r.Previous)
	}
	return out
}

func (t TotalFigures) plus(f ChannelFigures) TotalFigures {
	return TotalFigures{
		Sent: t.Sent + f.Sent, Tracked: t.Tracked + f.Tracked, Clicked: t.Clicked + f.Clicked,
		Unsubscribed: t.Unsubscribed + f.Unsubscribed,
	}
}
