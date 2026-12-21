// Package sendingenvelope names where an email Integration's envelope domain (MAIL FROM,
// Return-Path) is set for a Sending domain, and so where SPF is checked for its mail (ADR 0184). It is
// a leaf, so an ent schema can type a column with it.
package sendingenvelope

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// State is where an email Integration's envelope domain is set for a Sending domain.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type State string

const (
	// ProviderDefault: The Provider sends the domain's mail with its own MAIL FROM domain.
	ProviderDefault State = "provider_default"
	// Custom: SES sends it with the custom MAIL FROM set on the domain's identity.
	Custom State = "custom"
	// Unknown: the identity could not be read, or has not been read yet.
	Unknown State = "unknown"
)

// order is every member of State, in the order they are listed.
var order = closedset.Order[State]{ProviderDefault: 0, Custom: 1, Unknown: 2}

// All is every member of State, in order.
func All() []State { return order.Members() }

// Values is every member of State, as an ent enum column takes them.
func (State) Values() []string { return order.Values() }
