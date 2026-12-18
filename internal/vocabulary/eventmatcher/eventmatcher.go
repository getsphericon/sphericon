// Package eventmatcher is an Event matcher as an Automation version stores it (ADR 0133): an
// action and an optional filter on that Event's own properties. A version's Trigger of kind
// `event` is one, and so are its exit events and its goal event.
package eventmatcher

import (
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
		kind = SelectionCustomer
		if _, system := systemevent.ForAction(m.Action); system {
			kind = SelectionSystem
		} else if systemevent.IsInstanceActivity(m.Action) {
			kind = SelectionInstanceActivity
		}
	}
	return Selection{Kind: kind, Action: m.Action, Channels: m.Channels}
}
