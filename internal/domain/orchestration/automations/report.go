package automations

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/zonejudgment"
)

// Report is an Automation's engagement figures and its Results over a period. Every open and
// click is an Event (ADR 0053), so these are repeat counts over the Automation's whole history
// (ADR 0215); the engagement figures are not cut to the period.
type Report struct {
	// Channels lists delivery and engagement for the Channels that have sent.
	Channels []ChannelFigures
	// Revenue is the Orders credited to the Automation and their net revenue in the Reporting
	// currency (ADR 0064), nil Currency until it is chosen.
	Revenue orders.Revenue
	// RevenuePerRecipient is Revenue over the Automation's tracked messages on every Channel (ADR
	// 0191).
	RevenuePerRecipient orders.PerRecipient
	// Links counts the clicks by link, most clicked first.
	Links []linkclick.Clicks
	// Results is what the Enrollments did over the period and the period before it.
	Results Results
	// WorkspaceResults is each Result of the Workspace's list after a click of any of the
	// Automation's messages, over its whole history (ADR 0404); empty while the list is.
	WorkspaceResults []WorkspaceResultFigures
	// GoalResultID is the Result whose matcher is that of the goal of the live version, else of the
	// draft; nil when the goal is no Result.
	GoalResultID *int64
	// Steps is the send Steps' messages by Step id, each summed over the versions that had it
	// (ADR 0122), sorted by the newest of those versions and then by its place there.
	Steps []StepFigures
	// VersionSteps is the send Steps' messages by version and Step id, in version order and, within
	// a version, in its Step order.
	VersionSteps []VersionStepFigures
	// Paths is the Enrollments that took each path of each fork, by the fork's Step id and the
	// path's id, each summed over the versions that had the path (ADR 0124), sorted by the newest
	// of those versions, then by the fork's place there and the path's place in the fork.
	Paths []PathFigures
	// WaitUntilSteps is the Enrollments each Wait until let go on at once in the current period,
	// by its Step id and why (ADR 0126), in Step id order.
	WaitUntilSteps []WaitUntilFigures
	// EnrollSteps is what each Enroll step did in the current period, by its Step id (ADR 0125), in
	// Step id order.
	EnrollSteps []EnrollFigures
	// SetFieldSteps and NotifySteps are what each Set field and each Notify step did in the current
	// period, by its Step id (ADR 0125), in Step id order.
	SetFieldSteps []SetFieldFigures
	NotifySteps   []NotifyFigures
	// OptOutSteps is what each Record opt-out step did in the current period, by its Step id (ADR
	// 0277), in Step id order.
	OptOutSteps []OptOutFigures
	// Splits is each Split of the version read: its paths' figures over that version's Enrollments,
	// each path against the first (ADR 0192).
	Splits []SplitFigures
}

// WorkspaceResultFigures is one Result of the Workspace's list over the Automation's messages, and
// over those of each Channel that has sent.
type WorkspaceResultFigures struct {
	workspaceresults.AutomationFigure

	Channels []ChannelResultFigure
}

// ChannelResultFigure is a Result's figure over one Channel's messages.
type ChannelResultFigure struct {
	workspaceresults.Figure

	Channel channels.Channel
}

// SetFieldFigures is what one Set field step did, over every version that had it: the Enrollments
// it wrote for (Done), and those it skipped (SkippedTotal), by reason.
type SetFieldFigures struct {
	StepID       automationstep.ID
	Done         int
	SkippedTotal int
	Skipped      SetFieldSkipped
}

// SetFieldSkipped counts a Set field step's skips by reason.
type SetFieldSkipped struct {
	NoProperty, TypeMismatch, NoField int
}

// NotifyFigures is what one Notify step did, over every version that had it: the Enrollments whose
// Notice it queued (Done), and those it skipped (SkippedTotal), by reason.
type NotifyFigures struct {
	StepID       automationstep.ID
	Done         int
	SkippedTotal int
	Skipped      NotifySkipped
}

// NotifySkipped counts a Notify step's skips by reason.
type NotifySkipped struct {
	NoMembers, NotifyCap, NoSystemSender, RenderFailed int
}

// OptOutFigures is what one Record opt-out step did, over every version that had it: the Enrollments
// whose Contact it opted out or found opted out already (Done), and those it skipped
// (SkippedTotal), by reason.
type OptOutFigures struct {
	StepID       automationstep.ID
	Done         int
	SkippedTotal int
	Skipped      OptOutSkipped
}

// OptOutSkipped counts a Record opt-out step's skips by reason.
type OptOutSkipped struct {
	NoDestination int
}

// EnrollFigures is what one Enroll step did, over every version that had it: the Enrollments it
// made (Done), and the entries it skipped (SkippedTotal), by reason.
type EnrollFigures struct {
	StepID       automationstep.ID
	Done         int
	SkippedTotal int
	Skipped      EnrollSkipped
}

// EnrollSkipped counts an Enroll step's skipped entries by reason: the entry checks', and
// InactiveTarget and DateTrigger, which no check judged.
type EnrollSkipped struct {
	NoEnrollmentKey, Cycle, ActiveEnrollment, Once, Cooldown, EnrollmentCeiling, InactiveTarget, DateTrigger int
}

