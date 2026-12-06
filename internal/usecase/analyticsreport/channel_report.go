package analyticsreport

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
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
	Surfaces Surfaces
	Cohort   ClickCohort
}

// periodOfSends is the ChannelPeriod of w from the shared figures of its rows.
func periodOfSends(w reportday.Window, shared sends) ChannelPeriod {
	return ChannelPeriod{From: w.First(), To: w.Last(), Sent: shared.sent, Surfaces: shared.surfaces, Cohort: shared.cohort}
}

// ChannelRow is the shared columns of one kind of a Channel's messages sent in a period, or on one
// Report day of it. A Channel's own row embeds it and adds its own columns, one per ownCount. It is
// exported only because ent's scan reads an embedded struct through an exported field; it is not
// part of any report.
type ChannelRow struct {
	Day       string               `sql:"day"`
	Kind      outboundmessage.Kind `sql:"kind"`
	Sent      int                  `sql:"sent"`
	Tracked   int                  `sql:"tracked"`
	Clicked   int                  `sql:"clicked"`
	Untracked int                  `sql:"untracked"`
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

// channelSentIn matches the messages of ch sent in w through a surface of the Workspace's: a
// Broadcast, an Automation or a Transactional send. A confirmation email (ADR 0013) is no surface,
// so it is in no Channel's figures but email's list hygiene (listHygieneIn).
func channelSentIn(ch channels.Channel, w reportday.Window) predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.ChannelEQ(ch),
		sentIn(w.Since, w.Until),
		outboundmessage.KindIn(outboundmessage.KindBroadcast, outboundmessage.KindAutomation, outboundmessage.KindTransactional),
	)
}

// marketingOn matches the marketing messages of ch: its Broadcast and Automation sends, a
// Transactional one left out (ADR 0053).
func marketingOn(ch channels.Channel) predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.ChannelEQ(ch),
		outboundmessage.KindIn(outboundmessage.KindBroadcast, outboundmessage.KindAutomation),
	)
}

// sendCohort matches the send cohort of ch among the messages sent in a window: its marketing
// messages that are tracked (ADR 0120). It is the one definition every report and the overview
// count over, so a Channel's clicks, and email's opens, are counted among its own messages alone:
// an SMS or Telegram message has no opens, and counting one in email's would understate the open
// rate and push the click-to-open rate past 1. One sent untracked or withdrawn since is out of it,
// its stamps included (a withdrawal by the Workspace's default keeps them); untrackedOn counts it
// beside the rates.
func sendCohort(ch channels.Channel) predicate.OutboundMessage {
	return outboundmessage.And(marketingOn(ch), outboundmessages.TrackedMessages())
}

// untrackedOn matches the marketing messages of ch that are out of its send cohort: sent untracked,
// or withdrawn since.
func untrackedOn(ch channels.Channel) predicate.OutboundMessage {
	return outboundmessage.And(marketingOn(ch), outboundmessages.UntrackedMessages())
}

// channelCounts counts the messages of ch sent in w per kind, and per Report day of their send
// time as well when byDay, in one statement: the shared columns of ChannelRow and the Channel's
// own counts, each a filtered count over the same rows.
func channelCounts[R sharedRow](ctx context.Context, s *ent.Scoped, ch channels.Channel, w reportday.Window, byDay bool, own ...ownCount) ([]R, error) {
	cohort := sendCohort(ch)
	var rows []R
	err := s.OutboundMessage().Query().
		Where(channelSentIn(ch, w)).
		Modify(func(sel *sql.Selector) {
			sel.Select(sel.C(outboundmessage.FieldKind), sql.As(sql.Count("*"), "sent"))
			sel.AppendSelectExprAs(aggregates.CountMatching(sel, cohort), "tracked").
				AppendSelectExprAs(aggregates.CountMatching(sel, outboundmessage.And(cohort, outboundmessage.ClickedAtNotNil())), "clicked").
				AppendSelectExprAs(aggregates.CountMatching(sel, untrackedOn(ch)), "untracked")
			for _, c := range own {
				matching := c.matching
				if c.ofCohort {
					matching = outboundmessage.And(cohort, matching)
				}
				sel.AppendSelectExprAs(aggregates.CountMatching(sel, matching), c.alias)
			}
			sel.GroupBy(sel.C(outboundmessage.FieldKind))
			if byDay {
				sel.AppendSelectExprAs(reportday.Label(sel.C(outboundmessage.FieldSentAt), w.Loc), "day").
					GroupBy("day")
			}
		}).
		Scan(ctx, &rows)
	return rows, err
}

// sends is the shared figures of a Channel's rows: every message sent, by surface, and the cohort.
type sends struct {
	sent     int
	surfaces Surfaces
	cohort   ClickCohort
}

// sendsOf sums a Channel's rows into its shared figures.
func sendsOf[R sharedRow](rows []R) sends {
	var out sends
	for _, row := range rows {
		r := row.shared()
		switch r.Kind {
		case outboundmessage.KindBroadcast:
			out.surfaces.Broadcast += r.Sent
		case outboundmessage.KindAutomation:
			out.surfaces.Automation += r.Sent
		case outboundmessage.KindTransactional:
			out.surfaces.Transactional += r.Sent
		case outboundmessage.KindConfirmation:
			// channelSentIn leaves the confirmation emails out of every Channel's rows.
		}
		out.sent += r.Sent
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

// actionCounts counts the Events of each of actions that occurred in w (occurred_at, ADR 0044): a
// Channel's unsubscribes and the messages it received. An action with none is absent.
func actionCounts(ctx context.Context, s *ent.Scoped, w reportday.Window, actions ...string) (map[string]int, error) {
	var rows []struct {
		Action string `sql:"action"`
		Count  int    `sql:"count"`
	}
	err := s.Event().Query().
		Where(event.OccurredAtGTE(w.Since), event.OccurredAtLT(w.Until), event.ActionIn(actions...)).
		Modify(func(sel *sql.Selector) {
			sel.Select(sel.C(event.FieldAction), sql.As(sql.Count("*"), "count")).
				GroupBy(sel.C(event.FieldAction))
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int, len(rows))
	for _, r := range rows {
		counts[r.Action] = r.Count
	}
	return counts, nil
}
