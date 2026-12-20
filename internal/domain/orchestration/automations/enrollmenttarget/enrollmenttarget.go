// Package enrollmenttarget defines which Automation Triggers permit direct Enrollment.
package enrollmenttarget

import (
	"cmp"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/predicate"
)

// Reason explains why an Automation cannot be selected as an Enroll target.
type Reason string

const (
	Self         Reason = "self"
	Archived     Reason = "archived"
	SegmentEntry Reason = "segmentEntry"
	DateTrigger  Reason = "dateTrigger"
)

// A Segment entry Trigger uses the live version when present and otherwise the
// draft. A date Trigger excludes only a live version. The order also determines
// which refusal to show when both rules match.
var triggerRules = [...]struct {
	reason     Reason
	onDraft    bool
	hasTrigger func(*ent.AutomationVersion) bool
	predicate  predicate.AutomationVersion
}{
	{
		reason:     SegmentEntry,
		onDraft:    true,
		hasTrigger: func(v *ent.AutomationVersion) bool { return v.TriggerSegmentID != nil },
		predicate:  automationversion.TriggerSegmentIDNotNil(),
	},
	{
		reason:     DateTrigger,
		hasTrigger: func(v *ent.AutomationVersion) bool { return v.TriggerDate != nil },
		predicate:  automationversion.TriggerDateNotNil(),
	},
}

// EligibleTrigger applies the same Trigger rules as TriggerReason before counting and paging.
func EligibleTrigger() predicate.Automation {
	blocked := make([]predicate.Automation, 0, len(triggerRules))
	for _, rule := range triggerRules {
		match := automation.HasLiveVersionWith(rule.predicate)
		if rule.onDraft {
			match = automation.Or(match,
				automation.And(automation.Not(automation.HasLiveVersion()), automation.HasDraftVersionWith(rule.predicate)),
			)
		}
		blocked = append(blocked, match)
	}
	return automation.Not(automation.Or(blocked...))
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
	live := a.LiveVersion()
	for _, rule := range triggerRules {
		version := live
		if rule.onDraft {
			version = cmp.Or(live, a.DraftVersion())
		}
		if version != nil && rule.hasTrigger(version) {
			return rule.reason
		}
	}
	return ""
}
