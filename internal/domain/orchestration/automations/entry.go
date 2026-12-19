package automations

import (
	"context"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/entrypolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationindex"
)

// The entry checks (ADR 0127): before an Enrollment is made, under the Contact's lock it already
// holds, the entry is judged against the Contact's other Enrollments in the Automation, and a
// refused entry is recorded as a skipped entry with the reason of the first check that refused it.
// The checks run in a fixed order:
//
//  1. a Trigger filter miss (no entry at all, nothing recorded);
//  2. no Enrollment key property (`no_enrollment_key`);
//  3. a cycle (`cycle`);
//  4. an Enrollment active at the entry's moment (`active_enrollment`);
//  5. `once`, any earlier Enrollment (`once`);
//  6. the cooldown from the previous Enrollment's beginning (`cooldown`);
//  7. a keyed version's ceiling (`enrollment_ceiling`).
//
// The first is enrollOnTrigger's admission, before the others are judged (matchesEvent);
// entryChecks holds the others, in that order. `once` and the cooldown are the Entry policy of the
// version the Enrollment would begin on: `once` refuses any earlier Enrollment, `again` refuses one
// within the cooldown of another's beginning.
//
// A version with an Enrollment key (ADR 0165) judges each value of it apart: the active
// Enrollment, `once` and the cooldown look only at the Contact's Enrollments of the entry's key
// value, so a second order starts its own series while the same order never starts it again under
// `once`. An entry whose Event lacks the key's property has no value to judge (`no_enrollment_key`),
// and the ceiling bounds all of a keyed version's Contact's Enrollments together, whatever their
// values: a loop through an outside system that mints new keys meets no other check.
//
// A cycle is an entry whose cause already passed through the Automation: the Event, or the Event a
// Rule fired on, names it among the Automations its chain passed through (events.Envelope.Automations),
// so the Automation's own Tag, its own lifecycle Event or B enrolling back into A never enrolls the
// Contact again, however long the chain waited.
//
// The "other" Enrollments leave out the one the entry's own Event or Firing made: an Event handled
// again finds the Enrollment it began, which is no reason to skip it, and the insert's ON CONFLICT
// makes nothing (one Enrollment per Automation and Event, or Firing). An Enrollment made already
// ended, by an exit or goal Event recorded before it, counts like any other, for the checks and for
// the ordinal.

// entryCase is what an entry check judges: the Automation, the Entry policy and cooldown of the
// version the Enrollment would begin on, whether it is keyed and the entry's key value (nil when
// its Event lacks the property, or the version has no key), the Automations its cause's chain
// passed through, the moment the entry would begin (its Event's occurred_at), the Contact's other
// Enrollments in the Automation of the entry's key value (others) and of any (all).
type entryCase struct {
	automationID int64
	policy       entrypolicy.EntryPolicy
	cooldown     time.Duration
	keyed        bool
	keyValue     *string
	chain        []int64
	at           time.Time
	others       []*ent.AutomationRun
	all          []*ent.AutomationRun
}

// The ceiling of a keyed version (ADR 0165): a Contact has at most enrollmentCeiling active
// Enrollments in the Automation, and at most enrollmentCeiling begun within ceilingWindow of the
// entry's moment.
const (
	enrollmentCeiling = 10
	ceilingWindow     = 24 * time.Hour
)

// entryCheck is one entry check: the reason it skips the entry, or false when it lets it through.
type entryCheck func(c entryCase) (automationstep.SkipReason, bool)

// entryChecks are the entry checks built, in the order they run.
var entryChecks = []entryCheck{
	noEnrollmentKey,
	cycle,
	activeEnrollment,
	onceEver,
	cooldown,
	ceiling,
}

// noEnrollmentKey skips an entry into a keyed version whose Event lacks the key's property: it has
// no value to run an Enrollment for.
func noEnrollmentKey(c entryCase) (automationstep.SkipReason, bool) {
	if c.keyed && c.keyValue == nil {
		return automationstep.SkipNoEnrollmentKey, true
	}
	return "", false
}

