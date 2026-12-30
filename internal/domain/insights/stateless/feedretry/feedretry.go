// Package feedretry is what a failed load of a Warehouse feed's table leads to (ADR 0417): another try after a
// pause that grows with the failures in a row, or a stop until someone acts.
package feedretry

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

const (
	// firstPause doubles with every failure in a row.
	firstPause = 5 * time.Minute
	// NoticeAfter is how long a table fails before the Workspace is told. The tries of that time have
	// outlasted a restart or a short maintenance of the customer's server.
	NoticeAfter = 3 * time.Hour
)

// Stops says whether no other try mends the failure: someone has to change the authorization, or what it
// allows in the database, first.
func Stops(code syncrun.ErrorCode) bool {
	switch code {
	case syncrun.AuthorizationRejected, syncrun.PermissionDenied, syncrun.SetupRequired, syncrun.SettingsRejected, syncrun.ForeignTables:
		return true
	case syncrun.RecordsRejected, syncrun.StreamUnsupported, syncrun.ServiceUnavailable, syncrun.RequestRefused:
	}
	return false
}

// Action is what a Member does about the failure of a load: authorize the Connection again, or wait for the
// next try.
func Action(code syncrun.ErrorCode) syncrun.Action {
	if Stops(code) {
		return syncrun.Authorize
	}
	return syncrun.Wait
}

// Pause is the time to the next try after that many failures in a row, never longer than the interval of the
// feed.
func Pause(failures int, interval time.Duration) time.Duration {
	pause := min(firstPause, interval)
	for range failures - 1 {
		pause = min(pause*2, interval)
	}
	return pause
}

// Failure is a load that failed.
type Failure struct {
	At time.Time
	// InARow is how many loads failed without one that succeeded between them, this one included.
	InARow int
	// Interval is that of the feed, and Scheduled when its next load was due before the failure.
	Interval  time.Duration
	Scheduled time.Time
	// RunsUntil is until when a call that nobody answered may still write, zero for one that ended.
	RunsUntil time.Time
}

// Next is when the table is tried again: after the pause, or with the load of the interval when that comes sooner,
// but not while a call may still write.
func Next(f Failure) time.Time {
	next := f.At.Add(Pause(f.InARow, f.Interval))
	if f.Scheduled.After(f.At) && f.Scheduled.Before(next) {
		next = f.Scheduled
	}
	if f.RunsUntil.After(next) {
		return f.RunsUntil
	}
	return next
}
