// Package seriesdef is what a Broadcast series' version is made of and what its occurrences come to
// (ADR 0135). It is a leaf, so the ent schema types its columns with it.
package seriesdef

import (
	"fmt"
	"slices"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// Recurrence is how often a series sends. It is a closed enum (rule 19 of REVIEW.md).
type Recurrence string

const (
	// Weekly is on chosen weekdays; all seven make it daily.
	Weekly Recurrence = "weekly"
	// Monthly is on one day of every month.
	Monthly Recurrence = "monthly"
)

var recurrenceOrder = closedset.Order[Recurrence]{Weekly: 0, Monthly: 1}

// Values is every recurrence as a string.
func (Recurrence) Values() []string { return recurrenceOrder.Values() }

// Schedule is when a series sends, in the Workspace time zone.
type Schedule struct {
	Recurrence Recurrence `json:"recurrence"`
	// LocalTime is the time of day, `HH:MM`.
	LocalTime string `json:"localTime"`
	// Weekdays are the days of a weekly schedule, at least one; none on a monthly one.
	Weekdays []localcalendar.Weekday `json:"weekdays,omitempty"`
	// DayOfMonth is the day of a monthly schedule, from 1 through 31, the last day of a month that
	// lacks it; 0 on a weekly one.
	DayOfMonth int `json:"dayOfMonth,omitempty"`
}

// Equal reports whether the two schedules come at the same moments, whatever order their days are
// written in.
func (s Schedule) Equal(other Schedule) bool {
	sorted := func(days []localcalendar.Weekday) []localcalendar.Weekday { return slices.Sorted(slices.Values(days)) }
	return s.Recurrence == other.Recurrence && s.LocalTime == other.LocalTime && s.DayOfMonth == other.DayOfMonth &&
		slices.Equal(sorted(s.Weekdays), sorted(other.Weekdays))
}

// calendar is the schedule in the form the local calendar counts.
type calendar interface {
	Next(after time.Time, loc *time.Location) time.Time
}

func (s Schedule) calendar() (calendar, error) {
	switch s.Recurrence {
	case Weekly:
		return localcalendar.NewTimeOfDay(s.LocalTime, s.Weekdays)
	case Monthly:
		return localcalendar.NewDayOfMonth(s.LocalTime, s.DayOfMonth)
	}
	return nil, fmt.Errorf("%w: %q", localcalendar.ErrRecurrence, s.Recurrence)
}

// Between are the schedule's occurrences after from, up to and with to, in loc.
func (s Schedule) Between(from, to time.Time, loc *time.Location) ([]time.Time, error) {
	cal, err := s.calendar()
	if err != nil {
		return nil, err
	}
	var found []time.Time
	// A moment is kept to the microsecond, so the next one that can be stored is one after it.
	for at := cal.Next(from.Add(time.Microsecond), loc); !at.After(to); at = cal.Next(at.Add(time.Microsecond), loc) {
		found = append(found, at)
	}
	return found, nil
}

// Next is the schedule's first occurrence after the moment given, in loc.
func (s Schedule) Next(after time.Time, loc *time.Location) (time.Time, error) {
	cal, err := s.calendar()
	if err != nil {
		return time.Time{}, err
	}
	return cal.Next(after.Add(time.Microsecond), loc), nil
}