// cycle skips an entry whose cause's chain already passed through the Automation.
func cycle(c entryCase) (automationstep.SkipReason, bool) {
	if slices.Contains(c.chain, c.automationID) {
		return automationstep.SkipCycle, true
	}
	return "", false
}

// activeEnrollment skips an entry whose moment falls while another Enrollment of the Contact was
// active: begun at that moment or before and not ended by then. It judges the Event's moment, not
// the handling's, so a late or backdated Event does not start a second run of what it happened
// during. An Enrollment still active skips it too, whenever it began: a Contact has at most one
// active Enrollment in an Automation, or one per key value of a keyed version (ADR 0165), so an
// Event older than that Enrollment does not start another beside it. The others it reads are the
// Enrollments of the entry's key value only.
func activeEnrollment(c entryCase) (automationstep.SkipReason, bool) {
	for _, run := range c.others {
		begun := !run.BeganAt.After(c.at)
		ongoing := run.EndedAt == nil || c.at.Before(*run.EndedAt)
		if run.ProgressState == runstate.ProgressStateActive || begun && ongoing {
			return automationstep.SkipActiveEnrollment, true
		}
	}
	return "", false
}

// onceEver skips, under the `once` Entry policy, an entry of a Contact that had any other
// Enrollment in the Automation.
func onceEver(c entryCase) (automationstep.SkipReason, bool) {
	if c.policy == entrypolicy.EntryPolicyOnce && len(c.others) > 0 {
		return automationstep.SkipOnce, true
	}
	return "", false
}

// ceiling skips an entry into a keyed version of a Contact that has enrollmentCeiling active
// Enrollments in the Automation, whatever their key values, or that began enrollmentCeiling within
// ceilingWindow of the entry's moment, either way as the cooldown counts, ended or not.
func ceiling(c entryCase) (automationstep.SkipReason, bool) {
	if !c.keyed {
		return "", false
	}
	active := lo.CountBy(c.all, func(run *ent.AutomationRun) bool { return run.ProgressState == runstate.ProgressStateActive })
	recent := lo.CountBy(c.all, func(run *ent.AutomationRun) bool { return c.at.Sub(run.BeganAt).Abs() < ceilingWindow })
	if active >= enrollmentCeiling || recent >= enrollmentCeiling {
		return automationstep.SkipEnrollmentCeiling, true
	}
	return "", false
}

// cooldown skips, under the `again` Entry policy, an entry whose moment is less than the cooldown
// from another Enrollment's beginning: it caps how often a Contact enrolls, whatever the length of
// the path. The distance counts either way, so a backdated Event does not slip in just before an
// Enrollment begun after it either.
func cooldown(c entryCase) (automationstep.SkipReason, bool) {
	if c.policy != entrypolicy.EntryPolicyAgain {
		return "", false
	}
	for _, run := range c.others {
		if c.at.Sub(run.BeganAt).Abs() < c.cooldown {
			return automationstep.SkipCooldown, true
		}
	}
	return "", false
}

// entry is what the entry checks made of an entry: the reason of the first that refused it, when
// skipped, and the ordinal the Enrollment it makes takes otherwise.
type entry struct {
	reason  automationstep.SkipReason
	skipped bool
	ordinal int
}

