package automations

import (
	"context"
	"math"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// ReportPeriod is the length of the period an Automation's results are read over, in Report days
// (ADR 0057), today included.
type ReportPeriod int

const (
	ReportPeriod7Days  ReportPeriod = 7
	ReportPeriod14Days ReportPeriod = 14
	ReportPeriod30Days ReportPeriod = 30
	ReportPeriod90Days ReportPeriod = 90
)

// Results is what an Automation's Enrollments did over a period of Report days and over the
// period just before it (#753), read from the Enrollments themselves. Each figure counts what
// happened in the period: an Enrollment is entered on the Report day it began (began_at, when
// its triggering Event occurred) and counts under its outcome on the Report day it ended
// (ended_at). So a period is not short of the outcomes its newest Enrollments have not reached
// yet, and two periods compare like for like.
type Results struct {
	// Period is the length of the current period, and of the previous one.
	Period            ReportPeriod
	Current, Previous PeriodResults
	// Series is the current period by Report day, oldest first, a day with nothing at zero.
	Series []ResultsPoint
}

// ResultCounts is how many Enrollments began, and how many ended with each outcome.
type ResultCounts struct {
	Entered, Completed, GoalReached, Exited, Failed int
}

// PeriodResults is one period of Results.
type PeriodResults struct {
	ResultCounts

	// From and To are its first and last Report day, YYYY-MM-DD.
	From, To string
	// Contacts is how many distinct Contacts the Enrollments that began in the period enrolled.
	Contacts int
	// Skipped is the entries the entry checks refused in the period, by reason (ADR 0127), each on
	// the Report day of the moment it would have begun.
	Skipped SkippedCounts
	// AverageDuration is the mean time from beginning to end of the Enrollments that ended in the
	// period, whatever their outcome; nil when none did. An active Enrollment has no duration yet.
	AverageDuration *time.Duration
	// Revenue is what the Automation earned in the period (ADR 0064): the Orders credited to it
	// that were completed then, and the net revenue of the Movements of its Orders then.
	Revenue orders.Revenue
	// RevenuePerRecipient is the period's send cohort's (ADR 0191): the revenue credited to clicks
	// of the messages the Automation sent in the period, whenever its Movements are dated, over the
	// tracked messages sent in it (cohortPerRecipient). It differs from Revenue, dated by Movements.
	RevenuePerRecipient orders.PerRecipient
}

// SkippedCounts is how many entries were skipped for each reason. Missed and SendLocked are the
// occurrences of a date Trigger (ADR 0126) reached 24 hours late or more, and those held by the
// send lock; a send-locked occurrence is not decided, so it may count as entered later too.
type SkippedCounts struct {
	Cycle, ActiveEnrollment, Once, Cooldown, NoEnrollmentKey, EnrollmentCeiling, Missed, SendLocked int
}

func (c *SkippedCounts) add(reason automationstep.SkipReason, n int) {
	switch reason {
	case automationstep.SkipCycle:
		c.Cycle += n
	case automationstep.SkipActiveEnrollment:
		c.ActiveEnrollment += n
	case automationstep.SkipOnce:
		c.Once += n
	case automationstep.SkipCooldown:
		c.Cooldown += n
	case automationstep.SkipNoEnrollmentKey:
		c.NoEnrollmentKey += n
	case automationstep.SkipEnrollmentCeiling:
		c.EnrollmentCeiling += n
	case automationstep.SkipMissed:
		c.Missed += n
	case automationstep.SkipSendLocked:
		c.SendLocked += n
	case automationstep.SkipSuppressed, automationstep.SkipUnsubscribedEverything, automationstep.SkipUnsubscribedSource,
		automationstep.SkipControlGroup, automationstep.SkipUnconfirmed, automationstep.SkipNoDestination,
		automationstep.SkipContactErased, automationstep.SkipNoLocalTime, automationstep.SkipFrequencyCap,
		automationstep.SkipInactiveTarget, automationstep.SkipDateTrigger, automationstep.SkipNoProperty,
		automationstep.SkipTypeMismatch, automationstep.SkipNoField, automationstep.SkipNoMembers,
		automationstep.SkipNoSystemSender, automationstep.SkipNotifyCap, automationstep.SkipRenderFailed:
		// a Step's reason: no skipped entry keeps it
	}
}

// ResultsPoint is one Report day of Results.
type ResultsPoint struct {
	ResultCounts

	Date string
}

func (c *ResultCounts) add(status runstate.ProgressState, n int) {
	switch status {
	case runstate.ProgressStateCompleted:
		c.Completed += n
	case runstate.ProgressStateGoalReached:
		c.GoalReached += n
	case runstate.ProgressStateExited:
		c.Exited += n
	case runstate.ProgressStateFailed:
		c.Failed += n
	case runstate.ProgressStateActive:
		// An active Enrollment has not ended, so it has no ended_at to be counted by.
	}
}

func (c *ResultCounts) plus(o ResultCounts) {
	c.Entered += o.Entered
	c.Completed += o.Completed
	c.GoalReached += o.GoalReached
	c.Exited += o.Exited
	c.Failed += o.Failed
}

// resultsOf reads the Results of the Automation id over cur, the current period of p (periodOf).
func (m *Reports) resultsOf(ctx context.Context, s *ent.Scoped, id int64, p ReportPeriod, cur reportday.Window) (Results, error) {
	prev := cur.Previous()
	byDay, err := countsByDay(ctx, s, id, cur.WithPrevious())
	if err != nil {
		return Results{}, err
	}
	current, err := m.periodResultsOf(ctx, s, id, cur, byDay)
	if err != nil {
		return Results{}, err
	}
	previous, err := m.periodResultsOf(ctx, s, id, prev, byDay)
	if err != nil {
		return Results{}, err
	}
	series := reportday.Fill(cur, byDay, func(day string, c ResultCounts) ResultsPoint {
		return ResultsPoint{Date: day, ResultCounts: c}
	})
	return Results{Period: p, Current: current, Previous: previous, Series: series}, nil
}

// periodOf is the current period of p: its Report days ending today, in the Workspace time zone.
func (m *Reports) periodOf(ctx context.Context, s *ent.Scoped, p ReportPeriod) (reportday.Window, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return reportday.Window{}, err
	}
	return reportday.TrailingIn(m.now(), ws.Timezone, int(p))
}

