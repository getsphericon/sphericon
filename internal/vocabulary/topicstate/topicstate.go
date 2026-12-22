// Package topicstate names where the last change of a topic subscription stands. It is a leaf, so
// the ent schema types its column with it.
package topicstate

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// State is where the last change of a subscription stands: pending while the Provider has not
// answered, active once it confirmed the subscription, failed when it did not. A confirmed removal
// keeps no state: the subscription is gone.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new state is added by adding
// its constant, then following the lint errors.
type State string

const (
	Pending State = "pending"
	Active  State = "active"
	Failed  State = "failed"
)

// stateOrder is every state, in the order its column lists them.
var stateOrder = closedset.Order[State]{Pending: 0, Active: 1, Failed: 2}

// Values is every state, as an ent enum column takes them.
func (State) Values() []string { return stateOrder.Values() }
