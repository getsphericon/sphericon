package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Split compares its paths on every Result of the list (ADR 0404): the Events of the Result,
// counted per path as the goal's are, with a difference and its interval and no verdict. Forkton lists
// "Bought", "Trial" and "Ordered", in that order, which is not the order of their ids, and added them
// after every Event the reports count.

// The counted Enrollments are those that left the Split a window ago. A Result counts for a path
// when the Contact had it within the window after leaving, once however often: the control's first had it
// three times. Its second had it after the window and its fourth in loaded history, and its fifth is
// still inside its window.
func TestASplitCountsAResultsEventsAsItsGoalRateDoes(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonCountingID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	assert.Equal(t, []siteapi.AutomationSplitPathFigures{
		{PathID: forkControl, Enrollments: 5, Counted: 4, Conversions: siteapi.NewOptInt32(0)},
		{PathID: forkVariant, Enrollments: 3, Counted: 3, Conversions: siteapi.NewOptInt32(0)},
	}, split.Paths)
	results := forkResults(split)
	assert.Equal(t, map[string][]siteapi.AutomationSplitResultPath{
		"Bought":  {forkResult(forkControl, 0), forkResult(forkVariant, 0)},
		"Trial":   {forkResult(forkControl, 1), forkResult(forkVariant, 2)},
		"Ordered": {forkResult(forkControl, 0), forkResult(forkVariant, 0)},
	}, results)
	counted, compared := forkResultOf(t, split, "Trial")
	require.Equal(t, []siteapi.StepID{forkVariant}, compared)
	trial := counted.Comparisons[0]
	assert.InDelta(t, 1.0/4, trial.Control.Value, 1e-9)
	assert.InDelta(t, 2.0/3, trial.Path.Value, 1e-9)
	assert.InDelta(t, 2.0/3-1.0/4, trial.Difference, 1e-9)
	// The interval at 5% of 1 of 4 against 2 of 3, worked out apart from the app.
	assert.InDelta(t, -6.158381146, trial.Lower.Value, 1e-9)
	assert.InDelta(t, 6.991714480, trial.Upper.Value, 1e-9)
}

// A Result with the goal's matcher, "Bought", gives the goal's figures at the goal's level: a Result is
// not one of the comparisons the level is divided over, so the three of the list leave the goal's own
// comparison at 2.5% (automation_split_goal_rate_test.go has its figures). The Results are in the order
// of the list.
func TestAResultIsComparedAtTheGoalsLevelInTheOrderOfTheList(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonHoldoutsID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	names := lo.Map(split.WorkspaceResults, func(r siteapi.AutomationSplitWorkspaceResult, _ int) string { return string(r.Name) })
	require.Equal(t, []string{"Bought", "Trial", "Ordered"}, names)
	bought := split.WorkspaceResults[0]
	assert.Equal(t, eid(fixtures.WorkspaceResultForktonBoughtID), bought.ResultID)
	assert.Equal(t, []siteapi.AutomationSplitResultPath{forkResult(forkControl, 25), forkResult(forkVariant, 60), forkResult(forkThird, 26)}, bought.Paths)
	ofTheGoal := lo.Map(split.Comparisons, func(c siteapi.PathComparison, _ int) siteapi.WorkspaceResultComparison {
		return siteapi.WorkspaceResultComparison{Control: c.Control, Path: c.Path, Difference: c.Difference, Lower: c.Lower, Upper: c.Upper}
	})
	assert.NotEmpty(t, ofTheGoal)
	assert.Equal(t, ofTheGoal, bought.Comparisons)
}

// Without a Result the list is empty, and the goal is compared as it is.
func TestASplitOfAWorkspaceWithNoResultListsNone(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForklessID), AutomationID: eid(fixtures.AutomationForklessSplitID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	assert.Empty(t, split.WorkspaceResults)
	figures := forkFigures(split)
	assert.Equal(t, []siteapi.ComparedFigure{siteapi.ComparedFigureGoalRate}, figures)
}

// trialOfForktonCounting asserts the Result "Trial" of the Automation "What a Result counts" on /api, whose
// figures the frontend reads too (TestASplitCountsAResultsEventsAsItsGoalRateDoes).
func trialOfForktonCounting(t *testing.T, report *externalapi.AutomationReport) {
	t.Helper()
	splits := lo.Map(report.Splits, func(s externalapi.AutomationSplitFigures, _ int) externalapi.StepID { return s.StepID })
	require.Equal(t, []externalapi.StepID{externalapi.StepID(forkSplitID)}, splits)
	results := report.Splits[0].WorkspaceResults
	names := lo.Map(results, func(r externalapi.AutomationSplitWorkspaceResult, _ int) string { return string(r.Name) })
	require.Equal(t, []string{"Bought", "Trial", "Ordered"}, names)
	conversions := lo.Map(results[1].Paths, func(p externalapi.AutomationSplitResultPath, _ int) int32 { return p.Conversions })
	assert.Equal(t, []int32{1, 2}, conversions)
	compared := lo.Map(results[1].Comparisons, func(c externalapi.WorkspaceResultComparison, _ int) externalapi.StepID { return c.Path.PathID })
	require.Equal(t, []externalapi.StepID{externalapi.StepID(forkVariant)}, compared)
	assert.InDelta(t, 2.0/3-1.0/4, results[1].Comparisons[0].Difference, 1e-9)
	assert.InDelta(t, -6.158381146, results[1].Comparisons[0].Lower.Value, 1e-9)
	assert.InDelta(t, 6.991714480, results[1].Comparisons[0].Upper.Value, 1e-9)
}

