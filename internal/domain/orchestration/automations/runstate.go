package automations

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

	"github.com/qmuntal/stateless"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The Enrollment's lifecycle (ADR 0046): it starts `active` and leaves it exactly once, for
// `completed`, `failed`, `exited` or `goal_reached`; all four are final. Every move is a compare-and-swap
// from `active`, so whichever writer reaches the row first decides a race, and a late step
// cannot overwrite an exit (the move reports lifecycle.ErrInvalidTransition instead).
type trigger string

const (
	triggerComplete trigger = "complete"
	triggerFail     trigger = "fail"
	triggerExit     trigger = "exit"
	// triggerReachGoal ends the Enrollment when its version's goal event is recorded (#751).
	triggerReachGoal trigger = "reach_goal"
)

// failure is what an Enrollment keeps of the step that failed it. The zero value records
// nothing beyond the `failed` status.
type failure struct {
	Kind    runstate.FailureKind
	Status  int
	Excerpt string
}

// failureKindOf is the stored failure kind of a delivery error's kind: a run stores the webhook
// delivery's kinds as it gets them.
func failureKindOf(k webhookerror.Kind) runstate.FailureKind {
	switch k {
	case webhookerror.Timeout:
		return runstate.FailureKindTimeout
	case webhookerror.BlockedAddress:
		return runstate.FailureKindBlockedAddress
	case webhookerror.HTTPStatus:
		return runstate.FailureKindHTTPStatus
	case webhookerror.DNS:
		return runstate.FailureKindDNS
	case webhookerror.ConnectionRefused:
		return runstate.FailureKindConnectionRefused
	case webhookerror.ConnectionReset:
		return runstate.FailureKindConnectionReset
	case webhookerror.TLS:
		return runstate.FailureKindTLS
	case webhookerror.Protocol:
		return runstate.FailureKindProtocol
	case webhookerror.Network:
		return runstate.FailureKindNetwork
	case webhookerror.Expired:
		// Only a kept Webhook delivery expires: an HTTP step has none.
	}
	panic("automations: unknown delivery error kind " + string(k))
}

// failureOfDelivery is the record of a call to a third party that failed: the kind of the
// delivery error, with the answer's status and excerpt where the receiver gave one. An error that
// is not a delivery error is a network failure.
func failureOfDelivery(sendErr error) failure {
	delivery := webhook.AsDeliveryError(sendErr)
	f := failure{Kind: failureKindOf(delivery.Kind), Excerpt: delivery.Excerpt}
	if delivery.Kind == webhookerror.HTTPStatus {
		f.Status = delivery.Status
	}
	return f
}

// machine is the Enrollment's table over its stored status. A move out of `active` ends it at
// endedAt; extra adds fields to the write.
func machine(s *scoped.Scoped, runID int64, endedAt time.Time, extra func(*scoped.AutomationRunScopedUpdate)) *stateless.StateMachine {
	return machineOf(s, automationrun.ID(runID), func(ctx context.Context) (runstate.ProgressState, error) {
		run, err := s.AutomationRun().Query().Where(automationrun.ID(runID)).Select(automationrun.FieldProgressState).Only(ctx)
		if err != nil {
			return "", err
		}
		return run.ProgressState, nil
	}, endedAt, extra)
}

// machineOf is the table over the Enrollments which selects, which read says stand in one state: one
// Enrollment (machine) or a set the caller holds locked and knows to be active (deactivateRuns), whose move
// is one conditional update. The one place the state column is written, whatever the number of
// Enrollments, so a set ends as one does.
func machineOf(s *scoped.Scoped, which predicate.AutomationRun, read func(context.Context) (runstate.ProgressState, error), endedAt time.Time, extra func(*scoped.AutomationRunScopedUpdate)) *stateless.StateMachine {
	m := lifecycle.New(lifecycle.Storage[runstate.ProgressState]{
		Read: read,
		Write: func(ctx context.Context, from, to runstate.ProgressState) (bool, error) {
			// Every state but `active` is final, so this write is the Enrollment's one move out of
			// it, and the moment it ended is stamped with it.
			u := s.AutomationRun().Update().
				Where(which, automationrun.ProgressStateEQ(from)).
				SetProgressState(to).
				SetEndedAt(endedAt).
				ClearResumeAt().
				ClearDeferredSince().
				ClearDeferralCause().
				ClearQueueAt()
			if extra != nil {
				extra(u)
			}
			n, err := u.Save(ctx)
			return n > 0, err
		},
	})
	return permitted(m)
}

