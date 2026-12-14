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
	_, err := validation.ParseSchedule("monthly", 400, "25:00")

	require.ErrorIs(t, err, validation.ErrOutOfRange)
	require.ErrorIs(t, err, validation.ErrPatternMismatch)
}

func TestScheduleInsideItsBoundsIsTaken(t *testing.T) {
	_, err := validation.ParseSchedule(localcalendar.Once, -365, "23:59")

	require.NoError(t, err)
}

func TestTimeOfDayRefusesAMalformedLocalTimeAndKeepsTheWeekdayErrors(t *testing.T) {
	_, err := validation.ParseTimeOfDay("7pm", []localcalendar.Weekday{localcalendar.Monday, localcalendar.Monday, "someday"})

	require.ErrorIs(t, err, validation.ErrPatternMismatch)
	require.NotErrorIs(t, err, localcalendar.ErrRepeatedWeekday)
	require.NotErrorIs(t, err, localcalendar.ErrWeekday)
}

func TestMomentRefusesAValueOfAnotherShapeOnItsField(t *testing.T) {
	for _, value := range []string{"2027-01-15", "2027-01-15T24:00", "2027-02-30T09:30"} {
		_, err := validation.ParseMoment("scheduledAt", value, time.UTC)

		require.ErrorIs(t, err, validation.ErrPatternMismatch, value)
	}
	at, err := validation.ParseMoment("scheduledAt", "2027-01-15T09:30", time.UTC)
	require.NoError(t, err)
	assert.Equal(t, 9, at.Hour())
}

func TestCalendarRefusesWhatItDoesNotMapAsAnInvalidValueOnItsField(t *testing.T) {
	_, err := validation.ParseSchedule("sometimes", 0, "09:00")
	var refusal *validation.RefusalError
	require.ErrorAs(t, err, &refusal)
	require.ErrorIs(t, err, validation.ErrPatternMismatch)
	assert.Equal(t, "recurrence", refusal.Field())

	_, err = validation.ParseTimeOfDay("09:00", []localcalendar.Weekday{"someday"})
	require.ErrorAs(t, err, &refusal)
	require.ErrorIs(t, err, validation.ErrPatternMismatch)
	assert.Equal(t, "weekdays", refusal.Field())
}
