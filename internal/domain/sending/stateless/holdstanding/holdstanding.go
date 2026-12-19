// Package holdstanding decides a Workspace's freeze sources from facts of the Workspace and its
// active Staff holds (ADR 0009, ADR 0312).
package holdstanding

import "time"

// Workspace is what the standing reads of a Workspace row.
type Workspace struct {
	// SuspendedAt is when the Workspace was suspended (ADR 0007), nil when it is not.
	SuspendedAt *time.Time
	// DiscardedAt is when the Workspace was deleted, nil for a live one.
	DiscardedAt *time.Time
	// EraseAt is when the data of a deleted Workspace is erased, the end of its window; unread while
	// DiscardedAt is nil.
	EraseAt time.Time
}

// Deletion is the pending-deletion source of a deleted Workspace: it is not a row, lasts to the
// erase date and lifts on restore (ADR 0043).
type Deletion struct {
	DiscardedAt, EraseAt time.Time
}

// Hold is what the standing reads of an active Staff hold: its Key, unique among the Workspace's
// holds, which the shell maps back to the row.
type Hold struct {
	Key string
}

// Standing is a Workspace's independent freeze sources, never merged.
type Standing struct {
	Deletion    *Deletion
	SuspendedAt *time.Time
	Staff       []Hold
}

// Of is the standing of ws and its active Staff holds, which are ignored when staffHonoured is false
// (the `staff` license): deletion and suspension still count.
func Of(ws Workspace, staff []Hold, staffHonoured bool) Standing {
	st := Standing{SuspendedAt: ws.SuspendedAt}
	if ws.DiscardedAt != nil {
		st.Deletion = &Deletion{DiscardedAt: *ws.DiscardedAt, EraseAt: ws.EraseAt}
	}
	if staffHonoured {
		st.Staff = staff
	}
	return st
}