// ends is the state each trigger moves an active Enrollment to.
var ends = map[trigger]runstate.ProgressState{
	triggerComplete:  runstate.ProgressStateCompleted,
	triggerFail:      runstate.ProgressStateFailed,
	triggerExit:      runstate.ProgressStateExited,
	triggerReachGoal: runstate.ProgressStateGoalReached,
}

// permitted configures m with the Enrollment's table: `active` moves to each end (ends), and every
// other state is final.
func permitted(m *stateless.StateMachine) *stateless.StateMachine {
	active := m.Configure(runstate.ProgressStateActive)
	for t, to := range ends {
		active.Permit(t, to)
	}
	return m
}

// endingEvents is the System event each end of an Enrollment records (#897). A `failed` Enrollment
// also records its terminal outcome.
var endingEvents = map[trigger]string{
	triggerComplete:  systemevent.AutomationCompleted,
	triggerExit:      systemevent.AutomationExited,
	triggerFail:      systemevent.AutomationFailed,
	triggerReachGoal: systemevent.AutomationGoalReached,
}

type runTransition struct {
	runID   int64
	trigger trigger
}

// move fires t on one Enrollment, making the move out of `active` a conditional update that
// ends it at endedAt: the time of the Event that decided the end when an Event did (an exit or
// goal Event), else the caller's clock. The end is recorded as its System event through bus, in
// the transaction of the move, so it is published iff this writer made the move.
func (t runTransition) move(ctx context.Context, s *scoped.Scoped, bus *events.Bus, endedAt time.Time, extra func(*scoped.AutomationRunScopedUpdate)) error {
	end, err := moved(ctx, s, t.runID, t.trigger, endedAt, extra)
	if err != nil {
		return err
	}
	return bus.PublishIn(events.PassingThrough(ctx, end.Passing...), s, end.Event)
}

// moved fires t on one Enrollment as move does, and returns the System event that records the
// end. The caller publishes it in the transaction of the move, in
// the Enrollment's chain (ADR 0127) besides what its context's chain passed through (the Event that
// ended the Enrollment, say).
// An end other than a completion leaves the Step the Enrollment stood on (leaveOnEnd), and every end
// clears the Events its Wait for event Steps and the responses its HTTP steps kept (clearKept).
func moved(ctx context.Context, s *scoped.Scoped, runID int64, t trigger, endedAt time.Time, extra func(*scoped.AutomationRunScopedUpdate)) (events.Publication, error) {
	if err := machine(s, runID, endedAt, extra).FireCtx(ctx, t); err != nil {
		return events.Publication{}, err
	}
	if err := afterEnd(ctx, s, []int64{runID}, t, endedAt); err != nil {
		return events.Publication{}, err
	}
	run, err := s.AutomationRun().Query().Where(automationrun.ID(runID)).WithContact().WithVersion(enrollmentVersion).Only(ctx)
	if err != nil {
		return events.Publication{}, err
	}
	return endEvent(s, endingEvents[t], run), nil
}

// afterEnd is what the end t of the Enrollments runIDs, just moved out of `active` at endedAt,
// leaves behind, the same for one Enrollment and for many (deactivateRuns). Whatever the end, the copies of
// the Events its Wait for event Steps arrived on and the responses its HTTP steps kept go with it
// (ADR 0136, ADR 0161). A completion leaves its last Step with how it did it (completeOn); any
// other end leaves the Step the Enrollment stood on in the same move, with no outcome (ADR 0124).
func afterEnd(ctx context.Context, s *scoped.Scoped, runIDs []int64, t trigger, endedAt time.Time) error {
	if err := clearKept(ctx, s, runIDs); err != nil {
		return err
	}
	if t == triggerComplete {
		return nil
	}
	return leaveOnEnd(ctx, s, runIDs, endedAt)
}

// endEvent is the System event action that records the end of the Enrollment run, whose Contact
// edge is loaded, and the chain it is published in.
func endEvent(s *scoped.Scoped, action string, run *ent.AutomationRun) events.Publication {
	return events.Publication{Event: enrollmentChange(s, action, run), Passing: run.Chain}
}

