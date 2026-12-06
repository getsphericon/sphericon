// Package analyticsreport is the use case that reads the Analytics reports (ADR 0102): the
// dashboard's Overview (contacts, Engagement rates, automations and the daily time series,
// GLOSSARY "Engagement rates") and the reports beside it. It reads the rows of the modules that
// hold the facts and writes none.
//
// Days are Report days (ADR 0057): calendar days in the Workspace time zone, cut by
// internal/kernel/reportday, so the whole history is re-bucketed the moment the zone changes.
//
// Engagement rates are a send cohort: the denominator is the tracked Broadcast and Automation
// emails sent in the window (ADR 0120), and opens and clicks are counted among that same cohort,
// so opened never exceeds sent and every rate is within [0, 1]. The emails that are not tracked
// (sent untracked, or withdrawn since) are counted beside the rates, never in them. They are not
// the Sending-domain Complaint and Bounce rates of internal/domain/sending/reputation.
//
// Sending counts every message sent in the window, through every surface, from the Outbound
// messages themselves (ADR 0053): what went out and what the provider said became of it.
package analyticsreport

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
)

// Window is the selectable trailing window in Report days, today included.
type Window int

const (
	Window7Days  Window = 7
	Window30Days Window = 30
	Window90Days Window = 90
)

// Overview is everything the dashboard shows for one Workspace and window: the snapshots, which
// have no earlier period, and the figures of the window with those of the period just before it.
type Overview struct {
	Contacts    Contacts
	Automations Automations
	// Current is the window ending today; Previous is as many Report days just before it
	// (reportday.Window.Previous, the rule of the Automation report).
	Current, Previous Period
	// Series is the current period by Report day.
	Series []Point
	// Deliverability is the Sending domains' rates over the trailing 24 hours; the window does not
	// follow the range.
	Deliverability Deliverability
}

// Period is the figures of one period of Report days.
type Period struct {
	// From and To are its first and last Report day, YYYY-MM-DD.
	From, To    string
	Sending     Sending
	Email       Email
	NewContacts int
}

// Contacts is the contact breakdown now: Unsubscribed is "globally non-mailable" (ADR 0001),
// Active the remainder.
type Contacts struct {
	Total, Active, Unsubscribed int
}

// Sending is the messages sent in the window by the surface that asked for them, and of all of
// them, those a Delivery notice said were delivered, bounced or complained about.
type Sending struct {
	Broadcast, Automation, Transactional int
	Delivered, Bounced, Complained       int
}

// Email is the send cohort's counts and Engagement rates: Sent, Opened and Clicked are the tracked
// emails', Untracked the Broadcast and Automation emails sent in the window that are not tracked.
type Email struct {
	// MachineOpened is unknown when the period began before the Event retention cutoff.
	MachineOpened                        *int
	EventsRetentionDays                  int
	Sent, Opened, Clicked, Untracked     int
	OpenRate, ClickRate, ClickToOpenRate float32
}

// Automations is a point-in-time snapshot.
type Automations struct {
	Total, Active, RunsActive, RunsCompleted int
}

// Point is one Report day of the send cohort, and of the untracked emails beside it.
type Point struct {
	Date                             string
	Sent, Opened, Clicked, Untracked int
}

// UseCase computes Overviews.
type UseCase struct {
	clicks          *linkclick.Module
	rates           *reputation.Module
	split           *mailboxproviders.Split
	broadcasts      *broadcasts.Module
	automations     *automations.Module
	now             func() time.Time
	eventsRetention time.Duration
	revenues        *orders.Revenues
}

// Modules are the modules the reports read: the count of the Link clicks, the Sending domains'
// rates, the split of the messages by Mailbox provider, and the Broadcasts and Automations whose
// names a report shows.
type Modules struct {
	Clicks      *linkclick.Module
	Rates       *reputation.Module
	Split       *mailboxproviders.Split
	Broadcasts  *broadcasts.Module
	Automations *automations.Module
}

