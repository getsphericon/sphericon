// Package feedstartover is when a table of a Warehouse feed can no longer go on from its positions and is loaded
// anew (ADR 0417).
package feedstartover

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// margin is how long before the end of their retention the removals count as gone. A removal is dated by the
// start of its transaction, which may be earlier than the read that did not see it yet, and by the database's
// clock; and the pruning may run between this decision and the read of the log.
const margin = time.Hour

// Position is what the positions of a table count from.
type Position struct {
	// RemovedAt is the moment up to which the table took the removals.
	RemovedAt time.Time
	// Cluster is the PostgreSQL cluster whose transactions the positions name.
	Cluster int64
}

// Log is the log of removals as it is now.
type Log struct {
	Now time.Time
	// Kept is how long a removal stays in the log.
	Kept time.Duration
	// Cluster is the cluster the log is read from.
	Cluster int64
}

// Reason says why the table is loaded anew, or false while it goes on. The clusters are compared by their
// identity and never by how far they count: the count of the other one may have passed the position already.
func Reason(at Position, log Log) (warehousefeedstate.StartOverReason, bool) {
	switch {
	case at.Cluster != log.Cluster:
		return warehousefeedstate.DatabaseMoved, true
	case log.Now.Sub(at.RemovedAt) > log.Kept-margin:
		return warehousefeedstate.StoodStill, true
	}
	return "", false
}
