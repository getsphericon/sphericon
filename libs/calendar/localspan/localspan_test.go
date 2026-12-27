package localspan_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/calendar/localspan"
)

func TestTheSpanRunsFromTheTimeInTheEastmostZoneToTheTimeInTheWestmost(t *testing.T) {
	cases := []struct {
		name       string
		date       localcalendar.Date
		time       string
		start, end time.Time
	}{
		{"ten in the morning", localcalendar.NewDate(2026, time.November, 21), "10:00",
			time.Date(2026, time.November, 20, 20, 0, 0, 0, time.UTC), time.Date(2026, time.November, 21, 22, 0, 0, 0, time.UTC)},
		{"midnight", localcalendar.NewDate(2026, time.November, 21), "00:00",
			time.Date(2026, time.November, 20, 10, 0, 0, 0, time.UTC), time.Date(2026, time.November, 21, 12, 0, 0, 0, time.UTC)},
		{"the last minute of the year", localcalendar.NewDate(2026, time.December, 31), "23:59",
			time.Date(2026, time.December, 31, 9, 59, 0, 0, time.UTC), time.Date(2027, time.January, 1, 11, 59, 0, 0, time.UTC)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			span, err := localspan.Of(c.date, c.time)

			require.NoError(t, err)
			assert.True(t, c.start.Equal(span.Start), "starts %v, not %v", span.Start, c.start)
			assert.True(t, c.end.Equal(span.End), "ends %v, not %v", span.End, c.end)
			assert.Equal(t, 26*time.Hour, span.End.Sub(span.Start))
		})
	}
}

func TestATimeOfDayThatIsNoneIsRefused(t *testing.T) {
	_, err := localspan.Of(localcalendar.NewDate(2026, time.November, 21), "24:00")

	require.ErrorIs(t, err, localcalendar.ErrLocalDateTime)
}