// deactivateRuns moves the active Enrollments runIDs, whose rows the caller holds locked, to the end t at
// endedAt in a few statements, as moved does for one: one update writes them (machineOf), afterEnd
// clears what they kept, and their System events are published together (Bus.PublishManyIn) in
// the transaction s is bound to. An Enrollment of runIDs that is gone (erased with its Contact) is
// skipped. It returns the Enrollments it ended.
func deactivateRuns(ctx context.Context, s *scoped.Scoped, bus *events.Bus, runIDs []int64, endedAt time.Time) (int, error) {
	t := triggerExit
	to := ends[t]
	active := func(context.Context) (runstate.ProgressState, error) {
		return runstate.ProgressStateActive, nil
	}
	err := machineOf(s, automationrun.IDIn(runIDs...), active, endedAt, endingDetails(runstate.ExitReasonDeactivated, "")).FireCtx(ctx, t)
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return 0, nil // every one of them is gone: erased with its Contact
	}
	if err != nil {
		return 0, err
	}
	// The rows were active and locked, so those that are now in `to` are the ones this moved.
	runs, err := s.AutomationRun().Query().
		Where(automationrun.IDIn(runIDs...), automationrun.ProgressStateEQ(to)).
		Order(ent.Asc(automationrun.FieldID)).
		WithContact().
		WithVersion(enrollmentVersion).
		All(ctx)
	if err != nil || len(runs) == 0 {
		return 0, err
	}
	moved := lo.Map(runs, func(run *ent.AutomationRun, _ int) int64 { return run.ID })
	if err := afterEnd(ctx, s, moved, t, endedAt); err != nil {
		return 0, err
	}
	action := endingEvents[t]
	publications := lo.Map(runs, func(run *ent.AutomationRun, _ int) events.Publication {
		return endEvent(s, action, run)
	})
	return len(runs), bus.PublishManyIn(ctx, s, publications)
}

// publishEnrollment records the System event action of the Enrollment run, whose Contact edge is
// loaded, in the Enrollment's chain (ADR 0127).
func publishEnrollment(ctx context.Context, s *scoped.Scoped, bus *events.Bus, action string, run *ent.AutomationRun) error {
	return bus.PublishIn(events.PassingThrough(ctx, run.Chain...), s, enrollmentChange(s, action, run))
}

// enrollmentChange is the System event action of the Enrollment run, whose Contact edge is loaded.
func enrollmentChange(s *scoped.Scoped, action string, run *ent.AutomationRun) *orchestrationevents.EnrollmentChange {
	var email string
	if c := run.Edges.Contact; c != nil {
		email = lo.FromPtr(c.Email).String()
	}
	change := &orchestrationevents.EnrollmentChange{
		Action: action, WorkspaceID: s.WorkspaceID(), ContactID: run.ContactID, Email: email, AutomationID: run.AutomationID,
		EnrollmentID: strconv.FormatInt(run.ID, 10), AutomationVersion: run.Edges.Version.Version,
	}
	if action != systemevent.AutomationEnrolled {
		change.StepID = run.CurrentStepID
		change.Reason = string(lo.FromPtr(run.ExitReason))
		change.DecidingAction = lo.FromPtr(run.DecidingAction)
		change.FailureKind = string(lo.FromPtr(run.FailureKind))
	}
	return change
}

func enrollmentVersion(q *ent.AutomationVersionQuery) {
	q.Select(automationversion.FieldVersion)
}

func endingDetails(reason runstate.ExitReason, decidingAction string) func(*scoped.AutomationRunScopedUpdate) {
	return func(u *scoped.AutomationRunScopedUpdate) {
		if reason != "" {
			u.SetExitReason(reason)
		}
		if decidingAction != "" {
			u.SetDecidingAction(decidingAction)
		}
	}
}

func eventEndingDetails(t trigger, action string) func(*scoped.AutomationRunScopedUpdate) {
	var reason runstate.ExitReason
	if t == triggerExit {
		reason = runstate.ExitReasonConfigured
	}
	return endingDetails(reason, action)
}

// isActive reports, through the lifecycle table, whether the Enrollment as just loaded can still
// move: a step that finds it exited, completed or failed stops quietly. The table reads the loaded
// row, not the database again: a move that races this check loses its compare-and-swap anyway.
func isActive(ctx context.Context, run *ent.AutomationRun) (bool, error) {
	loaded := func(context.Context) (runstate.ProgressState, error) { return run.ProgressState, nil }
	return permitted(lifecycle.New(lifecycle.Storage[runstate.ProgressState]{Read: loaded})).CanFireCtx(ctx, triggerExit)
}

