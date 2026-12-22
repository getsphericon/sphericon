// Package webhookattemptorigin names how a Webhook attempt was made (ADR 0345): the closed list a
// receiver's owner and the API read. It is a leaf, so an ent schema can type a column with it.
package webhookattemptorigin

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Origin is how an attempt was made.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new origin is added by adding
// its constant, then following the lint errors, which name order below among the tables and
// switches that do not list it.
type Origin string

const (
	// Schedule: the delivery job's own attempt, the first or one of its retries.
	Schedule Origin = "schedule"
	// Redelivery: a person sent a kept delivery again.
	Redelivery Origin = "redelivery"
	// Test: a sample event sent on request.
	Test Origin = "test"
)

// order is every origin, in the order of the closed list.
var order = closedset.Order[Origin]{Schedule: 0, Redelivery: 1, Test: 2}

// Values is every origin, as an ent enum column takes them.
func (Origin) Values() []string { return order.Values() }
