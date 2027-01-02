package analyticsreport_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Drifter's Visitors nobody identified were deleted up to 100 days ago (workspace_standing.yml). Each report of their
// Events says so when it reaches back before that moment, and nothing when it begins after it (ADR 0215).

// missingIn is the moment before which each report of ws says it misses Events, the report being of the last days.
func missingIn(t *testing.T, env *testhelper.TestEnv, ws int64, days int) map[string]*time.Time {
	t.Helper()
	m, s, p := newReport(env, env.FixturesNow), scoped.New(env.DB, ws), reportday.Last(days)
	events, err := m.Events(t.Context(), s, p)
	require.NoError(t, err)
	campaigns, err := m.Campaigns(t.Context(), s, p, pagination.Params{Page: 1, PageSize: 10})
	require.NoError(t, err)
	return map[string]*time.Time{"events": events.VisitorsDeletedUpTo, "campaigns": campaigns.VisitorsDeletedUpTo}
}

func TestAReportOfDaysBeforeTheDeletionSaysThatEventsAreMissing(t *testing.T) {
	env := testhelper.Setup(t)
	upTo := env.Unscoped.WorkspaceStanding.Query().Where(workspacestanding.WorkspaceID(fixtures.DrifterID)).OnlyX(t.Context()).VisitorsDeletedUpTo

	longer, shorter := missingIn(t, env, fixtures.DrifterID, 120), missingIn(t, env, fixtures.DrifterID, 90)

	require.NotNil(t, upTo)
	assert.Equal(t, map[string]*time.Time{"events": upTo, "campaigns": upTo}, longer)
	assert.Equal(t, map[string]*time.Time{"events": nil, "campaigns": nil}, shorter)
}

// The report of the ad links is always of the last 30 days, so the clock is set back to when those reached the deletion.
func TestTheReportOfAdLinksSaysThatVisitsAreMissing(t *testing.T) {
	for name, tc := range map[string]struct {
		daysAgo int
		missing bool
	}{
		"the 30 days begin before the deletion": {80, true},
		"they begin after it":                   {0, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			clock := func() time.Time { return env.FixturesNow().AddDate(0, 0, -tc.daysAgo) }

			links, err := newReport(env, clock).AdLinks(t.Context(), scoped.New(env.DB, fixtures.DrifterID))

			require.NoError(t, err)
			assert.Equal(t, tc.missing, links.VisitorsDeletedUpTo != nil)
		})
	}
}

// Lingerer keeps its Visitors 25 months now: what a shorter period deleted is missing all the same.
func TestAReportSaysThatEventsAreMissingAfterThePeriodWasMadeLonger(t *testing.T) {
	env := testhelper.Setup(t)

	missing := missingIn(t, env, fixtures.LingererID, 120)

	assert.NotNil(t, missing["events"])
	assert.NotNil(t, missing["campaigns"])
}

// Passerby has deleted none yet.
func TestAReportOfAWorkspaceThatDeletedNoVisitorSaysNothing(t *testing.T) {
	env := testhelper.Setup(t)

	missing := missingIn(t, env, fixtures.PasserbyID, 360)

	assert.Equal(t, map[string]*time.Time{"events": nil, "campaigns": nil}, missing)
}

// The counts of a Result are compared with the period before, which may be the one that misses Events.
func TestAResultSaysThatEventsAreMissingInEitherOfItsPeriods(t *testing.T) {
	for name, tc := range map[string]struct {
		days    int
		missing bool
	}{
		"the period":             {120, true},
		"the one before it":      {60, true},
		"neither reaches so far": {45, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			summary, err := newReport(env, env.FixturesNow).Result(t.Context(), scoped.New(env.DB, fixtures.DrifterID), fixtures.WorkspaceResultDrifterID, reportday.Last(tc.days))

			require.NoError(t, err)
			assert.Equal(t, tc.missing, summary.VisitorsDeletedUpTo != nil)
		})
	}
}