// WaitUntilFigures is how many Enrollments went on at once from one Wait until on a date, over
// every version that had it, by why: its moment had passed, the Contact held no date, or the
// moment lay more than 366 days ahead.
type WaitUntilFigures struct {
	StepID                    automationstep.ID
	Past, NoDate, BeyondBound int
}

// PathFigures is how many Enrollments took one path of a fork, over every version of the
// Automation that had it, and how many of them reached the goal.
type PathFigures struct {
	StepID, PathID           automationstep.ID
	Enrollments, GoalReached int
}

// StepFigures is what one send Step sent and skipped over every version of the Automation that had
// it: a skip moves the Enrollment on (ADR 0081), so the report shows each Step's skips, by their
// Skipped reason, and the active Enrollments whose send there waits now, by the cause of its latest
// Deferral (ADR 0178). Both name every reason and cause of the closed lists. SingleZone counts the
// sent messages a Sending window judged by a single zone (ADR 0134). RevenuePerRecipient is the
// revenue credited to clicks of the Step's messages over its tracked messages (ADR 0191). Clicked
// is the tracked messages a person clicked (a message counts once, however often), and
// WorkspaceResults each Result after a click of the Step's messages (ADR 0404): both over the same
// tracked messages.
type StepFigures struct {
	Figures             ChannelFigures
	StepID              automationstep.ID
	Sent, Skipped       int
	Unconfirmed         int
	SkippedByReason     []closedset.Count[skipreason.Reason]
	WaitingByCause      []closedset.Count[deferralcause.Cause]
	SingleZone          int
	RevenuePerRecipient orders.PerRecipient
	Clicked             int
	WorkspaceResults    []workspaceresults.ResultFigure
}

// VersionStepFigures is StepFigures for one send Step of one version; Version is the version's
// number. Spread is what a comparison of a Split's paths reads of the Step beside its Clicked and
// RevenuePerRecipient (ADR 0192), over the same tracked messages.
type VersionStepFigures struct {
	StepFigures

	Version int
	// Spread is the credited Orders of the Step's RevenuePerRecipient and the spread of its
	// per-message revenue.
	Spread orders.Spread
}

// ReportInput is what a report is read for: the period of its Results and the version number whose
// Splits it reads, nil for the live one.
type ReportInput struct {
	Period  reportday.Period
	Version *int
}

// Reports reads the delivery, enrollment and revenue figures of an Automation.
type Reports struct {
	clicks   *linkclick.Module
	revenues *orders.Revenues
	credits  *workspaceresults.Module
	bus      *events.Bus
	now      func() time.Time
}

// ReportSources are the modules a report reads what other modules own from.
type ReportSources struct {
	Clicks   *linkclick.Module
	Revenues *orders.Revenues
	Results  *workspaceresults.Module
}

func NewReports(from ReportSources, bus *events.Bus, now func() time.Time) *Reports {
	return &Reports{clicks: from.Clicks, revenues: from.Revenues, credits: from.Results, bus: bus, now: now}
}

// ReportOf counts human and machine `email.opened` Events separately and counts the human click Events
// (message.clicked) that carry the Automation, and the clicks by link, and reads its Results
// over the period in names. Its Splits are read on the version number in names, the live one when
// it names none.
func (m *Reports) ReportOf(ctx context.Context, s *scoped.Scoped, id int64, in ReportInput) (Report, error) {
	var report Report
	err := m.bus.WithinSnapshotTx(ctx, s, func(ts *scoped.Scoped) error {
		var err error
		report, err = m.reportOf(ctx, ts, id, in)
		return err
	})
	return report, err
}

