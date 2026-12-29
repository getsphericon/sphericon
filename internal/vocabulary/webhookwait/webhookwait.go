// Package webhookwait names why a kept Webhook delivery still waits for its endpoint (ADR 0418). It is
// a leaf, so the ent schema types its column with it.
package webhookwait

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// State is what a kept Webhook delivery waits for. A delivery that waits for nothing has none: it had
// its turn, or was given up.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new state is added by adding
// its constant, then following the lint errors, which name order below among the tables and
// switches that do not list it.
type State string

const (
	// Waiting: the delivery has a job, and has not had its turn.
	Waiting State = "waiting"
	// Parked: the delivery has no job, since its endpoint is disabled.
	Parked State = "parked"
)

// order is every state, in the order its column lists them.
var order = closedset.Order[State]{Waiting: 0, Parked: 1}

// Values is every state, as an ent enum column takes them.
func (State) Values() []string { return order.Values() }
