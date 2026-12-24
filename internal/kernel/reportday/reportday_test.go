package reportday_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

var zones = []string{"UTC", "America/New_York", "Europe/Berlin", "Asia/Kolkata", "Pacific/Auckland", "Australia/Lord_Howe", "America/Sao_Paulo", "America/Santiago", "America/Havana", "Atlantic/Azores", "Asia/Amman"}

func TestADaylightSavingDayIsOneBucket(t *testing.T) {
	loc, err := timezone.Load("America/New_York")
	require.NoError(t, err)

	spring := reportday.Trailing(time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC), loc, 7)
	assert.Equal(t, []string{"2026-03-04", "2026-03-05", "2026-03-06", "2026-03-07", "2026-03-08", "2026-03-09", "2026-03-10"}, spring.Dates)
	assert.Equal(t, 7*24*time.Hour-time.Hour, spring.Until.Sub(spring.Since), "the window holds the 23-hour day")

	fall := reportday.Trailing(time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC), loc, 7)
	assert.Equal(t, []string{"2026-10-28", "2026-10-29", "2026-10-30", "2026-10-31", "2026-11-01", "2026-11-02", "2026-11-03"}, fall.Dates)
	assert.Equal(t, 7*24*time.Hour+time.Hour, fall.Until.Sub(fall.Since), "the window holds the 25-hour day")
}

// datesEndingOn lists the expected labels back from the local calendar date of last.
func datesEndingOn(last time.Time, days int) []string {
	year, month, day := last.Date()
	dates := make([]string, days)
	for i := range dates {
		dates[i] = time.Date(year, month, day-days+1+i, 12, 0, 0, 0, time.UTC).Format(time.DateOnly)
	}
	return dates
}

// Clocks go forward at midnight in Santiago, so 6 September 2026 begins at 01:00, and back at 01:00 in
// Amman, so 29 October 2021 has two midnights and begins at the first.
func TestADayBeginsAtItsFirstInstantWhereClocksChangeAtMidnight(t *testing.T) {
	santiago, err := timezone.Load("America/Santiago")
	require.NoError(t, err)
	amman, err := timezone.Load("Asia/Amman")
	require.NoError(t, err)

	week := reportday.Trailing(time.Date(2026, 9, 12, 15, 0, 0, 0, time.UTC), santiago, 7)
	twice := reportday.Trailing(time.Date(2021, 10, 29, 12, 0, 0, 0, time.UTC), amman, 1)

	assert.Equal(t, time.Date(2026, 9, 6, 4, 0, 0, 0, time.UTC), week.Since.UTC())
	previous := week.Previous()
	assert.Equal(t, "2026-08-30", previous.First())
	assert.Equal(t, "2026-09-05", previous.Last())
	assert.Equal(t, time.Date(2021, 10, 28, 21, 0, 0, 0, time.UTC), twice.Since.UTC())
}

func TestTrailingWindowsAreWholeConsecutiveLocalDays(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		loc, err := timezone.Load(rapid.SampledFrom(zones).Draw(t, "zone"))
		require.NoError(t, err)
		now := time.Unix(rapid.Int64Range(1_600_000_000, 1_900_000_000).Draw(t, "now"), 0)
		days := rapid.SampledFrom([]int{7, 30, 90}).Draw(t, "days")

		w := reportday.Trailing(now, loc, days)

		expected := datesEndingOn(now.In(loc), days)
		require.Equal(t, expected, w.Dates)
		assert.False(t, now.Before(w.Since), "now is inside the window")
		assert.True(t, now.Before(w.Until), "now is inside the window")
		assert.Equal(t, w.Since.In(loc).Format(reportday.Format), w.Dates[0])
		assert.Equal(t, now.In(loc).Format(reportday.Format), w.Dates[days-1])
		before := w.Since.Add(-time.Nanosecond).In(loc).Format(reportday.Format)
		assert.Less(t, before, w.Dates[0], "the window starts at the first instant of its day")
		for i := 1; i < days; i++ {
			prev, err := time.Parse(reportday.Format, w.Dates[i-1])
			require.NoError(t, err)
			assert.Equal(t, prev.AddDate(0, 0, 1).Format(reportday.Format), w.Dates[i])
		}
	})
}

