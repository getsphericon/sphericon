// Package holdstanding decides a Workspace's freeze sources from facts of the Workspace and the
// active Staff holds on it and on its Organization (ADR 0009, ADR 0312, ADR 0411).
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

// Standing is a Workspace's independent freeze sources. Staff holds pass through as two groups,
// the Workspace's and its Organization's, preserving each setter's row even when several setters,
// or both groups, use the same key.
type Standing[H, O any] struct {
	Deletion     *Deletion
	SuspendedAt  *time.Time
	Staff        []H
	Organization []O
}

// Of is the standing of ws and the active Staff holds on it and on its Organization, which are ignored when staffHonoured is false
// (the `staff` license): deletion and suspension still count.
func Of[H, O any](ws Workspace, staff []H, organization []O, staffHonoured bool) Standing[H, O] {
	st := Standing[H, O]{SuspendedAt: ws.SuspendedAt}
	if ws.DiscardedAt != nil {
		st.Deletion = &Deletion{DiscardedAt: *ws.DiscardedAt, EraseAt: ws.EraseAt}
	}
	if staffHonoured {
		st.Staff, st.Organization = staff, organization
	}
	return st
}
