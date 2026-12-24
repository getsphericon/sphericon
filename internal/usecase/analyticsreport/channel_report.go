package analyticsreport

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

// A Channel's report (ADR 0211) holds the figures only that Channel has, beside the ones every
// Channel's report shares, which this file reads: what the Channel sent in a period by surface, and
// its send cohort with the click rate. A report counts the Channel's messages alone, so no figure
// and no rate is pooled across Channels. A Channel's own figures are extra filtered counts over the
// same rows (channelCounts' own), and its daily series is dailySeries over the same rows by day.

// Surfaces is what a Channel sent in a period by the surface that asked for it.
type Surfaces struct {
	Broadcast, Automation, Transactional int
}

// ClickCohort is a Channel's send cohort (ADR 0120): Tracked is its tracked Broadcast and Automation
// messages sent in the period, Clicked those of them a person clicked, and ClickRate clicked over
// tracked. Untracked is the Broadcast and Automation messages sent untracked or withdrawn since,
// counted beside the rate and never in it.
type ClickCohort struct {
	Tracked, Clicked, Untracked int
	ClickRate                   float32
}

// ChannelPeriod is what every Channel's report has of one period of Report days: its first and
// last Report day (From and To, YYYY-MM-DD), Sent, every message of the Channel sent through a
// surface, split by it in Surfaces, and Cohort, its send cohort. A Channel's period embeds it.
type ChannelPeriod struct {
	From, To string
	Sent     int
	// Unconfirmed is the messages handed to the provider in the period whose answer never came
	// (ADR 0245): in no other figure.
	Unconfirmed int
	Surfaces    Surfaces
	Cohort      ClickCohort
}

// periodOfSends is the ChannelPeriod of w from the shared figures of its rows.
func periodOfSends(w reportday.Window, shared sends) ChannelPeriod {
	return ChannelPeriod{From: w.First(), To: w.Last(), Sent: shared.sent, Unconfirmed: shared.unconfirmed, Surfaces: shared.surfaces, Cohort: shared.cohort}
}

// ChannelRow is the shared columns of one kind of a Channel's messages sent in a period, or on one
// Report day of it. A Channel's own row embeds it and adds its own columns, one per ownCount. It is
// exported only because ent's scan reads an embedded struct through an exported field; it is not
// part of any report.
type ChannelRow struct {
	Channel   channels.Channel `sql:"channel"`
	Day       string           `sql:"day"`
	Kind      messagekind.Kind `sql:"kind"`
	Sent      int              `sql:"sent"`
	Tracked   int              `sql:"tracked"`
	Clicked   int              `sql:"clicked"`
	Untracked int              `sql:"untracked"`
	// Unconfirmed counts the messages handed to the provider whose answer never came (ADR 0245).
	Unconfirmed int `sql:"unconfirmed"`
}

func (r ChannelRow) shared() ChannelRow { return r }

// sharedRow is a Channel's row: ChannelRow embedded in it.
type sharedRow interface{ shared() ChannelRow }

// ownCount is a figure of one Channel's report: its messages that match, under alias, which the
// Channel's row names in its sql tag. One ofCohort counts among the Channel's send cohort alone
// (email's opens), which channelCounts already holds.
type ownCount struct {
	alias    string
	matching predicate.OutboundMessage
	ofCohort bool
}

// channelSentIn matches the messages of chs sent in w, and those handed to the provider whose answer
// never came (Unconfirmed, ADR 0245), through a surface of the Workspace's: a
// Broadcast, an Automation or a Transactional send. A confirmation email (ADR 0013) is no surface,
// so it is in no Channel's figures but email's list hygiene (listHygieneIn).
func channelSentIn(chs []channels.Channel, w reportday.Window) predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.ChannelIn(chs...),
		handedOverIn(w.Since, w.Until),
		outboundmessage.KindIn(messagekind.Broadcast, messagekind.Automation, messagekind.Transactional),
	)
}

// marketingOn matches the marketing messages of chs: their Broadcast and Automation sends, a
// Transactional one left out (ADR 0053).
func marketingOn(chs ...channels.Channel) predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.ChannelIn(chs...),
		outboundmessage.KindIn(handedover.MarketingKinds()...),
	)
}

