// Package visitorcutoff says since when a Visitor nobody identified must have been seen to be kept (ADR 0215).
package visitorcutoff

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/visitorretention"
)

// Before is the moment as many calendar months before now as the Period lasts, in UTC: a Visitor last seen
// before it is past the Period. A day the earlier month has not stands for that month's end (one month before
// 31 March is the end of February), so the moment never moves back as now goes on, and a Visitor once past a
// Period stays past it.
func Before(now time.Time, p visitorretention.Period) time.Time {
	now = now.UTC()
	moment := now.AddDate(0, -p.Months(), 0)
	if moment.Day() != now.Day() {
		// AddDate carried the days the shorter month has not into the next one.
		return time.Date(moment.Year(), moment.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	return moment
}