// /api gives the frontend's figures.
func TestTheExternalAPIGivesTheFrontendsResultsOfASplit(t *testing.T) {
	env := forkEnv(t)
	shop := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ForktonID, apitokens.ScopeAutomationsRead))
	params := externalapi.AutomationsReportParams{AutomationID: testhelper.EID[externalapi.EntityID](fixtures.AutomationForktonCountingID)}

	report, err := shop.AutomationsReport(t.Context(), params)

	require.NoError(t, err)
	trialOfForktonCounting(t, report)
}

// MCP gives the frontend's figures.
func TestMCPGivesTheFrontendsResultsOfASplit(t *testing.T) {
	env := forkEnv(t)
	agent := env.ExternalOverMCP(t, env.ScopedBearerFor(t, fixtures.ForktonID, apitokens.ScopeAutomationsRead))
	params := externalapi.AutomationsReportParams{AutomationID: testhelper.EID[externalapi.EntityID](fixtures.AutomationForktonCountingID)}

	report, err := agent.AutomationsReport(t.Context(), params)

	require.NoError(t, err)
	trialOfForktonCounting(t, report)
}

// An order Event of the tracker is no Result, though a goal takes it: a shop that sends both would
// count twice. Any other Event of the tracker is one: its "Trial Started" counts.
func TestAnOrderEventOfTheTrackerCountsForNoPathAsAResult(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonTrackerID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	assert.Equal(t, siteapi.NewOptInt32(1), split.Paths[0].Conversions)
	results := forkResults(split)
	assert.Equal(t, map[string][]siteapi.AutomationSplitResultPath{
		"Bought":  {forkResult(forkControl, 0), forkResult(forkVariant, 0)},
		"Trial":   {forkResult(forkControl, 1), forkResult(forkVariant, 0)},
		"Ordered": {forkResult(forkControl, 0), forkResult(forkVariant, 0)},
	}, results)
}

// With no goal the Results are all a Split compares, an empty path included, and their level is
// divided over the paths compared with the first.
func TestASplitOfAnAutomationWithNoGoalComparesItsResults(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonNoGoalID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	assert.Empty(t, split.Comparisons)
	trial, compared := forkResultOf(t, split, "Trial")
	assert.Equal(t, []siteapi.AutomationSplitResultPath{forkResult(forkControl, 0), forkResult(forkVariant, 3), forkResult(forkThird, 1)}, trial.Paths)
	require.Equal(t, []siteapi.StepID{forkVariant, forkThird}, compared)
	// The interval of 0 of 4 against 3 of 4 at 5% over the two comparisons, worked out apart from the app.
	assert.InDelta(t, -4.545851056, trial.Comparisons[0].Lower.Value, 1e-9)
	assert.InDelta(t, 6.045851056, trial.Comparisons[0].Upper.Value, 1e-9)
}

// A Result counts the Events recorded before it was added, in an earlier version too.
func TestAResultCountsTheEventsBeforeItInAnEarlierVersion(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{
		WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonRepublishedID), Version: siteapi.NewOptInt32(1),
	}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	results := forkResults(split)
	assert.Equal(t, map[string][]siteapi.AutomationSplitResultPath{
		"Bought":  {forkResult(forkControl, 0), forkResult(forkVariant, 0)},
		"Trial":   {forkResult(forkControl, 0), forkResult(forkVariant, 2)},
		"Ordered": {forkResult(forkControl, 0), forkResult(forkVariant, 0)},
	}, results)
}

// While nobody is counted the interval of a Result has no width, so the bounds are absent: the live version
// starts its Results at zero.
func TestAResultOfAVersionNobodyPassedHasNoInterval(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonRepublishedID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	trial, _ := forkResultOf(t, split, "Trial")
	assert.Equal(t, []siteapi.AutomationSplitResultPath{forkResult(forkControl, 0), forkResult(forkVariant, 0)}, trial.Paths)
	assert.Equal(t, []siteapi.WorkspaceResultComparison{{
		Control: siteapi.ComparedPath{PathID: forkControl}, Path: siteapi.ComparedPath{PathID: forkVariant},
	}}, trial.Comparisons)
}
