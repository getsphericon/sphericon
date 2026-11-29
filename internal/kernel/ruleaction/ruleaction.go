// Package ruleaction is a Rule's Action as its version stores it (ADR 0169): the type of the
// document the rule_versions.actions column holds, which the Rules module validates, seals and runs.
package ruleaction

import (
	"fmt"

	"github.com/getsphericon/sphericon/internal/kernel/httpspec"
	"github.com/getsphericon/sphericon/internal/kernel/tagname"
)

// Type is the kind of an Action; its values are the contract's RuleActionType.
type Type string

// The Action types. Each has a Runner (rules.ActionRunners) that does it.
const (
	ApplyTag  Type = "apply_tag"
	RemoveTag Type = "remove_tag"
	// Enroll enrolls the Contact in an Automation (once ever, ADR 0046).
	Enroll Type = "enroll_automation"
	// HTTP calls a URL with a body rendered for the Contact and the Event.
	HTTP Type = "http"
)

// Action is one Action of a Rule as stored: its type and the parameters of that type.
type Action struct {
	// Call is the call of an http Action (ADR 0039), its Body a Liquid JSON template that sees the
	// Contact and the `event`; the zero Call for any other type.
	httpspec.Call

	Type Type `json:"type"`
	// Tag is the Tag name of apply_tag and remove_tag.
	Tag string `json:"tag,omitempty"`
	// AutomationID is the Automation enroll_automation enrolls the Contact in.
	AutomationID int64 `json:"automation_id,omitempty"`

	// ID names an http Action across the Rule's versions: an Action being saved that names a
	// stored one keeps the stored values of the call it does not resend.
	ID string `json:"id,omitempty"`
}

// NamesTag reports whether the Action applies or removes the Tag.
func (a Action) NamesTag(name string) bool {
	return (a.Type == ApplyTag || a.Type == RemoveTag) && tagname.Same(a.Tag, name)
}

// EnrollsInto reports whether the Action enrolls Contacts in the Automation.
func (a Action) EnrollsInto(automationID int64) bool {
	return a.Type == Enroll && a.AutomationID == automationID
}

// Summary describes an Action in one line, without running it.
func (a Action) Summary() string {
	switch a.Type {
	case ApplyTag:
		return fmt.Sprintf("Apply tag %q", a.Tag)
	case RemoveTag:
		return fmt.Sprintf("Remove tag %q", a.Tag)
	case Enroll:
		return fmt.Sprintf("Enroll in automation %d", a.AutomationID)
	case HTTP:
		// The URL is stored sealed and may carry a secret: never described here.
		return "Call an HTTP endpoint"
	default:
		return string(a.Type)
	}
}
