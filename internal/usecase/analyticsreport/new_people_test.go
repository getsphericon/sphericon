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

func newPeopleAt(t *testing.T, env *testhelper.TestEnv, ws int64, p reportday.Period, now time.Time) *analyticsreport.NewPeople {
	t.Helper()
	m := newReport(env, func() time.Time { return now })
	report, err := m.NewPeople(t.Context(), scoped.New(env.DB, ws), p)
	require.NoError(t, err)
	return report
}

func byDay(report *analyticsreport.NewPeople) map[string]analyticsreport.NewPeoplePoint {
	days := map[string]analyticsreport.NewPeoplePoint{}
	for _, p := range report.Series {
		days[p.From] = p
	}
	return days
}

// Fixtures (Gotham, America/New_York): sign-ups at 2026-03-08 04:59Z (23:59 EST on 7 March, manual),
// 05:00Z (midnight EST, api), 12:00Z (8 March, api), 15:00Z (8 March, import), and 2026-03-09 03:59Z
// (23:59 EDT on 8 March, tracker), 04:00Z (9 March, manual) and 04:30Z (9 March, event source).
func TestNewPeopleAreCountedPerReportDayAndSplitBySource(t *testing.T) {
	env := testhelper.Setup(t)
	report := newPeopleAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC))

	dates := lo.Map(report.Series, func(p analyticsreport.NewPeoplePoint, _ int) string { return p.From })
	wantDays := testhelper.TrailingDays(time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC), 7)
	require.Equal(t, wantDays, dates, "one point per day, the 23-hour day included once")
	days := byDay(report)
	assert.Equal(t, analyticsreport.NewPeoplePoint{From: "2026-03-07", To: "2026-03-07", Manual: 1}, days["2026-03-07"])
	assert.Equal(t, analyticsreport.NewPeoplePoint{From: "2026-03-08", To: "2026-03-08", API: 2, Tracker: 1, Import: 1}, days["2026-03-08"])
	assert.Equal(t, analyticsreport.NewPeoplePoint{From: "2026-03-09", To: "2026-03-09", Manual: 1, EventSource: 1}, days["2026-03-09"])
	assert.Equal(t, analyticsreport.NewPeoplePoint{From: "2026-03-10", To: "2026-03-10"}, days["2026-03-10"], "an empty day is all zeros")
	assert.Equal(t, 6, report.Total, "an imported Contact is not a sign-up of the window, one a platform created is")
}

func TestNewPeopleOfAWindowLeavesOutContactsBeforeIt(t *testing.T) {
	env := testhelper.Setup(t)
	report := newPeopleAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 3, 8, 12, 0, 0, 0, time.UTC))

	assert.Equal(t, 4, report.Total, "the last day of the window ends at midnight EDT; the 9 March sign-up and the 2 January ones are outside it, the import is no sign-up")
}

func TestAZoneChangeMovesNewPeopleToOtherDays(t *testing.T) {
	env := testhelper.Setup(t)
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	inNewYork := byDay(newPeopleAt(t, env, fixtures.GothamID, reportday.Last(7), now))

	// The zone change is the transition under test: the report re-buckets its whole history the moment the zone changes.
	// test writes: the zone change is the operation under test: it must move the new people to other days
	_, err := testhelper.Module[*workspaces.Module](env).SetTimezone(t.Context(), scoped.New(env.DB, fixtures.GothamID), nil, "UTC")
	require.NoError(t, err)
	days := byDay(newPeopleAt(t, env, fixtures.GothamID, reportday.Last(7), now))

	assert.Equal(t, analyticsreport.NewPeoplePoint{From: "2026-03-07", To: "2026-03-07", Manual: 1}, inNewYork["2026-03-07"], "23:59 EST on the 7th")
	assert.Equal(t, analyticsreport.NewPeoplePoint{From: "2026-03-07", To: "2026-03-07"}, days["2026-03-07"])
	assert.Equal(t, analyticsreport.NewPeoplePoint{From: "2026-03-08", To: "2026-03-08", Manual: 1, API: 2, Import: 1}, days["2026-03-08"])
	assert.Equal(t, analyticsreport.NewPeoplePoint{From: "2026-03-09", To: "2026-03-09", Manual: 1, Tracker: 1, EventSource: 1}, days["2026-03-09"])
}

func TestAWorkspaceWithoutNewPeopleHasAZeroFilledSeries(t *testing.T) {
	env := testhelper.Setup(t)
	report := newPeopleAt(t, env, fixtures.GlobexID, reportday.Last(30), time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC))

	assert.Zero(t, report.Total)
	zeros := lo.Map(testhelper.TrailingDays(time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC), 30), func(day string, _ int) analyticsreport.NewPeoplePoint {
		return analyticsreport.NewPeoplePoint{From: day, To: day}
	})
	assert.Equal(t, zeros, report.Series)
}

// The sign-ups of March (see above) are of two weeks of a period that began on Monday, 1 December.
func TestALongPeriodIsReportedByWeek(t *testing.T) {
	env := testhelper.Setup(t)
	from, to := time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)

	report := newPeopleAt(t, env, fixtures.GothamID, reportday.Between(&from, &to), time.Date(2026, 4, 1, 12, 0, 0, 0, time.UTC))

	assert.Equal(t, analyticsreport.NewPeoplePoint{From: "2025-12-01", To: "2025-12-07"}, report.Series[0])
	assert.Equal(t, []analyticsreport.NewPeoplePoint{
		{From: "2026-03-02", To: "2026-03-08", Manual: 1, API: 2, Tracker: 1, Import: 1},
		{From: "2026-03-09", To: "2026-03-10", Manual: 1, EventSource: 1},
	}, report.Series[len(report.Series)-2:])
}
