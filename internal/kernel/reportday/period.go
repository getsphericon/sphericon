package reportday

import (
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

const (
	// defaultDays is the length of a period whose first day is not named (ADR 0370).
	defaultDays = 30
	// MaxDays is the longest period a request may name.
	MaxDays = 366
	// maxDailyDays is the longest period a series by day covers.
	maxDailyDays = 92
)

// The refusals of a period a request names.
var (
	ErrPeriodReversed  = validation.RefuseField(fieldname.From, "reportday: the period begins after it ends", i18n.ErrorsReportPeriodReversed)
	ErrPeriodTooLong   = validation.RefuseField(fieldname.From, "reportday: the period is too long", i18n.ErrorsReportPeriodTooLong)
	ErrPeriodAhead     = validation.RefuseField(fieldname.To, "reportday: the period ends after today", i18n.ErrorsReportPeriodAhead)
	ErrIntervalTooFine = validation.RefuseField(fieldname.Interval, "reportday: the interval is too fine for the period", i18n.ErrorsReportIntervalTooFine)
)

// Period is the Report days a report is asked for, before the Workspace's time zone and the clock
// make a Window of it. The zero Period is the last 30 days, today included.
type Period struct {
	// days is the length of a trailing period, 0 for one named by its dates.
	days     int
	from, to *time.Time
}

// Last is the last days Report days, today included.
func Last(days int) Period { return Period{days: days} }

// Between is the period from one calendar date to another, both included. Without from it is the 30
// days that end on to, and without to it ends today.
func Between(from, to *time.Time) Period { return Period{from: from, to: to} }

// WindowIn is the period in the time zone a Workspace names, as TrailingIn takes it. A period that
// begins after it ends, ends after today or is longer than MaxDays is refused.
func (p Period) WindowIn(now time.Time, zone *string) (Window, error) {
	if p.days > 0 {
		return TrailingIn(now, zone, p.days)
	}
	loc, err := timezone.Location(zone)
	if err != nil {
		return Window{}, err
	}
	today := civil(now.In(loc))
	to := today
	if p.to != nil {
		to = civil(*p.to)
	}
	from := to.AddDate(0, 0, 1-defaultDays)
	if p.from != nil {
		from = civil(*p.from)
	}
	days := int(to.Sub(from)/(24*time.Hour)) + 1
	switch {
	case to.After(today):
		return Window{}, ErrPeriodAhead.Args(map[string]any{"Today": today.Format(Format)})
	case from.After(to):
		return Window{}, ErrPeriodReversed
	case days > MaxDays:
		return Window{}, ErrPeriodTooLong.Args(map[string]any{"Max": MaxDays})
	}
	y, m, d := from.Date()
	return span(loc, y, m, d, days), nil
}

// civil is the calendar date of t at midnight in UTC, where every day has 24 hours.
func civil(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// Interval is the step of a series.
type Interval string

const (
	IntervalDay   Interval = "day"
	IntervalWeek  Interval = "week"
	IntervalMonth Interval = "month"
)

// By cuts w into runs of its days, oldest first: each day, each week from Monday or each calendar
// month. The first and the last run hold only their days in w. Days are refused over more than 92.
func (w Window) By(interval Interval) ([]Window, error) {
	if interval == IntervalDay && len(w.Dates) > maxDailyDays {
		return nil, ErrIntervalTooFine.Args(map[string]any{"Max": maxDailyDays})
	}
	return w.cut(interval), nil
}

// Steps are the runs a frontend's series has a point for: each day of a period of at most 92 days, and
// each week of a longer one (ADR 0377).
func (w Window) Steps() []Window {
	if len(w.Dates) > maxDailyDays {
		return w.cut(IntervalWeek)
	}
	return w.cut(IntervalDay)
}

// Sum adds up the values of the Report days of w in byDay, the zero value when none has one.
func Sum[V any](w Window, byDay map[string]V, add func(a, b V) V) V {
	return lo.Reduce(w.Dates, func(total V, day string, _ int) V { return add(total, byDay[day]) }, *new(V))
}

// Series lists one point per step, oldest first: point builds each from the Sum of its days, so a
// series has every step of its window and sums to its figures.
func Series[V, P any](steps []Window, byDay map[string]V, add func(a, b V) V, point func(step Window, v V) P) []P {
	return lo.Map(steps, func(step Window, _ int) P { return point(step, Sum(step, byDay, add)) })
}

func (w Window) cut(interval Interval) []Window {
	y, m, d := w.Since.In(w.Loc).Date()
	first := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	runs := lo.PartitionBy(lo.Range(len(w.Dates)), func(i int) time.Time {
		return interval.start(first.AddDate(0, 0, i))
	})
	return lo.Map(runs, func(run []int, _ int) Window { return span(w.Loc, y, m, d+run[0], len(run)) })
}

// start is the first day of the run the calendar date day is in.
func (i Interval) start(day time.Time) time.Time {
	switch i {
	case IntervalWeek:
		sinceMonday := (int(day.Weekday()) + 6) % 7
		return day.AddDate(0, 0, -sinceMonday)
	case IntervalMonth:
		return time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	case IntervalDay:
	}
	return day
}