// begunIn are the predicates of the Automation's Enrollments that began in the window.
func begunIn(id int64, w reportday.Window) []predicate.AutomationRun {
	return []predicate.AutomationRun{automationrun.AutomationID(id), automationrun.BeganAtGTE(w.Since), automationrun.BeganAtLT(w.Until)}
}

// endedIn are the predicates of the Automation's Enrollments that ended in the window.
func endedIn(id int64, w reportday.Window) []predicate.AutomationRun {
	return []predicate.AutomationRun{automationrun.AutomationID(id), automationrun.EndedAtGTE(w.Since), automationrun.EndedAtLT(w.Until)}
}

// countsByDay counts the Automation's Enrollments that began, and those that ended by outcome, in
// the window, by the Report day of the moment each happened.
func countsByDay(ctx context.Context, s *ent.Scoped, id int64, w reportday.Window) (map[string]ResultCounts, error) {
	byDay := map[string]ResultCounts{}
	var began []struct {
		Day string `sql:"day"`
		N   int    `sql:"n"`
	}
	err := s.AutomationRun().Query().
		Where(begunIn(id, w)...).
		Modify(func(sel *sql.Selector) {
			sel.Select(sql.As(sql.Count("*"), "n")).
				AppendSelectExprAs(reportday.Label(sel.C(automationrun.FieldBeganAt), w.Loc), "day").
				GroupBy("day")
		}).Scan(ctx, &began)
	if err != nil {
		return nil, err
	}
	for _, r := range began {
		c := byDay[r.Day]
		c.Entered = r.N
		byDay[r.Day] = c
	}
	var ended []struct {
		Day           string                 `sql:"day"`
		ProgressState runstate.ProgressState `sql:"progress_state"`
		N             int                    `sql:"n"`
	}
	err = s.AutomationRun().Query().
		Where(endedIn(id, w)...).
		Modify(func(sel *sql.Selector) {
			sel.Select(sel.C(automationrun.FieldProgressState), sql.As(sql.Count("*"), "n")).
				AppendSelectExprAs(reportday.Label(sel.C(automationrun.FieldEndedAt), w.Loc), "day").
				GroupBy(sel.C(automationrun.FieldProgressState), "day")
		}).Scan(ctx, &ended)
	if err != nil {
		return nil, err
	}
	for _, r := range ended {
		c := byDay[r.Day]
		c.add(r.ProgressState, r.N)
		byDay[r.Day] = c
	}
	return byDay, nil
}

