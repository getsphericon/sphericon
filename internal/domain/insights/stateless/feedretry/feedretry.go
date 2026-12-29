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
	case syncrun.AuthorizationRejected, syncrun.PermissionDenied, syncrun.SetupRequired, syncrun.SettingsRejected:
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
	pause := firstPause
	for range failures - 1 {
		if pause >= interval {
			break
		}
		pause *= 2
	}
	return min(pause, interval)
}
