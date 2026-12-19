package localdue_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/localdue"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

var date = localcalendar.NewDate(2026, time.November, 20)

func zone(s string) *string { return &s }

func TestForIsTheTimeOnItsDateInTheContactsZone(t *testing.T) {
	got, err := localdue.For(date, "09:00", zone("Europe/Berlin"), zone("America/New_York"))

	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, time.November, 20, 8, 0, 0, 0, time.UTC), got)
}

func TestForFallsBackToTheWorkspaceZoneThenUTC(t *testing.T) {
	inWorkspace, err := localdue.For(date, "09:00", nil, zone("America/New_York"))
	require.NoError(t, err)
	inUTC, err := localdue.For(date, "09:00", nil, nil)
	require.NoError(t, err)

	assert.Equal(t, time.Date(2026, time.November, 20, 14, 0, 0, 0, time.UTC), inWorkspace)
	assert.Equal(t, time.Date(2026, time.November, 20, 9, 0, 0, 0, time.UTC), inUTC)
}
