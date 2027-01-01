package automations

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reactions"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/arrival"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationindex"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Enrollment rules (GLOSSARY: Enrollment). A Contact has at most one active Enrollment in an
// Automation, or one per value of the version's Enrollment key (ADR 0165), and whether it is
// enrolled again after one ended is the Entry policy of the version
// it would begin on (ADR 0127): `once` enrolls it at most once, ever, `again` once more after each
// end and the cooldown. The entry checks (entry.go) decide under the Contact's lock and record why
// they refuse. These are package functions rather than Module methods because callers already hold
// the Workspace's scoped client, often bound to a transaction (the unsubscribe path exits inside
// the bus's).
//
// Making an Enrollment and ending Enrollments on an exit or goal Event (endOnEvent) are ordered
// per Contact: both lock the Contact's row first (lockContact) and hold it to the end of their
// transaction. Without it, at READ COMMITTED, an Enrollment written but not yet committed is
// invisible to an exit or goal Event handled meanwhile, and that Event, stored after the
// Enrollment looked for it, would be missed by both: the Enrollment would walk its steps after the
// payment it was waiting for.
//
// Lock order: the Contact, then the Enrollment (contactlock). Every transaction that writes both an
// Enrollment's row and its Contact's row takes the Contact's lock before it touches the
// Enrollment: making one, ending them on an Event, a tag step, whose change of the Contact's Tags
// updates the Contact's row, and an Erasure, which deletes both (#811). Taken the other way round,
// such a transaction and an exit of the same Contact wait for each other and Postgres aborts one of
// them. A move that writes no Contact row (a wait, an email or HTTP step, a completion, a failure)
// takes no Contact lock.
//
// endOnEvent keeps the Contact's lock while it waits for an in-flight send's fence (FenceOn) on an
// Enrollment it ends, so a write of that Contact row (an identify upsert, an /api update) waits up
// to the send's length, which the provider's and the job's timeouts bound. That is deliberate:
// releasing the Contact before the end would reopen the race above (an Enrollment made meanwhile
// missing the Event that ends it), and the send path writes no Contact row, so the wait cannot
// close a cycle Postgres does not see.

// Event is an Event the Automations react to, as its trigger job hands it on (#751, #752): its
// action, the id its row is stored under (events.Envelope.SourceID) and when it occurred.
type Event struct {
	Action     string
	SourceID   string
	OccurredAt time.Time
	// SendLocked marks an Event a write through an Agent connection without mcp:send published
	// (events.Envelope.SendLocked): it ends Enrollments, but enrolls no one (ADR 0132).
	SendLocked bool
	// Chain is the Automations the chain that caused the Event passed through
	// (events.Envelope.Automations, ADR 0127): none of them enrolls the Contact on it (`cycle`).
	Chain []int64
}

// origin is what an Enrollment keeps of the Event it began on: when it occurred (began_at), and its
// action and properties, which every step binds as `event` (#752). An origin with only OccurredAt
// is an Enrollment no Event began: its `event` is empty. Cause names what caused the entry, so that
// one cause enrolls a Contact in an Automation once (ADR 0127). Chain is the Automations the chain
// that caused the entry passed through (ADR 0127): the entry checks skip an entry into one of them
// (`cycle`), and the Enrollment made keeps them with its own. BegunOnSourceID is the source id of
// the stored Event the Enrollment begins on, the trigger's or the one the Rule fired on, empty when
// none is stored: that Event never ends the Enrollment (ADR 0133), and the Enrollment key's value
// is read from it (ADR 0165), into KeyValue once the version the entry is judged on is known (nil
// when the Event lacks the property).
type origin struct {
	TriggerVersionID *int64
	Action           string
	OccurredAt       time.Time
	Properties       map[string]any
	Cause            cause
	Chain            []int64
	BegunOnSourceID  string
	KeyValue         *string
	// BegunOnRunID is the Enrollment whose copied `event` an Enroll step's entry carries (ADR 0125):
	// the Enrollment key's value is read from it, as from the stored Event of any other entry.
	BegunOnRunID int64
}

// originOf is the origin of an Event: its action and occurred_at, and the properties of the row
// stored with its source id, bounded as a Rule sees them (events.BoundedProperties). The row is
// stored before the trigger job is queued (#751); an Event no longer stored (an Erasure removed it)
// gives no properties.
func originOf(ctx context.Context, s *scoped.Scoped, ev Event) (origin, error) {
	o := origin{Action: ev.Action, OccurredAt: ev.OccurredAt, Cause: eventCause(ev.SourceID), Chain: ev.Chain}
	stored, err := storedEvent(ctx, s, ev.SourceID)
	if err != nil || stored == nil {
		return o, err
	}
	properties, err := copiedProperties(ctx, s, stored.ID)
	if err != nil {
		return o, err
	}
	o.Properties, o.BegunOnSourceID = properties, ev.SourceID
	return o, nil
}

