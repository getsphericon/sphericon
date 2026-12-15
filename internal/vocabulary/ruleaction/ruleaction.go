// Package ruleaction is a Rule's Action as its version stores it (ADR 0169): the type of the
// document the rule_versions.actions column holds, which the Rules module validates, seals and runs.
package ruleaction

import (
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/internal/vocabulary/tagname"
)

// Type is the kind of an Action; its values are the contract's RuleActionType.
type Type string

// The Action types. The Rule module does each (rules.Runner.Run).
const (
	ApplyTag  Type = "apply_tag"
	RemoveTag Type = "remove_tag"
	// Enroll enrolls the Contact in an Automation (once ever, ADR 0046).
	Enroll Type = "enroll"
	// HTTP calls a URL with a body rendered for the Contact and the Event.
	HTTP Type = "http"
	// Notify mails chosen Members of the Workspace a Notice about the Contact (ADR 0125).
	Notify Type = "notify"
	// SetField gives one Custom field of the Contact a value, or clears it (ADR 0125).
	SetField Type = "set_field"
)

// ValueKind is what a Set field writes: the contract's SetFieldValue by `kind`.
type ValueKind string

// The kinds of a Set field's value.
const (
	// Literal is a JSON value the author saved, which the field's type reads (contacts.TypeReads).
	Literal ValueKind = "literal"
	// Clear removes the field's value.
	Clear ValueKind = "clear"
	// Property copies one property of an Event.
	Property ValueKind = "property"
)

// The reasons a Set field is skipped: the Result's detail.
const (
	// SkipNoProperty means the Event the value is copied from lacks the property.
	SkipNoProperty = "no_property"
	// SkipTypeMismatch means the field's type does not read the copied value.
	SkipTypeMismatch = "type_mismatch"
)

// Value is what a Set field writes.
type Value struct {
	Kind ValueKind `json:"kind"`
	// Literal is the value of a literal, a JSON value as stored.
	Literal any `json:"literal,omitempty"`
	// Source is whose property a property value copies; a Rule admits only the Event it fired on
	// (conditiontree.RuleSources), a Step also the body an earlier HTTP step kept.
	Source conditiontree.Source `json:"source,omitempty"`
	// Name is the name of the Wait for event or HTTP step a property of source awaited or http copies
	// from, in a field of its own (ADR 0181, ADR 0136, ADR 0161); empty for the Event's own.
	Name string `json:"name,omitempty"`
	// Key is the property's key, as one key (never a prefixed string).
	Key string `json:"key,omitempty"`
}

// Action is one Action of a Rule as stored: its type and the parameters of that type.
type Action struct {
	// Call is the call of an http Action (ADR 0039), its Body a Liquid JSON template that sees the
	// Contact and the `event`; the zero Call for any other type.
	httpspec.Call

	Type Type `json:"type"`
	// Tag is the Tag name of apply_tag and remove_tag.
	Tag string `json:"tag,omitempty"`
	// AutomationID is the Automation enroll enrolls the Contact in.
	AutomationID int64 `json:"automation_id,omitempty"`
	// MembershipIDs are the Memberships a notify Action mails, in the order the author gave them.
	MembershipIDs []int64 `json:"membership_ids,omitempty"`
	// Text is the author's text of a notify Action, Liquid in plain text.
	Text string `json:"text,omitempty"`
	// Field is the key of the Custom field a set_field Action writes.
	Field string `json:"field,omitempty"`
	// Value is what a set_field Action writes.
	Value Value `json:"value,omitzero"`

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

// SetsField reports whether the Action is a Set field that names the Custom field.
func (a Action) SetsField(key string) bool {
	return a.Type == SetField && a.Field == key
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
	case Notify:
		// The text is the author's and may be long: only who is told is described.
		return fmt.Sprintf("Notify %d member(s)", len(a.MembershipIDs))
	case SetField:
		// A literal is the author's and may be long: only the field is described.
		return fmt.Sprintf("Set field %q", a.Field)
	default:
		return string(a.Type)
	}
}
