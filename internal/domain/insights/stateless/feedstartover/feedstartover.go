// Package feedstartover is when a table of a Warehouse feed can no longer go on from its positions and is loaded
// anew (ADR 0417).
package feedstartover

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// margin is how long before the end of their retention the removals count as gone. It covers a removal whose
// transaction was open for long, which is older than the read that did not see it yet, and the load that reads
// them.
const margin = 24 * time.Hour

// Position is where a table stands in the log of removals.
type Position struct {
	// RemovalsReadAt is when every removal up to the position was read.
	RemovalsReadAt time.Time
	// XID is the transaction the position names. The server that stored it had counted that far.
	XID uint64
	// Cluster is the PostgreSQL cluster that counted it, 0 when it was not known.
	Cluster int64
}

// Log is the log of removals as it is now.
type Log struct {
	Now time.Time
	// Kept is how long a removal stays in the log.
	Kept time.Duration
	// XID is how far the server has counted.
	XID uint64
	// Cluster is the cluster the log is read from, 0 when it is not known.
	Cluster int64
}

// Reason says why the table is loaded anew, or false while it goes on. Two clusters are told apart by their
// identity, since the count of the other one may have passed the position already. A backup restored to an
// earlier point keeps the identity, and is known only while its count is behind the position: once it has passed
// it, nothing tells, and a Member starts the feed over by hand.
func Reason(at Position, log Log) (warehousefeedstate.StartOverReason, bool) {
	known := at.Cluster != 0 && log.Cluster != 0
	switch {
	case known && at.Cluster != log.Cluster, at.XID > log.XID:
		return warehousefeedstate.DatabaseMoved, true
	case log.Now.Sub(at.RemovalsReadAt) > log.Kept-margin:
		return warehousefeedstate.StoodStill, true
	}
	return "", false
}
