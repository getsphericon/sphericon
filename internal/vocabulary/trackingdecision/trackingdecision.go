// Package trackingdecision names the Workspace's engagement tracking setting (ADR 0120).
package trackingdecision

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Decision is whether the Workspace tracks opens and clicks by default.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Decision string

const (
	Track     Decision = "track"
	DontTrack Decision = "dont_track"
)

// decisionOrder is every Decision, in the order of the closed list.
var decisionOrder = closedset.Order[Decision]{
	Track:     0,
	DontTrack: 1,
}

// Values is every Decision as a string, for the ent enum columns typed with it.
func (Decision) Values() []string { return decisionOrder.Values() }
