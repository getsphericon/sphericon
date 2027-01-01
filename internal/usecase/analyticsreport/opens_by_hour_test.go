package analyticsreport_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
)

func opensByHourAt(t *testing.T, env *testhelper.TestEnv, ws int64, p reportday.Period, now time.Time) *analyticsreport.OpensByHour {
	t.Helper()
	m := newReport(env, func() time.Time { return now })
	r, err := m.OpensByHour(t.Context(), scoped.New(env.DB, ws), p)
	require.NoError(t, err)
	return r
}

// opens is the count of one cell, weekday 1 (Monday) to 7 (Sunday). The report holds a cell for
// every weekday and hour, Monday 00:00 first, so the cell is at a fixed position.
func opens(r *analyticsreport.OpensByHour, weekday, hour int) int {
	return r.Cells[(weekday-1)*24+hour].Opens
}

// hourGrid is every weekday (1 Monday to 7 Sunday) and hour, Monday 00:00 first.
func hourGrid() [][2]int {
	var grid [][2]int
	for weekday := 1; weekday <= 7; weekday++ {
		for hour := range 24 {
			grid = append(grid, [2]int{weekday, hour})
		}
	}
	return grid
}

// Fixtures (events.yml, Gotham, America/New_York): human opens at 2026-07-15 02:30Z and 02:50Z
// (Tuesday 22:30 and 22:50 EDT), a machine open at 15:00Z and a human open on 2026-01-10.
func TestOpensLandInTheHourOfTheWorkspaceZoneAndMachineOpensAreLeftOut(t *testing.T) {
	env := testhelper.Setup(t)
	r := opensByHourAt(t, env, fixtures.GothamID, reportday.Last(30), time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC))

	assert.Equal(t, 2, opens(r, 2, 22), "Tuesday 22:00 in New York")
	assert.Equal(t, 2, r.Total, "the machine open and the open before the window are not counted")
	slots := lo.Map(r.Cells, func(c analyticsreport.HourCell, _ int) [2]int { return [2]int{c.Weekday, c.Hour} })
	assert.Equal(t, hourGrid(), slots, "every weekday and hour is a cell, empty ones are zero")
	assert.Zero(t, opens(r, 2, 11))
}

func TestAZoneChangeMovesTheSameOpensToAnotherHourAndDay(t *testing.T) {
	env := testhelper.Setup(t)
	now := time.Date(2026, 7, 20, 12, 0, 0, 0, time.UTC)
	inNewYork := opensByHourAt(t, env, fixtures.GothamID, reportday.Last(30), now)

	// The zone change is the transition under test: the report re-buckets its whole history the moment the zone changes.
	// test writes: the zone change is the operation under test: it must move the opens to another hour and day
	_, err := testhelper.Module[*workspaces.Module](env).SetTimezone(t.Context(), scoped.New(env.DB, fixtures.GothamID), nil, "UTC")
	require.NoError(t, err)
	inUTC := opensByHourAt(t, env, fixtures.GothamID, reportday.Last(30), now)

	assert.Equal(t, 2, opens(inNewYork, 2, 22), "Tuesday 22:00 in New York")
	assert.Equal(t, 2, opens(inUTC, 3, 2), "Wednesday 02:00 in UTC")
	assert.Zero(t, opens(inUTC, 2, 22))
}

func TestAWindowWithoutOpensHasNoTotal(t *testing.T) {
	env := testhelper.Setup(t)
	r := opensByHourAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC))

	assert.Zero(t, r.Total)
}
