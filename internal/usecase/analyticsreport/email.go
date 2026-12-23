package analyticsreport

import (
	"context"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// EmailReport is the email report (ADR 0211): what email can tell of the range and of the period
// just before it, and the range by Report day. Opens by hour and Deliverability are its pages.
type EmailReport struct {
	Current, Previous EmailPeriod
	Series            []EmailPoint
}

// EmailPeriod is the emails of one period of Report days. A confirmation email (ADR 0013) is no
// surface and is in no figure but bounced and complained. Opened is the send cohort's (ADR 0120)
// opened, with the open rate over tracked and the click-to-open rate over opened, and
// MachineOpened the cohort's messages a machine opened, known for any period since every Event is
// kept (ADR 0215). Bounced and Complained are the stamps among every email sent in the
// period, a confirmation email included: list hygiene is every address mailed.
type EmailPeriod struct {
	ChannelPeriod

	Opened                    int
	MachineOpened             int
	OpenRate, ClickToOpenRate float32
	Bounced, Complained       int
}

// EmailPoint is one Report day of the emails sent on it: every one (Sent) and the cohort's opened
// and clicked, so each figure of the series sums to its card.
type EmailPoint struct {
	Date                  string
	Sent, Opened, Clicked int
}

// emailRow is a row of email's messages: the shared columns and the cohort's opens.
type emailRow struct {
	ChannelRow

	Opened int `sql:"opened"`
}

// Email computes the email report for the Workspace behind s over the window.
func (m *UseCase) Email(ctx context.Context, s *ent.Scoped, w Window) (*EmailReport, error) {
	days, err := daysAt(ctx, s, w, m.now())
	if err != nil {
		return nil, err
	}
	hygiene, err := listHygieneIn(ctx, s, days)
	if err != nil {
		return nil, err
	}
	machine, err := machineOpenedCount(ctx, s, days)
	if err != nil {
		return nil, err
	}
	own := []ownCount{{alias: "opened", matching: outboundmessage.OpenedAtNotNil(), ofCohort: true}}
	rows, err := channelCounts[emailRow](ctx, s, []channels.Channel{channels.Email}, days.WithPrevious(), own...)
	if err != nil {
		return nil, err
	}
	current, previous, series := channelReport(days, rows,
		func(w reportday.Window, rows []emailRow, at side) EmailPeriod {
			return emailPeriod(w, rows, hygiene.at(at), machine.at(at))
		}, emailPoint)
	return &EmailReport{Current: current, Previous: previous, Series: series}, nil
}

// listHygiene is the bounce and complaint stamps among every email sent in w, through a surface or
// not: a confirmation email (ADR 0013), which channelCounts leaves out, bounces and draws
// complaints like any other.
type listHygiene struct {
	Bounced    int `sql:"bounced"`
	Complained int `sql:"complained"`
}

// listHygieneIn reads the stamps of each period of days in one read over both.
func listHygieneIn(ctx context.Context, s *ent.Scoped, days reportday.Window) (pair[listHygiene], error) {
	w := days.WithPrevious()
	type dayRow struct {
		Day        string `sql:"day"`
		Bounced    int    `sql:"bounced"`
		Complained int    `sql:"complained"`
	}
	var rows []dayRow
	err := s.OutboundMessage().Query().
		Where(outboundmessage.ChannelEQ(channels.Email), sentIn(w.Since, w.Until)).
		Modify(func(sel *sql.Selector) {
			sel.Select().AppendSelectExprAs(reportday.Label(sel.C(outboundmessage.FieldSentAt), w.Loc), "day").
				AppendSelectExprAs(aggregates.CountMatching(sel, outboundmessage.BouncedAtNotNil()), "bounced").
				AppendSelectExprAs(aggregates.CountMatching(sel, outboundmessage.ComplainedAtNotNil()), "complained").
				GroupBy("day")
		}).
		Scan(ctx, &rows)
	if err != nil {
		return pair[listHygiene]{}, err
	}
	split := splitByDay(days, rows, func(r dayRow) string { return r.Day })
	sum := func(rows []dayRow) (out listHygiene) {
		for _, r := range rows {
			out.Bounced += r.Bounced
			out.Complained += r.Complained
		}
		return out
	}
	return pair[listHygiene]{Current: sum(split.Current), Previous: sum(split.Previous)}, nil
}

// emailPeriod is the period w from its rows, with its list hygiene and its machine opens read
// beside them.
func emailPeriod(w reportday.Window, rows []emailRow, hygiene listHygiene, machineOpened int) EmailPeriod {
	shared := sendsOf(rows)
	p := EmailPeriod{
		ChannelPeriod: periodOfSends(w, shared), Bounced: hygiene.Bounced, Complained: hygiene.Complained,
		MachineOpened: machineOpened,
	}
	for _, r := range rows {
		p.Opened += r.Opened
	}
	p.OpenRate = ratio.Of(p.Opened, p.Cohort.Tracked)
	p.ClickToOpenRate = ratio.Of(p.Cohort.Clicked, p.Opened)
	return p
}

func emailPoint(day string, rows []emailRow) EmailPoint {
	shared := sendsOf(rows)
	p := EmailPoint{Date: day, Sent: shared.sent, Clicked: shared.cohort.Clicked}
	for _, r := range rows {
		p.Opened += r.Opened
	}
	return p
}
