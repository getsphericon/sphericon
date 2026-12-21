// Package storeorderprocessing names where a received store order event stands: the processing of what a store connection sent. It is a leaf, so the ent schema types the column with it.
package storeorderprocessing

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// State is how far the processing of a store order event has come.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type State string

const (
	// Pending is an event not yet applied.
	Pending State = "pending"
	// Applied is an event applied to its Order.
	Applied State = "applied"
	// Conflict is an event that conflicts with the stored Order.
	Conflict State = "conflict"
	// Invalid is an event that cannot be read.
	Invalid State = "invalid"
	// Failed is an event whose processing failed.
	Failed State = "failed"
	// Discarded is a failed event a Member dropped without applying it.
	Discarded State = "discarded"
)

var order = closedset.Order[State]{Pending: 0, Applied: 1, Conflict: 2, Invalid: 3, Failed: 4, Discarded: 5}

// Values is every State as a string, for the ent enum column typed with it.
func (State) Values() []string { return order.Values() }
