package automations

import (
	"fmt"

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
	case skipreason.NoConfirmation:
		return automationstep.SkipNoConfirmation
	case skipreason.AddressNotVerified:
		return automationstep.SkipAddressNotVerified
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

// checkEnrollStepSkip refuses the reason of a skipped entry that an Enroll step never makes: `missed`
// and `send_locked` are an occurrence's of a date Trigger. Every other reason of the entry checks is
// the Step record's own, under the same type.
func checkEnrollStepSkip(r automationstep.SkipReason) error {
	if r == automationstep.SkipMissed || r == automationstep.SkipSendLocked {
		return fmt.Errorf("an Enroll step's entry was skipped as %q, which only a date Trigger's occurrence is", r)
	}
	return nil
}
