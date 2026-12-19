// Package trackingconsent names the state of an Engagement tracking consent. It is a leaf, so the ent schema types the column with it.
package trackingconsent

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// State is whether a Destination granted or denied Engagement tracking.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type State string

const (
	// Granted is a Destination that allows tracking.
	Granted State = "granted"
	// Denied is a Destination that refuses tracking.
	Denied State = "denied"
)

var order = closedset.Order[State]{Granted: 0, Denied: 1}

// Values is every State as a string, for the ent enum column typed with it.
func (State) Values() []string { return order.Values() }