// sendCohort matches the send cohort of chs among the messages sent in a window: their marketing
// messages that are tracked (ADR 0120). It is the one definition every report and the overview
// count over, so a Channel's clicks, and email's opens, are counted among its own messages alone:
// an SMS or Telegram message has no opens, and counting one in email's would understate the open
// rate and push the click-to-open rate past 1. One sent untracked or withdrawn since is out of it,
// its stamps included (a withdrawal by the Workspace's default keeps them); untrackedOn counts it
// beside the rates.
func sendCohort(chs ...channels.Channel) predicate.OutboundMessage {
	return outboundmessage.And(marketingOn(chs...), outboundmessages.TrackedMessages())
}

// untrackedOn matches the marketing messages of chs that are out of their send cohort: sent
// untracked, or withdrawn since.
func untrackedOn(chs ...channels.Channel) predicate.OutboundMessage {
	return outboundmessage.And(marketingOn(chs...), outboundmessages.UntrackedMessages())
}

// pair is a figure of the current period and of the one before it.
type pair[T any] struct{ Current, Previous T }

// side picks one of a pair.
type side int

const (
	current side = iota
	previous
)

func (p pair[T]) at(s side) T {
	if s == previous {
		return p.Previous
	}
	return p.Current
}

// over sums the values of the Report days of w, the zero value when none has one.
func over[V any](w reportday.Window, byDay map[string]V, plus func(a, b V) V) V {
	return lo.Reduce(w.Dates, func(total V, day string, _ int) V { return plus(total, byDay[day]) }, *new(V))
}

// pairOf sums values read by Report day over days.WithPrevious() into the two periods.
func pairOf[V any](days reportday.Window, byDay map[string]V, plus func(a, b V) V) pair[V] {
	return pair[V]{Current: over(days, byDay, plus), Previous: over(days.Previous(), byDay, plus)}
}

func sum(a, b int) int { return a + b }

// splitByDay splits rows read over days.WithPrevious() into the periods by their Report day, which dayOf
// names: the periods are cut from the rows, not by a second read.
func splitByDay[R any](days reportday.Window, rows []R, dayOf func(R) string) pair[[]R] {
	inCurrent := lo.SliceToMap(days.Dates, func(d string) (string, struct{}) { return d, struct{}{} })
	var out pair[[]R]
	for _, r := range rows {
		if _, ok := inCurrent[dayOf(r)]; ok {
			out.Current = append(out.Current, r)
		} else {
			out.Previous = append(out.Previous, r)
		}
	}
	return out
}

// channelCounts counts the messages of chs sent in w per Channel, kind and Report day of their send
// time, in one statement: the shared columns of ChannelRow and the Channel's own counts, each a
// filtered count over the same rows.
func channelCounts[R sharedRow](ctx context.Context, s *ent.Scoped, chs []channels.Channel, w reportday.Window, own ...ownCount) ([]R, error) {
	// Only a message the provider accepted is of the send cohort: an Unconfirmed one is counted
	// apart, and has no opens or clicks to count.
	accepted := outboundmessage.DeliveryStateEQ(deliverystate.Sent)
	cohort := outboundmessage.And(sendCohort(chs...), accepted)
	var rows []R
	err := s.OutboundMessage().Query().
		Where(channelSentIn(chs, w)).
		Modify(func(sel *sql.Selector) {
			sel.Select(sel.C(outboundmessage.FieldChannel), sel.C(outboundmessage.FieldKind))
			sel.AppendSelectExprAs(aggregates.CountMatching(sel, accepted), "sent").
				AppendSelectExprAs(aggregates.CountMatching(sel, outboundmessage.DeliveryStateEQ(deliverystate.Unconfirmed)), "unconfirmed").
				AppendSelectExprAs(aggregates.CountMatching(sel, cohort), "tracked").
				AppendSelectExprAs(aggregates.CountMatching(sel, outboundmessage.And(cohort, outboundmessage.ClickedAtNotNil())), "clicked").
				AppendSelectExprAs(aggregates.CountMatching(sel, outboundmessage.And(untrackedOn(chs...), accepted)), "untracked")
			for _, c := range own {
				matching := c.matching
				if c.ofCohort {
					matching = outboundmessage.And(cohort, matching)
				}
				sel.AppendSelectExprAs(aggregates.CountMatching(sel, matching), c.alias)
			}
			sel.AppendSelectExprAs(reportday.Label(sel.C(outboundmessage.FieldSentAt), w.Loc), "day").
				GroupBy(sel.C(outboundmessage.FieldChannel), sel.C(outboundmessage.FieldKind), "day")
		}).
		Scan(ctx, &rows)
	return rows, err
}