// New builds the use case over the modules it reads and the Instance clock, with eventsRetention
// the Event retention it reports (config.EventsRetention): the age past which Events are deleted, 0
// when they are kept forever.
func New(m Modules, now func() time.Time, eventsRetention time.Duration) *UseCase {
	return &UseCase{
		clicks: m.Clicks, rates: m.Rates, split: m.Split, broadcasts: m.Broadcasts, automations: m.Automations,
		now: now, eventsRetention: eventsRetention, revenues: orders.NewRevenues(),
	}
}

// RetentionDays is the Event retention in whole days, which a report over history states next
// to its figures.
func (m *UseCase) RetentionDays() int { return events.RetentionDays(m.eventsRetention) }

// days is the trailing Report-day window of w days for the Workspace behind s, read in its
// time zone; every report of the use case cuts its window here.
func (m *UseCase) days(ctx context.Context, s *ent.Scoped, w Window) (reportday.Window, error) {
	return daysAt(ctx, s, w, m.now())
}

func daysAt(ctx context.Context, s *ent.Scoped, w Window, now time.Time) (reportday.Window, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return reportday.Window{}, err
	}
	return reportday.TrailingIn(now, ws.Timezone, int(w))
}

// Overview computes the dashboard for the Workspace behind s over the window.
func (m *UseCase) Overview(ctx context.Context, s *ent.Scoped, w Window) (*Overview, error) {
	now := m.now()
	days, err := daysAt(ctx, s, w, now)
	if err != nil {
		return nil, err
	}
	contacts, err := contactCounts(ctx, s)
	if err != nil {
		return nil, err
	}
	automationsNow, err := automationCounts(ctx, s)
	if err != nil {
		return nil, err
	}
	// The current period's sends are read by Report day, for the series, and its totals summed from
	// the same rows; the previous period's only need the totals.
	sentNow, err := sentCounts(ctx, s, days, true)
	if err != nil {
		return nil, err
	}
	current, err := m.periodOf(ctx, s, days, now, sentNow)
	if err != nil {
		return nil, err
	}
	prev := days.Previous()
	sentBefore, err := sentCounts(ctx, s, prev, false)
	if err != nil {
		return nil, err
	}
	previous, err := m.periodOf(ctx, s, prev, now, sentBefore)
	if err != nil {
		return nil, err
	}
	deliverability, err := m.overviewDeliverability(ctx, s)
	if err != nil {
		return nil, err
	}
	return &Overview{
		Contacts: contacts, Automations: automationsNow, Current: current, Previous: previous,
		Series: timeSeries(days, sentNow), Deliverability: deliverability,
	}, nil
}

// periodOf reads the figures of the period of Report days w, whose sends sent counts.
func (m *UseCase) periodOf(ctx context.Context, s *ent.Scoped, w reportday.Window, now time.Time, sent []sentRow) (Period, error) {
	sending, email := tally(sent)
	email.EventsRetentionDays = m.RetentionDays()
	if events.HorizonAt(m.eventsRetention, now).Covers(w.Since) {
		n, err := machineOpenedCount(ctx, s, w)
		if err != nil {
			return Period{}, err
		}
		email.MachineOpened = &n
	}
	newContacts, err := s.Contact().Query().Where(contact.CreatedAtGTE(w.Since), contact.CreatedAtLT(w.Until)).Count(ctx)
	if err != nil {
		return Period{}, err
	}
	return Period{From: w.First(), To: w.Last(), Sending: sending, Email: email, NewContacts: newContacts}, nil
}

// contactCounts counts the Contacts and, in the same statement, those globally opted out.
func contactCounts(ctx context.Context, s *ent.Scoped) (Contacts, error) {
	var rows []struct {
		Total        int `sql:"total"`
		Unsubscribed int `sql:"unsubscribed"`
	}
	err := s.Contact().Query().
		Modify(func(sel *sql.Selector) {
			sel.Select(sql.As(sql.Count("*"), "total"))
			sel.AppendSelectExprAs(aggregates.CountMatching(sel, eligibility.GloballyOptedOut(channels.Email)), "unsubscribed")
		}).
		Scan(ctx, &rows)
	if err != nil {
		return Contacts{}, err
	}
	var out Contacts
	for _, r := range rows {
		out = Contacts{Total: r.Total, Active: r.Total - r.Unsubscribed, Unsubscribed: r.Unsubscribed}
	}
	return out, nil
}

