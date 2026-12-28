// Package erasureprogress names how far the Erasure of a Segment has come. It is a leaf, so the ent schema types the column with it.
package erasureprogress

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// State is the progress of a Bulk erasure (ADR 0283).
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type State string

const (
	// Running is an Erasure in progress.
	Running State = "running"
	// Completed is an Erasure that erased every candidate.
	Completed State = "completed"
	// Stopping is an Erasure asked to stop that has not yet.
	Stopping State = "stopping"
	// Stopped is an Erasure that stopped before it finished.
	Stopped State = "stopped"
)

var order = closedset.Order[State]{Running: 0, Completed: 1, Stopping: 2, Stopped: 3}

// Values is every State as a string, for the ent enum column typed with it.
func (State) Values() []string { return order.Values() }