// judgeEntry runs the entry checks on the Contact's entry, for the origin o, into the Automation
// whose live version v the Enrollment would begin on, o's key value read for v's Enrollment key. An
// entry whose Event or Firing made an Enrollment already is handled again: no check judges it, and
// the insert makes nothing, so a redelivery records no skip whatever came after its Enrollment. The
// ordinal counts every Enrollment of the Contact in the Automation, whatever its key value.
func judgeEntry(ctx context.Context, s *ent.Scoped, v *ent.AutomationVersion, contactID int64, o origin) (entry, error) {
	runs, err := s.AutomationRun().Query().
		Where(automationrun.AutomationID(v.AutomationID), automationrun.ContactID(contactID)).
		// What the checks, the ordinal and cause.made read: not the kept Event or the chain, which a
		// Contact's every Enrollment in the Automation would bring along.
		Select(
			automationrun.FieldOrdinal, automationrun.FieldProgressState, automationrun.FieldBeganAt, automationrun.FieldEndedAt,
			automationrun.FieldKeyValue, automationrun.FieldTriggerSourceID, automationrun.FieldFiringID, automationrun.FieldOccurrence,
			automationrun.FieldEnrollingRunID, automationrun.FieldEnrollingStepID,
		).
		All(ctx)
	if err != nil {
		return entry{}, err
	}
	all := lo.Reject(runs, func(run *ent.AutomationRun, _ int) bool { return o.Cause.made(run) })
	next := entry{ordinal: 1}
	if len(runs) > 0 {
		next.ordinal = lo.MaxBy(runs, func(a, b *ent.AutomationRun) bool { return a.Ordinal > b.Ordinal }).Ordinal + 1
	}
	if len(all) < len(runs) {
		// The entry's Event or Firing made an Enrollment already: handled again, it is no new
		// entry to judge, and the insert makes nothing.
		return next, nil
	}
	attempt := EntryAttempt{At: o.OccurredAt, KeyValue: o.KeyValue, Chain: o.Chain}
	if reason := attempt.SkipReason(v, all); reason != "" {
		return entry{reason: reason, skipped: true}, nil
	}
	return next, nil
}

// EntryAttempt is the input to a version's entry policy, after trigger matching and deduplication.
type EntryAttempt struct {
	At       time.Time
	KeyValue *string
	Chain    []int64
}

// SkipReason judges an attempt against the Contact's prior Enrollments in the Automation.
// An empty reason admits the entry.
func (attempt EntryAttempt) SkipReason(v *ent.AutomationVersion, all []*ent.AutomationRun) automationstep.SkipReason {
	// Removing a key restores automation-wide checks, including earlier keyed runs.
	others := all
	if v.EnrollmentKey != nil {
		others = lo.Filter(all, func(run *ent.AutomationRun, _ int) bool { return optional.Equal(run.KeyValue, attempt.KeyValue) })
	}
	c := entryCase{
		automationID: v.AutomationID,
		policy:       v.EntryPolicy,
		cooldown:     time.Duration(v.CooldownSeconds) * time.Second,
		keyed:        v.EnrollmentKey != nil,
		keyValue:     attempt.KeyValue,
		chain:        attempt.Chain,
		at:           attempt.At,
		others:       others,
		all:          all,
	}
	checks := entryChecks
	if v.TriggerDate != nil {
		// An occurrence of a date Trigger (ADR 0126) has no key, no chain before it and no Entry
		// policy: its uniqueness stands in for `once`, so only an Enrollment active at its moment
		// skips it.
		checks = []entryCheck{activeEnrollment}
	}
	for _, check := range checks {
		reason, skipped := check(c)
		if skipped {
			return reason
		}
	}
	return ""
}

// recordSkip records the Contact's entry into the Automation of the origin o as skipped for the
// reason, once per Automation and Event (or Firing): an entry handled again records nothing new. A
// Firing the cause names belongs to the Contact (ADR 0250: the skipped entry's Contact and Firing are
// two references no key compares, so this write does), and an entry on another Contact's Firing is
// refused with errFiringOfAnotherContact. An Event or an occurrence names no Firing.
func recordSkip(ctx context.Context, s *ent.Scoped, automationID, contactID int64, o origin, reason automationstep.SkipReason) error {
	if f, ok := o.Cause.(byFiring); ok {
		firing, err := s.RuleFiring().Get(ctx, f.firingID)
		if err != nil {
			return err
		}
		if firing.ContactID != contactID {
			return errFiringOfAnotherContact
		}
	}
	create := s.AutomationSkippedEntry().Create().
		SetAutomationID(automationID).
		SetNillableTriggerVersionID(o.TriggerVersionID).
		SetContactID(contactID).
		SetReason(reason).
		SetOccurredAt(o.OccurredAt)
	err := o.Cause.insertSkip(ctx, create, reason)
	_, err = db.Inserted(err)
	return err
}