// sentIn matches the Outbound messages sent in [since, until), through every surface. The send
// time is the Outbound message's (ADR 0015), and so are its opened and clicked stamps (ADR 0053),
// so every message counts, not one per person.
func sentIn(since, until time.Time) predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.StatusEQ(outboundmessage.StatusSent),
		outboundmessage.SentAtGTE(since), outboundmessage.SentAtLT(until),
	)
}

// marketingEmail matches the marketing emails: the Broadcast and Automation sends, a Transactional
// one left out (ADR 0053), through email alone. An SMS or Telegram message can be tracked and
// clicked too (ADR 0120), but only an email has opens, so counting one would understate the open
// rate and push the click-to-open rate past 1; the figures of the other Channels come with the
// split by Channel (ADR 0211).
func marketingEmail() predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.KindIn(outboundmessage.KindBroadcast, outboundmessage.KindAutomation),
		outboundmessage.ChannelEQ(channels.Email),
	)
}

// engagementCohort matches the send cohort among the messages sentIn a window: the marketing
// emails that are tracked (ADR 0120). One sent untracked or withdrawn since is out of it, its
// stamps included: a withdrawal by the Workspace's default keeps them.
func engagementCohort() predicate.OutboundMessage {
	return outboundmessage.And(marketingEmail(), outboundmessages.TrackedMessages())
}

// untrackedBeside matches the marketing emails that are not tracked: the ones the reports count
// beside the rates.
func untrackedBeside() predicate.OutboundMessage {
	return outboundmessage.And(marketingEmail(), outboundmessages.UntrackedMessages())
}

// machineOpenedCount counts each tracked message in the send cohort once, however many machine
// opens it has. An open can arrive after the period in which the message was sent.
func machineOpenedCount(ctx context.Context, s *ent.Scoped, w reportday.Window) (int, error) {
	log := sql.Table(event.Table)
	opened := sql.SelectExpr(events.MessageIDExpr(log.C(event.FieldProperties))).From(log).Where(sql.And(
		sql.EQ(log.C(event.FieldWorkspaceID), s.WorkspaceID()),
		sql.EQ(log.C(event.FieldAction), systemevent.EmailOpened),
		sql.EQ(log.C(event.FieldMachine), true),
	))
	return s.OutboundMessage().Query().Where(sentIn(w.Since, w.Until), engagementCohort(), func(sel *sql.Selector) {
		sel.Where(sql.In(sel.C(outboundmessage.FieldID), opened))
	}).Count(ctx)
}

// sentRow is the messages of one kind sent in a window, or on one Report day of it: how many went
// out and the delivery stamps among them, tracked or not, since delivery is not tracking; and of
// the marketing emails, the engagementCohort's sends, opens and clicks and the untracked ones
// beside it.
type sentRow struct {
	Day        string               `sql:"day"`
	Kind       outboundmessage.Kind `sql:"kind"`
	Sent       int                  `sql:"sent"`
	Delivered  int                  `sql:"delivered"`
	Bounced    int                  `sql:"bounced"`
	Complained int                  `sql:"complained"`
	Cohort     int                  `sql:"cohort"`
	Opened     int                  `sql:"opened"`
	Clicked    int                  `sql:"clicked"`
	Untracked  int                  `sql:"untracked"`
}

