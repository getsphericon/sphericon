// Package sendstate names where a Broadcast stands in its send. It is a leaf, so the ent schema types its column with it.
package sendstate

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// State is where a Broadcast stands in its send: a draft, scheduled for a time, sending, or how it ended.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new send state is added by
// adding its constant, then following the lint errors, which name stateOrder below among the tables and
// switches that do not list it.
type State string

const (
	Draft     State = "draft"
	Scheduled State = "scheduled"
	Sending   State = "sending"
	Sent      State = "sent"
	Failed    State = "failed"
	Cancelled State = "cancelled"
)

// stateOrder is every send state, in the order its column lists them.
var stateOrder = closedset.Order[State]{
	Draft:     0,
	Scheduled: 1,
	Sending:   2,
	Sent:      3,
	Failed:    4,
	Cancelled: 5,
}

// Values is every send state, as an ent enum column takes them.
func (State) Values() []string { return stateOrder.Values() }
