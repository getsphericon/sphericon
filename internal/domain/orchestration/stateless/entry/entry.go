// Package entry holds who may enter an Automation (ADR 0127, ADR 0312): the Entry policy, the
// re-entry of a Contact the Automation enrolled before, the Enrollment key, the cycle and the
// ceiling, and the skip reason of an entry refused. It decides from its arguments alone: the
// Contact's other Enrollments and the Automation's live version come in as values, the shell
// (enrollment, the path preview) reads them and records a skipped entry.
//
// The checks run in a fixed order, the first that refuses an entry giving its reason:
//
//  1. no Enrollment key property (`no_enrollment_key`);
//  2. a cycle (`cycle`);
//  3. an Enrollment active at the entry's moment (`active_enrollment`);
//  4. `once`, any earlier Enrollment (`once`);
//  5. the cooldown from the previous Enrollment's beginning (`cooldown`);
//  6. a keyed version's ceiling (`enrollment_ceiling`).
//
// A Trigger filter miss, judged before these, is no entry at all and is the shell's.
//
// A version with an Enrollment key (ADR 0165) judges each value of it apart: the active
// Enrollment, `once` and the cooldown look only at the Contact's Enrollments of the entry's key
// value, so a second order starts its own series while the same order never starts it again under
// `once`. An entry whose Event lacks the key's property has no value to judge, and the ceiling
// bounds all of a keyed version's Contact's Enrollments together, whatever their values: a loop
// through an outside system that mints new keys meets no other check.
//
// A cycle is an entry whose cause already passed through the Automation: the Event, or the Event a
// Rule fired on, names it among the Automations its chain passed through.
package entry

import (
	"slices"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/entrypolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// The ceiling of a keyed version (ADR 0165): a Contact has at most Ceiling active Enrollments in
// the Automation, and at most Ceiling begun within CeilingWindow of the entry's moment.
const (
	Ceiling       = 10
	CeilingWindow = 24 * time.Hour
)

// Version is what the rule reads of the live version the Enrollment would begin on: the
// Automation, its Entry policy and cooldown, whether it is keyed and whether its Trigger is a
// date.
type Version struct {
	AutomationID int64
	Policy       entrypolicy.EntryPolicy
	Cooldown     time.Duration
	Keyed        bool
	DateTrigger  bool
}

// Run is what the rule reads of one of the Contact's earlier Enrollments in the Automation.
type Run struct {
	Progress runstate.ProgressState
	BeganAt  time.Time
	EndedAt  *time.Time
	KeyValue *string
}

// Attempt is the entry to judge, after trigger matching and deduplication: the moment it would
// begin (its Event's occurred_at), its key value (nil when its Event lacks the key's property, or
// the version has no key) and the Automations its cause's chain passed through.
type Attempt struct {
	At       time.Time
	KeyValue *string
	Chain    []int64
}

// judged is what a check looks at: the attempt, the version, the Contact's other Enrollments in
// the Automation of the entry's key value (others) and of any (all).
type judged struct {
	Attempt

	v      Version
	others []Run
	all    []Run
}

// check is one entry check: the reason it skips the entry, or false when it lets it through.
type check func(c judged) (automationstep.SkipReason, bool)

// checks are the entry checks, in the order they run.
var checks = []check{
	noEnrollmentKey,
	cycle,
	activeEnrollment,
	onceEver,
	cooldown,
	ceiling,
}

// SkipReason judges the attempt against the Contact's prior Enrollments in the Automation (all of
// them, whatever their key value). An empty reason admits the entry.
func (a Attempt) SkipReason(v Version, all []Run) automationstep.SkipReason {
	// Removing a key restores automation-wide checks, including earlier keyed runs.
	others := all
	if v.Keyed {
		others = lo.Filter(all, func(run Run, _ int) bool { return optional.Equal(run.KeyValue, a.KeyValue) })
	}
	c := judged{Attempt: a, v: v, others: others, all: all}
	run := checks
	if v.DateTrigger {
		// An occurrence of a date Trigger (ADR 0126) has no key, no chain before it and no Entry
		// policy: its uniqueness stands in for `once`, so only an Enrollment active at its moment
		// skips it.
		run = []check{activeEnrollment}
	}
	for _, check := range run {
		if reason, skipped := check(c); skipped {
			return reason
		}
	}
	return ""
}

// noEnrollmentKey skips an entry into a keyed version whose Event lacks the key's property: it has
// no value to run an Enrollment for.
func noEnrollmentKey(c judged) (automationstep.SkipReason, bool) {
	if c.v.Keyed && c.KeyValue == nil {
		return automationstep.SkipNoEnrollmentKey, true
	}
	return "", false
}

// cycle skips an entry whose cause's chain already passed through the Automation.
func cycle(c judged) (automationstep.SkipReason, bool) {
	if slices.Contains(c.Chain, c.v.AutomationID) {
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
func activeEnrollment(c judged) (automationstep.SkipReason, bool) {
	for _, run := range c.others {
		begun := !run.BeganAt.After(c.At)
		ongoing := run.EndedAt == nil || c.At.Before(*run.EndedAt)
		if run.Progress == runstate.ProgressStateActive || begun && ongoing {
			return automationstep.SkipActiveEnrollment, true
		}
	}
	return "", false
}

// onceEver skips, under the `once` Entry policy, an entry of a Contact that had any other
// Enrollment in the Automation.
func onceEver(c judged) (automationstep.SkipReason, bool) {
	if c.v.Policy == entrypolicy.EntryPolicyOnce && len(c.others) > 0 {
		return automationstep.SkipOnce, true
	}
	return "", false
}

// cooldown skips, under the `again` Entry policy, an entry whose moment is less than the cooldown
// from another Enrollment's beginning: it caps how often a Contact enrolls, whatever the length of
// the path. The distance counts either way, so a backdated Event does not slip in just before an
// Enrollment begun after it either.
func cooldown(c judged) (automationstep.SkipReason, bool) {
	if c.v.Policy != entrypolicy.EntryPolicyAgain {
		return "", false
	}
	for _, run := range c.others {
		if c.At.Sub(run.BeganAt).Abs() < c.v.Cooldown {
			return automationstep.SkipCooldown, true
		}
	}
	return "", false
}

// ceiling skips an entry into a keyed version of a Contact that has Ceiling active Enrollments in
// the Automation, whatever their key values, or that began Ceiling within CeilingWindow of the
// entry's moment, either way as the cooldown counts, ended or not.
func ceiling(c judged) (automationstep.SkipReason, bool) {
	if !c.v.Keyed {
		return "", false
	}
	active := lo.CountBy(c.all, func(run Run) bool { return run.Progress == runstate.ProgressStateActive })
	recent := lo.CountBy(c.all, func(run Run) bool { return c.At.Sub(run.BeganAt).Abs() < CeilingWindow })
	if active >= Ceiling || recent >= Ceiling {
		return automationstep.SkipEnrollmentCeiling, true
	}
	return "", false
}
