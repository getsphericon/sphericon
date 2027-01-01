package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// The Split report's goal rate (ADR 0192).

// Only an Enrollment that left the Split at least the Conversion window ago is counted, and it is
// converted when its Contact recorded the goal Event within the window after leaving, whatever its
// Enrollment did afterwards: these had completed. The control's second shopper bought on the eighth day,
// and the fourth of each path, who bought too, left five days ago. A send that was Skipped (the variant's
// fifth shopper left only a phone number) keeps the Enrollment on its path, converting nobody. With four
// Enrollments or fewer the comparison is collecting, and gives its estimate.
func TestAPathCountsEnrollmentsPastTheWindowAndConvertsThemWithinIt(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonWindowID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	assert.Equal(t, int32(7), split.ConversionWindowDays)
	assert.Equal(t, []siteapi.AutomationSplitPathFigures{
		{PathID: forkControl, Enrollments: 4, Counted: 3, Conversions: siteapi.NewOptInt32(1)},
		{PathID: forkVariant, Enrollments: 5, Counted: 4, Conversions: siteapi.NewOptInt32(2)},
	}, split.Paths)
	figures := forkFigures(split)
	require.Equal(t, []siteapi.ComparedFigure{siteapi.ComparedFigureGoalRate, siteapi.ComparedFigureClickRate, siteapi.ComparedFigureRevenuePerRecipient}, figures)
	goal := split.Comparisons[0]
	assert.Equal(t, siteapi.ComparisonStatusCollecting, goal.Status)
	assert.False(t, goal.Direction.Set)
	assert.Equal(t, int32(3), goal.Control.Count)
	assert.Equal(t, int32(4), goal.Path.Count)
	assert.InDelta(t, 0.5-1.0/3, goal.Difference, 1e-9)
}

// Past 100 counted Enrollments and 10 conversions a path, each path is compared with the first at
// 5% over the two comparisons: 25 of 110 against 60 of 110 is significant and better, 25 against 26
// is not significant.
func TestAPathPastTheMinimumsIsComparedWithTheControlOnTheGoalRate(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonHoldoutsID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	assert.Equal(t, []siteapi.AutomationSplitPathFigures{
		{PathID: forkControl, Enrollments: 110, Counted: 110, Conversions: siteapi.NewOptInt32(25)},
		{PathID: forkVariant, Enrollments: 110, Counted: 110, Conversions: siteapi.NewOptInt32(60)},
		{PathID: forkThird, Enrollments: 110, Counted: 110, Conversions: siteapi.NewOptInt32(26)},
	}, split.Paths)
	compared := lo.Map(split.Comparisons, func(c siteapi.PathComparison, _ int) siteapi.StepID { return c.Path.PathID })
	require.Equal(t, []siteapi.StepID{forkVariant, forkThird}, compared)
	better, same := split.Comparisons[0], split.Comparisons[1]
	assert.Equal(t, siteapi.ComparisonStatusSignificant, better.Status)
	assert.Equal(t, siteapi.NewOptComparisonDirection(siteapi.ComparisonDirectionBetter), better.Direction)
	assert.Equal(t, int32(25), better.Control.Successes)
	assert.Equal(t, int32(60), better.Path.Successes)
	assert.InDelta(t, 0.3182, better.Difference, 1e-4)
	assert.InDelta(t, 0.0611, better.Lower.Value, 1e-4, "read at 2.5%, the 5% over two comparisons")
	assert.InDelta(t, 0.5753, better.Upper.Value, 1e-4)
	assert.Equal(t, siteapi.ComparisonStatusNotSignificant, same.Status)
	assert.False(t, same.Direction.Set)
	assert.InDelta(t, 0.0091, same.Difference, 1e-4)
	assert.InDelta(t, -0.2276, same.Lower.Value, 1e-4)
	assert.InDelta(t, 0.2458, same.Upper.Value, 1e-4)
}

// The report reads the live version by default. A version published again starts at zero, though the
// Split did not change: the first version has three Enrollments on each path.
func TestASplitOfAVersionPublishedAgainStartsAtZero(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonRepublishedID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	assert.Equal(t, int32(2), split.Version)
	assert.Equal(t, []siteapi.AutomationSplitPathFigures{
		{PathID: forkControl, Conversions: siteapi.NewOptInt32(0)},
		{PathID: forkVariant, Conversions: siteapi.NewOptInt32(0)},
	}, split.Paths)
}

// An earlier version is read on request, with the figures it ended with.
func TestASplitOfAnEarlierVersionKeepsItsFigures(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{
		WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonRepublishedID), Version: siteapi.NewOptInt32(1),
	}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	assert.Equal(t, int32(1), split.Version)
	assert.Equal(t, []siteapi.AutomationSplitPathFigures{
		{PathID: forkControl, Enrollments: 3, Counted: 3, Conversions: siteapi.NewOptInt32(0)},
		{PathID: forkVariant, Enrollments: 3, Counted: 3, Conversions: siteapi.NewOptInt32(0)},
	}, split.Paths)
}

// An Automation with no goal lists the goal rate absent, with its reason, and has no conversions. Its
// paths send nothing, so it has no message figure either.
func TestASplitOfAnAutomationWithNoGoalHasNoGoalRate(t *testing.T) {
	env := forkEnv(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(fixtures.AutomationForktonNoGoalID)}

	report, err := fern.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	split := forkSplit(t, report)
	assert.Equal(t, []siteapi.AbsentFigure{
		{Figure: siteapi.ComparedFigureGoalRate, Reason: siteapi.AbsentFigureReasonNoGoal},
		{Figure: siteapi.ComparedFigureClickRate, Reason: siteapi.AbsentFigureReasonPathsUnlike},
		{Figure: siteapi.ComparedFigureRevenuePerRecipient, Reason: siteapi.AbsentFigureReasonPathsUnlike},
	}, split.Absent)
	assert.Empty(t, split.Comparisons)
	assert.Equal(t, []siteapi.AutomationSplitPathFigures{
		{PathID: forkControl, Enrollments: 4, Counted: 4},
		{PathID: forkVariant, Enrollments: 4, Counted: 4},
		{PathID: forkThird, Enrollments: 4, Counted: 4},
	}, split.Paths)
}

// Which goal Events convert the control's two Enrollments: one of them alone, in both cases.
func TestASplitConvertsAnEnrollmentOnALiveGoalEventWithinTheWindow(t *testing.T) {
	for name, automationID := range map[string]int64{
		// Both bought inside the window: the one whose Event was loaded as history is not converted.
		"loaded history converts nobody": fixtures.AutomationForktonHistoryID,
		// Both exited while they waited after the Split, and the one that bought after that is converted.
		"an exited Enrollment still converts": fixtures.AutomationForktonExitedID,
	} {
		t.Run(name, func(t *testing.T) {
			env := forkEnv(t)
			fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
			params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.ForktonID), AutomationID: eid(automationID)}

			report, err := fern.SiteAutomationReportsGet(t.Context(), params)

			require.NoError(t, err)
			split := forkSplit(t, report)
			assert.Equal(t, []siteapi.AutomationSplitPathFigures{
				{PathID: forkControl, Enrollments: 2, Counted: 2, Conversions: siteapi.NewOptInt32(1)},
				{PathID: forkVariant, Conversions: siteapi.NewOptInt32(0)},
			}, split.Paths)
		})
	}
}