func (m *Reports) reportOf(ctx context.Context, s *scoped.Scoped, id int64, in ReportInput) (Report, error) {
	a, err := getAutomation(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	period, err := m.periodOf(ctx, s, in.Period)
	if err != nil {
		return Report{}, err
	}
	links, err := m.clicks.ByLink(ctx, s, linkclick.Between{}, event.AutomationID(id))
	if err != nil {
		return Report{}, err
	}
	channelFigures, byOrigin, err := channelFiguresOf(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	earned, err := m.revenues.CreditedToAutomation(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	tracked, err := trackedOf(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	results, err := m.resultsOf(ctx, s, id, period)
	if err != nil {
		return Report{}, err
	}
	sent, err := sentByStep(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	for origin, figures := range byOrigin {
		key := origin.versionStep
		if key.VersionID == 0 || key.StepID == (automationstep.ID{}) {
			continue
		}
		countsOf(sent, key).deliveryEngagement = figures
	}
	if err := waitingByStep(ctx, s, id, sent); err != nil {
		return Report{}, err
	}
	taken, err := pathsTaken(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	// Read after the figures above, so it holds every version they name.
	versions, err := s.AutomationVersion().Query().
		Where(automationversion.AutomationID(id)).
		Order(ent.Asc(automationversion.FieldVersion)).
		All(ctx)
	if err != nil {
		return Report{}, err
	}
	report := Report{
		Channels: channelFigures, Links: links, Revenue: earned.Figures.Of(id), Results: results,
		RevenuePerRecipient: earned.Figures.PerRecipient(tracked.All(), id),
		Paths:               pathFiguresOf(versions, taken),
	}
	credits, err := m.credits.AutomationCredits(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	report.GoalResultID = goalResult(a, credits)
	byChannel := stepFiguresOf(versions, sent, stepSources{tracked: tracked, earned: earned, credits: credits}, &report)
	report.WorkspaceResults = workspaceResultsOf(credits, tracked, byChannel, channelFigures)
	resultEvents, err := m.credits.Events(ctx, s)
	if err != nil {
		return Report{}, err
	}
	if report.Splits, err = (splitReport{reports: m, steps: report.VersionSteps, taken: taken, results: resultEvents}).splitsOf(ctx, s, a, versions, in.Version); err != nil {
		return Report{}, err
	}
	if report.WaitUntilSteps, err = wentOnByStep(ctx, s, id, period); err != nil {
		return Report{}, err
	}
	if err := effectsByStep(ctx, s, id, period, versions, &report); err != nil {
		return Report{}, err
	}
	return report, nil
}

// goalResult is the Result that has the matcher of the goal of the Automation's live version, else
// of its draft.
func goalResult(a *ent.Automation, credits workspaceresults.AutomationCredits) *int64 {
	live, draft := versioneddefinition.LiveAndDraft(a)
	version := cmp.Or(live, draft)
	if version == nil || version.Goal == nil {
		return nil
	}
	return credits.WithMatcher(*version.Goal)
}

// workspaceResultsOf is the report's figure of each Result over every message, and over the messages
// of each Channel that has sent, whose Steps byChannel names.
func workspaceResultsOf(credits workspaceresults.AutomationCredits, tracked trackedSends, byChannel map[channels.Channel][]automationstep.VersionStep, sending []ChannelFigures) []WorkspaceResultFigures {
	out := lo.Map(credits.All(tracked.All().Messages), func(f workspaceresults.AutomationFigure, _ int) WorkspaceResultFigures {
		return WorkspaceResultFigures{AutomationFigure: f, Channels: make([]ChannelResultFigure, 0, len(sending))}
	})
	for _, channel := range sending {
		steps := byChannel[channel.Channel]
		for i, f := range credits.Over(tracked.Of(steps...).Messages, steps...) {
			out[i].Channels = append(out[i].Channels, ChannelResultFigure{Channel: channel.Channel, Figure: f.Figure})
		}
	}
	return out
}

// A Step ID can be reused for a different kind in another version. Classify
// records on the version the Enrollment ran before summing like effects.
type effectStep struct {
	id   automationstep.ID
	kind automationstep.Kind
}

// effectKinds are the kinds of Steps whose effect effectsByStep counts.
var effectKinds = []automationstep.Kind{automationstep.KindEnroll, automationstep.KindSetField, automationstep.KindNotify, automationstep.KindOptOut}

// stepOutcome is what the Enrollments that left a Step did there: how many did it (Done), and how
// many skipped it, by the reason its record keeps.
type stepOutcome struct {
	done    int
	skipped map[automationstep.SkipReason]int
}

// outcomesByStep counts, for each of the Steps, the Enrollments that left it in the window w, as
// their Step records say: done, or skipped with the reason of the one skip_reason column, each
// counted on the moment the Enrollment left the Step. A record with another outcome (a path taken)
// counts for neither.
func outcomesByStep(ctx context.Context, s *scoped.Scoped, id int64, w reportday.Window, steps map[automationstep.VersionStep]automationstep.Kind) (map[effectStep]*stepOutcome, error) {
	var rows []struct {
		VersionID int64                      `sql:"version_id"`
		StepID    automationstep.ID          `sql:"step_id"`
		Outcome   automationstep.Outcome     `sql:"outcome"`
		Reason    *automationstep.SkipReason `sql:"skip_reason"`
		N         int                        `sql:"n"`
	}
	ids := lo.Uniq(lo.Map(lo.Keys(steps), func(k automationstep.VersionStep, _ int) automationstep.ID { return k.StepID }))
	err := s.AutomationStepRecord().Query().
		Where(
			automationsteprecord.StepIDIn(ids...),
			automationsteprecord.OutcomeIn(automationstep.OutcomeDone, automationstep.OutcomeSkipped),
			automationsteprecord.LeftAtGTE(w.Since), automationsteprecord.LeftAtLT(w.Until),
		).
		Modify(func(sel *sql.Selector) {
			run := joinRunsOf(sel, id)
			sel.Select(sql.As(run.C(automationrun.FieldVersionID), "version_id"),
				sql.As(sel.C(automationsteprecord.FieldStepID), "step_id"),
				sql.As(sel.C(automationsteprecord.FieldOutcome), "outcome"),
				sql.As(sel.C(automationsteprecord.FieldSkipReason), "skip_reason"),
				sql.As(sql.Count("*"), "n"),
			).GroupBy(run.C(automationrun.FieldVersionID), sel.C(automationsteprecord.FieldStepID), sel.C(automationsteprecord.FieldOutcome), sel.C(automationsteprecord.FieldSkipReason))
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := map[effectStep]*stepOutcome{}
	for _, r := range rows {
		kind, ok := steps[automationstep.VersionStep{VersionID: r.VersionID, StepID: r.StepID}]
		if !ok {
			continue
		}
		key := effectStep{id: r.StepID, kind: kind}
		o, ok := out[key]
		if !ok {
			o = &stepOutcome{skipped: map[automationstep.SkipReason]int{}}
			out[key] = o
		}
		switch r.Outcome {
		case automationstep.OutcomeDone:
			o.done += r.N
		case automationstep.OutcomeSkipped:
			o.skipped[lo.FromPtr(r.Reason)] += r.N
		case automationstep.OutcomePath:
			// a fork's record: no effect Step takes it
		}
	}
	return out, nil
}

// skippedTotal is how many Enrollments skipped the Step, by any reason.
func (o *stepOutcome) skippedTotal() int {
	return lo.Sum(lo.Values(o.skipped))
}

// effectsByStep sets the report's EnrollSteps, SetFieldSteps, NotifySteps and OptOutSteps: what the
// Automation's Steps of those kinds did (ADR 0125), by Step id and, for a skip, its reason, as their
// Step records say, within the window w. The Steps are those any of the versions holds.
func effectsByStep(ctx context.Context, s *scoped.Scoped, id int64, w reportday.Window, versions []*ent.AutomationVersion, report *Report) error {
	report.EnrollSteps, report.SetFieldSteps = []EnrollFigures{}, []SetFieldFigures{}
	report.NotifySteps, report.OptOutSteps = []NotifyFigures{}, []OptOutFigures{}
	kindOf := map[automationstep.VersionStep]automationstep.Kind{}
	for _, v := range versions {
		for _, st := range automationstep.All(v.Steps) {
			if slices.Contains(effectKinds, st.Kind()) {
				kindOf[automationstep.VersionStep{VersionID: v.ID, StepID: st.ID}] = st.Kind()
			}
		}
	}
	if len(kindOf) == 0 {
		return nil
	}
	outcomes, err := outcomesByStep(ctx, s, id, w, kindOf)
	if err != nil {
		return err
	}
	steps := slices.SortedFunc(maps.Keys(outcomes), func(a, b effectStep) int { return a.id.Compare(b.id) })
	for _, step := range steps {
		o := outcomes[step]
		switch step.kind {
		case automationstep.KindEnroll:
			report.EnrollSteps = append(report.EnrollSteps, EnrollFigures{StepID: step.id, Done: o.done, SkippedTotal: o.skippedTotal(), Skipped: enrollSkipped(o.skipped)})
		case automationstep.KindSetField:
			report.SetFieldSteps = append(report.SetFieldSteps, SetFieldFigures{StepID: step.id, Done: o.done, SkippedTotal: o.skippedTotal(), Skipped: setFieldSkipped(o.skipped)})
		case automationstep.KindNotify:
			report.NotifySteps = append(report.NotifySteps, NotifyFigures{StepID: step.id, Done: o.done, SkippedTotal: o.skippedTotal(), Skipped: notifySkipped(o.skipped)})
		case automationstep.KindOptOut:
			report.OptOutSteps = append(report.OptOutSteps, OptOutFigures{StepID: step.id, Done: o.done, SkippedTotal: o.skippedTotal(), Skipped: optOutSkipped(o.skipped)})
		case automationstep.KindEmail, automationstep.KindTelegram, automationstep.KindSMS, automationstep.KindWhatsApp, automationstep.KindWait, automationstep.KindWaitUntil,
			automationstep.KindApplyTag, automationstep.KindRemoveTag, automationstep.KindHTTP, automationstep.KindEnd, automationstep.KindBranch,
			automationstep.KindSplit, automationstep.KindWaitForEvent:
			// Only the effectKinds are counted above.
		}
	}
	return nil
}

// optOutSkipped is a Record opt-out step's skips by reason: the Contact had no Destination on its
// Channel. A reason it never records counts for none.
func optOutSkipped(by map[automationstep.SkipReason]int) OptOutSkipped {
	return OptOutSkipped{NoDestination: by[automationstep.SkipNoDestination]}
}

// enrollSkipped is an Enroll step's skips by reason; a reason it never records counts for none.
func enrollSkipped(by map[automationstep.SkipReason]int) EnrollSkipped {
	var out EnrollSkipped
	for reason, n := range by {
		switch reason {
		case automationstep.SkipNoEnrollmentKey:
			out.NoEnrollmentKey += n
		case automationstep.SkipCycle:
			out.Cycle += n
		case automationstep.SkipActiveEnrollment:
			out.ActiveEnrollment += n
		case automationstep.SkipOnce:
			out.Once += n
		case automationstep.SkipCooldown:
			out.Cooldown += n
		case automationstep.SkipEnrollmentCeiling:
			out.EnrollmentCeiling += n
		case automationstep.SkipInactiveTarget:
			out.InactiveTarget += n
		case automationstep.SkipDateTrigger:
			out.DateTrigger += n
		case automationstep.SkipSuppressed, automationstep.SkipUnsubscribedEverything, automationstep.SkipUnsubscribedSource,
			automationstep.SkipControlGroup, automationstep.SkipNoConfirmation, automationstep.SkipAddressNotVerified, automationstep.SkipNoDestination,
			automationstep.SkipContactErased, automationstep.SkipNoLocalTime, automationstep.SkipFrequencyCap,
			automationstep.SkipNoProperty, automationstep.SkipTypeMismatch, automationstep.SkipNoField,
			automationstep.SkipNoMembers, automationstep.SkipNoSystemSender, automationstep.SkipNotifyCap, automationstep.SkipRenderFailed,
			automationstep.SkipMissed, automationstep.SkipSendLocked:
			// a send's, a Set field's or a Notify's reason, or an occurrence's, which no Enroll step records
		}
	}
	return out
}

// setFieldSkipped is a Set field step's skips by reason; a reason it never records counts for none.
func setFieldSkipped(by map[automationstep.SkipReason]int) SetFieldSkipped {
	var out SetFieldSkipped
	for reason, n := range by {
		switch reason {
		case automationstep.SkipNoProperty:
			out.NoProperty += n
		case automationstep.SkipTypeMismatch:
			out.TypeMismatch += n
		case automationstep.SkipNoField:
			out.NoField += n
		case automationstep.SkipSuppressed, automationstep.SkipUnsubscribedEverything, automationstep.SkipUnsubscribedSource,
			automationstep.SkipControlGroup, automationstep.SkipNoConfirmation, automationstep.SkipAddressNotVerified, automationstep.SkipNoDestination,
			automationstep.SkipContactErased, automationstep.SkipNoLocalTime, automationstep.SkipFrequencyCap,
			automationstep.SkipNoEnrollmentKey, automationstep.SkipCycle, automationstep.SkipActiveEnrollment, automationstep.SkipOnce,
			automationstep.SkipCooldown, automationstep.SkipEnrollmentCeiling, automationstep.SkipInactiveTarget, automationstep.SkipDateTrigger, automationstep.SkipMissed, automationstep.SkipSendLocked,
			automationstep.SkipNoMembers, automationstep.SkipNoSystemSender, automationstep.SkipNotifyCap, automationstep.SkipRenderFailed:
			// a send's, an Enroll step's or a Notify's reason, which no Set field step records
		}
	}
	return out
}

// notifySkipped is a Notify step's skips by reason; a reason it never records counts for none.
func notifySkipped(by map[automationstep.SkipReason]int) NotifySkipped {
	var out NotifySkipped
	for reason, n := range by {
		switch reason {
		case automationstep.SkipNoMembers:
			out.NoMembers += n
		case automationstep.SkipNotifyCap:
			out.NotifyCap += n
		case automationstep.SkipNoSystemSender:
			out.NoSystemSender += n
		case automationstep.SkipRenderFailed:
			out.RenderFailed += n
		case automationstep.SkipSuppressed, automationstep.SkipUnsubscribedEverything, automationstep.SkipUnsubscribedSource,
			automationstep.SkipControlGroup, automationstep.SkipNoConfirmation, automationstep.SkipAddressNotVerified, automationstep.SkipNoDestination,
			automationstep.SkipContactErased, automationstep.SkipNoLocalTime, automationstep.SkipFrequencyCap,
			automationstep.SkipNoEnrollmentKey, automationstep.SkipCycle, automationstep.SkipActiveEnrollment, automationstep.SkipOnce,
			automationstep.SkipCooldown, automationstep.SkipEnrollmentCeiling, automationstep.SkipInactiveTarget, automationstep.SkipDateTrigger, automationstep.SkipMissed, automationstep.SkipSendLocked,
			automationstep.SkipNoProperty, automationstep.SkipTypeMismatch, automationstep.SkipNoField:
			// a send's, an Enroll step's or a Set field's reason, which no Notify step records
		}
	}
	return out
}

// wentOnByStep counts the Automation's Enrollments that went on at once from a Wait until (ADR
// 0126), by its Step id and why, as their Step records say: each counted on the moment it left the
// Step, within the window w. A record left by an end of the Enrollment before its job ran has no
// outcome and is not counted: the Enrollment never went on.
func wentOnByStep(ctx context.Context, s *scoped.Scoped, id int64, w reportday.Window) ([]WaitUntilFigures, error) {
	var rows []struct {
		StepID automationstep.ID     `sql:"step_id"`
		WentOn automationstep.WentOn `sql:"went_on"`
		N      int                   `sql:"n"`
	}
	err := s.AutomationStepRecord().Query().
		Where(
			automationsteprecord.WentOnNotNil(),
			automationsteprecord.OutcomeEQ(automationstep.OutcomeDone),
			automationsteprecord.LeftAtGTE(w.Since), automationsteprecord.LeftAtLT(w.Until),
		).
		Modify(func(sel *sql.Selector) {
			joinRunsOf(sel, id)
			sel.Select(
				sql.As(sel.C(automationsteprecord.FieldStepID), "step_id"),
				sql.As(sel.C(automationsteprecord.FieldWentOn), "went_on"),
				sql.As(sql.Count("*"), "n"),
			).GroupBy(sel.C(automationsteprecord.FieldStepID), sel.C(automationsteprecord.FieldWentOn))
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	figures := []WaitUntilFigures{}
	at := map[automationstep.ID]int{}
	for _, r := range rows {
		i, ok := at[r.StepID]
		if !ok {
			i = len(figures)
			at[r.StepID] = i
			figures = append(figures, WaitUntilFigures{StepID: r.StepID})
		}
		switch r.WentOn {
		case automationstep.WentOnPast:
			figures[i].Past += r.N
		case automationstep.WentOnNoDate:
			figures[i].NoDate += r.N
		case automationstep.WentOnBeyondBound:
			figures[i].BeyondBound += r.N
		}
	}
	slices.SortFunc(figures, func(a, b WaitUntilFigures) int { return a.StepID.Compare(b.StepID) })
	return figures, nil
}

// sentSkipped is what a send Step sent and skipped, its skips by reason, the active Enrollments
// whose send waits there now by cause, and the sent messages a Sending window judged by a single
// zone.
type sentSkipped struct {
	deliveryEngagement                     ChannelFigures
	sent, skipped, unconfirmed, singleZone int
	skippedBy                              map[skipreason.Reason]int
	waiting                                map[deferralcause.Cause]int
}

// add adds counts for the same Channel.
func (c *sentSkipped) add(o *sentSkipped) {
	if c.deliveryEngagement.Channel == "" {
		c.deliveryEngagement.Channel = o.deliveryEngagement.Channel
	}
	c.deliveryEngagement.add(o.deliveryEngagement)
	c.sent += o.sent
	c.skipped += o.skipped
	c.unconfirmed += o.unconfirmed
	c.singleZone += o.singleZone
	for r, n := range o.skippedBy {
		c.skip(r, n)
	}
	for cause, n := range o.waiting {
		c.wait(cause, n)
	}
}

// figures is c as the figures of the send Step stepID, naming every reason and cause.
func (c *sentSkipped) figures(stepID automationstep.ID) StepFigures {
	return StepFigures{
		StepID: stepID, Figures: c.deliveryEngagement, Sent: c.sent, Unconfirmed: c.unconfirmed, Skipped: c.skipped, SingleZone: c.singleZone,
		SkippedByReason: closedset.Counts(skipreason.All(), c.skippedBy), WaitingByCause: closedset.Counts(deferralcause.All(), c.waiting),
	}
}

// skip counts n sends Skipped for the reason r.
func (c *sentSkipped) skip(r skipreason.Reason, n int) {
	if c.skippedBy == nil {
		c.skippedBy = map[skipreason.Reason]int{}
	}
	c.skippedBy[r] += n
}

// wait counts n Enrollments waiting for the cause.
func (c *sentSkipped) wait(cause deferralcause.Cause, n int) {
	if c.waiting == nil {
		c.waiting = map[deferralcause.Cause]int{}
	}
	c.waiting[cause] += n
}

// countsOf is the counts of the Step in sent, added at zero when it has none yet.
func countsOf(sent map[automationstep.VersionStep]*sentSkipped, k automationstep.VersionStep) *sentSkipped {
	c := sent[k]
	if c == nil {
		c = &sentSkipped{}
		sent[k] = c
	}
	return c
}

// sentByStep counts the Automation's sent and skipped Outbound messages by the version and the
// Step id that sent them, on every Channel, the skipped ones by their Skipped reason too.
func sentByStep(ctx context.Context, s *scoped.Scoped, id int64) (map[automationstep.VersionStep]*sentSkipped, error) {
	var rows []struct {
		Channel       channels.Channel    `json:"channel"`
		VersionID     int64               `json:"automation_version_id"`
		StepID        automationstep.ID   `json:"automation_step_id"`
		DeliveryState deliverystate.State `json:"delivery_state"`
		Reason        *skipreason.Reason  `json:"skipped_reason"`
		Count         int                 `json:"count"`
		Single        int                 `json:"single_zone"`
	}
	err := s.OutboundMessage().Query().
		Where(
			outboundmessage.AutomationID(id),
			outboundmessage.AutomationVersionIDNotNil(), outboundmessage.AutomationStepIDNotNil(),
			outboundmessage.DeliveryStateIn(handedover.With(deliverystate.Skipped)...),
		).
		GroupBy(outboundmessage.FieldChannel, outboundmessage.FieldAutomationVersionID, outboundmessage.FieldAutomationStepID, outboundmessage.FieldDeliveryState, outboundmessage.FieldSkippedReason).
		Aggregate(ent.Count(), aggregates.CountEQ(outboundmessage.FieldWindowZones, string(zonejudgment.OneZone), "single_zone")).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	sent := map[automationstep.VersionStep]*sentSkipped{}
	for _, r := range rows {
		c := countsOf(sent, automationstep.VersionStep{VersionID: r.VersionID, StepID: r.StepID})
		c.deliveryEngagement.Channel = r.Channel
		switch r.DeliveryState {
		case deliverystate.Sent:
			c.sent += r.Count
			c.singleZone += r.Single
		case deliverystate.Unconfirmed:
			c.unconfirmed += r.Count
		case deliverystate.Skipped:
			c.skipped += r.Count
			// The outcome check sets a reason on every skipped message.
			c.skip(lo.FromPtr(r.Reason), r.Count)
		case deliverystate.Pending, deliverystate.Failed:
			// The read matches neither.
		}
	}
	return sent, nil
}

// waitingByStep counts into sent the Automation's active Enrollments whose send waits now (ADR
// 0178), by the version and the Step id they stand on and the cause of the latest Deferral there:
// the move off the Step and the end of the Enrollment clear it.
func waitingByStep(ctx context.Context, s *scoped.Scoped, id int64, sent map[automationstep.VersionStep]*sentSkipped) error {
	var rows []struct {
		VersionID int64               `json:"version_id"`
		StepID    automationstep.ID   `json:"current_step_id"`
		Cause     deferralcause.Cause `json:"deferral_cause"`
		Count     int                 `json:"count"`
	}
	err := s.AutomationRun().Query().
		Where(
			automationrun.AutomationID(id),
			automationrun.ProgressStateEQ(runstate.ProgressStateActive),
			automationrun.DeferralCauseNotNil(),
			automationrun.CurrentStepIDNotNil(),
		).
		GroupBy(automationrun.FieldVersionID, automationrun.FieldCurrentStepID, automationrun.FieldDeferralCause).
		Aggregate(ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return err
	}
	for _, r := range rows {
		countsOf(sent, automationstep.VersionStep{VersionID: r.VersionID, StepID: r.StepID}).wait(r.Cause, r.Count)
	}
	return nil
}

// stepFiguresOf sets the report's Steps and VersionSteps from what each version's send Steps
// sent and earned: per version in version order, then each Step's place in its version, a Step the
// version no longer holds after the ones it does; and summed by Step id and Channel, in the order
// of the newest version that had each Step on that Channel.
//
// A Step's Revenue per recipient (ADR 0191) is keyed as its figures are (ADR 0122): what the Orders
// module counts of the credits that name the Step's version and id (earned.Steps), over the tracked
// messages the Step sent in that version (tracked). Each total includes the Step's versions
// on its Channel, and so do its clicked messages and its Results. It returns the version Steps of
// each Channel.
func stepFiguresOf(versions []*ent.AutomationVersion, sent map[automationstep.VersionStep]*sentSkipped, from stepSources, report *Report) map[channels.Channel][]automationstep.VersionStep {
	tracked, earned := from.tracked, from.earned
	byChannel := map[channels.Channel][]automationstep.VersionStep{}
	// Each version's send Steps, in their place in it.
	byVersion := make([][]automationstep.VersionStep, 0, len(versions))
	report.VersionSteps = []VersionStepFigures{}
	for _, v := range versions {
		place := map[automationstep.ID]int{}
		for pos, st := range automationstep.All(v.Steps) {
			place[st.ID] = pos
			key := automationstep.VersionStep{VersionID: v.ID, StepID: st.ID}
			if counts := sent[key]; counts != nil && counts.deliveryEngagement.Channel == "" {
				counts.deliveryEngagement.Channel, _ = st.Kind().Channel()
			}
		}
		keys := lo.Filter(lo.Keys(sent), func(k automationstep.VersionStep, _ int) bool { return k.VersionID == v.ID })
		slices.SortFunc(keys, func(a, b automationstep.VersionStep) int {
			return cmp.Or(cmp.Compare(placeOf(place, a.StepID), placeOf(place, b.StepID)), a.StepID.Compare(b.StepID))
		})
		byVersion = append(byVersion, keys)
		for _, k := range keys {
			figures := sent[k].figures(k.StepID)
			figures.RevenuePerRecipient = earned.Steps.PerRecipient(tracked.Of(k), k)
			figures.Clicked = tracked.clicked[k]
			figures.WorkspaceResults = from.credits.Over(tracked.Of(k).Messages, k)
			byChannel[figures.Figures.Channel] = append(byChannel[figures.Figures.Channel], k)
			report.VersionSteps = append(report.VersionSteps, VersionStepFigures{
				Version: v.Version, StepFigures: figures, Spread: earned.Spreads[k],
			})
		}
	}
	type channelStep struct {
		stepID  automationstep.ID
		channel channels.Channel
	}
	var order []channelStep
	sums := map[channelStep]*sentSkipped{}
	versionsOf := map[channelStep][]automationstep.VersionStep{}
	for _, keys := range slices.Backward(byVersion) {
		for _, k := range keys {
			counts := sent[k]
			key := channelStep{stepID: k.StepID, channel: counts.deliveryEngagement.Channel}
			sum, ok := sums[key]
			if !ok {
				sum = &sentSkipped{}
				sums[key] = sum
				order = append(order, key)
			}
			sum.add(counts)
			versionsOf[key] = append(versionsOf[key], k)
		}
	}
	report.Steps = lo.Map(order, func(key channelStep, _ int) StepFigures {
		figures := sums[key].figures(key.stepID)
		versions := versionsOf[key]
		figures.RevenuePerRecipient = earned.Steps.PerRecipient(tracked.Of(versions...), versions...)
		figures.Clicked = lo.SumBy(versions, func(k automationstep.VersionStep) int { return tracked.clicked[k] })
		figures.WorkspaceResults = from.credits.Over(tracked.Of(versions...).Messages, versions...)
		return figures
	})
	return byChannel
}

// stepSources is what a Step's figures read beside what it sent.
type stepSources struct {
	tracked trackedSends
	earned  orders.AutomationRevenue
	credits workspaceresults.AutomationCredits
}

// placeOf is the Step's place in a version, after every Step it holds when it holds none of that
// id.
func placeOf(place map[automationstep.ID]int, stepID automationstep.ID) int {
	if pos, ok := place[stepID]; ok {
		return pos
	}
	return len(place)
}

// versionPath names a path of a fork of one version: the version's row id, the fork's Step id and
// the path's id.
type versionPath struct {
	versionID      int64
	stepID, pathID automationstep.ID
}

// tookAndGoal is how many Enrollments took a path and how many of them reached the goal.
type tookAndGoal struct{ took, goal int }

// pathsTaken counts the Automation's Enrollments by the version they began on and each path a
// fork sent them down, as their Step records say (ADR 0124), and those of them that reached the
// goal.
func pathsTaken(ctx context.Context, s *scoped.Scoped, id int64) (map[versionPath]tookAndGoal, error) {
	var rows []struct {
		VersionID     int64                  `sql:"version_id"`
		StepID        automationstep.ID      `sql:"step_id"`
		PathID        automationstep.ID      `sql:"path_id"`
		ProgressState runstate.ProgressState `sql:"progress_state"`
		N             int                    `sql:"n"`
	}
	err := s.AutomationStepRecord().Query().
		Where(automationsteprecord.OutcomeEQ(automationstep.OutcomePath)).
		Modify(func(sel *sql.Selector) {
			run := joinRunsOf(sel, id)
			sel.Select(
				sql.As(run.C(automationrun.FieldVersionID), "version_id"),
				sql.As(sel.C(automationsteprecord.FieldStepID), "step_id"),
				sql.As(sel.C(automationsteprecord.FieldPathID), "path_id"),
				sql.As(run.C(automationrun.FieldProgressState), "progress_state"),
				sql.As(sql.Count("*"), "n"),
			).GroupBy(
				run.C(automationrun.FieldVersionID), sel.C(automationsteprecord.FieldStepID),
				sel.C(automationsteprecord.FieldPathID), run.C(automationrun.FieldProgressState),
			)
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	taken := map[versionPath]tookAndGoal{}
	for _, r := range rows {
		k := versionPath{versionID: r.VersionID, stepID: r.StepID, pathID: r.PathID}
		c := taken[k]
		c.took += r.N
		if r.ProgressState == runstate.ProgressStateGoalReached {
			c.goal += r.N
		}
		taken[k] = c
	}
	return taken, nil
}

// pathFiguresOf sums what each path's Enrollments did by the fork's Step id and the path's id, in
// the order of the newest version that had each path: the fork's place there, then the path's
// place in the fork, a path the version no longer holds after the ones it does.
func pathFiguresOf(versions []*ent.AutomationVersion, taken map[versionPath]tookAndGoal) []PathFigures {
	figures := []PathFigures{}
	sums := map[forkPath]int{}
	for _, v := range slices.Backward(versions) {
		place := pathPlaces(v.Steps)
		var own []versionPath
		for k := range taken {
			if k.versionID == v.ID {
				own = append(own, k)
			}
		}
		slices.SortFunc(own, func(a, b versionPath) int {
			return cmp.Or(
				cmp.Compare(placeOfPath(place, a), placeOfPath(place, b)),
				a.stepID.Compare(b.stepID), a.pathID.Compare(b.pathID),
			)
		})
		for _, k := range own {
			fp := forkPath{stepID: k.stepID, pathID: k.pathID}
			i, ok := sums[fp]
			if !ok {
				i = len(figures)
				sums[fp] = i
				figures = append(figures, PathFigures{StepID: k.stepID, PathID: k.pathID})
			}
			figures[i].Enrollments += taken[k].took
			figures[i].GoalReached += taken[k].goal
		}
	}
	return figures
}

// forkPath names a path of a fork, the same in every version that has it.
type forkPath struct{ stepID, pathID automationstep.ID }

// pathPlaces is the place of each path of each fork of the root path: the forks in pre-order and,
// within a fork, its paths in order.
func pathPlaces(root automationstep.Path) map[forkPath]int {
	place := map[forkPath]int{}
	for _, st := range automationstep.All(root) {
		for _, p := range automationstep.Forks(st) {
			place[forkPath{stepID: st.ID, pathID: p.ID}] = len(place)
		}
	}
	return place
}

// placeOfPath is the path's place in a version, after every path it holds when it holds none of
// that fork and id.
func placeOfPath(place map[forkPath]int, k versionPath) int {
	if pos, ok := place[forkPath{stepID: k.stepID, pathID: k.pathID}]; ok {
		return pos
	}
	return len(place)
}

// joinRunsOf joins the step records sel reads to their runs, keeps the records of the Automation
// id and returns the runs' table. The run's foreign key is composite: joined on both columns, the
// runs stay in the scope's Workspace and the read takes the runs' Workspace and Automation index.
func joinRunsOf(sel *sql.Selector, id int64) *sql.SelectTable {
	run := sql.Table(automationrun.Table)
	sel.Join(run).OnP(sql.And(
		sql.ColumnsEQ(sel.C(automationsteprecord.FieldWorkspaceID), run.C(automationrun.FieldWorkspaceID)),
		sql.ColumnsEQ(sel.C(automationsteprecord.FieldRunID), run.C(automationrun.FieldID)),
	))
	sel.Where(sql.EQ(run.C(automationrun.FieldAutomationID), id))
	return run
}
