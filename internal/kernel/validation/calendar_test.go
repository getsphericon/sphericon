package validation_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/localcalendar"
)

func TestScheduleRefusesEachPartOutOfBoundsOnItsField(t *testing.T) {
	_, err := validation.NewSchedule("monthly", 400, "25:00")

	require.ErrorIs(t, err, localcalendar.ErrRecurrence)
	require.ErrorIs(t, err, validation.ErrOutOfRange)
	require.ErrorIs(t, err, validation.ErrPatternMismatch)
}

func TestScheduleInsideItsBoundsIsTaken(t *testing.T) {
	_, err := validation.NewSchedule(localcalendar.Once, -365, "23:59")

	require.NoError(t, err)
}

func TestTimeOfDayRefusesAMalformedLocalTimeAndKeepsTheWeekdayErrors(t *testing.T) {
	_, err := validation.NewTimeOfDay("7pm", []localcalendar.Weekday{localcalendar.Monday, localcalendar.Monday, "someday"})

	require.ErrorIs(t, err, validation.ErrPatternMismatch)
	require.ErrorIs(t, err, localcalendar.ErrRepeatedWeekday)
	require.ErrorIs(t, err, localcalendar.ErrWeekday)
}

func TestMomentRefusesAValueOfAnotherShapeOnItsField(t *testing.T) {
	for _, value := range []string{"2027-01-15", "2027-01-15T24:00", "2027-02-30T09:30"} {
		_, err := validation.Moment("scheduledAt", value, time.UTC)

		require.ErrorIs(t, err, validation.ErrPatternMismatch, value)
	}
	at, err := validation.Moment("scheduledAt", "2027-01-15T09:30", time.UTC)
	require.NoError(t, err)
	assert.Equal(t, 9, at.Hour())
}
