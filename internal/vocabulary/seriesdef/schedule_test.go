package seriesdef_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

func at(t *testing.T, moment string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, moment)
	require.NoError(t, err)
	return parsed
}

// An occurrence keeps its time of day in the zone when the clocks change, comes on the last day of a month
// that lacks its day, and none at the start of the span is counted twice.
func TestTheOccurrencesOfASchedule(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)
	mondays := seriesdef.Schedule{Recurrence: seriesdef.Weekly, LocalTime: "09:00", Weekdays: []localcalendar.Weekday{localcalendar.Monday}}
	skipped := seriesdef.Schedule{Recurrence: seriesdef.Weekly, LocalTime: "02:30", Weekdays: []localcalendar.Weekday{localcalendar.Sunday}}
	lastDay := seriesdef.Schedule{Recurrence: seriesdef.Monthly, LocalTime: "09:00", DayOfMonth: 31}
	cases := []struct {
		name     string
		schedule seriesdef.Schedule
		from, to string
		want     []string
	}{
		{"weekly as the clocks go back", mondays, "2026-10-26T13:00:00Z", "2026-11-09T14:00:00Z", []string{"2026-11-02T14:00:00Z", "2026-11-09T14:00:00Z"}},
		{"weekly as the clocks go forward", mondays, "2027-03-08T13:59:59Z", "2027-03-15T13:00:00Z", []string{"2027-03-08T14:00:00Z", "2027-03-15T13:00:00Z"}},
		{"at a time the clocks skip", skipped, "2027-03-13T00:00:00Z", "2027-03-15T00:00:00Z", []string{"2027-03-14T07:00:00Z"}},
		{"on a day some months lack", lastDay, "2027-01-15T00:00:00Z", "2027-04-01T00:00:00Z", []string{"2027-01-31T14:00:00Z", "2027-02-28T14:00:00Z", "2027-03-31T13:00:00Z"}},
		{"between two occurrences", mondays, "2026-10-26T13:00:00Z", "2026-11-02T13:59:59Z", []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			found, err := c.schedule.Between(at(t, c.from), at(t, c.to), newYork)

			require.NoError(t, err)
			assert.Equal(t, c.want, lo.Map(found, func(o time.Time, _ int) string { return o.UTC().Format(time.RFC3339) }))
		})
	}
}

// The days of a schedule are a set: their order says nothing.
func TestTwoOrdersOfTheSameDaysAreOneSchedule(t *testing.T) {
	first := seriesdef.Schedule{Recurrence: seriesdef.Weekly, LocalTime: "09:00", Weekdays: []localcalendar.Weekday{localcalendar.Monday, localcalendar.Friday}}
	second := seriesdef.Schedule{Recurrence: seriesdef.Weekly, LocalTime: "09:00", Weekdays: []localcalendar.Weekday{localcalendar.Friday, localcalendar.Monday}}

	assert.True(t, first.Equal(second))
	assert.False(t, first.Equal(seriesdef.Schedule{Recurrence: seriesdef.Weekly, LocalTime: "10:00", Weekdays: first.Weekdays}))
}
