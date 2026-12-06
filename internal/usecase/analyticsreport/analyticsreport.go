// Package analyticsreport is the use case that reads the Analytics reports (ADR 0102): the
// dashboard's Overview, a report per Channel (ADR 0211) and the shared reports beside them. It
// reads the rows of the modules that hold the facts and writes none.
//
// Days are Report days (ADR 0057): calendar days in the Workspace time zone, cut by
// internal/kernel/reportday, so the whole history is re-bucketed the moment the zone changes.
//
// Rates are a Channel's (ADR 0211): a send cohort is the tracked Broadcast and Automation messages
// of one Channel sent in the window (ADR 0120), and its clicks, and on email its opens, are counted
// among that same cohort, so every rate is within [0, 1]. No rate is pooled across Channels. The
// messages that are not tracked (sent untracked, or withdrawn since) are counted beside the rates,
// never in them. They are not the Sending-domain Complaint and Bounce rates of
// internal/domain/sending/reputation.
package analyticsreport

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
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

// UseCase computes the Analytics reports.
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
// rate and push the click-to-open rate past 1.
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
