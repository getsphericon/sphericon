// Package localcalendar is the local calendar of ADR 0126: every calendar moment a date Trigger
// and a Wait until read, computed from a calendar date, a local time and a zone. It touches no
// database and keeps no clock: the caller passes "now".
//
// Its calendar rules: a local time a daylight-saving change skips is the first moment after the
// gap, one that occurs twice is the first of the two, and 29 February is 28 February in a year
// without it.
package localcalendar

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/libs/calendar/localcalendarbounds"
)

// Date is a calendar date, with no time or zone.
type Date struct {
	year  int
	month time.Month
	day   int
}

// NewDate is the calendar date of year, month and day, normalized as time.Date normalizes them.
func NewDate(year int, month time.Month, day int) Date {
	return DateOf(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
}

// DateOf is the calendar date t reads in its own location, never moved into another zone: a
// value that is a date already, such as a date column's, is its own year, month and day.
func DateOf(t time.Time) Date {
	year, month, day := t.Date()
	return Date{year: year, month: month, day: day}
}

// String is the date as YYYY-MM-DD.
func (d Date) String() string { return d.Midnight().Format(time.DateOnly) }

// MonthDay is the date's month and day as one number, month × 100 + day: 14 March is 314. It
// orders the days of a year as the calendar does.
func (d Date) MonthDay() int { return int(d.month)*100 + d.day }

// Midnight is the date's start in UTC, the instant its calendar arithmetic runs on and the value a
// date column holds.
func (d Date) Midnight() time.Time { return time.Date(d.year, d.month, d.day, 0, 0, 0, 0, time.UTC) }

// AddDays is the date days calendar days after d (before it when negative).
func (d Date) AddDays(days int) Date { return DateOf(d.Midnight().AddDate(0, 0, days)) }

// Weekday is the day of the week the date falls on, by the contract's name.
func (d Date) Weekday() Weekday { return Weekday(strings.ToLower(d.weekday().String())) }

// At is the moment the minute of the day (0 for 00:00 to 1439 for 23:59) reads on the date in loc,
// by the calendar rules of the package: a minute a daylight-saving change skips is the first moment
// after the gap, one that occurs twice the first of the two.
func (d Date) At(minute int, loc *time.Location) time.Time {
	wall := d.Midnight().Add(time.Duration(minute) * time.Minute)
	// Every instant that may read as wall in loc lies within a day of wall read as UTC, and the
	// offsets in effect over those two days are the ones at their ends and middle.
	var first time.Time
	for _, probe := range []time.Time{wall.Add(-24 * time.Hour), wall, wall.Add(24 * time.Hour)} {
		at := readWith(wall, probe, loc)
		reads := at.In(loc)
		if sameWall(reads, wall) && (first.IsZero() || at.Before(first)) {
			first = at
		}
	}
	if !first.IsZero() {
		return first.In(loc)
	}
	// No instant reads as wall: the change skipped it. Read with the offset before the change, it
	// lands after the change, in the zone that begins at the first moment after the gap.
	after := readWith(wall, wall.Add(-24*time.Hour), loc)
	zone := after.In(loc)
	start, _ := zone.ZoneBounds()
	return start.In(loc)
}

// weekday is the day of the week the date falls on.
func (d Date) weekday() time.Weekday { return d.Midnight().Weekday() }

// in is the date's day and month in year; 29 February is 28 February in a year without it.
func (d Date) in(year int) Date {
	if d.month == time.February && d.day == 29 && !isLeap(year) {
		return Date{year: year, month: time.February, day: 28}
	}
	return Date{year: year, month: d.month, day: d.day}
}

func isLeap(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// isoLayouts are the ISO forms of a date: a date-time with an offset (RFC 3339, "Z" or "+03:00",
// fractional seconds allowed), one without an offset and a bare date. A slash form such as
// 01/15/2026 is read month-first by some tools and day-first by others, so it is no date.
var isoLayouts = []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", time.DateOnly}

// ISOMoment reads the supported ISO date forms as instants. A date-time with an explicit
// offset names its own instant. The zone loc supplies the clock and midnight otherwise.
func ISOMoment(value string, loc *time.Location) (time.Time, error) {
	if localDateTimePattern.MatchString(value) {
		return Moment(value, loc)
	}
	var err error
	for _, layout := range isoLayouts {
		var at time.Time
		at, err = time.ParseInLocation(layout, value, loc)
		if err == nil {
			return at, nil
		}
	}
	return time.Time{}, err
}

// ISODate is the calendar date an ISO form reads in loc: a date-time with an offset is moved into
// loc, one without an offset and a bare date keep their own date, whatever the clock of loc skips
// that day. It is false for a value in no ISO form.
func ISODate(value string, loc *time.Location) (Date, bool) {
	zoned, err := time.Parse(time.RFC3339Nano, value)
	if err == nil {
		return DateOf(zoned.In(loc)), true
	}
	for _, layout := range isoLayouts[1:] {
		local, err := time.Parse(layout, value)
		if err == nil {
			return DateOf(local), true
		}
	}
	return Date{}, false
}

// The refusals of a constructor, matched with errors.Is. They carry no code and no message:
// validation's ParseSchedule, ParseTimeOfDay and ParseMoment turn them into the refusal of the field that
// held the value.
var (
	// ErrOffsetDays is an offset in days beyond the contract's DateOffsetDays.
	ErrOffsetDays = errors.New("offset out of range")
	// ErrLocalTime is a local time that is not of the contract's LocalTime shape.
	ErrLocalTime = errors.New("malformed local time")
	// ErrLocalDateTime is a local date and time that is not of the contract's LocalDateTime shape
	// or names a date the calendar does not have.
	ErrLocalDateTime = errors.New("malformed local date and time")
	// ErrRecurrence is a recurrence that is no DateRecurrence of the contract.
	ErrRecurrence = errors.New("unknown recurrence")
	// ErrWeekday is a name that is no Weekday of the contract.
	ErrWeekday         = errors.New("unknown weekday")
	ErrRepeatedWeekday = errors.New("repeated weekday")
)

var (
	localTimePattern     = regexp.MustCompile(localcalendarbounds.LocalTimePattern)
	localDateTimePattern = regexp.MustCompile(localcalendarbounds.LocalDateTimePattern)
)

// localTimeLayout is a local time of the contract's shape (LocalTime).
const localTimeLayout = "15:04"

// MinuteOfDay reads a local time of the contract's shape (LocalTime: HH:MM from 00:00 to 23:59) as
// minutes since midnight, from 0 through 1439, or refuses it (ErrLocalTime).
func MinuteOfDay(value string) (int, error) {
	if !localTimePattern.MatchString(value) {
		return 0, fmt.Errorf("%w: %q", ErrLocalTime, value)
	}
	clock, err := time.Parse(localTimeLayout, value)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrLocalTime, value)
	}
	return MinuteOf(clock), nil
}

