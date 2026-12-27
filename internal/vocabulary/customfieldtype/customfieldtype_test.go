package customfieldtype_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// The Workspace time zone decides the day of a value with an offset (ADR 0087).
func TestADatetimeValuesDateIsReadInTheWorkspaceZone(t *testing.T) {
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)

	date, ok := customfieldtype.DateIn("2026-01-15T20:00:00Z", tokyo)

	require.True(t, ok)
	assert.Equal(t, localcalendar.NewDate(2026, time.January, 16), date)
}

func TestADatetimeIsAStringInAnISOForm(t *testing.T) {
	cases := []struct {
		name  string
		value any
		want  bool
	}{
		{"a date-time", "2026-01-15T20:00:00Z", true},
		{"a bare date", "2026-01-15", true},
		{"text", "tomorrow", false},
		{"a number", 1736899200.0, false},
		{"a boolean", true, false},
		{"null", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, customfieldtype.IsDatetime(c.value))
		})
	}
}