// stale reports that err means the Enrollment is no longer there to move: another writer
// took it out of `active` (an exit won) or it was erased with its Contact. A step that gets
// it finishes quietly; nil and every other error are not stale.
func stale(err error) bool {
	return errors.Is(err, lifecycle.ErrInvalidTransition) || ent.IsNotFound(err)
}

// advanceRun moves an active Enrollment standing on the Step of the id from to the Step of the id
// to, where it stands as on says. It is a compare-and-swap on `active` and on the
// current Step, so a step cannot overwrite an exit and a job delivered twice cannot move the
// Enrollment twice: lifecycle.ErrInvalidTransition when the Enrollment is no longer active or no
// longer on from.
func advanceRun(ctx context.Context, s *scoped.Scoped, runID int64, from, to automationstep.ID, on footing) error {
	u := s.AutomationRun().Update().
		Where(automationrun.ID(runID), automationrun.ProgressStateEQ(runstate.ProgressStateActive), automationrun.CurrentStepID(from)).
		SetCurrentStepID(to)
	if on.resumeAt != nil {
		u.SetResumeAt(*on.resumeAt)
	} else {
		u.ClearResumeAt()
	}
	if on.turn != nil {
		on.turn.arrive(u)
	} else {
		u.ClearDeferredSince().ClearDeferralCause().ClearQueueAt()
	}
	n, err := u.Save(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return lifecycle.ErrInvalidTransition
	}
	return nil
}

// deferral is the wait of a deferred send at its Step (ADR 0178): since when, why and until when.
type deferral struct {
	since time.Time
	cause deferralcause.Cause
	until time.Time
	// own says the wait is the recipient's own and not one of its account.
	own bool
}

// deferRun records on an active Enrollment standing on the Step of the id step that its send waits,
// as d says: the Step is held until d.until (resume_at). It is a compare-and-swap on `active` and on
// the Step, lifecycle.ErrInvalidTransition when the Enrollment is no longer there. The move off the
// Step clears it (advanceRun, machine). It takes the Enrollment out of the backlog: what follows the
// Deferral (queueAgain) puts it back where it gets no job.
func deferRun(ctx context.Context, s *scoped.Scoped, runID int64, step automationstep.ID, d deferral) error {
	n, err := s.AutomationRun().Update().
		Where(automationrun.ID(runID), automationrun.ProgressStateEQ(runstate.ProgressStateActive), automationrun.CurrentStepID(step)).
		SetDeferredSince(d.since).
		SetDeferralCause(d.cause).
		SetResumeAt(d.until).
		ClearQueueAt().
		Save(ctx)
	if err != nil {
		return err
	}
	if n == 0 {
		return lifecycle.ErrInvalidTransition
	}
	return nil
}

// completeRun ends the Enrollment `completed` at now, the caller's clock, and records
// automation.completed through bus. at is the Step it completes on, the last one it left, or ""
// for an Enrollment of a version of no Steps: the move is a compare-and-swap on that Step too, so
// a job delivered twice completes it once. lifecycle.ErrInvalidTransition when it is no longer
// active (an exit won) or no longer on at, which the step executor treats as a finished step.
func completeRun(ctx context.Context, s *scoped.Scoped, bus *events.Bus, runID int64, at automationstep.ID, now time.Time) error {
	return (runTransition{runID: runID, trigger: triggerComplete}).move(ctx, s, bus, now, func(u *scoped.AutomationRunScopedUpdate) {
		if at.IsZero() {
			u.Where(automationrun.CurrentStepIDIsNil())
			return
		}
		u.Where(automationrun.CurrentStepID(at))
	})
}

// failRun ends the Enrollment `failed` on the Step it stands on and records the safe failure category in
// the same transaction. It is a compare-and-swap on that Step too, so a late failure of a Step never
// ends an Enrollment that moved past it (lifecycle.ErrInvalidTransition).
func failRun(ctx context.Context, s *scoped.Scoped, bus *events.Bus, at runPosition, now time.Time, f failure) error {
	if f.Kind == "" {
		f.Kind = runstate.FailureKindExecution
	}
	return (runTransition{runID: at.runID, trigger: triggerFail}).move(ctx, s, bus, now, func(u *scoped.AutomationRunScopedUpdate) {
		u.Where(automationrun.CurrentStepID(at.step))
		u.SetFailureKind(f.Kind)
		if f.Status != 0 {
			u.SetFailureStatus(f.Status)
		}
		if f.Excerpt != "" {
			u.SetFailureExcerpt(f.Excerpt)
		}
	})
}
