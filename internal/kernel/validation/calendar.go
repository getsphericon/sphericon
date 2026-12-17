package validation

import (
	"errors"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/localcalendarbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/vocabulary/localcalendar"
)

// ParseSchedule is localcalendar.NewSchedule read from input: an offset beyond the contract's
// DateOffsetDays is refused on offsetDays (ErrOutOfRange) and a local time not of its LocalTime on
// localTime (ErrPatternMismatch), each with the code and message of the kernel's one form.
func ParseSchedule(recurrence localcalendar.Recurrence, offsetDays int, localTime string) (localcalendar.Schedule, error) {
	schedule, err := localcalendar.NewSchedule(recurrence, offsetDays, localTime)
	if err != nil {
		return localcalendar.Schedule{}, refuseCalendar(err)
	}
	return schedule, nil
}

// ParseTimeOfDay is localcalendar.NewTimeOfDay read from input: a local time not of the contract's
// LocalTime is refused on localTime (ErrPatternMismatch).
func ParseTimeOfDay(localTime string, weekdays []localcalendar.Weekday) (localcalendar.TimeOfDay, error) {
	timeOfDay, err := localcalendar.NewTimeOfDay(localTime, weekdays)
	if err != nil {
		return localcalendar.TimeOfDay{}, refuseCalendar(err)
	}
	return timeOfDay, nil
}

// ParseMoment is localcalendar.Moment read from input: a value of another shape, or a date the calendar
// does not have, is refused on field (ErrPatternMismatch), as is any other error.
func ParseMoment(field, value string, loc *time.Location) (time.Time, error) {
	at, err := localcalendar.Moment(value, loc)
	if err != nil {
		return time.Time{}, patternRefusal(field)
	}
	return at, nil
}

// ParseISOMoment reads a bare date or an ISO date-time in the caller's Workspace zone.
func ParseISOMoment(field, value string, loc *time.Location) (time.Time, error) {
	at, err := localcalendar.ISOMoment(value, loc)
	if err != nil {
		return time.Time{}, patternRefusal(field)
	}
	return at, nil
}

// refuseCalendar turns each refusal of the calendar a joined error holds into the refusal of its
// field, in the order the calendar reported them; the recurrence and weekday errors pass as they are,
// for the caller to refuse, and any other error is refused as an invalid value (ErrPatternMismatch).
func refuseCalendar(err error) error {
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		parts := joined.Unwrap()
		refused := make([]error, len(parts))
		for i, part := range parts {
			refused[i] = refuseCalendar(part)
		}
		return errors.Join(refused...)
	}
	switch {
	case errors.Is(err, localcalendar.ErrOffsetDays):
		return ErrOutOfRange.On(fieldname.OffsetDays).Args(map[string]any{
			argField: fieldname.OffsetDays,
			argMin:   localcalendarbounds.DateOffsetDaysMin,
			argMax:   localcalendarbounds.DateOffsetDaysMax,
		})
	case errors.Is(err, localcalendar.ErrLocalTime):
		return patternRefusal(fieldname.LocalTime)
	case errors.Is(err, localcalendar.ErrRecurrence),
		errors.Is(err, localcalendar.ErrWeekday),
		errors.Is(err, localcalendar.ErrRepeatedWeekday):
		// The callers name these themselves (a Wait until's step, a Trigger's date).
		return err
	}
	return patternRefusal("")
}

func patternRefusal(field string) error {
	return ErrPatternMismatch.On(field).Args(map[string]any{argField: field})
}
