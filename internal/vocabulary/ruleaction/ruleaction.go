// Package ruleaction is a Rule's Action as its version stores it (ADR 0169): the type of the
// document the rule_versions.actions column holds, which the Rules module validates, seals and runs.
package ruleaction

import (
	"fmt"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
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
	// RecordOptOut records an Unsubscribe of the Contact's Destination on a Channel from a Sending
	// source, as an opt-out by any other route does (ADR 0277).
	RecordOptOut Type = "record_opt_out"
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

// Stored is the Value with the fields that do not belong to its kind dropped; a kind nobody knows is
// kept as it is, which a save refuses before it is stored.
func (v Value) Stored() Value {
	switch v.Kind {
	case Literal:
		return Value{Kind: v.Kind, Literal: v.Literal}
	case Clear:
		return Value{Kind: v.Kind}
	case Property:
		name := ""
		if v.Source == conditiontree.SourceHttp || v.Source == conditiontree.SourceAwaited {
			name = v.Name
		}
		return Value{Kind: v.Kind, Source: v.Source, Name: name, Key: v.Key}
	}
	return v
}

// The four members a Rule's Action and an Automation's Step share (ADR 0125, ADR 0277): the contract's
// Enroll, Notify, Set field and Record opt-out, one model each in Go and one stored form, the keys written here. A Rule
// stores them flat beside its Action's type (Action), a Step beside its id (automationstep).

// EnrollMember is what an Enroll does: it enrolls the Contact in an Automation.
type EnrollMember struct {
	// AutomationID is the Automation the Contact is enrolled in.
	AutomationID int64 `json:"automationId,omitempty"`
}

// NotifyMember is what a Notify does: it mails Members a Notice about the Contact.
type NotifyMember struct {
	// MembershipIDs are the Memberships it mails, in the order the author gave them.
	MembershipIDs []int64 `json:"membershipIds,omitempty"`
	// Text is the author's text of the Notice, Liquid in plain text.
	Text string `json:"text,omitempty"`
}

// SetFieldMember is what a Set field does: it gives one Custom field of the Contact a value, or
// clears it.
type SetFieldMember struct {
	// Field is the key of the Custom field, one of the Workspace's catalogue.
	Field string `json:"field,omitempty"`
	// Value is what it writes.
	Value Value `json:"value,omitzero"`
}

// Stored is the member with its Value as stored (Value.Stored).
func (m SetFieldMember) Stored() SetFieldMember {
	m.Value = m.Value.Stored()
	return m
}

// OptOutMember is what a Record opt-out does: it records an Unsubscribe of the Contact's own
// Destination on the Channel from the Sending source (ADR 0277).
type OptOutMember struct {
	// Channel is the Channel whose Destination opts out.
	Channel channels.Channel `json:"channel,omitempty"`
	// SendingSource is what the Contact leaves, in the text form the stored document keeps
	// (sendingsource.Source.MarshalText).
	SendingSource sendingsource.Source `json:"sendingSource,omitzero"`
}

// OptOutProblem is why no Unsubscribe can be recorded for an opt-out, and OptOutRecordable when one
// can; the kernel's validation words it.
type OptOutProblem int

const (
	OptOutRecordable OptOutProblem = iota
	OptOutUnknownChannel
	OptOutNeedsSource
	OptOutForEverythingOnly
)

// Problem is what keeps an Unsubscribe from being recorded for the member, by the rules the API's
// create of one has, for a Rule's Action and an Automation's Step alike (ADR 0277): the request
// field it is about (`channel`, `sendingSource`) and why; "" and OptOutRecordable for none. A known Channel and
// a Sending source are required, and SMS and Telegram take `everything` only. That an Automation or a Topic it
// names is the Workspace's is the caller's to check against the Workspace.
func (m OptOutMember) Problem() (field string, why OptOutProblem) {
	if !m.Channel.Valid() {
		return "channel", OptOutUnknownChannel
	}
	if sendingsource.Required(m.SendingSource) != nil {
		return "sendingSource", OptOutNeedsSource
	}
	switch m.Channel {
	case channels.SMS, channels.Telegram:
		if m.SendingSource != sendingsource.Everything() {
			return "sendingSource", OptOutForEverythingOnly
		}
	case channels.Email:
	case channels.WhatsApp:
		// No Rule opts a number out of WhatsApp yet.
		return "channel", OptOutUnknownChannel
	}
	return "", OptOutRecordable
}

// Action is one Action of a Rule as stored: its type and the parameters of that type.
type Action struct {
	// Call is the call of an http Action (ADR 0039), its Body a Liquid JSON template that sees the
	// Contact and the `event`; the zero Call for any other type.
	httpspec.Call

	// EnrollMember is what an enroll Action does.
	EnrollMember
	// NotifyMember is what a notify Action does.
	NotifyMember
	// SetFieldMember is what a set_field Action does.
	SetFieldMember
	// OptOutMember is what a record_opt_out Action does.
	OptOutMember

	Type Type `json:"type"`
	// Tag is the Tag name of apply_tag and remove_tag.
	Tag string `json:"tag,omitempty"`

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
	case RecordOptOut:
		return fmt.Sprintf("Record an opt-out of %s on %s", a.SendingSource, a.Channel)
	default:
		return string(a.Type)
	}
}
