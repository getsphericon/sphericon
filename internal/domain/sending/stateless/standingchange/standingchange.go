// Package standingchange says which change of a Connection's sending a write of what its provider
// said, or of its stored settings, made (ADR 0327): the changes its Owners are told of.
package standingchange

import (
	"slices"

	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// Standing is what a change is read from: the reasons that hold the whole Connection, and whether
// its provider has the account on probation.
type Standing struct {
	Holds     []holdreason.Reason
	Probation bool
	// Told is that the Owners were told it is held. It is read of the earlier standing alone.
	Told bool
}

// Change is what became of the sending between two standings.
type Change struct {
	// Stopped are the reasons that newly hold, in the order of the later standing.
	Stopped []holdreason.Reason
	// Resumed is that the last reason of a stop the Owners were told of ended.
	Resumed bool
	// ProbationStarted is that an account that sends now is on probation, and no resumption says so.
	ProbationStarted bool
}

// Between is the change from before to after. The end of a stop is told to those told of it, and a
// probation that comes with it is told by that; with an untold stop the probation is told by itself.
// One of an account that is held is not told.
func Between(before, after Standing) Change {
	var change Change
	for _, reason := range after.Holds {
		if !slices.Contains(before.Holds, reason) {
			change.Stopped = append(change.Stopped, reason)
		}
	}
	if len(after.Holds) > 0 {
		return change
	}
	ended := len(before.Holds) > 0
	change.Resumed = ended && before.Told
	change.ProbationStarted = !change.Resumed && after.Probation && (ended || !before.Probation)
	return change
}