// channelReport assembles a Channel's report from the rows for both periods. period builds each
// period's figures, with at selecting the corresponding counts from other queries. point builds
// one day of the current period's series.
func channelReport[R sharedRow, P, T any](
	days reportday.Window, rows []R,
	period func(w reportday.Window, rows []R, at side) P,
	point func(day string, rows []R) T,
) (currentPeriod, previousPeriod P, series []T) {
	split := splitByDay(days, rows, func(r R) string { return r.shared().Day })
	cur := period(days, split.Current, current)
	prev := period(days.Previous(), split.Previous, previous)
	return cur, prev, dailySeries(days, split.Current, point)
}

// sends is the shared figures of a Channel's rows: every message sent, by surface, and the cohort.
type sends struct {
	sent        int
	unconfirmed int
	surfaces    Surfaces
	cohort      ClickCohort
}

// sendsOf sums a Channel's rows into its shared figures.
func sendsOf[R sharedRow](rows []R) sends {
	var out sends
	for _, row := range rows {
		r := row.shared()
		switch r.Kind {
		case messagekind.Broadcast:
			out.surfaces.Broadcast += r.Sent
		case messagekind.Automation:
			out.surfaces.Automation += r.Sent
		case messagekind.Transactional:
			out.surfaces.Transactional += r.Sent
		case messagekind.Confirmation, messagekind.Preference:
			// channelSentIn leaves confirmation and Preference messages out of every Channel's rows.
		}
		out.sent += r.Sent
		out.unconfirmed += r.Unconfirmed
		out.cohort.Tracked += r.Tracked
		out.cohort.Clicked += r.Clicked
		out.cohort.Untracked += r.Untracked
	}
	out.cohort.ClickRate = ratio.Of(out.cohort.Clicked, out.cohort.Tracked)
	return out
}

// dailySeries is one point per Report day of days, oldest first, from a Channel's rows by day:
// point builds a day's from its rows, none on a day nothing was sent. The local dates make a 23- or
// 25-hour day one bucket.
func dailySeries[R sharedRow, P any](days reportday.Window, rows []R, point func(day string, rows []R) P) []P {
	byDay := lo.GroupBy(rows, func(r R) string { return r.shared().Day })
	return reportday.Fill(days, byDay, point)
}

// actionDayRow is the Events of one action on one Report day.
type actionDayRow struct {
	Action string `sql:"action"`
	Day    string `sql:"day"`
	Count  int    `sql:"count"`
}

// actionCounts counts the Events of each of actions that occurred in each period of days (occurred_at,
// ADR 0044) in one read over both: a Channel's unsubscribes and the messages it received. An
// action with none is absent.
func actionCounts(ctx context.Context, s *ent.Scoped, days reportday.Window, actions ...string) (pair[map[string]int], error) {
	rows, err := actionsByDay(ctx, s, days.WithPrevious(), actions...)
	if err != nil {
		return pair[map[string]int]{}, err
	}
	out := pair[map[string]int]{Current: map[string]int{}, Previous: map[string]int{}}
	split := splitByDay(days, rows, func(r actionDayRow) string { return r.Day })
	for _, r := range split.Current {
		out.Current[r.Action] += r.Count
	}
	for _, r := range split.Previous {
		out.Previous[r.Action] += r.Count
	}
	return out, nil
}

// actionsByDay counts the Events of each of actions by the Report day they occurred on.
func actionsByDay(ctx context.Context, s *ent.Scoped, w reportday.Window, actions ...string) ([]actionDayRow, error) {
	var rows []actionDayRow
	err := s.Event().Query().
		Where(event.OccurredAtGTE(w.Since), event.OccurredAtLT(w.Until), event.ActionIn(actions...)).
		Modify(func(sel *sql.Selector) {
			sel.Select(sel.C(event.FieldAction), sql.As(sql.Count("*"), "count")).
				AppendSelectExprAs(reportday.Label(sel.C(event.FieldOccurredAt), w.Loc), "day").
				GroupBy(sel.C(event.FieldAction), "day")
		}).
		Scan(ctx, &rows)
	return rows, err
}