// periodResultsOf sums the days of w and reads its average duration, its revenue and its send
// cohort's Revenue per recipient.
func (m *Reports) periodResultsOf(ctx context.Context, s *ent.Scoped, id int64, w reportday.Window, byDay map[string]ResultCounts) (PeriodResults, error) {
	out := PeriodResults{From: w.First(), To: w.Last()}
	for _, day := range w.Dates {
		out.plus(byDay[day])
	}
	var avg []struct {
		Seconds *float64 `sql:"seconds"`
	}
	err := s.AutomationRun().Query().
		Where(endedIn(id, w)...).
		Modify(func(sel *sql.Selector) {
			// raw sql: ent has no interval arithmetic; the mean of ended_at - began_at in seconds.
			// The clamp at zero is for an Enrollment a step or an unsubscribe ended by the clock:
			// it began when its triggering Event occurred, and a live Event may be dated ahead of
			// the server's clock (eventrecording refuses only a Backfill from the future), so the clock
			// can end it before it began. An exit or goal Event ends it at that Event's time, which
			// is never before it began.
			sel.Select(sql.As("AVG(GREATEST(EXTRACT(EPOCH FROM "+sel.C(automationrun.FieldEndedAt)+" - "+sel.C(automationrun.FieldBeganAt)+"), 0))::float8", "seconds"))
		}).Scan(ctx, &avg)
	if err != nil {
		return PeriodResults{}, err
	}
	if len(avg) > 0 && avg[0].Seconds != nil {
		d := time.Duration(math.Round(*avg[0].Seconds)) * time.Second
		out.AverageDuration = &d
	}
	contacts, err := contactsBegun(ctx, s, id, w)
	if err != nil {
		return PeriodResults{}, err
	}
	skipped, err := skippedIn(ctx, s, id, w)
	if err != nil {
		return PeriodResults{}, err
	}
	revenue, err := m.revenues.CreditedToAutomationsOver(ctx, s, w, id)
	if err != nil {
		return PeriodResults{}, err
	}
	perRecipient, err := m.cohortPerRecipient(ctx, s, id, w)
	if err != nil {
		return PeriodResults{}, err
	}
	out.Contacts, out.Skipped, out.Revenue, out.RevenuePerRecipient = contacts, skipped, revenue.Of(id), perRecipient
	return out, nil
}

// contactsBegun counts the distinct Contacts of the Automation's Enrollments that began in the
// window.
func contactsBegun(ctx context.Context, s *ent.Scoped, id int64, w reportday.Window) (int, error) {
	return s.AutomationRun().Query().
		Where(begunIn(id, w)...).
		Unique(true).
		Select(automationrun.FieldContactID).
		Count(ctx)
}

// skippedIn counts the Automation's skipped entries whose moment falls in the window, by reason.
func skippedIn(ctx context.Context, s *ent.Scoped, id int64, w reportday.Window) (SkippedCounts, error) {
	var rows []struct {
		Reason automationstep.SkipReason `json:"reason"`
		Count  int                       `json:"count"`
	}
	err := s.AutomationSkippedEntry().Query().
		Where(
			automationskippedentry.AutomationID(id),
			automationskippedentry.OccurredAtGTE(w.Since),
			automationskippedentry.OccurredAtLT(w.Until),
		).
		GroupBy(automationskippedentry.FieldReason).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	var out SkippedCounts
	for _, r := range rows {
		out.add(r.Reason, r.Count)
	}
	return out, err
}
