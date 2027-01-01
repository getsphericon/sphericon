package analyticsreport

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// EmailReport is the email report (ADR 0211): what email can tell of the range and of the period
// just before it, and the range by step. Opens by hour and Deliverability are its pages.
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

// EmailPoint is one step (reportday.Series) of the emails sent on it: every one (Sent) and the cohort's opened
// and clicked, so each figure of the series sums to its card.
type EmailPoint struct {
	From, To              string
	Sent, Opened, Clicked int
}

// emailRow is a row of email's messages: the shared columns and the cohort's opens.
type emailRow struct {
	ChannelRow

	Opened int `sql:"opened"`
}

// Email computes the email report for the Workspace behind s over the window.
func (m *UseCase) Email(ctx context.Context, s *scoped.Scoped, p reportday.Period) (*EmailReport, error) {
	return readOver(ctx, m, s, p, emailIn)
}

func emailIn(ctx context.Context, s *scoped.Scoped, days reportday.Window) (*EmailReport, error) {
	hygiene, err := listHygieneIn(ctx, s, days)
	if err != nil {
		return nil, err
	}
	machine, err := machineOpenedCount(ctx, s, days)
	if err != nil {
		return nil, err
	}
	rows, err := emailCounts(ctx, s, days.WithPrevious())
	if err != nil {
		return nil, err
	}
	current, previous, series := channelReport(days, rows,
		func(w reportday.Window, rows []emailRow, at side) EmailPeriod {
			return emailPeriod(w, rows, hygiene.at(at), machine.at(at))
		}, emailPoint)
	return &EmailReport{Current: current, Previous: previous, Series: series}, nil
}

// emailCounts is email's rows of w: the shared counts and the cohort's opens.
func emailCounts(ctx context.Context, s *scoped.Scoped, w reportday.Window) ([]emailRow, error) {
	opened := ownCount{alias: "opened", matching: outboundmessage.OpenedAtNotNil(), ofCohort: true}
	return channelCounts[emailRow](ctx, s, []channels.Channel{channels.Email}, w, opened)
}

// listHygiene is the bounce and complaint stamps among every email sent in w, through a surface or
// not: a confirmation email (ADR 0013), which channelCounts leaves out, bounces and draws
// complaints like any other.
type listHygiene struct {
	Bounced    int `sql:"bounced"`
	Complained int `sql:"complained"`
}

func (h listHygiene) plus(o listHygiene) listHygiene {
	return listHygiene{Bounced: h.Bounced + o.Bounced, Complained: h.Complained + o.Complained}
}

// listHygieneIn is the stamps of each period of days, from one read over both.
func listHygieneIn(ctx context.Context, s *scoped.Scoped, days reportday.Window) (pair[listHygiene], error) {
	byDay, err := listHygieneByDay(ctx, s, days.WithPrevious())
	return pairOf(days, byDay, listHygiene.plus), err
}

// listHygieneByDay reads the stamps by the Report day their email was sent.
func listHygieneByDay(ctx context.Context, s *scoped.Scoped, w reportday.Window) (map[string]listHygiene, error) {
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
	return lo.SliceToMap(rows, func(r dayRow) (string, listHygiene) {
		return r.Day, listHygiene{Bounced: r.Bounced, Complained: r.Complained}
	}), err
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

func emailPoint(step reportday.Window, rows []emailRow) EmailPoint {
	shared := sendsOf(rows)
	p := EmailPoint{From: step.First(), To: step.Last(), Sent: shared.sent, Clicked: shared.cohort.Clicked}
	for _, r := range rows {
		p.Opened += r.Opened
	}
	return p
}
