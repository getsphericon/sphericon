package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The report counts each path of a Wait for event as it counts a Branch's and a Split's: by path id
// across versions, the Enrollments that took it and how many of them reached the goal (ADR 0124).

// waitPaths is the Automation's report of its forks' paths.
func (w waiting) waitPaths(t *testing.T) []automations.PathFigures {
	t.Helper()
	report, err := testhelper.Module[*automations.Reports](w.env).ReportOf(t.Context(), scoped.New(w.env.DB, fixtures.OrScenariosID), w.automationID, automations.ReportInput{Period: reportday.Last(7)})
	require.NoError(t, err)
	return report.Paths
}

// The fixtures hold five Enrollments of AutomationWaitsToReport: three took `arrived` and one of them
// then reached the goal; two took `timed_out` at the deadline. The report shows 3/1 for `arrived` and
// 2/0 for `timed_out`, in the Step's order.
func TestTheReportCountsEachWaitForEventPathsEnrollmentsAndGoals(t *testing.T) {
	w := waitOnAutomation(t, fixtures.AutomationWaitsToReportID)

	paths := w.waitPaths(t)

	arrivedPath := w.pathOf(t, w.arrived)
	timedOutPath := w.pathOf(t, w.timedOut)
	assert.Equal(t, []automations.PathFigures{
		{StepID: w.wait, PathID: arrivedPath, Enrollments: 3, GoalReached: 1},
		{StepID: w.wait, PathID: timedOutPath, Enrollments: 2},
	}, paths)
}

// A path's figures stay under its path id when a later version moves the Step. The fixtures hold
// AutomationWaitsToReportMoved with two versions: version 1 holds the Wait for event first, and one
// Contact took `arrived` there and reached the goal; version 2 keeps the Step and its paths' ids
// behind a minute's wait, and another Contact took `arrived` there. The report sums both under the
// one path.
func TestAWaitForEventPathKeepsItsFiguresWhenALaterVersionMovesTheStep(t *testing.T) {
	env := testhelper.Setup(t)
	live := liveVersionOf(t, env, fixtures.AutomationWaitsToReportMovedID)
	moved := live.Steps.Steps[1]
	arrivedPath := moved.Payload.(automationstep.WaitForEvent).Arrived.ID

	report, err := testhelper.Module[*automations.Reports](env).ReportOf(t.Context(), scoped.New(env.DB, fixtures.OrScenariosID), fixtures.AutomationWaitsToReportMovedID, automations.ReportInput{Period: reportday.Last(7)})
	require.NoError(t, err)

	assert.NotEqual(t, moved.ID, live.Steps.Steps[0].ID, "version 2 holds a Step before the Wait for event")
	firstVersion := versionOfRun(t, env, fixtures.AutomationRunWaitsToReportMovedFirstID)
	assert.Equal(t, 1, firstVersion)
	secondVersion := versionOfRun(t, env, fixtures.AutomationRunWaitsToReportMovedSecondID)
	assert.Equal(t, 2, secondVersion)
	assert.Equal(t, []automations.PathFigures{
		{StepID: moved.ID, PathID: arrivedPath, Enrollments: 2, GoalReached: 1},
	}, report.Paths)
}
