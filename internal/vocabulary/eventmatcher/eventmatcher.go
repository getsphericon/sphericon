// Package eventmatcher is an Event matcher as an Automation version stores it (ADR 0133): an
// action and an optional filter on that Event's own properties. A version's Trigger of kind
// `event` is one, and so are its exit events and its goal event.
package eventmatcher

import (
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// SelectionKind is the family an Event selection takes its action from.
type SelectionKind string

const (
	SelectionCustomer         SelectionKind = "customer"
	SelectionSystem           SelectionKind = "system"
	SelectionInstanceActivity SelectionKind = "instanceActivity"
	// SelectionOperational is an operational action of a Webhook endpoint, which no matcher selects.
	SelectionOperational SelectionKind = "operational"
)

// Matcher names the Events it matches: those of Action whose properties pass Filter. A nil Filter
// matches every Event of the action. Its JSON form is the document a matcher column holds.
type Matcher struct {
	Kind     SelectionKind              `json:"kind,omitempty"`
	Channels []channels.Channel         `json:"channels,omitempty"`
	Action   string                     `json:"action"`
	Filter   *conditiontree.EventFilter `json:"filter,omitempty"`
	// CoversAutomationEmail limits an email.unsubscribed exit to opt-outs covering its Automation.
	CoversAutomationEmail bool `json:"coversAutomationEmail,omitempty"`
}

// Selection is the structural public choice, without the matcher's property filter.
type Selection struct {
	Kind     SelectionKind      `json:"kind"`
	Action   string             `json:"action"`
	Channels []channels.Channel `json:"channels,omitempty"`
}

func (m Matcher) Selection() Selection {
	kind := m.Kind
	if kind == "" {
		kind = KindOf(m.Action)
	}
	return Selection{Kind: kind, Action: m.Action, Channels: m.Channels}
}

// KindOf infers the family an action belongs to: a System action, an Instance activity action, or
// else a customer's own.
func KindOf(action string) SelectionKind {
	if _, system := systemevent.ForAction(action); system {
		return SelectionSystem
	}
	if systemevent.IsInstanceActivity(action) {
		return SelectionInstanceActivity
	}
	return SelectionCustomer
}

// Field is a field of a Selection.
type Field int

const (
	FieldKind Field = iota
	FieldAction
	FieldChannels
)

// Reason is why a Selection is no legal choice, in the English words the error reads in; the
// kernel's validation words it in the reader's language.
type Reason string

const (
	EventEmpty                 Reason = "the event is empty"
	SystemUnknown              Reason = "the System action is unknown"
	DeliveryNeedsSMS           Reason = "select SMS for a delivery Trigger"
	ChannelsNotAllAllow        Reason = "the selected Channels do not all allow this action"
	UseNotPermitted            Reason = "this System action does not permit this Automation use"
	InstanceUnknown            Reason = "the Instance activity action is unknown"
	InstanceTakesNoChannels    Reason = "an Instance activity action takes no Channels"
	ChooseAction               Reason = "choose a System or customer action"
	OperationalUnknown         Reason = "the operational action is unknown"
	OperationalTakesNoChannels Reason = "an operational action takes no Channels"
	NameReserved               Reason = "the event name belongs to the system"
	CustomerTakesNoChannels    Reason = "a customer action takes no Channels"
)

// RefusalError is why a Selection is no legal choice: the field of the Selection that is wrong and the
// reason, which a caller may show against that field.
type RefusalError struct {
	Field  Field
	Reason Reason
}

func (r *RefusalError) Error() string { return string(r.Reason) }

// Check is nil when the selection is a legal choice for use: a System action that allows use on
// its Channels, a declared Instance activity action or an operational Webhook action (no
// Channels), or a customer action outside the system's namespaces (no Channels). Otherwise it is
// the RefusalError that names the field.
func (s Selection) Check(use systemevent.Use) *RefusalError {
	if strings.TrimSpace(s.Action) == "" {
		return &RefusalError{Field: FieldAction, Reason: EventEmpty}
	}
	switch s.Kind {
	case SelectionSystem:
		capability, known := systemevent.ForAction(s.Action)
		if !known {
			return &RefusalError{Field: FieldAction, Reason: SystemUnknown}
		}
		if use == systemevent.UseStart && s.Action == systemevent.MessageUndelivered && len(s.Channels) == 0 {
			return &RefusalError{Field: FieldChannels, Reason: DeliveryNeedsSMS}
		}
		if capability.Allows(use, s.Channels) {
			return nil
		}
		if len(s.Channels) > 0 || slices.ContainsFunc(capability.ApplicableChannels(), func(channel channels.Channel) bool {
			return capability.Allows(use, []channels.Channel{channel})
		}) {
			return &RefusalError{Field: FieldChannels, Reason: ChannelsNotAllAllow}
		}
		return &RefusalError{Field: FieldAction, Reason: UseNotPermitted}
	case SelectionInstanceActivity:
		if !systemevent.IsInstanceActivity(s.Action) {
			return &RefusalError{Field: FieldAction, Reason: InstanceUnknown}
		}
		if len(s.Channels) > 0 {
			return &RefusalError{Field: FieldChannels, Reason: InstanceTakesNoChannels}
		}
		return nil
	case SelectionOperational:
		if use != systemevent.UseWebhook {
			return &RefusalError{Field: FieldKind, Reason: ChooseAction}
		}
		if !slices.Contains(systemevent.OperationalWebhookActions, s.Action) {
			return &RefusalError{Field: FieldAction, Reason: OperationalUnknown}
		}
		if len(s.Channels) > 0 {
			return &RefusalError{Field: FieldChannels, Reason: OperationalTakesNoChannels}
		}
		return nil
	case SelectionCustomer:
		if systemevent.ReservedAction(s.Action) {
			return &RefusalError{Field: FieldAction, Reason: NameReserved}
		}
		if len(s.Channels) > 0 {
			return &RefusalError{Field: FieldChannels, Reason: CustomerTakesNoChannels}
		}
		return nil
	default:
		return &RefusalError{Field: FieldKind, Reason: ChooseAction}
	}
}

// Valid reports whether the selection is a legal choice for use: Check finds no RefusalError.
func (s Selection) Valid(use systemevent.Use) bool { return s.Check(use) == nil }