// sentCounts counts the Outbound messages sentIn the window w per kind, and per Report day of their
// send time as well when byDay, in one statement: every figure of the period's Sending and Email
// is a filtered count over the same rows.
func sentCounts(ctx context.Context, s *ent.Scoped, w reportday.Window, byDay bool) ([]sentRow, error) {
	var rows []sentRow
	err := s.OutboundMessage().Query().
		Where(sentIn(w.Since, w.Until)).
		Modify(func(sel *sql.Selector) {
			sel.Select(
				sel.C(outboundmessage.FieldKind),
				sql.As(sql.Count("*"), "sent"),
				aggregates.CountSet(outboundmessage.FieldDeliveredAt, "delivered")(sel),
				aggregates.CountSet(outboundmessage.FieldBouncedAt, "bounced")(sel),
				aggregates.CountSet(outboundmessage.FieldComplainedAt, "complained")(sel),
			)
			sel.AppendSelectExprAs(aggregates.CountMatching(sel, engagementCohort()), "cohort").
				AppendSelectExprAs(aggregates.CountMatching(sel, outboundmessage.And(engagementCohort(), outboundmessage.OpenedAtNotNil())), "opened").
				AppendSelectExprAs(aggregates.CountMatching(sel, outboundmessage.And(engagementCohort(), outboundmessage.ClickedAtNotNil())), "clicked").
				AppendSelectExprAs(aggregates.CountMatching(sel, untrackedBeside()), "untracked").
				GroupBy(sel.C(outboundmessage.FieldKind))
			if byDay {
				sel.AppendSelectExprAs(reportday.Label(sel.C(outboundmessage.FieldSentAt), w.Loc), "day").
					GroupBy("day")
			}
		}).
		Scan(ctx, &rows)
	return rows, err
}

// tally sums a period's sentCounts into its Sending by surface and its send cohort's Email, with
// the Engagement rates.
func tally(rows []sentRow) (Sending, Email) {
	var sending Sending
	var email Email
	for _, r := range rows {
		switch r.Kind {
		case outboundmessage.KindBroadcast:
			sending.Broadcast += r.Sent
		case outboundmessage.KindAutomation:
			sending.Automation += r.Sent
		case outboundmessage.KindTransactional:
			sending.Transactional += r.Sent
		case outboundmessage.KindConfirmation:
			// The confirmation emails of double opt-in (ADR 0013) are no surface of the Workspace's
			// own: they count only in what became of all the messages.
		}
		sending.Delivered += r.Delivered
		sending.Bounced += r.Bounced
		sending.Complained += r.Complained
		email.Sent += r.Cohort
		email.Opened += r.Opened
		email.Clicked += r.Clicked
		email.Untracked += r.Untracked
	}
	email.OpenRate = ratio.Of(email.Opened, email.Sent)
	email.ClickRate = ratio.Of(email.Clicked, email.Sent)
	email.ClickToOpenRate = ratio.Of(email.Clicked, email.Opened)
	return sending, email
}

func automationCounts(ctx context.Context, s *ent.Scoped) (Automations, error) {
	var automationsByStatus []struct {
		Status automation.Status `json:"status"`
		Count  int               `json:"count"`
	}
	err := s.Automation().Query().GroupBy(automation.FieldStatus).Aggregate(ent.Count()).Scan(ctx, &automationsByStatus)
	if err != nil {
		return Automations{}, err
	}
	var runsByStatus []struct {
		Status automationrun.Status `json:"status"`
		Count  int                  `json:"count"`
	}
	err = s.AutomationRun().Query().
		Where(automationrun.StatusIn(automationrun.StatusActive, automationrun.StatusCompleted)).
		GroupBy(automationrun.FieldStatus).Aggregate(ent.Count()).Scan(ctx, &runsByStatus)
	if err != nil {
		return Automations{}, err
	}
	var out Automations
	for _, r := range automationsByStatus {
		out.Total += r.Count
		if r.Status == automation.StatusActive {
			out.Active = r.Count
		}
	}
	for _, r := range runsByStatus {
		switch r.Status {
		case automationrun.StatusActive:
			out.RunsActive = r.Count
		case automationrun.StatusCompleted:
			out.RunsCompleted = r.Count
		default:
			// The query reads only active and completed runs.
		}
	}
	return out, nil
}

// timeSeries is the send cohort, and the untracked emails beside it, of each Report day of days
// from the current period's sentCounts by day, zero-filled over every day of the window from the
// local dates, so a 23- or 25-hour day is one bucket.
func timeSeries(days reportday.Window, rows []sentRow) []Point {
	byDay := make(map[string]Point, len(days.Dates))
	for _, r := range rows {
		p := byDay[r.Day]
		p.Sent += r.Cohort
		p.Opened += r.Opened
		p.Clicked += r.Clicked
		p.Untracked += r.Untracked
		byDay[r.Day] = p
	}
	return reportday.Fill(days, byDay, func(day string, p Point) Point {
		p.Date = day
		return p
	})
}
