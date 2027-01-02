package seriescheck_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/seriescheck"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

func TestAScheduleThatNeverComesIsRefusedOnItsField(t *testing.T) {
	monday := []localcalendar.Weekday{localcalendar.Monday}
	cases := []struct {
		name  string
		in    seriesdef.Schedule
		field string
	}{
		{"no time of day", seriesdef.Schedule{Recurrence: seriesdef.Weekly, LocalTime: "24:00", Weekdays: monday}, "schedule.localTime"},
		{"no weekday", seriesdef.Schedule{Recurrence: seriesdef.Weekly, LocalTime: "09:00"}, "schedule.weekdays"},
		{"no such weekday", seriesdef.Schedule{Recurrence: seriesdef.Weekly, LocalTime: "09:00", Weekdays: []localcalendar.Weekday{"someday"}}, "schedule.weekdays"},
		{"a day before the first", seriesdef.Schedule{Recurrence: seriesdef.Monthly, LocalTime: "09:00"}, "schedule.dayOfMonth"},
		{"a day no month has", seriesdef.Schedule{Recurrence: seriesdef.Monthly, LocalTime: "09:00", DayOfMonth: 32}, "schedule.dayOfMonth"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := seriescheck.Schedule(c.in)

			var refused *validation.RefusalError
			require.ErrorAs(t, err, &refused)
			assert.Equal(t, c.field, refused.Field())
		})
	}
}

// A schedule keeps only what its recurrence reads.
func TestAScheduleDropsWhatItsRecurrenceDoesNotRead(t *testing.T) {
	both := seriesdef.Schedule{LocalTime: "09:00", Weekdays: []localcalendar.Weekday{localcalendar.Monday}, DayOfMonth: 31}
	weekly, monthly := both, both
	weekly.Recurrence, monthly.Recurrence = seriesdef.Weekly, seriesdef.Monthly

	gotWeekly, weeklyErr := seriescheck.Schedule(weekly)
	gotMonthly, monthlyErr := seriescheck.Schedule(monthly)

	require.NoError(t, weeklyErr)
	require.NoError(t, monthlyErr)
	assert.Equal(t, seriesdef.Schedule{Recurrence: seriesdef.Weekly, LocalTime: "09:00", Weekdays: both.Weekdays}, gotWeekly)
	assert.Equal(t, seriesdef.Schedule{Recurrence: seriesdef.Monthly, LocalTime: "09:00", DayOfMonth: 31}, gotMonthly)
}

func TestTheAddressOfAFeedIsAnHTTPSOneWithNoPassword(t *testing.T) {
	kept, err := seriescheck.FeedURL(new("  https://blog.example.com/feed.xml "))
	require.NoError(t, err)
	assert.Equal(t, new("https://blog.example.com/feed.xml"), kept)

	blank, err := seriescheck.FeedURL(new(" "))
	require.NoError(t, err)
	assert.Nil(t, blank)

	for _, raw := range []string{
		"http://blog.example.com/feed.xml", "https://ann:secret@blog.example.com/feed.xml", "/feed.xml", "https:///feed.xml", "file:///etc/passwd",
		"https://blog.example.com/" + strings.Repeat("a", 2048),
	} {
		_, err := seriescheck.FeedURL(&raw)

		var refused *validation.RefusalError
		require.ErrorAs(t, err, &refused, raw)
		assert.Equal(t, "feedUrl", refused.Field())
	}
}
