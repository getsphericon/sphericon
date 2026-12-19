// Package localdue is when a Contact is due under a Local-time schedule (ADR 0157, ADR 0312).
package localdue

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/calendar/localspan"
)

// For is when a Contact whose time zone is contactZone is due at the local time of day (`HH:MM`) on
// date: the time on its date in the Contact's zone, else the Workspace's (workspaceZone), else UTC
// (timezone.Zone: a zone the database does not know is the Workspace's). The plan freezes it on each
// Recipient and the Sending window question judges each Contact at it, so the two agree.
func For(date localcalendar.Date, timeOfDay string, contactZone, workspaceZone *string) (time.Time, error) {
	loc, err := timezone.Zone(contactZone, workspaceZone)
	if err != nil {
		return time.Time{}, err
	}
	due, err := localspan.DueIn(date, timeOfDay, loc)
	return due.UTC(), err
}
