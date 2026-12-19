// Package deliverystate names where an Outbound message stands in its delivery (ADR 0245): the
// states of its machine, which a send policy and the sending modules decide over. It is a leaf, so an
// ent schema can type a column with it.
package deliverystate

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// State is where an Outbound message stands in its delivery.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type State string

const (
	// Pending: claimed or waiting to be sent.
	Pending State = "pending"
	// Sent: handed to the provider.
	Sent State = "sent"
	// Skipped: never sent, for a skipreason.
	Skipped State = "skipped"
	// Failed: the provider or the renderer refused it.
	Failed State = "failed"
	// Unconfirmed: handed over with no answer, so it may have gone out.
	Unconfirmed State = "unconfirmed"
)

// order is every member of State, in the order they are listed.
var order = closedset.Order[State]{Pending: 0, Sent: 1, Skipped: 2, Failed: 3, Unconfirmed: 4}

// All is every member of State, in order.
func All() []State { return order.Members() }

// Values is every member of State, as an ent enum column takes them.
func (State) Values() []string { return order.Values() }