// MinuteOf is the minute of the day t's clock reads.
func MinuteOf(t time.Time) int { return t.Hour()*60 + t.Minute() }

// localDateTimeLayout is a local date and time of the contract's shape (LocalDateTime).
const localDateTimeLayout = "2006-01-02T15:04"

// Moment is the moment a local date and time of the contract's shape (LocalDateTime:
// YYYY-MM-DDTHH:MM) names in loc, by the calendar rules of the package; a value of another shape, or
// a date the calendar does not have (30 February), is refused (ErrLocalDateTime).
func Moment(value string, loc *time.Location) (time.Time, error) {
	if !localDateTimePattern.MatchString(value) {
		return time.Time{}, fmt.Errorf("%w: %q", ErrLocalDateTime, value)
	}
	wall, err := time.Parse(localDateTimeLayout, value)
	if err != nil {
		// The pattern admits a day past its month's end, which no instant reads as.
		return time.Time{}, fmt.Errorf("%w: %q", ErrLocalDateTime, value)
	}
	return DateOf(wall).At(MinuteOf(wall), loc), nil
}

// readWith is the instant the wall-clock time wall names under the offset loc has at probe.
func readWith(wall, probe time.Time, loc *time.Location) time.Time {
	_, offset := probe.In(loc).Zone()
	return wall.Add(-time.Duration(offset) * time.Second)
}

func sameWall(t, wall time.Time) bool {
	y, mo, d := t.Date()
	return y == wall.Year() && mo == wall.Month() && d == wall.Day() && t.Hour() == wall.Hour() && t.Minute() == wall.Minute()
}

// Schedule is when a date's occurrences come: its recurrence, an offset in whole days from the
// date and a local time on the day the offset lands on.
type Schedule struct {
	recurrence Recurrence
	offsetDays int
	minute     int // of the day, the local time
}

// NewSchedule is the schedule of the recurrence, offset and local time given, or the refusal of
// every one out of bounds, joined: ErrRecurrence, ErrOffsetDays for an offset beyond the contract's
// DateOffsetDays and ErrLocalTime for a local time not of its LocalTime.
func NewSchedule(recurrence Recurrence, offsetDays int, localTime string) (Schedule, error) {
	var errs []error
	if !slices.Contains(Recurrences, recurrence) {
		errs = append(errs, fmt.Errorf("%w: %q", ErrRecurrence, recurrence))
	}
	if offsetDays < localcalendarbounds.DateOffsetDaysMin || offsetDays > localcalendarbounds.DateOffsetDaysMax {
		errs = append(errs, fmt.Errorf("%w: %d", ErrOffsetDays, offsetDays))
	}
	minute, err := MinuteOfDay(localTime)
	if err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return Schedule{}, errors.Join(errs...)
	}
	return Schedule{recurrence: recurrence, offsetDays: offsetDays, minute: minute}, nil
}

// Moment is the moment of date's occurrence in the anniversary year given, in loc. The
// anniversary year is the year of the date the offset counts from, so "3 days before" 2 January
// falls on 30 December of the year before. A yearly date has none in its own year or before; a
// once date has one only in its own year.
func (s Schedule) Moment(date Date, year int, loc *time.Location) (time.Time, bool) {
	switch s.recurrence {
	case Yearly:
		if year <= date.year {
			return time.Time{}, false
		}
	case Once:
		if year != date.year {
			return time.Time{}, false
		}
	}
	day := date.in(year).AddDays(s.offsetDays)
	return day.At(s.minute, loc), true
}

