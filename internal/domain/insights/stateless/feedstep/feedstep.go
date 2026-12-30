// Package feedstep is what follows an answered call of a step of a Warehouse feed's table (ADR 0417).
package feedstep

import "github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"

// Outcome is where an answered call leaves its load.
type Outcome struct {
	// More says that another call follows at once.
	More bool
	// Full says that the table readers see has everything there was, so that the load has come to its end.
	Full bool
}

// After is the outcome of a call of the step. left says that the call did not take everything the step has, and
// whole that the table is one sent whole in each load, so that its first load leaves nothing to follow.
func After(step warehousefeedstate.LoadState, left, whole bool) Outcome {
	if left {
		return Outcome{More: true}
	}
	switch step {
	case warehousefeedstate.LoadFollowing:
		return Outcome{Full: true}
	case warehousefeedstate.LoadFirst:
		// What was written while the history went is taken by a call after it.
		return Outcome{More: !whole, Full: true}
	case warehousefeedstate.LoadAgain, warehousefeedstate.LoadClosing:
		// Readers do not see the new table until it is swapped in.
		return Outcome{More: true}
	case warehousefeedstate.LoadSwapping:
	}
	// What was written since the load anew began is taken by a call after the swap.
	return Outcome{More: true, Full: true}
}
