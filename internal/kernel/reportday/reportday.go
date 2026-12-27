// Package reportday is the Report day of ADR 0057: a calendar day in the Workspace time zone.
// It cuts a trailing window of whole local days in a zone internal/vocabulary/timezone loaded, so every
// report counts days the same way and a 23- or 25-hour day at a daylight-saving change is one
// bucket.
package reportday

import (
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

// Format is the layout of a Report day's label.
const Format = time.DateOnly

// Window is a run of whole Report days: Since is the first instant of the first day, Until the
// first instant after the last (exclusive), and Dates one label per day, oldest first.
type Window struct {
	Loc          *time.Location
	Since, Until time.Time
	Dates        []string
}

// Trailing is the last days Report days in loc, the one holding now included.
func Trailing(now time.Time, loc *time.Location, days int) Window {
	y, m, d := now.In(loc).Date()
	return span(loc, y, m, d-(days-1), days)
}

// TrailingIn is Trailing in the time zone a Workspace names (timezone.Location: an unset zone is
// UTC), the window every report of a Workspace cuts; a name the zone database does not know is
// refused.
func TrailingIn(now time.Time, zone *string, days int) (Window, error) {
	loc, err := timezone.Location(zone)
	if err != nil {
		return Window{}, err
	}
	return Trailing(now, loc, days), nil
}

// Previous is the window of as many Report days just before w, ending where w begins: the period
// a report compares w with.
func (w Window) Previous() Window {
	days := len(w.Dates)
	y, m, d := w.Since.In(w.Loc).Date()
	return span(w.Loc, y, m, d-days, days)
}

// WithPrevious is the window covering w and the one before it: what a report that shows both
// periods reads once.
func (w Window) WithPrevious() Window {
	prev := w.Previous()
	return Window{Loc: w.Loc, Since: prev.Since, Until: w.Until, Dates: slices.Concat(prev.Dates, w.Dates)}
}

// First is the label of w's first Report day, the one a report names its period from.
func (w Window) First() string { return w.Dates[0] }

// Last is the label of w's last Report day, included.
func (w Window) Last() string { return w.Dates[len(w.Dates)-1] }

// DayStarts is the first instant of each Report day of w, oldest first: the bounds a query buckets a
// large table by, where a label of every row (Label) is too slow.
func (w Window) DayStarts() []time.Time {
	y, m, d := w.Since.In(w.Loc).Date()
	return lo.Times(len(w.Dates), func(i int) time.Time { return dayStart(w.Loc, y, m, d+i) })
}

// Fill lists one point per Report day of w, oldest first: point builds each from its day's value
// of byDay, the zero value on a day with none, so a series has every day of its window.
func Fill[V, P any](w Window, byDay map[string]V, point func(day string, v V) P) []P {
	return lo.Map(w.Dates, func(day string, _ int) P { return point(day, byDay[day]) })
}

// span is the days Report days in loc from the calendar date y-m-first on; time.Date normalizes a
// first day outside the month.
func span(loc *time.Location, y int, m time.Month, first, days int) Window {
	w := Window{
		Loc:   loc,
		Since: dayStart(loc, y, m, first),
		Until: dayStart(loc, y, m, first+days),
	}
	// The labels walk calendar dates in UTC, where every day has 24 hours: adding a day to a
	// local instant would skip or repeat a date across a daylight-saving change.
	civil := time.Date(y, m, first, 0, 0, 0, 0, time.UTC)
	for range days {
		w.Dates = append(w.Dates, civil.Format(Format))
		civil = civil.AddDate(0, 0, 1)
	}
	return w
}

// dayStart is the first instant of a calendar date in loc. It is midnight, but where clocks change at
// midnight: a day whose midnight they skip begins at the change, and time.Date answers an hour of the
// day before; a day with two midnights begins at the first, and time.Date may answer the second.
func dayStart(loc *time.Location, y int, m time.Month, d int) time.Time {
	day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Format(Format)
	at := time.Date(y, m, d, 0, 0, 0, 0, loc)
	if at.Format(Format) < day {
		_, change := at.ZoneBounds()
		return change
	}
	if before := at.Add(-time.Nanosecond); before.Format(Format) == day {
		_, was := before.Zone()
		_, is := at.Zone()
		return at.Add(-time.Duration(was-is) * time.Second)
	}
	return at
}

// Label is the Report-day label (YYYY-MM-DD) of a timestamp column in loc, for a query that counts
// by Report day. The zone is a bound argument, never spliced into the statement.
func Label(column string, loc *time.Location) sql.Querier {
	// raw sql: ent has no to_char expression.
	return sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("to_char(").Join(Local(column, loc)).WriteString(", 'YYYY-MM-DD')")
	})
}

// Local is a timestamp column as local time in loc, the base of every Report-day expression (a
// label, an hour, a weekday). The zone is a bound argument, never spliced into the statement.
func Local(column string, loc *time.Location) sql.Querier {
	// raw sql: ent has no AT TIME ZONE expression; the zone is a bound argument.
	return sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString(column).WriteString(" AT TIME ZONE ").Arg(loc.String())
	})
}