func TestThePreviousWindowIsAsManyLocalDaysEndingWhereTheWindowBegins(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		loc, err := timezone.Load(rapid.SampledFrom(zones).Draw(t, "zone"))
		require.NoError(t, err)
		now := time.Unix(rapid.Int64Range(1_600_000_000, 1_900_000_000).Draw(t, "now"), 0)
		days := rapid.SampledFrom([]int{7, 14, 30, 90}).Draw(t, "days")
		w := reportday.Trailing(now, loc, days)

		prev := w.Previous()

		lastDay := w.Since.Add(-time.Nanosecond).In(loc)
		expected := datesEndingOn(lastDay, days)
		require.Equal(t, expected, prev.Dates)
		assert.Equal(t, w.Since, prev.Until, "the previous window ends where the window begins")
		since := prev.Since.In(loc)
		before := since.Add(-time.Nanosecond).Format(reportday.Format)
		assert.Less(t, before, prev.Dates[0], "the previous window starts at the first instant of its day")
		assert.Equal(t, since.Format(reportday.Format), prev.Dates[0])
		last, err := time.Parse(reportday.Format, prev.Dates[days-1])
		require.NoError(t, err)
		assert.Equal(t, last.AddDate(0, 0, 1).Format(reportday.Format), w.Dates[0], "no day is skipped or repeated between them")
	})
}

func TestAWindowIsNamedByTheReportDaysItBeginsAndEndsOn(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		loc, err := timezone.Load(rapid.SampledFrom(zones).Draw(t, "zone"))
		require.NoError(t, err)
		now := time.Unix(rapid.Int64Range(1_600_000_000, 1_900_000_000).Draw(t, "now"), 0)
		w := reportday.Trailing(now, loc, rapid.SampledFrom([]int{7, 14, 30, 90}).Draw(t, "days"))

		first, last := w.First(), w.Last()

		assert.Equal(t, w.Since.In(loc).Format(reportday.Format), first, "the day of its first instant")
		assert.Equal(t, now.In(loc).Format(reportday.Format), last, "a trailing window ends today")
	})
}

func TestThePreviousWindowOverADaylightSavingChangeHoldsItsShortDay(t *testing.T) {
	loc, err := timezone.Load("America/New_York")
	require.NoError(t, err)

	prev := reportday.Trailing(time.Date(2026, 3, 17, 12, 0, 0, 0, time.UTC), loc, 7).Previous()

	assert.Equal(t, []string{"2026-03-04", "2026-03-05", "2026-03-06", "2026-03-07", "2026-03-08", "2026-03-09", "2026-03-10"}, prev.Dates)
	assert.Equal(t, 7*24*time.Hour-time.Hour, prev.Until.Sub(prev.Since), "the window holds the 23-hour day")
}

func TestAWorkspaceWindowIsTheTrailingWindowOfTheZoneItNames(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		zone := rapid.SampledFrom(zones).Draw(t, "zone")
		loc, err := timezone.Load(zone)
		require.NoError(t, err)
		now := time.Unix(rapid.Int64Range(1_600_000_000, 1_900_000_000).Draw(t, "now"), 0)
		days := rapid.SampledFrom([]int{7, 14, 30, 90}).Draw(t, "days")

		named, err := reportday.TrailingIn(now, &zone, days)
		require.NoError(t, err)
		unset, err := reportday.TrailingIn(now, nil, days)
		require.NoError(t, err)

		assert.Equal(t, reportday.Trailing(now, loc, days), named)
		assert.Equal(t, reportday.Trailing(now, time.UTC, days), unset, "an unset zone is UTC")
	})
}

func TestAnUnknownZoneHasNoWindow(t *testing.T) {
	zone := "Mars/Olympus_Mons"

	_, err := reportday.TrailingIn(time.Now(), &zone, 7)

	require.ErrorIs(t, err, timezone.ErrUnknown)
}

func TestAFilledSeriesHasEveryDayOfItsWindowWithItsValueOrZero(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		now := time.Unix(rapid.Int64Range(1_600_000_000, 1_900_000_000).Draw(t, "now"), 0)
		w := reportday.Trailing(now, time.UTC, rapid.SampledFrom([]int{7, 14, 30, 90}).Draw(t, "days"))
		byDay := map[string]int{}
		for _, day := range rapid.SliceOfDistinct(rapid.SampledFrom(w.Dates), rapid.ID).Draw(t, "counted") {
			byDay[day] = rapid.IntRange(1, 1000).Draw(t, "count of "+day)
		}
		type point struct {
			Day   string
			Count int
		}
		expected := make([]point, 0, len(w.Dates))
		for _, day := range w.Dates {
			expected = append(expected, point{Day: day, Count: byDay[day]})
		}

		filled := reportday.Fill(w, byDay, func(day string, n int) point { return point{Day: day, Count: n} })

		assert.Equal(t, expected, filled)
	})
}