// The unique constraints of the entry identities (ADR 0106): no client can break them.
var _ = db.Declare(
	db.Fault("automation_runs_workspace_automation_trigger_source",
		"an Enrollment on an Event is written with ON CONFLICT DO NOTHING on this index: an Event handled again makes nothing"),
	db.Fault("automation_runs_workspace_automation_firing",
		"an Enrollment on a Firing is written with ON CONFLICT DO NOTHING on this index: a Firing run again makes nothing"),
	db.Fault("automation_skipped_entries_workspace_automation_source",
		"a skipped entry of an Event is written with ON CONFLICT DO NOTHING on this index"),
	db.Fault("automation_skipped_entries_workspace_automation_firing",
		"a skipped entry of a Firing is written with ON CONFLICT DO NOTHING on this index"),
	db.Fault("automation_runs_workspace_automation_enrolling_step",
		"an Enrollment an Enroll step makes is written with ON CONFLICT DO NOTHING on this index: a Step job delivered again makes nothing"),
	db.Fault("automation_skipped_entries_workspace_automation_enrolling_step",
		"a skipped entry of an Enroll step is written with ON CONFLICT DO NOTHING on this index"),
	db.Fault(automationindex.OccurrenceEnrollment,
		"an Enrollment on an occurrence of a date Trigger is written with ON CONFLICT DO NOTHING on this index"),
	db.Fault(automationindex.OccurrenceSkip,
		"a skipped entry deciding an occurrence is written with ON CONFLICT DO NOTHING on this index"),
	db.Fault(automationindex.OccurrenceSendLocked,
		"a skipped entry of a send-locked occurrence is written with ON CONFLICT DO NOTHING on this index"),
)

// SkippedEntriesFilter names the Automation whose skipped entries are listed and, optionally, the
// one Contact they are of (0 for all).
type SkippedEntriesFilter struct {
	AutomationID int64
	ContactID    int64
}

// SkippedEntries returns one page of an Automation's skipped entries, newest first, optionally only
// those of one Contact. ErrNotFound when the Workspace has no such Automation.
func (m *Module) SkippedEntries(ctx context.Context, s *ent.Scoped, p pagination.Params, f SkippedEntriesFilter) (pagination.Page[*ent.AutomationSkippedEntry], error) {
	q, err := m.skippedEntriesQuery(ctx, s, f)
	if err != nil {
		return pagination.Page[*ent.AutomationSkippedEntry]{}, err
	}
	return pagination.List(ctx, p, q.Order(ent.Desc(automationskippedentry.FieldOccurredAt), ent.Desc(automationskippedentry.FieldID)))
}

// SkippedEntriesPage is SkippedEntries read by cursor (ADR 0222): one page of an Automation's
// skipped entries, newest first by the instant each was recorded, with the id as the tiebreaker. A
// cursor no page handed out is pagination.ErrBadCursor.
func (m *Module) SkippedEntriesPage(ctx context.Context, s *ent.Scoped, p pagination.NewestParams, f SkippedEntriesFilter) (pagination.NewestPage[*ent.AutomationSkippedEntry], error) {
	q, err := m.skippedEntriesQuery(ctx, s, f)
	if err != nil {
		return pagination.NewestPage[*ent.AutomationSkippedEntry]{}, err
	}
	return pagination.ReadNewest(ctx, q, p, func(r *ent.AutomationSkippedEntry) pagination.Newest {
		return pagination.NewestOf(r.CreatedAt, r.ID)
	})
}

// skippedEntriesQuery is the skipped entries f lets through. ErrNotFound when the Workspace has no
// such Automation.
func (m *Module) skippedEntriesQuery(ctx context.Context, s *ent.Scoped, f SkippedEntriesFilter) (*ent.AutomationSkippedEntryQuery, error) {
	_, err := s.Automation().Get(ctx, f.AutomationID)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrNotFound)
	}
	q := s.AutomationSkippedEntry().Query().Where(automationskippedentry.AutomationID(f.AutomationID))
	if f.ContactID != 0 {
		q = q.Where(automationskippedentry.ContactID(f.ContactID))
	}
	return q, nil
}
