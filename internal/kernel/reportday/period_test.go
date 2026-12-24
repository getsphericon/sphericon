package reportday_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

// lateEvening is 30 November in New York and already 1 December in UTC.
var lateEvening = time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)

const newYork = "America/New_York"

func date(y int, m time.Month, d int) *time.Time {
	return new(time.Date(y, m, d, 0, 0, 0, 0, time.UTC))
}

func windowOf(t *testing.T, p reportday.Period) reportday.Window {
	t.Helper()
	w, err := p.WindowIn(lateEvening, new(newYork))
	require.NoError(t, err)
	return w
}

func ends(w reportday.Window) [2]string { return [2]string{w.First(), w.Last()} }

func TestAPeriodIsTheDatesItNamesInTheWorkspacesTimeZone(t *testing.T) {
	loc, err := timezone.Load(newYork)
	require.NoError(t, err)

	november := windowOf(t, reportday.Between(date(2026, 11, 1), date(2026, 11, 30)))

	assert.Equal(t, [2]string{"2026-11-01", "2026-11-30"}, ends(november))
	assert.True(t, november.Since.Equal(time.Date(2026, 11, 1, 0, 0, 0, 0, loc)))
	assert.True(t, november.Until.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, loc)))
	assert.Equal(t, [2]string{"2026-10-02", "2026-10-31"}, ends(november.Previous()))
}

func TestAPeriodWithoutADateIsThirtyDays(t *testing.T) {
	neither := windowOf(t, reportday.Between(nil, nil))
	noFrom := windowOf(t, reportday.Between(nil, date(2026, 9, 30)))
	noTo := windowOf(t, reportday.Between(date(2026, 11, 28), nil))

	assert.Equal(t, [2]string{"2026-11-01", "2026-11-30"}, ends(neither))
	assert.Equal(t, [2]string{"2026-09-01", "2026-09-30"}, ends(noFrom))
	assert.Equal(t, [2]string{"2026-11-28", "2026-11-30"}, ends(noTo))
}

func TestAPeriodThatCannotBeReadIsRefused(t *testing.T) {
	refusals := map[string]struct {
		period reportday.Period
		want   error
	}{
		"after today":          {reportday.Between(date(2026, 11, 1), date(2026, 12, 1)), reportday.ErrPeriodAhead},
		"begins after it ends": {reportday.Between(date(2026, 11, 2), date(2026, 11, 1)), reportday.ErrPeriodReversed},
		"367 days":             {reportday.Between(date(2025, 11, 29), date(2026, 11, 30)), reportday.ErrPeriodTooLong},
		"centuries":            {reportday.Between(date(1, 1, 1), date(2026, 11, 30)), reportday.ErrPeriodTooLong},
	}
	for name, tc := range refusals {
		t.Run(name, func(t *testing.T) {
			_, err := tc.period.WindowIn(lateEvening, new(newYork))
			require.ErrorIs(t, err, tc.want)
		})
	}

	longest := windowOf(t, reportday.Between(date(2025, 11, 30), date(2026, 11, 30)))
	assert.Equal(t, [2]string{"2025-11-30", "2026-11-30"}, ends(longest))
}

func TestAWeekBeginsOnMondayAndAMonthOnItsFirst(t *testing.T) {
	w := windowOf(t, reportday.Between(date(2026, 10, 30), date(2026, 11, 10)))

	weeks, err := w.By(reportday.IntervalWeek)
	require.NoError(t, err)
	months, err := w.By(reportday.IntervalMonth)
	require.NoError(t, err)

	endsOf := func(w reportday.Window, _ int) [2]string { return ends(w) }
	assert.Equal(t, [][2]string{{"2026-10-30", "2026-11-01"}, {"2026-11-02", "2026-11-08"}, {"2026-11-09", "2026-11-10"}}, lo.Map(weeks, endsOf))
	assert.Equal(t, [][2]string{{"2026-10-30", "2026-10-31"}, {"2026-11-01", "2026-11-10"}}, lo.Map(months, endsOf))
}

func TestDaysAreRefusedOverALongPeriod(t *testing.T) {
	_, err := windowOf(t, reportday.Between(date(2026, 8, 30), date(2026, 11, 30))).By(reportday.IntervalDay)
	require.ErrorIs(t, err, reportday.ErrIntervalTooFine)

	_, err = windowOf(t, reportday.Between(date(2026, 8, 31), date(2026, 11, 30))).By(reportday.IntervalDay)
	require.NoError(t, err)
}

func TestTheRunsOfAnIntervalAreThePeriodWithoutGaps(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		zone := rapid.SampledFrom(zones).Draw(t, "zone")
		now := time.Unix(rapid.Int64Range(1_600_000_000, 1_900_000_000).Draw(t, "now"), 0)
		w, err := reportday.Last(rapid.IntRange(1, 92).Draw(t, "days")).WindowIn(now, &zone)
		require.NoError(t, err)

		runs, err := w.By(rapid.SampledFrom([]reportday.Interval{reportday.IntervalDay, reportday.IntervalWeek, reportday.IntervalMonth}).Draw(t, "interval"))

		require.NoError(t, err)
		require.Equal(t, w.Dates, lo.FlatMap(runs, func(r reportday.Window, _ int) []string { return r.Dates }))
		at := w.Since
		for _, r := range runs {
			require.True(t, at.Equal(r.Since))
			at = r.Until
		}
		require.True(t, at.Equal(w.Until))
		for _, r := range runs {
			before := r.Since.Add(-time.Nanosecond).In(r.Loc)
			require.Equal(t, r.First(), r.Since.In(r.Loc).Format(reportday.Format), "a run begins on its first day")
			require.Less(t, before.Format(reportday.Format), r.First(), "and at its first instant")
		}
	})
}

func TestASeriesIsByDayUpTo92DaysAndByWeekBeyond(t *testing.T) {
	endsOf := func(w reportday.Window, _ int) [2]string { return ends(w) }

	days := windowOf(t, reportday.Between(date(2026, 8, 31), date(2026, 11, 30))).Steps()
	weeks := windowOf(t, reportday.Between(date(2026, 8, 30), date(2026, 11, 30))).Steps()

	assert.Equal(t, [][2]string{{"2026-08-31", "2026-08-31"}, {"2026-09-01", "2026-09-01"}}, lo.Map(days[:2], endsOf))
	assert.Equal(t, [2]string{"2026-11-30", "2026-11-30"}, ends(days[len(days)-1]))
	assert.Equal(t, [][2]string{{"2026-08-30", "2026-08-30"}, {"2026-08-31", "2026-09-06"}}, lo.Map(weeks[:2], endsOf))
	assert.Equal(t, [2]string{"2026-11-30", "2026-11-30"}, ends(weeks[len(weeks)-1]))
}

func TestAPointOfASeriesSumsTheDaysOfItsStep(t *testing.T) {
	weeks, err := windowOf(t, reportday.Between(date(2026, 10, 30), date(2026, 11, 10))).By(reportday.IntervalWeek)
	require.NoError(t, err)
	byDay := map[string]int{"2026-10-30": 1, "2026-11-01": 2, "2026-11-10": 4, "2026-11-11": 8}

	sums := reportday.Series(weeks, byDay, func(a, b int) int { return a + b }, func(_ reportday.Window, n int) int { return n })

	assert.Equal(t, []int{3, 0, 4}, sums)
}
