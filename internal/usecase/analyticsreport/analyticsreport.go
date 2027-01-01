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
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// UseCase computes the Analytics reports.
type UseCase struct {
	clicks           *linkclick.Module
	rates            *reputation.Module
	split            *mailboxproviders.Split
	broadcasts       *broadcasts.Module
	automations      *automations.Module
	now              func() time.Time
	revenues         *orders.Revenues
	workspaceResults *workspaceresults.Module
	bus              *events.Bus
	spend            *adspend.Module
	sources          *contactsources.Module
	workspaces       *workspaces.Module
}

// Modules are the modules the reports read: the count of the Link clicks, the Sending domains'
// rates, the split of the messages by Mailbox provider, the Broadcasts and Automations whose
// names a report shows, the reads of revenue, the Workspace's Results, the ad spend and the Sources
// the report of campaigns puts side by side, and the Workspaces, which know up to when Visitors were deleted.
type Modules struct {
	Clicks      *linkclick.Module
	Rates       *reputation.Module
	Split       *mailboxproviders.Split
	Broadcasts  *broadcasts.Module
	Automations *automations.Module
	Revenues    *orders.Revenues
	Results     *workspaceresults.Module
	Bus         *events.Bus
	Spend       *adspend.Module
	Sources     *contactsources.Module
	Workspaces  *workspaces.Module
}

// New builds the use case over the modules it reads and the Instance clock.
func New(m Modules, now func() time.Time) *UseCase {
	return &UseCase{
		clicks: m.Clicks, rates: m.Rates, split: m.Split, broadcasts: m.Broadcasts, automations: m.Automations,
		now: now, revenues: m.Revenues, workspaceResults: m.Results, bus: m.Bus,
		spend: m.Spend, sources: m.Sources, workspaces: m.Workspaces,
	}
}

// days is the Report days of p for the Workspace behind s, read in its time zone; every report of
// the frontend cuts its window here.
func (m *UseCase) days(ctx context.Context, s *scoped.Scoped, p reportday.Period) (reportday.Window, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return reportday.Window{}, err
	}
	return p.WindowIn(m.now(), ws.Timezone)
}

// readOver runs read over the Report days of p, every query of it in one snapshot: a year is read
// several times faster there, each query planned for its own values (events.Bus.WithinSnapshotTx).
func readOver[T any](ctx context.Context, m *UseCase, s *scoped.Scoped, p reportday.Period, read func(context.Context, *scoped.Scoped, reportday.Window) (T, error)) (T, error) {
	var report T
	err := m.bus.WithinSnapshotTx(ctx, s, func(ts *scoped.Scoped) error {
		days, err := m.days(ctx, ts, p)
		if err != nil {
			return err
		}
		report, err = read(ctx, ts, days)
		return err
	})
	return report, err
}

// visitorsDeletedUpTo is the moment up to which the Visitors nobody identified of the Workspace behind s were
// deleted (ADR 0215), when days reach back before it: a count of Events over days misses theirs. It is nil
// when days begin at it or later, which count every Event.
func (m *UseCase) visitorsDeletedUpTo(ctx context.Context, s *scoped.Scoped, days reportday.Window) (*time.Time, error) {
	upTo, err := m.workspaces.VisitorsDeletedUpTo(ctx, s)
	if err != nil || upTo == nil || !days.Since.Before(*upTo) {
		return nil, err
	}
	return upTo, nil
}

// sentIn matches the Outbound messages sent in [since, until), through every surface. The send
// time is the Outbound message's (ADR 0015), and so are its opened and clicked stamps (ADR 0053),
// so every message counts, not one per person.
func sentIn(since, until time.Time) predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.DeliveryStateEQ(deliverystate.Sent),
		outboundmessage.SentAtGTE(since), outboundmessage.SentAtLT(until),
	)
}

// handedOverIn matches the Outbound messages handed to a provider in [since, until): the sent ones,
// and the Unconfirmed ones, whose answer never came (ADR 0245) and which count from when they were
// handed over.
func handedOverIn(since, until time.Time) predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.DeliveryStateIn(handedover.States()...),
		outboundmessage.SentAtGTE(since), outboundmessage.SentAtLT(until),
	)
}

// machineOpenedCount counts each message of email's send cohort once, however many machine opens
// it has, for each period of days in one read over both.
func machineOpenedCount(ctx context.Context, s *scoped.Scoped, days reportday.Window) (pair[int], error) {
	byDay, err := machineOpenedByDay(ctx, s, days.WithPrevious())
	return pairOf(days, byDay, sum), err
}

// machineOpenedByDay counts them by the Report day the message was sent. An open can arrive after
// the period in which the message was sent.
func machineOpenedByDay(ctx context.Context, s *scoped.Scoped, w reportday.Window) (map[string]int, error) {
	log := sql.Table(event.Table)
	opened := sql.SelectExpr(events.MessageIDExpr(log.C(event.FieldProperties))).From(log).Where(sql.And(
		sql.EQ(log.C(event.FieldWorkspaceID), s.WorkspaceID()),
		sql.EQ(log.C(event.FieldAction), systemevent.EmailOpened),
		sql.EQ(log.C(event.FieldMachine), true),
	))
	type dayRow struct {
		Day   string `sql:"day"`
		Count int    `sql:"count"`
	}
	var rows []dayRow
	err := s.OutboundMessage().Query().Where(sentIn(w.Since, w.Until), sendCohort(channels.Email), func(sel *sql.Selector) {
		sel.Where(sql.In(sel.C(outboundmessage.FieldID), opened))
	}).Modify(func(sel *sql.Selector) {
		sel.Select(sql.As(sql.Count("*"), "count")).
			AppendSelectExprAs(reportday.Label(sel.C(outboundmessage.FieldSentAt), w.Loc), "day").
			GroupBy("day")
	}).Scan(ctx, &rows)
	return lo.SliceToMap(rows, func(r dayRow) (string, int) { return r.Day, r.Count }), err
}

func automationCounts(ctx context.Context, s *scoped.Scoped) (Automations, error) {
	var automationsByState []struct {
		ActivityState definitionstate.ActivityState `json:"activity_state"`
		Count         int                           `json:"count"`
	}
	err := s.Automation().Query().GroupBy(automation.FieldActivityState).Aggregate(ent.Count()).Scan(ctx, &automationsByState)
	if err != nil {
		return Automations{}, err
	}
	var runsByStatus []struct {
		ProgressState runstate.ProgressState `json:"progress_state"`
		Count         int                    `json:"count"`
	}
	err = s.AutomationRun().Query().
		Where(automationrun.ProgressStateIn(runstate.ProgressStateActive, runstate.ProgressStateCompleted)).
		GroupBy(automationrun.FieldProgressState).Aggregate(ent.Count()).Scan(ctx, &runsByStatus)
	if err != nil {
		return Automations{}, err
	}
	var out Automations
	for _, r := range automationsByState {
		out.Total += r.Count
		if r.ActivityState == definitionstate.ActivityStateActive {
			out.Active = r.Count
		}
	}
	for _, r := range runsByStatus {
		switch r.ProgressState {
		case runstate.ProgressStateActive:
			out.RunsActive = r.Count
		case runstate.ProgressStateCompleted:
			out.RunsCompleted = r.Count
		default:
			// The query reads only active and completed runs.
		}
	}
	return out, nil
}