// Occurrence is one occurrence of a date: its anniversary year and its moment.
type Occurrence struct {
	Year int
	At   time.Time
}

// Next is date's first occurrence at or after the moment given, in loc: an occurrence at that very
// moment is ahead. A yearly date always has one; a once date has none once its own has passed.
func (s Schedule) Next(date Date, after time.Time, loc *time.Location) (Occurrence, bool) {
	if s.recurrence == Once {
		at, _ := s.Moment(date, date.year, loc)
		return Occurrence{Year: date.year, At: at}, !at.Before(after)
	}
	// An offset of up to a year moves an anniversary year's moment into the calendar year before or
	// after it, and each year's moment is later than the one before.
	local := after.In(loc)
	for year := max(date.year+1, local.Year()-2); ; year++ {
		at, _ := s.Moment(date, year, loc)
		if !at.Before(after) {
			return Occurrence{Year: year, At: at}, true
		}
	}
}

// TimeOfDay is a local time on chosen weekdays, every day when none is chosen.
type TimeOfDay struct {
	minute   int     // of the day, the local time
	weekdays [7]bool // by time.Weekday; all false is every day
}

// NewTimeOfDay is the local time on the weekdays named, or the refusal of every part out of bounds,
// joined: ErrLocalTime for a local time not of the contract's LocalTime, ErrWeekday and
// ErrRepeatedWeekday.
func NewTimeOfDay(localTime string, weekdays []Weekday) (TimeOfDay, error) {
	var errs []error
	minute, err := MinuteOfDay(localTime)
	if err != nil {
		errs = append(errs, err)
	}
	var days [7]bool
	for _, name := range weekdays {
		day, ok := weekday(name)
		switch {
		case !ok:
			errs = append(errs, fmt.Errorf("%w: %q", ErrWeekday, name))
		case days[day]:
			errs = append(errs, fmt.Errorf("%w: %q", ErrRepeatedWeekday, name))
		default:
			days[day] = true
		}
	}
	if len(errs) > 0 {
		return TimeOfDay{}, errors.Join(errs...)
	}
	return TimeOfDay{minute: minute, weekdays: days}, nil
}

// weekday is the day a Weekday of the contract names: its ISO name is Go's in lower case.
func weekday(name Weekday) (time.Weekday, bool) {
	for day := time.Sunday; day <= time.Saturday; day++ {
		if string(name) == strings.ToLower(day.String()) {
			return day, true
		}
	}
	return 0, false
}

// takes reports whether the time of day comes on the weekday.
func (w TimeOfDay) takes(day time.Weekday) bool {
	return w.weekdays == [7]bool{} || w.weekdays[day]
}

// Next is the first moment of the local time on a chosen weekday at or after the moment given, in
// loc: one at that very moment is ahead.
func (w TimeOfDay) Next(after time.Time, loc *time.Location) time.Time {
	local := after.In(loc)
	today := DateOf(local)
	// The same weekday a week on is the last day the search can reach.
	for days := 0; ; days++ {
		day := today.AddDays(days)
		if !w.takes(day.weekday()) {
			continue
		}
		at := day.At(w.minute, loc)
		if !at.Before(after) {
			return at
		}
	}
}

// ErrDayOfMonth is a day of the month that no month has.
var ErrDayOfMonth = errors.New("day of the month out of range")

// LastDayOfMonth is the last day the longest month has.
const LastDayOfMonth = 31

// DayOfMonth is a local time on one day of every month; a day the month lacks is its last day.
type DayOfMonth struct {
	day    int
	minute int // of the day, the local time
}

// NewDayOfMonth is the local time on the day of every month given, from 1 through 31, or the refusal of
// every part out of bounds, joined: ErrDayOfMonth, and ErrLocalTime for a local time not of the
// contract's LocalTime.
func NewDayOfMonth(localTime string, day int) (DayOfMonth, error) {
	var errs []error
	minute, err := MinuteOfDay(localTime)
	if err != nil {
		errs = append(errs, err)
	}
	if day < 1 || day > LastDayOfMonth {
		errs = append(errs, fmt.Errorf("%w: %d", ErrDayOfMonth, day))
	}
	if len(errs) > 0 {
		return DayOfMonth{}, errors.Join(errs...)
	}
	return DayOfMonth{day: day, minute: minute}, nil
}

// Next is the first moment of the local time on the day of a month at or after the moment given, in
// loc: one at that very moment is ahead.
func (d DayOfMonth) Next(after time.Time, loc *time.Location) time.Time {
	local := after.In(loc)
	for months := 0; ; months++ {
		first := NewDate(local.Year(), local.Month()+time.Month(months), 1)
		// Day 0 of a month is the last day of the one before it.
		last := NewDate(first.year, first.month+1, 0)
		at := NewDate(first.year, first.month, min(d.day, last.day)).At(d.minute, loc)
		if !at.Before(after) {
			return at
		}
	}
}
