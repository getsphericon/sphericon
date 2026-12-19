// Package arrival decides what an Automation step does as an Enrollment reaches it, and the path a
// Wait for event on an open or a click takes (ADR 0124, ADR 0126, ADR 0312). It reads nothing: a
// fact that costs a query is a function the shell binds.
package arrival

import (
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// Heard is what a Wait for event on an open or a click reads of the message the send Step it names
// sent to the Enrollment: whether the message was sent tracked and its tracking was not withdrawn
// since (false when there is no message: the Step was skipped, or the Enrollment never passed it),
// and whether a human open, or click, of it is stamped or recorded, whenever it happened.
type Heard struct {
	Tracked bool
	Engaged bool
}

// Facts is what a Step reads, on demand, of the Enrollment that reaches it: its Contact's calendar,
// which a Wait until reads, and the message a send Step sent it, which a Wait for event on an open
// or a click reads (the one the Step awaits, which the shell binds). Each is a function so that a
// fact is read only on the branch that needs it; its error is returned as it is.
type Facts struct {
	Contact func() (automationstep.Contact, error)
	Message func() (Heard, error)
}

// Arrive is what the Step st decides for an Enrollment that reaches it at now, computed once, then
// kept on its Step record (ADR 0124, ADR 0126): a wait's delay after now; a Wait for event's
// deadline, its timeout after now, or, on an open or a click, the path it already knows of
// (ReachedPath); and a Wait until's moment for its Contact, in the Contact's zone or else the
// Workspace's, or why it goes on at once (automationstep.Reach). Any other Step decides nothing
// (nil) and runs at once.
func Arrive(st *automationstep.Step, now time.Time, f Facts) (automationstep.Due, error) {
	switch p := st.Payload.(type) {
	case automationstep.Wait:
		return automationstep.WaitsUntil{At: now.Add(time.Duration(p.Seconds) * time.Second)}, nil
	case automationstep.WaitForEvent:
		// Its deadline, kept as its due moment: the job that runs then takes the timeout.
		deadline := now.Add(time.Duration(p.TimeoutSeconds) * time.Second)
		if _, onMessage := p.Message(); onMessage {
			h, err := f.Message()
			if err != nil {
				return nil, err
			}
			if path, decided := ReachedPath(p, h); decided {
				return automationstep.GoesDown{Path: path, Deadline: deadline}, nil
			}
		}
		return automationstep.WaitsUntil{At: deadline}, nil
	case automationstep.WaitUntil:
		c, err := f.Contact()
		if err != nil {
			return nil, err
		}
		reached, err := automationstep.Reach(p.Until, c, now)
		if err != nil {
			return nil, fmt.Errorf("wait until step %s: %w", st.ID, err)
		}
		return reached, nil
	default:
		return nil, nil
	}
}

// ReachedPath is the path a Wait for event on an open or a click takes as the Enrollment reaches it,
// by what it heard of the message then; false while it waits on. The unknown path when the message
// is not tracked (it went out untracked, there is none, or its tracking was withdrawn since), and
// arrived when it was opened or clicked.
func ReachedPath(w automationstep.WaitForEvent, h Heard) (automationstep.ID, bool) {
	switch {
	case !h.Tracked:
		return UnknownPath(w), true
	case h.Engaged:
		return w.Arrived.ID, true
	default:
		return automationstep.ID{}, false
	}
}

// DeadlinePath is the path a Wait for event on an open or a click that waited takes at its deadline,
// by what it heard of the message then: arrived when it was opened or clicked, else the unknown path
// when its tracking was withdrawn during the wait (it was tracked when the Enrollment reached the
// Step, or the Step would not have waited), else timed out.
func DeadlinePath(w automationstep.WaitForEvent, h Heard) automationstep.ID {
	switch {
	case h.Engaged:
		return w.Arrived.ID
	case !h.Tracked:
		return UnknownPath(w)
	default:
		return w.TimedOut.ID
	}
}

// UnknownPath is the id of the Wait for event's unknown path. Publish refuses one on an open or a
// click without it, so a version that runs has it; were it missing, timed out is taken, as a Branch
// takes otherwise.
func UnknownPath(w automationstep.WaitForEvent) automationstep.ID {
	if w.Unknown == nil {
		return w.TimedOut.ID
	}
	return w.Unknown.ID
}

// DueAt is the moment a wait holds the Enrollment until, nil for a Step it does not hold (one that
// decided nothing on arrival, nil, a Wait until that went on at once, or a Wait for event that knew
// its path at once): when its job runs.
func DueAt(d automationstep.Due) *time.Time {
	switch d := d.(type) {
	case automationstep.WaitsUntil:
		return &d.At
	case automationstep.GoesOn, automationstep.GoesDown, nil:
	}
	return nil
}

// RecordedDue is the due moment the Step record keeps: a wait's, and a Wait for event's deadline,
// whether it waits for it or knew its path at once (ADR 0124); nil for any other arrival.
func RecordedDue(d automationstep.Due) *time.Time {
	switch d := d.(type) {
	case automationstep.WaitsUntil:
		return &d.At
	case automationstep.GoesDown:
		return &d.Deadline
	case automationstep.GoesOn, nil:
	}
	return nil
}

// WentOn is why a Wait until let the Enrollment go on at once, nil for any other arrival.
func WentOn(d automationstep.Due) *automationstep.WentOn {
	switch d := d.(type) {
	case automationstep.GoesOn:
		return &d.Reason
	case automationstep.WaitsUntil, automationstep.GoesDown, nil:
	}
	return nil
}

// DecidedPath is the path a Wait for event on an open or a click decided on arrival, nil for any
// other arrival.
func DecidedPath(d automationstep.Due) *automationstep.ID {
	switch d := d.(type) {
	case automationstep.GoesDown:
		return &d.Path
	case automationstep.WaitsUntil, automationstep.GoesOn, nil:
	}
	return nil
}
