// Package localspan is the span of a Local-time schedule (ADR 0157): how long a date and a time of
// day take to come across the Earth. It touches no database and no zone database: the span is read
// in two fixed offsets, so it depends on the date and the time alone.
package localspan

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/localcalendar"
)

// The easternmost and the westernmost offsets any zone has over the years a Broadcast can be
// scheduled in (UTC+14, UTC-12): a test walks the zone database to hold every offset in force
// between them.
const (
	easternmost = 14 * time.Hour
	westernmost = -12 * time.Hour
)

// Span is when a local time of day on a date comes in every zone of the Earth: from the first zone
// it reaches to the last.
type Span struct {
	// Start is the moment the time comes in UTC+14, the first zone to reach it.
	Start time.Time
	// End is the moment the time comes in UTC-12, the last.
	End time.Time
}

// Value is the local date and time a date and a local time of day name, `YYYY-MM-DDTHH:MM`: the one
// place the two are joined.
func Value(date localcalendar.Date, localTime string) string {
	return date.String() + "T" + localTime
}

// DueIn is the moment the local time of day on date comes in loc, by the local calendar's rules for a
// time a daylight-saving change skips or repeats (localcalendar.Moment). A time that is none is
// refused (localcalendar.ErrLocalDateTime).
func DueIn(date localcalendar.Date, localTime string, loc *time.Location) (time.Time, error) {
	return localcalendar.Moment(Value(date, localTime), loc)
}

// Of is the span of the local time of day localTime (HH:MM) on date. A time that is none is
// refused (localcalendar.ErrLocalDateTime).
func Of(date localcalendar.Date, localTime string) (Span, error) {
	start, err := DueIn(date, localTime, time.FixedZone("UTC+14", int(easternmost/time.Second)))
	if err != nil {
		return Span{}, err
	}
	end, err := DueIn(date, localTime, time.FixedZone("UTC-12", int(westernmost/time.Second)))
	if err != nil {
		return Span{}, err
	}
	return Span{Start: start.UTC(), End: end.UTC()}, nil
}
