// Package enrollmenttarget defines which Automation Triggers permit direct Enrollment.
package enrollmenttarget

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/predicate"
)

// Reason explains why an Automation cannot be selected as an Enroll target.
type Reason string

const (
	Self        Reason = "self"
	Archived    Reason = "archived"
	DateTrigger Reason = "dateTrigger"
)

// EligibleTrigger applies the same Trigger rule as TriggerReason before counting and paging: a
// date Trigger excludes only a live version.
func EligibleTrigger() predicate.Automation {
	return automation.Not(automation.HasLiveVersionWith(automationversion.TriggerDateNotNil()))
}

// Unavailable reports whether an Automation can be chosen. A Rule has no source Automation.
func Unavailable(a *ent.Automation, sourceID int64) Reason {
	switch {
	case a.ID == sourceID:
		return Self
	case a.ArchivedAt != nil:
		return Archived
	default:
		return TriggerReason(a)
	}
}

// TriggerReason reports which Trigger rules out direct Enrollment.
func TriggerReason(a *ent.Automation) Reason {
	if live := a.LiveVersion(); live != nil && live.TriggerDate != nil {
		return DateTrigger
	}
	return ""
}
