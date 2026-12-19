// Package inboundadapter names the Inbound adapters an Integration reads its provider's callbacks
// with (ADR 0254): the list an Integration stores and the contract's adapter union carries. It is a
// leaf, so the ent schema types that column with it.
package inboundadapter

import (
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Adapter is the built-in adapter that verifies and parses one provider's callbacks, in one of the
// shapes it posts them in. A Workspace never supplies one: a new provider is a new constant here and
// a Go adapter in the repository (docs/architecture/inbound-adapters.md).
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Adapter string

const (
	// SES is Amazon SES's events, in one of the Forms it publishes them in.
	SES      Adapter = "ses"
	Postmark Adapter = "postmark"
	Mailgun  Adapter = "mailgun"
	Telegram Adapter = "telegram"
	Twilio   Adapter = "twilio"
)

var order = closedset.Order[Adapter]{
	SES: 0, Postmark: 1, Mailgun: 2, Telegram: 3, Twilio: 4,
}

// Named is the Adapter of the provider the catalog names by id; false when no built-in adapter
// reads that provider's callbacks.
func Named(id providers.ID) (Adapter, bool) {
	for _, a := range order.Members() {
		if string(a) == string(id) {
			return a, true
		}
	}
	return "", false
}

// Values is every Adapter as a string, for the ent enum column typed with it.
func (Adapter) Values() []string { return order.Values() }

// Form is the shape an adapter's provider posts its callbacks in, for an adapter that reads more
// than one: only SES does. Each Form has its own settings.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Form string

const (
	// SNS is SES's events in an SNS notification of one topic, signed by AWS.
	SNS Form = "sns"
	// EventPublishing is SES's event-publishing JSON posted straight over HTTP, verified by HTTP
	// basic auth.
	EventPublishing Form = "eventPublishing"
)

var formOrder = closedset.Order[Form]{SNS: 0, EventPublishing: 1}

// Values is every Form as a string, for the ent enum column typed with it.
func (Form) Values() []string { return formOrder.Values() }
