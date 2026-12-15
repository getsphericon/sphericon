package automations

import (
	"fmt"

	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// The Step record keeps every skip under one reason, automationstep.SkipReason; these name the
// reasons of the closed lists the Steps' effects give, member by member (rule 19), never by a cast.

// sendSkip is the reason a send Step is skipped for, as the Step record keeps it.
func sendSkip(r skipreason.Reason) automationstep.SkipReason {
	switch r {
	case skipreason.Suppressed:
		return automationstep.SkipSuppressed
	case skipreason.UnsubscribedEverything:
		return automationstep.SkipUnsubscribedEverything
	case skipreason.UnsubscribedSource:
		return automationstep.SkipUnsubscribedSource
	case skipreason.ControlGroup:
		return automationstep.SkipControlGroup
	case skipreason.Unconfirmed:
		return automationstep.SkipUnconfirmed
	case skipreason.NoDestination:
		return automationstep.SkipNoDestination
	case skipreason.ContactErased:
		return automationstep.SkipContactErased
	case skipreason.NoLocalTime:
		return automationstep.SkipNoLocalTime
	case skipreason.FrequencyCap:
		return automationstep.SkipFrequencyCap
	}
	return ""
}

// entrySkip is the reason an Enroll step is skipped for when the target's entry checks refused the
// entry, as the Step record keeps it. `missed` and `send_locked` are an occurrence's of a date
// Trigger, which an Enroll step never makes: ok is false for them.
func entrySkip(r automationskippedentry.Reason) (reason automationstep.SkipReason, ok bool) {
	switch r {
	case automationskippedentry.ReasonNoEnrollmentKey:
		return automationstep.SkipNoEnrollmentKey, true
	case automationskippedentry.ReasonCycle:
		return automationstep.SkipCycle, true
	case automationskippedentry.ReasonActiveEnrollment:
		return automationstep.SkipActiveEnrollment, true
	case automationskippedentry.ReasonOnce:
		return automationstep.SkipOnce, true
	case automationskippedentry.ReasonCooldown:
		return automationstep.SkipCooldown, true
	case automationskippedentry.ReasonEnrollmentCeiling:
		return automationstep.SkipEnrollmentCeiling, true
	case automationskippedentry.ReasonMissed, automationskippedentry.ReasonSendLocked:
		return "", false
	}
	return "", false
}

// errNoStepEntrySkip is an entry refused for a reason only an occurrence of a date Trigger has.
func errNoStepEntrySkip(r automationskippedentry.Reason) error {
	return fmt.Errorf("an Enroll step's entry was skipped as %q, which only a date Trigger's occurrence is", r)
}
