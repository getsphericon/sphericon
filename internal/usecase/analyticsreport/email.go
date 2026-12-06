package analyticsreport

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
)

// EmailReport is the email report (ADR 0211): what email can tell of the range and of the period
// just before it, and the range by Report day. Opens by hour and Deliverability are its pages.
type EmailReport struct {
	Current, Previous EmailPeriod
	Series            []EmailPoint
	// EventsRetentionDays is the Event retention in whole days, 0 when Events are kept forever:
	// machine opens are Events, so a period that began before it has them unknown.
	EventsRetentionDays int
}

// EmailPeriod is the emails of one period of Report days. Sent is every email sent through a
// surface, split by it in Surfaces; a confirmation email (ADR 0013) is no surface and is in no
// figure but bounced and complained. Cohort is the send cohort (ADR 0120); Opened is the cohort's
// opened, with the open rate over tracked and the click-to-open rate over opened, and
// MachineOpened the cohort's messages a machine opened, unknown when the period began before the
// Event retention cutoff. Bounced and Complained are the stamps among every email sent in the
// period, a confirmation email included: list hygiene is every address mailed.
type EmailPeriod struct {
	// From and To are its first and last Report day, YYYY-MM-DD.
	From, To                  string
	Sent                      int
	Surfaces                  Surfaces
	Cohort                    ClickCohort
	Opened                    int
	MachineOpened             *int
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
	now := m.now()
	days, err := daysAt(ctx, s, w, now)
	if err != nil {
		return nil, err
	}
	byDay, err := emailCounts(ctx, s, days, true)
	if err != nil {
		return nil, err
	}
	current, err := m.emailPeriod(ctx, s, days, now, byDay)
	if err != nil {
		return nil, err
	}
	prev := days.Previous()
	before, err := emailCounts(ctx, s, prev, false)
	if err != nil {
		return nil, err
	}
	previous, err := m.emailPeriod(ctx, s, prev, now, before)
	if err != nil {
		return nil, err
	}
	return &EmailReport{
		Current: current, Previous: previous, Series: dailySeries(days, byDay, emailPoint),
		EventsRetentionDays: m.RetentionDays(),
	}, nil
}

func emailCounts(ctx context.Context, s *ent.Scoped, w reportday.Window, byDay bool) ([]emailRow, error) {
	return channelCounts[emailRow](ctx, s, channels.Email, w, byDay,
		ownCount{alias: "opened", matching: outboundmessage.And(engagementCohort(), outboundmessage.OpenedAtNotNil())},
	)
}

// listHygiene is the bounce and complaint stamps among every email sent in w, through a surface or
// not: a confirmation email (ADR 0013), which channelCounts leaves out, bounces and draws
// complaints like any other.
type listHygiene struct {
	Bounced    int `sql:"bounced"`
	Complained int `sql:"complained"`
}

func listHygieneIn(ctx context.Context, s *ent.Scoped, w reportday.Window) (listHygiene, error) {
	var rows []listHygiene
	err := s.OutboundMessage().Query().
		Where(outboundmessage.ChannelEQ(channels.Email), sentIn(w.Since, w.Until)).
		Aggregate(
			aggregates.CountSet(outboundmessage.FieldBouncedAt, "bounced"),
			aggregates.CountSet(outboundmessage.FieldComplainedAt, "complained"),
		).
		Scan(ctx, &rows)
	if err != nil {
		return listHygiene{}, err
	}
	// An aggregate with no GROUP BY answers one row, of zeros when nothing was sent.
	return rows[0], nil
}

// emailPeriod is the period w from its rows, with its list hygiene read beside them, and its
// machine opens while the Events of the whole period are kept.
func (m *UseCase) emailPeriod(ctx context.Context, s *ent.Scoped, w reportday.Window, now time.Time, rows []emailRow) (EmailPeriod, error) {
	hygiene, err := listHygieneIn(ctx, s, w)
	if err != nil {
		return EmailPeriod{}, err
	}
	shared := sendsOf(rows)
	p := EmailPeriod{
		From: w.First(), To: w.Last(), Sent: shared.sent, Surfaces: shared.surfaces, Cohort: shared.cohort,
		Bounced: hygiene.Bounced, Complained: hygiene.Complained,
	}
	for _, r := range rows {
		p.Opened += r.Opened
	}
	p.OpenRate = ratio.Of(p.Opened, p.Cohort.Tracked)
	p.ClickToOpenRate = ratio.Of(p.Cohort.Clicked, p.Opened)
	if events.HorizonAt(m.eventsRetention, now).Covers(w.Since) {
		n, err := machineOpenedCount(ctx, s, w)
		if err != nil {
			return EmailPeriod{}, err
		}
		p.MachineOpened = &n
	}
	return p, nil
}

func emailPoint(day string, rows []emailRow) EmailPoint {
	shared := sendsOf(rows)
	p := EmailPoint{Date: day, Sent: shared.sent, Clicked: shared.cohort.Clicked}
	for _, r := range rows {
		p.Opened += r.Opened
	}
	return p
}
