// Package window finds simultaneous openings of weekly schedules across time zones.
package window

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// OpenHours is the stretch of one day a Sending window is open: from the minute of the day StartMinute
// to the later EndMinute (1440 is midnight at the day's end).
type OpenHours struct {
	Day         localcalendar.Weekday `json:"day"`
	StartMinute int                   `json:"startMinute"`
	EndMinute   int                   `json:"endMinute"`
}

var (
	ErrOpens      = errors.New("invalid opening time")
	ErrCloses     = errors.New("invalid closing time")
	ErrHoursOrder = errors.New("closing time must follow opening time")
)

// ParseHours reads a day's opening and closing times in HH:MM. A closing
// midnight ends this day, so 00:00 to 00:00 covers the whole day.
func ParseHours(day localcalendar.Weekday, opens, closes string) (OpenHours, error) {
	start, err := localcalendar.MinuteOfDay(opens)
	if err != nil {
		return OpenHours{}, fmt.Errorf("%w: %w", ErrOpens, err)
	}
	end, err := localcalendar.MinuteOfDay(closes)
	if err != nil {
		return OpenHours{}, fmt.Errorf("%w: %w", ErrCloses, err)
	}
	if end == 0 {
		end = 24 * 60
	}
	if end <= start {
		return OpenHours{}, ErrHoursOrder
	}
	return OpenHours{Day: day, StartMinute: start, EndMinute: end}, nil
}

// Times returns the opening and closing times in HH:MM, including 00:00 for the day's end.
func (h OpenHours) Times() (opens, closes string) {
	format := func(minute int) string { return fmt.Sprintf("%02d:%02d", minute/60%24, minute%60) }
	return format(h.StartMinute), format(h.EndMinute)
}

// week is how far ahead the window is looked for: a window open at no moment of a week in every
// zone at once never is, and the message has no local time (ADR 0134).
const week = 7 * 24 * time.Hour

// Window is a Sending window: the hours of the days of the week it is open, in the local time of
// whichever zone it is read in. A day it has no hours for stays closed.
type Window struct {
	days map[localcalendar.Weekday]OpenHours
}

// NewWindow is the window open on the hours given, one stretch per day at most, as the
// Workspace's settings keep them.
func NewWindow(hours []OpenHours) Window {
	days := make(map[localcalendar.Weekday]OpenHours, len(hours))
	for _, h := range hours {
		days[h.Day] = h
	}
	return Window{days: days}
}

// openFor reports whether the window is open at local, which reads as a minute inside its day's
// hours, and the minutes from that minute to their end.
func (w Window) openFor(local time.Time) (minutes int, open bool) {
	h, ok := w.days[localcalendar.DateOf(local).Weekday()]
	minute := localcalendar.MinuteOf(local)
	return h.EndMinute - minute, ok && h.StartMinute <= minute && minute < h.EndMinute
}

// openInAll reports whether the window is open at t in every one of zones.
func (w Window) openInAll(t time.Time, zones []*time.Location) bool {
	for _, loc := range zones {
		if _, open := w.openFor(t.In(loc)); !open {
			return false
		}
	}
	return true
}

// Evaluation describes a weekly window at an instant. The zero value means
// there is no overlap in the next week.
type Evaluation struct {
	open bool
	// The next change is a closing when open and an opening when closed.
	change *time.Time
}

// HasOverlap reports whether the window is open now or opens within a week.
func (e Evaluation) HasOverlap() bool { return e.open || e.change != nil }

// Open reports whether the window is open in every zone now.
func (e Evaluation) Open() bool { return e.open }

// Opens returns the next opening when waiting, zero otherwise.
func (e Evaluation) Opens() time.Time {
	if e.open || e.change == nil {
		return time.Time{}
	}
	return *e.change
}

// Closes ends the current opening, or is nil when closed or unrestricted.
func (e Evaluation) Closes() *time.Time {
	if !e.open || e.change == nil {
		return nil
	}
	return new(*e.change)
}

// Evaluate finds the opening shared by every zone. With no zones there is no restriction.
// An overlap starts when the last zone opens, either at its scheduled time or a clock change.
func (w Window) Evaluate(at time.Time, zones []*time.Location) Evaluation {
	if w.openInAll(at, zones) {
		return Evaluation{open: true, change: w.closes(at, zones)}
	}
	until := at.Add(week)
	var candidates []time.Time
	for _, loc := range zones {
		candidates = append(candidates, w.starts(at, until, loc)...)
	}
	slices.SortFunc(candidates, time.Time.Compare)
	// Zones with one offset give the same instant.
	candidates = slices.CompactFunc(candidates, time.Time.Equal)
	for _, c := range candidates {
		if w.openInAll(c, zones) {
			return Evaluation{change: &c}
		}
	}
	return Evaluation{}
}

// starts is every moment after at and up to until at which a stretch of the window may begin in
// loc: each day's opening there, and each change of its clock, which can bring a minute inside the
// day's hours back (a fall-back change) or move past one (a spring-forward change).
func (w Window) starts(at, until time.Time, loc *time.Location) []time.Time {
	var out []time.Time
	keep := func(t time.Time) {
		if t.After(at) && !t.After(until) {
			out = append(out, t)
		}
	}
	first := localcalendar.DateOf(at.In(loc)).AddDays(-1)
	for i := range 10 {
		day := first.AddDays(i)
		if h, ok := w.days[day.Weekday()]; ok {
			keep(day.At(h.StartMinute, loc))
		}
	}
	for t := at; ; {
		_, end := t.In(loc).ZoneBounds()
		if end.IsZero() || end.After(until) {
			break
		}
		keep(end)
		t = end
	}
	return out
}

// closes finds the first instant the current open stretch ends in any zone.
// Pass an open instant. A nil result means the window never closes.
// Re-evaluate at the earlier of the local closing minute and a clock change, since a clock
// change can jump past a closing minute or repeat it. Midnight may start another open day.
func (w Window) closes(at time.Time, zones []*time.Location) *time.Time {
	if len(zones) == 0 || w.alwaysOpen() {
		return nil
	}
	var earliest time.Time
	for _, zone := range zones {
		cursor := at
		for {
			local := cursor.In(zone)
			remainingMinutes, open := w.openFor(local)
			if !open {
				break
			}
			end := cursor.Add(time.Duration(remainingMinutes)*time.Minute -
				time.Duration(local.Second())*time.Second - time.Duration(local.Nanosecond()))
			if _, change := local.ZoneBounds(); change.After(cursor) && change.Before(end) {
				end = change
			}
			cursor = end
		}
		if earliest.IsZero() || cursor.Before(earliest) {
			earliest = cursor
		}
	}
	end := earliest.UTC()
	return &end
}

func (w Window) alwaysOpen() bool {
	for _, day := range localcalendar.Weekdays {
		hours := w.days[day]
		if hours.StartMinute != 0 || hours.EndMinute != 24*60 {
			return false
		}
	}
	return true
}
