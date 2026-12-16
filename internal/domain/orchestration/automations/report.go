package automations

import (
	"cmp"
	"context"
	"slices"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/handedover"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/infra/aggregates"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Report is an Automation's engagement figures and its Results over a period. Every open and
// click is an Event (ADR 0053), so these are repeat counts over the Automation's whole history
// (ADR 0215); the engagement figures are not cut to the period.
type Report struct {
	Opens, MachineOpens, Clicks int
	// Delivered, Bounced and Complained count the Automation's Outbound messages by their
	// delivery result stamp (ADR 0053), never by Events.
	Delivered, Bounced, Complained int
	// Captured counts the messages that went through a sender delivering nowhere outside (a Test
	// inbox): captured, not delivered.
	Captured int
	// Unsubscribed counts the unsubscribes recorded through the Automation on each Channel.
	Unsubscribed Unsubscribed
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
// revenue credited to clicks of the Step's messages over its tracked messages (ADR 0191).
type StepFigures struct {
	StepID              automationstep.ID
	Sent, Skipped       int
	Unconfirmed         int
	SkippedByReason     []closedset.Count[skipreason.Reason]
	WaitingByCause      []closedset.Count[deferralcause.Cause]
	SingleZone          int
	RevenuePerRecipient orders.PerRecipient
}

// Unsubscribed is the opt-outs by a link in a message an Automation sent, on each Channel it sends
// on, over its whole history. It is attribution, as a Broadcast's is: the stamp
// (outbound_messages.unsubscribed_at) is on the anonymous delivery record, so the count survives an
// Erasure, which anonymises the Events. An opt-out of the Automation by hand names no message and
// counts nothing.
type Unsubscribed struct {
	Email, SMS, Telegram int
}

// unsubscribedThrough counts the Automation's messages stamped as answered by an opt-out, by Channel.
func unsubscribedThrough(ctx context.Context, s *ent.Scoped, id int64) (Unsubscribed, error) {
	var rows []struct {
		Channel channels.Channel `json:"channel"`
		Count   int              `json:"count"`
	}
	err := s.OutboundMessage().Query().
		Where(outboundmessage.AutomationID(id), outboundmessage.UnsubscribedAtNotNil()).
		GroupBy(outboundmessage.FieldChannel).Aggregate(ent.Count()).Scan(ctx, &rows)
	if err != nil {
		return Unsubscribed{}, err
	}
	var out Unsubscribed
	for _, row := range rows {
		switch row.Channel {
		case channels.Email:
			out.Email = row.Count
		case channels.SMS:
			out.SMS = row.Count
		case channels.Telegram:
			out.Telegram = row.Count
		}
	}
	return out, nil
}

// VersionStepFigures is StepFigures for one send Step of one version; Version is the version's
// number. Clicked and Spread are what a comparison of a Split's paths reads of the Step beside its
// RevenuePerRecipient (ADR 0192): both over the same tracked messages.
type VersionStepFigures struct {
	StepFigures

	Version int
	// Clicked is the tracked messages a person clicked (a message counts once, however often).
	Clicked int
	// Spread is the credited Orders of the Step's RevenuePerRecipient and the spread of its
	// per-message revenue.
	Spread orders.Spread
}

// ReportInput is what a report is read for: the period of its Results and the version number whose
// Splits it reads, nil for the live one.
type ReportInput struct {
	Period  ReportPeriod
	Version *int
}

// ReportOf counts human and machine `email.opened` Events separately and counts the human click Events
// (`email.clicked`, `telegram.clicked`, `sms.clicked`) that carry the Automation, and the clicks by link, and reads its Results
// over the period in names. Its Splits are read on the version number in names, the live one when
// it names none.
func (m *Module) ReportOf(ctx context.Context, s *ent.Scoped, id int64, in ReportInput) (Report, error) {
	p := in.Period
	a, err := m.Get(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	var opens []struct {
		Machine bool `json:"machine"`
		Count   int  `json:"count"`
	}
	err = s.Event().Query().
		Where(event.ActionEQ(systemevent.EmailOpened), event.AutomationID(id)).
		GroupBy(event.FieldMachine).Aggregate(ent.Count()).Scan(ctx, &opens)
	if err != nil {
		return Report{}, err
	}
	links, err := m.clicks.ByLink(ctx, s, linkclick.Between{}, event.AutomationID(id))
	if err != nil {
		return Report{}, err
	}
	var delivery []struct {
		Delivered  int `json:"delivered"`
		Bounced    int `json:"bounced"`
		Complained int `json:"complained"`
		Captured   int `json:"captured"`
	}
	err = s.OutboundMessage().Query().
		Where(outboundmessage.AutomationID(id)).
		Aggregate(
			aggregates.CountSet(outboundmessage.FieldDeliveredAt, "delivered"),
			aggregates.CountSet(outboundmessage.FieldBouncedAt, "bounced"),
			aggregates.CountSet(outboundmessage.FieldComplainedAt, "complained"),
			aggregates.CountTrue(outboundmessage.FieldCaptured, "captured"),
		).
		Scan(ctx, &delivery)
	if err != nil {
		return Report{}, err
	}
	unsubscribed, err := unsubscribedThrough(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	earned, err := m.revenues.CreditedToAutomation(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	revenue, stepAmounts := earned.Figures, earned.Steps
	tracked, err := trackedOf(ctx, s, []int64{id})
	if err != nil {
		return Report{}, err
	}
	clicked, err := clickedOf(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	results, err := m.resultsOf(ctx, s, id, p)
	if err != nil {
		return Report{}, err
	}
	sent, err := sentByStep(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	if err := waitingByStep(ctx, s, id, sent); err != nil {
		return Report{}, err
	}
	report := Report{
		Clicks: linkclick.Total(links), Links: links, Revenue: revenue.Of(id), Results: results,
		Unsubscribed:        unsubscribed,
		RevenuePerRecipient: revenue.PerRecipient(tracked.Where(sentBy(id)), id),
	}
	for _, row := range opens {
		if row.Machine {
			report.MachineOpens = row.Count
		} else {
			report.Opens = row.Count
		}
	}
	if len(delivery) > 0 {
		report.Delivered, report.Bounced, report.Complained = delivery[0].Delivered, delivery[0].Bounced, delivery[0].Complained
		report.Captured = delivery[0].Captured
	}
	if err := stepFiguresOf(ctx, s, id, sent, tracked, stepAmounts, messageSamples{clicked: clicked, spreads: earned.Spreads}, &report); err != nil {
		return Report{}, err
	}
	taken, err := pathsTaken(ctx, s, id)
	if err != nil {
		return Report{}, err
	}
	if report.Paths, err = pathFiguresOf(ctx, s, id, taken); err != nil {
		return Report{}, err
	}
	if report.Splits, err = m.splitsOf(ctx, s, a, in.Version, report.VersionSteps); err != nil {
		return Report{}, err
	}
	period, err := m.periodOf(ctx, s, p)
	if err != nil {
		return Report{}, err
	}
	if report.WaitUntilSteps, err = wentOnByStep(ctx, s, id, period); err != nil {
		return Report{}, err
	}
	if report.EnrollSteps, err = enrolledByStep(ctx, s, id, period); err != nil {
		return Report{}, err
	}
	if report.SetFieldSteps, report.NotifySteps, report.OptOutSteps, err = effectsByStep(ctx, s, id, period); err != nil {
		return Report{}, err
	}
	return report, nil
}

// stepsOfKinds are the Steps any version of the Automation holds that are of one of the kinds, by id.
func stepsOfKinds(ctx context.Context, s *ent.Scoped, id int64, kinds ...automationstep.Kind) (map[automationstep.ID]automationstep.Kind, error) {
	versions, err := s.AutomationVersion().Query().
		Where(automationversion.AutomationID(id)).
		Select(automationversion.FieldSteps).
		All(ctx)
	if err != nil {
		return nil, err
	}
	found := map[automationstep.ID]automationstep.Kind{}
	for _, v := range versions {
		for _, st := range automationstep.All(v.Steps) {
			if slices.Contains(kinds, st.Kind()) {
				found[st.ID] = st.Kind()
			}
		}
	}
	return found, nil
}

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
func outcomesByStep(ctx context.Context, s *ent.Scoped, id int64, w reportday.Window, steps []automationstep.ID) (map[automationstep.ID]*stepOutcome, error) {
	var rows []struct {
		StepID  automationstep.ID            `sql:"step_id"`
		Outcome automationsteprecord.Outcome `sql:"outcome"`
		Reason  *automationstep.SkipReason   `sql:"skip_reason"`
		N       int                          `sql:"n"`
	}
	err := s.AutomationStepRecord().Query().
		Where(
			automationsteprecord.StepIDIn(steps...),
			automationsteprecord.OutcomeIn(automationsteprecord.OutcomeDone, automationsteprecord.OutcomeSkipped),
			automationsteprecord.LeftAtGTE(w.Since), automationsteprecord.LeftAtLT(w.Until),
		).
		Modify(func(sel *sql.Selector) {
			joinRunsOf(sel, id)
			sel.Select(
				sql.As(sel.C(automationsteprecord.FieldStepID), "step_id"),
				sql.As(sel.C(automationsteprecord.FieldOutcome), "outcome"),
				sql.As(sel.C(automationsteprecord.FieldSkipReason), "skip_reason"),
				sql.As(sql.Count("*"), "n"),
			).GroupBy(sel.C(automationsteprecord.FieldStepID), sel.C(automationsteprecord.FieldOutcome), sel.C(automationsteprecord.FieldSkipReason))
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := map[automationstep.ID]*stepOutcome{}
	for _, r := range rows {
		o, ok := out[r.StepID]
		if !ok {
			o = &stepOutcome{skipped: map[automationstep.SkipReason]int{}}
			out[r.StepID] = o
		}
		switch r.Outcome {
		case automationsteprecord.OutcomeDone:
			o.done += r.N
		case automationsteprecord.OutcomeSkipped:
			o.skipped[lo.FromPtr(r.Reason)] += r.N
		case automationsteprecord.OutcomePath:
			// a fork's record: no effect Step takes it
		}
	}
	return out, nil
}

// skippedTotal is how many Enrollments skipped the Step, by any reason.
func (o *stepOutcome) skippedTotal() int {
	return lo.Sum(lo.Values(o.skipped))
}

// enrolledByStep counts what the Automation's Enroll steps did (ADR 0125), by Step id and, for a
// skip, its reason, as their Step records say, within the window w. The Steps are those any version
// of the Automation holds.
func enrolledByStep(ctx context.Context, s *ent.Scoped, id int64, w reportday.Window) ([]EnrollFigures, error) {
	steps, err := stepsOfKinds(ctx, s, id, automationstep.KindEnroll)
	if err != nil {
		return nil, err
	}
	figures := []EnrollFigures{}
	if len(steps) == 0 {
		return figures, nil
	}
	outcomes, err := outcomesByStep(ctx, s, id, w, lo.Keys(steps))
	if err != nil {
		return nil, err
	}
	for stepID, o := range outcomes {
		figures = append(figures, EnrollFigures{StepID: stepID, Done: o.done, SkippedTotal: o.skippedTotal(), Skipped: enrollSkipped(o.skipped)})
	}
	slices.SortFunc(figures, func(a, b EnrollFigures) int { return a.StepID.Compare(b.StepID) })
	return figures, nil
}

// effectsByStep counts what the Automation's Set field, Notify and Record opt-out steps did (ADR 0125), by Step id
// and, for a skip, its reason, as their Step records say, within the window w. The Steps are those
// any version of the Automation holds.
func effectsByStep(ctx context.Context, s *ent.Scoped, id int64, w reportday.Window) ([]SetFieldFigures, []NotifyFigures, []OptOutFigures, error) {
	kindOf, err := stepsOfKinds(ctx, s, id, automationstep.KindSetField, automationstep.KindNotify, automationstep.KindOptOut)
	if err != nil {
		return nil, nil, nil, err
	}
	setFields, notifies, optOuts := []SetFieldFigures{}, []NotifyFigures{}, []OptOutFigures{}
	if len(kindOf) == 0 {
		return setFields, notifies, optOuts, nil
	}
	outcomes, err := outcomesByStep(ctx, s, id, w, lo.Keys(kindOf))
	if err != nil {
		return nil, nil, nil, err
	}
	for stepID, o := range outcomes {
		switch kindOf[stepID] {
		case automationstep.KindNotify:
			notifies = append(notifies, NotifyFigures{StepID: stepID, Done: o.done, SkippedTotal: o.skippedTotal(), Skipped: notifySkipped(o.skipped)})
		case automationstep.KindOptOut:
			optOuts = append(optOuts, OptOutFigures{StepID: stepID, Done: o.done, SkippedTotal: o.skippedTotal(), Skipped: optOutSkipped(o.skipped)})
		case automationstep.KindSetField:
			setFields = append(setFields, SetFieldFigures{StepID: stepID, Done: o.done, SkippedTotal: o.skippedTotal(), Skipped: setFieldSkipped(o.skipped)})
		case automationstep.KindEmail, automationstep.KindTelegram, automationstep.KindSMS, automationstep.KindWait, automationstep.KindWaitUntil,
			automationstep.KindApplyTag, automationstep.KindRemoveTag, automationstep.KindHTTP, automationstep.KindEnd, automationstep.KindBranch,
			automationstep.KindSplit, automationstep.KindWaitForEvent, automationstep.KindEnroll:
			// Only a Set field and a Notify are asked for (stepsOfKinds).
		}
	}
	slices.SortFunc(setFields, func(a, b SetFieldFigures) int { return a.StepID.Compare(b.StepID) })
	slices.SortFunc(notifies, func(a, b NotifyFigures) int { return a.StepID.Compare(b.StepID) })
	slices.SortFunc(optOuts, func(a, b OptOutFigures) int { return a.StepID.Compare(b.StepID) })
	return setFields, notifies, optOuts, nil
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
			automationstep.SkipControlGroup, automationstep.SkipUnconfirmed, automationstep.SkipNoDestination,
			automationstep.SkipContactErased, automationstep.SkipNoLocalTime, automationstep.SkipFrequencyCap,
			automationstep.SkipNoProperty, automationstep.SkipTypeMismatch, automationstep.SkipNoField,
			automationstep.SkipNoMembers, automationstep.SkipNoSystemSender, automationstep.SkipNotifyCap, automationstep.SkipRenderFailed:
			// a send's, a Set field's or a Notify's reason, which no Enroll step records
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
			automationstep.SkipControlGroup, automationstep.SkipUnconfirmed, automationstep.SkipNoDestination,
			automationstep.SkipContactErased, automationstep.SkipNoLocalTime, automationstep.SkipFrequencyCap,
			automationstep.SkipNoEnrollmentKey, automationstep.SkipCycle, automationstep.SkipActiveEnrollment, automationstep.SkipOnce,
			automationstep.SkipCooldown, automationstep.SkipEnrollmentCeiling, automationstep.SkipInactiveTarget, automationstep.SkipDateTrigger,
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
			automationstep.SkipControlGroup, automationstep.SkipUnconfirmed, automationstep.SkipNoDestination,
			automationstep.SkipContactErased, automationstep.SkipNoLocalTime, automationstep.SkipFrequencyCap,
			automationstep.SkipNoEnrollmentKey, automationstep.SkipCycle, automationstep.SkipActiveEnrollment, automationstep.SkipOnce,
			automationstep.SkipCooldown, automationstep.SkipEnrollmentCeiling, automationstep.SkipInactiveTarget, automationstep.SkipDateTrigger,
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
func wentOnByStep(ctx context.Context, s *ent.Scoped, id int64, w reportday.Window) ([]WaitUntilFigures, error) {
	var rows []struct {
		StepID automationstep.ID     `sql:"step_id"`
		WentOn automationstep.WentOn `sql:"went_on"`
		N      int                   `sql:"n"`
	}
	err := s.AutomationStepRecord().Query().
		Where(
			automationsteprecord.WentOnNotNil(),
			automationsteprecord.OutcomeEQ(automationsteprecord.OutcomeDone),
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
	sent, skipped, unconfirmed, singleZone int
	skippedBy                              map[skipreason.Reason]int
	waiting                                map[deferralcause.Cause]int
}

// add adds o's counts to c's.
func (c *sentSkipped) add(o *sentSkipped) {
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
		StepID: stepID, Sent: c.sent, Unconfirmed: c.unconfirmed, Skipped: c.skipped, SingleZone: c.singleZone,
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
func sentByStep(ctx context.Context, s *ent.Scoped, id int64) (map[automationstep.VersionStep]*sentSkipped, error) {
	var rows []struct {
		VersionID     int64                         `json:"automation_version_id"`
		StepID        automationstep.ID             `json:"automation_step_id"`
		DeliveryState outboundmessage.DeliveryState `json:"delivery_state"`
		Reason        *skipreason.Reason            `json:"skipped_reason"`
		Count         int                           `json:"count"`
		Single        int                           `json:"single_zone"`
	}
	err := s.OutboundMessage().Query().
		Where(
			outboundmessage.AutomationID(id),
			outboundmessage.DeliveryStateIn(handedover.With(outboundmessage.DeliveryStateSkipped)...),
		).
		GroupBy(outboundmessage.FieldAutomationVersionID, outboundmessage.FieldAutomationStepID, outboundmessage.FieldDeliveryState, outboundmessage.FieldSkippedReason).
		Aggregate(ent.Count(), aggregates.CountEQ(outboundmessage.FieldWindowZones, string(outboundmessage.WindowZonesOneZone), "single_zone")).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	sent := map[automationstep.VersionStep]*sentSkipped{}
	for _, r := range rows {
		c := countsOf(sent, automationstep.VersionStep{VersionID: r.VersionID, StepID: r.StepID})
		switch r.DeliveryState {
		case outboundmessage.DeliveryStateSent:
			c.sent += r.Count
			c.singleZone += r.Single
		case outboundmessage.DeliveryStateUnconfirmed:
			c.unconfirmed += r.Count
		case outboundmessage.DeliveryStateSkipped:
			c.skipped += r.Count
			// The outcome check sets a reason on every skipped message.
			c.skip(lo.FromPtr(r.Reason), r.Count)
		case outboundmessage.DeliveryStatePending, outboundmessage.DeliveryStateFailed:
			// The read matches neither.
		}
	}
	return sent, nil
}

// waitingByStep counts into sent the Automation's active Enrollments whose send waits now (ADR
// 0178), by the version and the Step id they stand on and the cause of the latest Deferral there:
// the move off the Step and the end of the Enrollment clear it.
func waitingByStep(ctx context.Context, s *ent.Scoped, id int64, sent map[automationstep.VersionStep]*sentSkipped) error {
	var rows []struct {
		VersionID int64               `json:"version_id"`
		StepID    automationstep.ID   `json:"current_step_id"`
		Cause     deferralcause.Cause `json:"deferral_cause"`
		Count     int                 `json:"count"`
	}
	err := s.AutomationRun().Query().
		Where(
			automationrun.AutomationID(id),
			automationrun.ProgressStateEQ(automationrun.ProgressStateActive),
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
// version no longer holds after the ones it does; and summed by Step id, in the order of the newest
// version that had each Step.
//
// A Step's Revenue per recipient (ADR 0191) is keyed as its figures are (ADR 0122): what the Orders
// module counts of the credits that name the Step's version and id (amounts), over the tracked
// messages the Step sent in that version (tracked). A Step's figure by its id is
// that of every version that had it together.
func stepFiguresOf(ctx context.Context, s *ent.Scoped, id int64, sent map[automationstep.VersionStep]*sentSkipped,
	tracked trackedSends, amounts orders.Amounts[automationstep.VersionStep], samples messageSamples, report *Report,
) error {
	versionIDs := lo.Uniq(lo.Map(lo.Keys(sent), func(k automationstep.VersionStep, _ int) int64 { return k.VersionID }))
	versions, err := s.AutomationVersion().Query().
		Where(automationversion.AutomationID(id), automationversion.IDIn(versionIDs...)).
		Order(ent.Asc(automationversion.FieldVersion)).
		All(ctx)
	if err != nil {
		return err
	}
	// Each version's send Steps, in their place in it.
	byVersion := make([][]automationstep.VersionStep, 0, len(versions))
	report.VersionSteps = []VersionStepFigures{}
	for _, v := range versions {
		place := map[automationstep.ID]int{}
		for pos, st := range automationstep.All(v.Steps) {
			place[st.ID] = pos
		}
		keys := lo.Filter(lo.Keys(sent), func(k automationstep.VersionStep, _ int) bool { return k.VersionID == v.ID })
		slices.SortFunc(keys, func(a, b automationstep.VersionStep) int {
			return cmp.Or(cmp.Compare(placeOf(place, a.StepID), placeOf(place, b.StepID)), a.StepID.Compare(b.StepID))
		})
		byVersion = append(byVersion, keys)
		for _, k := range keys {
			figures := sent[k].figures(k.StepID)
			figures.RevenuePerRecipient = amounts.PerRecipient(tracked.Of(sendersOf(id, k)...), k)
			report.VersionSteps = append(report.VersionSteps, VersionStepFigures{
				Version: v.Version, StepFigures: figures, Clicked: samples.clicked[k], Spread: samples.spreads[k],
			})
		}
	}
	var order []automationstep.ID
	sums := map[automationstep.ID]*sentSkipped{}
	versionsOf := map[automationstep.ID][]automationstep.VersionStep{}
	for _, keys := range slices.Backward(byVersion) {
		for _, k := range keys {
			sum, ok := sums[k.StepID]
			if !ok {
				sum = &sentSkipped{}
				sums[k.StepID] = sum
				order = append(order, k.StepID)
			}
			sum.add(sent[k])
			versionsOf[k.StepID] = append(versionsOf[k.StepID], k)
		}
	}
	report.Steps = lo.Map(order, func(stepID automationstep.ID, _ int) StepFigures {
		figures := sums[stepID].figures(stepID)
		figures.RevenuePerRecipient = amounts.PerRecipient(tracked.Of(sendersOf(id, versionsOf[stepID]...)...), versionsOf[stepID]...)
		return figures
	})
	return nil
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
func pathsTaken(ctx context.Context, s *ent.Scoped, id int64) (map[versionPath]*tookAndGoal, error) {
	var rows []struct {
		VersionID     int64                       `sql:"version_id"`
		StepID        automationstep.ID           `sql:"step_id"`
		PathID        automationstep.ID           `sql:"path_id"`
		ProgressState automationrun.ProgressState `sql:"progress_state"`
		N             int                         `sql:"n"`
	}
	err := s.AutomationStepRecord().Query().
		Where(automationsteprecord.OutcomeEQ(automationsteprecord.OutcomePath)).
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
	taken := map[versionPath]*tookAndGoal{}
	for _, r := range rows {
		k := versionPath{versionID: r.VersionID, stepID: r.StepID, pathID: r.PathID}
		c := taken[k]
		if c == nil {
			c = &tookAndGoal{}
			taken[k] = c
		}
		c.took += r.N
		if r.ProgressState == automationrun.ProgressStateGoalReached {
			c.goal += r.N
		}
	}
	return taken, nil
}

// pathFiguresOf sums what each path's Enrollments did by the fork's Step id and the path's id, in
// the order of the newest version that had each path: the fork's place there, then the path's
// place in the fork, a path the version no longer holds after the ones it does.
func pathFiguresOf(ctx context.Context, s *ent.Scoped, id int64, taken map[versionPath]*tookAndGoal) ([]PathFigures, error) {
	versionIDs := lo.Uniq(lo.Map(lo.Keys(taken), func(k versionPath, _ int) int64 { return k.versionID }))
	versions, err := s.AutomationVersion().Query().
		Where(automationversion.AutomationID(id), automationversion.IDIn(versionIDs...)).
		Order(ent.Desc(automationversion.FieldVersion)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	figures := []PathFigures{}
	sums := map[forkPath]int{}
	for _, v := range versions {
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
	return figures, nil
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