// copiedProperties are the properties an Enrollment copies from the stored Event of the id, as its
// `event` or as an `awaited`: bounded as a Rule sees them, every number with the digits it was sent with.
func copiedProperties(ctx context.Context, s *scoped.Scoped, eventID int64) (map[string]any, error) {
	properties, err := events.ExactProperties(ctx, s, eventID)
	if err != nil {
		return nil, fmt.Errorf("read the properties of the event %d: %w", eventID, err)
	}
	return events.BoundedProperties(properties), nil
}

// storedEvent is the Event stored with sourceID, nil when there is none.
func storedEvent(ctx context.Context, s *scoped.Scoped, sourceID string) (*ent.Event, error) {
	stored, err := s.Event().Query().Where(event.SourceID(sourceID)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return stored, err
}

// entered is what an entry made: the Enrollment, by its run id (0 when none was made), the Step
// whose job is to run, and the reason the entry checks skipped the entry (none when they let it
// through).
type entered struct {
	runID int64
	// first is the Step the Enrollment stands on when a step is to run (nil when none is), due when
	// it is a wait.
	first   *automationstep.Step
	due     *time.Time
	skipped automationstep.SkipReason
}

// enrollmentTargetSkip checks the live target again when a queued Action or Step runs.
func enrollmentTargetSkip(a *ent.Automation) automationstep.SkipReason {
	live := a.LiveVersion()
	if !active(a) || live == nil {
		return automationstep.SkipInactiveTarget
	}
	if live.TriggerDate != nil {
		return automationstep.SkipDateTrigger
	}
	return ""
}

// enrollOnRule enrolls the Contact (enroll) for the Firing of a Rule that fired on the Event stored
// with in.SourceID (the Firing's source_id): the Enrollment began when that Event occurred and keeps its
// action and properties, as the Rule's own http Action binds them (#752). When no such Event is
// stored any more (an Erasure removed it), it begins now and its `event` is empty.
// The Rule job reads the Automation before it enrolls, so a Deactivate or an Archive may have
// landed since: under the lock it enrolls nobody and returns ErrInactive unless the Automation is
// still kept and active (ADR 0099). A newly published date Trigger refuses the Firing too (ADR 0126).
func (m *StepExecution) enrollOnRule(ctx context.Context, s *scoped.Scoped, in EnrollOnRuleInput, now time.Time) (entered, error) {
	automationID, contactID := in.AutomationID, in.ContactID
	fired, err := storedEvent(ctx, s, in.SourceID)
	if err != nil {
		return entered{}, err
	}
	o := origin{OccurredAt: now, Cause: firingCause(in.FiringID), Chain: in.Chain}
	if fired != nil {
		o.Action, o.OccurredAt, o.BegunOnSourceID = fired.Action, fired.OccurredAt, in.SourceID
		if o.Properties, err = copiedProperties(ctx, s, fired.ID); err != nil {
			return entered{}, err
		}
	}
	return (entryAttempt{steps: m, automationID: automationID, contactID: contactID}).enroll(ctx, s, o, func(a *ent.Automation, _ *ent.Contact, _ *origin) (bool, error) {
		reason := enrollmentTargetSkip(a)
		if reason == automationstep.SkipDateTrigger {
			return false, ErrDateTriggerEnrolledInto
		}
		if reason == automationstep.SkipInactiveTarget {
			return false, ErrInactive
		}
		return true, nil
	})
}

// enrollOnTrigger enrolls the Contact (enroll) for the Event of the origin (originOf): the
// Enrollment began when it occurred (#751) and keeps its action and properties (#752). The trigger
// consumer picks the Automations before it enrolls, so a Publish that moved the Trigger, a
// Deactivate or an Archive may have landed since: under the lock it enrolls nobody (no run id) unless
// the Automation is still kept, active and its live version's Trigger matches the Event, its
// action and its filter (matchesEvent): a filter miss is the first entry check, no entry and no
// skipped entry (ADR 0133).
func (m *StepExecution) enrollOnTrigger(ctx context.Context, s *scoped.Scoped, automationID, contactID int64, o origin) (entered, error) {
	return (entryAttempt{steps: m, automationID: automationID, contactID: contactID}).enroll(ctx, s, o, func(a *ent.Automation, _ *ent.Contact, _ *origin) (bool, error) {
		live := a.LiveVersion()
		if !active(a) || live == nil || live.TriggerAction != o.Action {
			return false, nil
		}
		// The first entry check: an Event its filter misses is no entry, and nothing is recorded.
		starts, err := startsFrom(ctx, s, []eventmatcher.Matcher{eventMatcherOf(live)}, o.Action, sourceOf(o.Cause), contactID)
		if err != nil {
			return false, err
		}
		return starts[0], nil
	})
}

// active is whether the Automation is kept and active, so it may enroll anybody.
func active(a *ent.Automation) bool {
	return a.ArchivedAt == nil && a.ActivityState == definitionstate.ActivityStateActive
}

// The unique constraints of the Automation's tables (ADR 0106): no client can break them.
var _ = db.Declare(
	db.Fault(automationindex.ActiveEnrollment,
		"an Enrollment is made under the Contact's lock once the entry checks found none of the Contact's active in the Automation"),
	db.Fault("automation_runs_workspace_automation_contact_ordinal",
		"an Enrollment's ordinal is the next after the Contact's Enrollments in the Automation, read under the Contact's lock"),
	db.Fault("automation_versions_workspace_id_automation_id_version",
		"a version's number is the next after the newest, read under the Workspace lock (versioneddefinition)"),
	db.Fault("automation_versions_one_live",
		"a version goes live only in the move fenced by the owner's revision, which supersedes the live one first (versioneddefinition)"),
	db.Fault("automation_versions_one_draft",
		"a draft is made only when the owner has none, in a move fenced by the owner's revision (versioneddefinition)"),
)

type entryAttempt struct {
	steps        *StepExecution
	automationID int64
	contactID    int64
}

// enroll makes the Enrollment that began on the Event of o when admits, called under the share lock
// with the Automation and its live version and under the Contact's lock with the Contact, accepts
// it (it may set when the entry begins, o.OccurredAt, from what it reads there), and the entry checks let it through
// (judgeEntry), and copies o's action and properties onto it (#752). A live version with an
// Enrollment key reads the key's value from o's stored Event (keyValueOf) before the checks judge
// the entry, and the Enrollment keeps it (ADR 0165). admits answers whether the
// Enrollment is made: a refusal with an error returns that error, one without makes nothing and
// returns none. An entry the checks refuse makes nothing and is recorded as skipped, with its
// reason (entered.skipped). An exit or goal Event of the live version recorded for the Contact since o occurred
// may have been handled before the Enrollment existed, with nothing to end then: the Enrollment is
// made already ended by the first of them (exited or goal_reached, so it counts for the ordinal, the
// cooldown and `once`), and no step is to run. It returns what the entry made: no run id, and
// nothing is made, when the entry is refused or its Event or Firing made an Enrollment already (an
// entry handled again). The Contact's lock is held to the end of the transaction s is
// bound to.
func (entry entryAttempt) enroll(ctx context.Context, s *scoped.Scoped, o origin, admits func(*ent.Automation, *ent.Contact, *origin) (bool, error)) (entered, error) {
	m, automationID, contactID := entry.steps, entry.automationID, entry.contactID
	held, locked, err := m.lockContact(ctx, s, contactID)
	if err != nil {
		return entered{}, err
	}
	if !locked {
		// Another Workspace's Contact is not in this one: the reference check the Create below
		// would make says so, so keep that answer.
		return entered{}, scoped.ErrNotInWorkspace
	}
	a, err := shareLive(ctx, s, automationID)
	if ent.IsNotFound(err) {
		// Another Workspace's Automation is not in this one: the reference check the Create
		// below would make says so, so keep that answer.
		return entered{}, scoped.ErrNotInWorkspace
	}
	if err != nil {
		return entered{}, err
	}
	admitted, err := admits(a.row, held.Contact(), &o)
	if err != nil || !admitted {
		return entered{}, err
	}
	if key := a.row.LiveVersion().EnrollmentKey; key != nil {
		keyValue, err := keyOf(ctx, s, o, *key)
		if err != nil {
			return entered{}, err
		}
		o.KeyValue = keyValue
	}
	judged, err := judgeEntry(ctx, s, a.row.LiveVersion(), contactID, o)
	if err != nil {
		return entered{}, err
	}
	if judged.reason != "" {
		if sourceOf(o.Cause) != "" {
			o.TriggerVersionID = &a.row.LiveVersion().ID
		}
		return entered{skipped: judged.reason}, recordSkip(ctx, s, automationID, contactID, o, judged.reason)
	}
	ending, endedBy, err := endedSince(ctx, s, a.row, contactID, o)
	if err != nil {
		return entered{}, err
	}
	// The Enrollment reaches its first Step as it is made; a wait there is due from now (ADR 0124).
	now := m.now()
	first, stepping := automationstep.First(a.row.LiveVersion().Steps)
	var on automationstep.ID
	var arrived automationstep.Due
	if stepping && endedBy == nil {
		on = first.ID
		arrived, err = arrival.Arrive(first, now, arrival.Facts{
			Contact: func() (automationstep.Contact, error) { return calendarOf(ctx, s, held.Contact()) },
			// An Enrollment that begins has passed no send Step: it was sent no message.
			Message: func() (arrival.Heard, error) { return arrival.Heard{}, nil },
		})
		if err != nil {
			return entered{}, err
		}
	}
	begun, inserted, err := (enrollmentStart{held: held, live: a}).begin(ctx, s, o, judged.ordinal, arrival.DueAt(arrived), on)
	if err != nil || !inserted {
		return entered{}, err
	}
	runID := begun.ID
	// The Enrollment begins (automation.enrolled) and, made already ended, ends in the same
	// transaction: the Contact entered and left.
	if err := publishEnrollment(ctx, s, m.bus, systemevent.AutomationEnrolled, begun); err != nil {
		return entered{}, err
	}
	if endedBy != nil {
		if endedBy.SendLocked {
			ctx = events.SendLocked(ctx)
		}
		if err := (runTransition{runID: runID, trigger: ending}).move(ctx, s, m.bus, endedBy.OccurredAt, eventEndingDetails(ending, endedBy.Action)); err != nil {
			return entered{}, err
		}
		return entered{runID: runID}, nil
	}
	if !stepping {
		// A version of no Steps has nothing to run: the Enrollment completes as it begins.
		if err := completeRun(ctx, s, m.bus, runID, automationstep.ID{}, now); err != nil {
			return entered{}, err
		}
		return entered{runID: runID}, nil
	}
	if err := reach(ctx, s, runID, first.ID, now, arrived); err != nil {
		return entered{}, err
	}
	return entered{runID: runID, first: first, due: begun.ResumeAt}, nil
}

// enrollmentEvents shares the Contact lock and the Firing source lookup between queued
// evaluations and mandatory enrollment reactions in the publishing transaction.
type enrollmentEvents struct {
	bus     *events.Bus
	locks   *contactlock.Module
	firings *rules.Firings
}

func newEnrollmentEvents(bus *events.Bus) enrollmentEvents {
	return enrollmentEvents{bus: bus, locks: contactlock.New(), firings: rules.NewFirings()}
}

// lockContact locks the Contact's row to the end of the transaction s is bound to (contactlock):
// the one point that orders the making of the Contact's Enrollments against the exit and goal
// Events that end them, and against a tag step's change of its Tags. It comes before any write of
// an Enrollment in the transaction (the lock order above). false when the Contact is not in the
// Workspace.
func (m enrollmentEvents) lockContact(ctx context.Context, s *scoped.Scoped, contactID int64) (contactlock.Locked, bool, error) {
	held, err := m.locks.Lock(ctx, s, contactID)
	if ent.IsNotFound(err) {
		return contactlock.Locked{}, false, nil
	}
	return held, err == nil, err
}

// liveShared stands for an Automation share-locked to the end of the transaction with its live
// version read under the lock (shareLive, ADR 0108): a Publish, which locks the row exclusively,
// either finished before the version was read or waits for the Enrollment begun on it. Only
// shareLive makes one, and begin takes it.
type liveShared struct {
	row *ent.Automation
}

// shareLive share-locks the Automation row, archived or not, and reads its live version under the
// lock, so the Enrollment never begins on a version that is no longer live. ErrNoVersion when the
// Automation has none; an ent not-found error when it is not in the Workspace.
func shareLive(ctx context.Context, s *scoped.Scoped, automationID int64) (liveShared, error) {
	a, err := s.Automation().QueryWithArchived().Where(automation.ID(automationID)).WithLiveVersion().ForShare().Only(ctx)
	if err != nil {
		return liveShared{}, err
	}
	// The Enrollment begins on the Automation's live version and stays on it (ADR 0049, ADR 0065).
	if a.LiveVersion() == nil {
		return liveShared{}, ErrNoVersion
	}
	return liveShared{row: a}, nil
}

type enrollmentStart struct {
	held contactlock.Locked
	live liveShared
}

// begin writes the Enrollment of the Contact held in the Automation a, on a's live version, both
// locked to the end of the transaction (ADR 0099, ADR 0108), numbered ordinal among the Contact's
// Enrollments in the Automation, standing on the Step on, that version's first (zero for an
// Enrollment to stand on none) and parked there until due when that Step is a wait, keeping the
// chain of o with a's own Automation (ADR 0127). One cause enrolls a Contact in an Automation once (cause.insertRun): an
// Enrollment it made already is the answer, and nothing is written (inserted false). The run it
// returns is what it wrote, with the Contact edge held: the Enrollment's id, Automation, Contact,
// chain, first Step and due moment, not read back, so a field the database fills is not on it.
func (start enrollmentStart) begin(ctx context.Context, s *scoped.Scoped, o origin, ordinal int, due *time.Time, on automationstep.ID) (begun *ent.AutomationRun, inserted bool, err error) {
	a, held := start.live, start.held
	begun = &ent.AutomationRun{
		AutomationID: a.row.ID, ContactID: held.Contact().ID, Chain: events.AutomationSet(o.Chain, a.row.ID), ResumeAt: due,
		Edges: ent.AutomationRunEdges{Contact: held.Contact(), Version: a.row.LiveVersion()},
	}
	create := s.AutomationRun().Create().
		SetAutomationID(begun.AutomationID).
		SetVersionID(a.row.LiveVersion().ID).
		SetContactID(begun.ContactID).
		SetOrdinal(ordinal).
		SetProgressState(runstate.ProgressStateActive).
		SetBeganAt(o.OccurredAt).
		SetChain(begun.Chain).
		SetNillableKeyValue(o.KeyValue).
		SetNillableResumeAt(due)
	if !on.IsZero() {
		begun.CurrentStepID = &on
		create.SetCurrentStepID(on)
	}
	if o.Action != "" {
		create.SetEventAction(o.Action)
	}
	if len(o.Properties) > 0 {
		create.SetEventProperties(o.Properties)
	}
	begun.ID, err = o.Cause.insertRun(ctx, create)
	inserted, err = db.Inserted(err)
	return begun, inserted, err
}

// endedSince is the end the first exit or goal Event of the version recorded for the Contact since
// the Event of o occurred makes, and when that Event occurred, if there is one (ADR 0133): an Event
// of an exit's or the goal's action whose properties pass its filter, run in Postgres. The Event
// the Enrollment begins on (o.BegunOnSourceID: its Trigger's, or the one its Rule fired on) never
// ends it, and a keyed Enrollment ends only on an
// Event carrying none of the key or o's value (ofKey, ADR 0165). Like the trigger consumer it
// leaves out loaded history and a machine open or click (ADR 0053); an exit and the goal at the
// same moment are taken in the order they were recorded, and the Event found ends the Enrollment as
// endingOf says.
func endedSince(ctx context.Context, s *scoped.Scoped, a *ent.Automation, contactID int64, o origin) (trigger, *ent.Event, error) {
	v := a.LiveVersion()
	exits, goal := ExitsOf(v), v.Goal
	ending, err := exitPredicates(s.WorkspaceID(), exits, a)
	if err != nil {
		return "", nil, err
	}
	if goal != nil {
		if goal.Selection().Check(systemevent.UseGoal) == nil {
			p, err := condition.EventMatching(s.WorkspaceID(), *goal)
			if err != nil {
				return "", nil, err
			}
			ending = append(ending, p)
		}
	}
	if len(ending) == 0 {
		return "", nil, nil
	}
	where := []predicate.Event{
		event.ContactID(contactID),
		event.Or(ending...),
		event.OccurredAtGTE(o.OccurredAt),
		reactions.LiveOccurrence(),
	}
	if o.BegunOnSourceID != "" {
		where = append(where, event.Or(event.SourceIDIsNil(), event.SourceIDNEQ(o.BegunOnSourceID)))
	}
	if key := v.EnrollmentKey; key != nil && o.KeyValue != nil {
		where = append(where, ofKey(*key, *o.KeyValue))
	}
	first, err := firstSatisfying(ctx, s, where)
	if err != nil || first == nil {
		return "", nil, err
	}
	t, ends, err := (endingMatch{version: v, automation: a, action: first.Action, row: event.ID(first.ID)}).endingOf(ctx, s, false)
	if err != nil || !ends {
		return "", nil, err
	}
	return t, first, nil
}

// Exit ends the Contact's active Enrollments in the Automation at the Instance clock's now (status
// exited, no pending resume), and records each end as its System event in the bus transaction s is
// bound to (events.ErrNotInBusTx for a scope bound to none). It reports whether an active
// Enrollment was ended; the finished ones are left alone, and so is one another writer moved first.
// An Enrollment that begins after it is not exited (ADR 0081, ADR 0127).
func (m *Module) Exit(ctx context.Context, s *scoped.Scoped, automationID, contactID int64) (bool, error) {
	return m.exit(ctx, s, automationID, contactID, runstate.ExitReasonDirect, "")
}

// ExitOnTelegramLink stops the Enrollments covered by an Automation-scoped Telegram unsubscribe.
func (m *Module) ExitOnTelegramLink(ctx context.Context, s *scoped.Scoped, automationID, contactID int64) (bool, error) {
	return m.exit(ctx, s, automationID, contactID, runstate.ExitReasonTelegramLink, systemevent.TelegramUnsubscribed)
}

func (m *Module) exit(ctx context.Context, s *scoped.Scoped, automationID, contactID int64, reason runstate.ExitReason, action string) (bool, error) {
	runIDs, err := s.AutomationRun().Query().
		Where(
			automationrun.AutomationID(automationID),
			automationrun.ContactID(contactID),
			automationrun.ProgressStateEQ(runstate.ProgressStateActive),
		).
		Order(ent.Asc(automationrun.FieldID)).
		IDs(ctx)
	if err != nil {
		return false, err
	}
	exited := false
	for _, runID := range runIDs {
		err := m.exitRun(ctx, s, runID, reason, action)
		if errors.Is(err, lifecycle.ErrInvalidTransition) {
			continue // another writer moved it out of active first
		}
		if err != nil {
			return false, err
		}
		exited = true
	}
	return exited, nil
}

// endBatch bounds the Enrollments endActive ends in one round of statements, so the parameters of
// a statement and the events published at once stay bounded however many Enrollments the
// Automation has.
const endBatch = 1000

// endActive ends every active Enrollment of the Automation at now, as an exit does (deactivateRuns: move
// to exited, its System event published in the transaction s is bound to), and counts those it
// ended: one another writer moved out of `active` first is left to that writer, and one erased with
// its Contact meanwhile is skipped. It works in batches (endBatch) of statements over sets, not of
// statements for each Enrollment, and locks each batch's rows first, in id order. Deactivate calls
// it after its own lock and write of the Automation's row, which hold the row to the end of the
// transaction: an Enrollment made meanwhile holds the share lock (shareLive), so the write waits
// for it and finds it here, and one made later finds the Automation inactive. It takes no Contact
// lock, since the Automation's row comes before the Enrollments' rows here and a Contact's lock
// before the Automation's in enroll.
func endActive(ctx context.Context, s *scoped.Scoped, bus *events.Bus, automationID int64, now time.Time) (int, error) {
	ended := 0
	for {
		runIDs, err := s.AutomationRun().Query().
			Where(automationrun.AutomationID(automationID), automationrun.ProgressStateEQ(runstate.ProgressStateActive)).
			Order(ent.Asc(automationrun.FieldID)).
			Limit(endBatch).
			ForUpdate(func(o *sql.LockOptions) { o.Strength = sql.LockNoKeyUpdate }).
			IDs(ctx)
		if err != nil || len(runIDs) == 0 {
			return ended, err
		}
		n, err := deactivateRuns(ctx, s, bus, runIDs, now)
		if err != nil {
			return 0, err
		}
		ended += n
	}
}

// exitRun ends one Enrollment by run id at now, the caller's clock, and publishes its end with bus
// in the transaction s is bound to (Bus.PublishIn). lifecycle.ErrInvalidTransition when it is no
// longer active.
func (m *Module) exitRun(ctx context.Context, s *scoped.Scoped, runID int64, reason runstate.ExitReason, action string) error {
	end, err := moved(ctx, s, runID, triggerExit, m.now(), endingDetails(reason, action))
	if err != nil {
		return err
	}
	return m.bus.PublishIn(events.PassingThrough(ctx, end.Passing...), s, end.Event)
}

// ScopedEmailExitSubscriber applies configured scoped exits in the transaction that records the
// opt-out, so a queued Step cannot run after the opt-out commits and before the exit is evaluated.
// The consumer still handles other endings, waits and Triggers.
func ScopedEmailExitSubscriber(bus *events.Bus) events.Subscriber {
	react := newEnrollmentEvents(bus)
	return events.Subscriber{
		Wants: func(env events.Envelope, ev events.DomainEvent) bool {
			e, ok := ev.(*contactevents.EmailUnsubscribed)
			return ok && e.ContactID != 0 && !events.IsHistory(env)
		},
		Handle: func(ctx context.Context, s *scoped.Scoped, env events.Envelope, ev events.DomainEvent) error {
			e, _ := ev.(*contactevents.EmailUnsubscribed) // Wants established the type.
			if env.SendLocked {
				ctx = events.SendLocked(ctx)
			}
			in := Event{Action: systemevent.EmailUnsubscribed, SourceID: env.SourceID(), OccurredAt: env.OccurredAt}
			return react.endOnEvent(ctx, s, e.ContactID, in, true)
		},
	}
}

// endOnEvent ends the Contact's active Enrollments that the Event ends (#751, ADR 0133, endingOf):
// one whose version's goal matches it reaches its goal (`goal_reached`), one whose version has an
// exit matching it leaves early (`exited`). Each Enrollment reads the version it stands on, whatever
// the Automation's status or live version now. Only an Event that occurred when the Enrollment began
// (the triggering Event's occurred_at) or later ends it, so loaded history does not end a fresh
// Enrollment, and an Event that came after the trigger but was handled before the Enrollment was
// made still does; the Event that began an Enrollment never ends it. An Enrollment of a keyed
// version ends only on an Event carrying none of the key or its own value (endsKey, ADR 0165), so a
// cancel of order A ends A's series and leaves B's, and a cancel naming no order ends both.
// The version's goal and exits are asked about the Event once, however many Enrollments stand on it.
// It matches by Contact alone, and an Enrollment another writer moved first is left alone; the
// Contact's ended Enrollments, however many, are not read. It locks
// the Contact first, as making an Enrollment does, so s is bound to a transaction: an Enrollment
// being made meanwhile is either committed before the active ones are read, or made after this
// transaction and finds the Event among the stored ones.
func (m enrollmentEvents) endOnEvent(ctx context.Context, s *scoped.Scoped, contactID int64, ev Event, scopedOnly bool) error {
	_, locked, err := m.lockContact(ctx, s, contactID)
	if err != nil || !locked {
		return err // a Contact erased since has no Enrollment left to end
	}
	query := s.AutomationRun().Query().
		Where(automationrun.ContactID(contactID), automationrun.ProgressStateEQ(runstate.ProgressStateActive)).
		// In id order, as every writer of many Enrollments takes them (endActive), so two of them
		// never wait for each other's rows.
		Order(ent.Asc(automationrun.FieldID)).
		// What endingFor reads of the version: its goal, exits and Enrollment key, not its steps.
		WithVersion(func(q *ent.AutomationVersionQuery) {
			q.Select(automationversion.FieldGoal, automationversion.FieldExits, automationversion.FieldEnrollmentKey)
		})
	if ev.Action == systemevent.EmailUnsubscribed {
		query.WithAutomation(func(q *ent.AutomationQuery) { q.Select(automation.FieldID, automation.FieldTopicID) })
	}
	runs, err := query.All(ctx)
	if err != nil {
		return err
	}
	call := endingCall{event: ev, scopedOnly: scopedOnly, verdicts: map[int64]verdict{}, keys: map[string]*string{}}
	for _, run := range runs {
		t, ends, err := m.endingFor(ctx, s, run, call)
		if err != nil {
			return fmt.Errorf("end enrollment %d on event: %w", run.ID, err)
		}
		if !ends {
			continue
		}
		// It ends when the Event that ends it occurred, on the clock its beginning was read on.
		err = (runTransition{runID: run.ID, trigger: t}).move(ctx, s, m.bus, ev.OccurredAt, eventEndingDetails(t, ev.Action))
		if errors.Is(err, lifecycle.ErrInvalidTransition) {
			continue // another writer moved it out of active first
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// endingCall is one Event handled for the Contact's active Enrollments, and what is read once for
// all of them under the Contact's lock: verdicts, what the goal and exits of each version make of
// the Event, and keys, the Event's value of each key name (endsKey).
type endingCall struct {
	event      Event
	scopedOnly bool
	verdicts   map[int64]verdict
	keys       map[string]*string
}

// verdict is what endingOf answered for one version.
type verdict struct {
	trigger trigger
	ends    bool
}

// endingFor is the move the call's Event makes on the active Enrollment run, whose version is
// loaded: none when the Event occurred before the Enrollment began or is the one it began on
// (begunOnSource), else its version's ending (endingOf), on a keyed Enrollment only when the Event
// may act on its key value (endsKey).
func (m enrollmentEvents) endingFor(ctx context.Context, s *scoped.Scoped, run *ent.AutomationRun, call endingCall) (by trigger, ended bool, err error) {
	ev := call.event
	if ev.OccurredAt.Before(run.BeganAt) {
		return "", false, nil
	}
	of, asked := call.verdicts[run.VersionID]
	if !asked {
		row := event.And(event.SourceID(ev.SourceID), event.ContactID(run.ContactID))
		match := endingMatch{version: run.Edges.Version, automation: run.Edges.Automation, action: ev.Action, row: row}
		t, ends, err := match.endingOf(ctx, s, call.scopedOnly)
		if err != nil {
			return "", false, err
		}
		of = verdict{trigger: t, ends: ends}
		call.verdicts[run.VersionID] = of
	}
	if !of.ends {
		return "", false, nil
	}
	if ev.SourceID != "" {
		begunOn, err := m.begunOnSource(ctx, s, run)
		if err != nil || begunOn == ev.SourceID {
			return "", false, err
		}
	}
	ends, err := endsKey(ctx, s, run, ev.SourceID, call.keys)
	if err != nil || !ends {
		return "", false, err
	}
	return of.trigger, true, nil
}

type endingMatch struct {
	version    *ent.AutomationVersion
	automation *ent.Automation
	action     string
	row        predicate.Event
}

// endingOf is the move a stored Event of the action, the one row names, makes on an Enrollment
// standing on the version: its goal when the goal matches it (matchesEvent), else exited when one of
// its exits does, else none. The goal comes first, so an Event matching the goal and an exit reaches
// the goal (ADR 0133): the one place that order is stated, for an Event handled and for one an
// Enrollment finds recorded as it is made (endedSince). Only a live occurrence ends one
// (liveOccurrence), which is asked here, so row need only name the Event.
func (m endingMatch) endingOf(ctx context.Context, s *scoped.Scoped, scopedOnly bool) (trigger, bool, error) {
	if scopedOnly {
		matched, err := m.matchingExit(ctx, s, true)
		if err != nil || !matched {
			return "", false, err
		}
	}
	if m.version.Goal != nil {
		if m.version.Goal.Selection().Check(systemevent.UseGoal) == nil {
			reached, err := matchesEvent(ctx, s, *m.version.Goal, m.action, m.row, reactions.LiveOccurrence())
			if err != nil || reached {
				return triggerReachGoal, reached, err
			}
		}
	}
	if scopedOnly {
		return triggerExit, true, nil // the matching exit admitted this synchronous reaction
	}
	exited, err := m.matchingExit(ctx, s, false)
	return triggerExit, exited, err
}

// matchingExit is whether an exit of the version matches the Event row names, only those covering
// the Automation's email when scopedOnly.
func (m endingMatch) matchingExit(ctx context.Context, s *scoped.Scoped, scopedOnly bool) (bool, error) {
	exits := lo.Filter(ExitsOf(m.version), func(exit eventmatcher.Matcher, _ int) bool {
		return exit.Action == m.action && (!scopedOnly || exit.CoversAutomationEmail)
	})
	preds, err := exitPredicates(s.WorkspaceID(), exits, m.automation)
	if err != nil || len(preds) == 0 {
		return false, err
	}
	return storedMatch(ctx, s, m.row, event.Or(preds...), reactions.LiveOccurrence())
}

// exitPredicates is the predicate of each of the exits a stored Event can end an Enrollment of the
// Automation a by (condition.EventMatching, exitScope): none of an exit that is no exit selection, nor of one
// covering the Automation's email when a is not loaded.
func exitPredicates(workspaceID int64, exits []eventmatcher.Matcher, a *ent.Automation) ([]predicate.Event, error) {
	preds := make([]predicate.Event, 0, len(exits))
	for _, exit := range exits {
		if (exit.CoversAutomationEmail && a == nil) || exit.Selection().Check(systemevent.UseExit) != nil {
			continue
		}
		p, err := condition.EventMatching(workspaceID, exit)
		if err != nil {
			return nil, err
		}
		preds = append(preds, event.And(append(exitScope(exit, a), p)...))
	}
	return preds, nil
}

// exitScope adds the Sending source test for a scoped email opt-out exit. The Automation's
// Topic belongs to the Automation itself, so the check uses its current assignment.
func exitScope(m eventmatcher.Matcher, a *ent.Automation) []predicate.Event {
	if !m.CoversAutomationEmail {
		return nil
	}
	mode := eligibility.AutomationMarketing(a.ID, lo.FromPtr(a.TopicID))
	sources := append(mode.Covering(), sendingsource.Everything())
	return []predicate.Event{events.UnsubscribedFrom(sources...)}
}

// triggeredBy lists the active Automations whose live version's Trigger the Event matches (ADR
// 0065, ADR 0133): the candidates by the action, the hot lookup the action's column serves, then
// every candidate's filter run on the stored Event in one statement (startsFrom).
func triggeredBy(ctx context.Context, s *scoped.Scoped, ev Event, contactID int64) ([]int64, error) {
	candidates, err := s.Automation().Query().
		Where(
			automation.ActivityStateEQ(definitionstate.ActivityStateActive),
			automation.HasLiveVersionWith(automationversion.TriggerAction(ev.Action)),
		).
		// What eventMatcherOf reads of the version: its Trigger, not its steps.
		WithLiveVersion(func(q *ent.AutomationVersionQuery) {
			q.Select(automationversion.FieldTriggerAction, automationversion.FieldTriggerFilter, automationversion.FieldTriggerChannels, automationversion.FieldTriggerChannelSnapshot)
		}).
		All(ctx)
	if err != nil {
		return nil, err
	}
	matchers := lo.Map(candidates, func(a *ent.Automation, _ int) eventmatcher.Matcher { return eventMatcherOf(a.LiveVersion()) })
	starts, err := startsFrom(ctx, s, matchers, ev.Action, ev.SourceID, contactID)
	if err != nil {
		return nil, err
	}
	return lo.FilterMap(candidates, func(a *ent.Automation, i int) (int64, bool) { return a.ID, starts[i] }), nil
}
