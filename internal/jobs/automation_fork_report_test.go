package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The report gives each path of a fork the Enrollments that took it and how many of them reached
// the goal (ADR 0124).

// forkGoal is the action of the goal Event of the Automation of these tests.
const forkGoal = "fork.goal"

// pathFigures is the Automation's report of its forks' paths, read through /api.
func pathFigures(t *testing.T, env *testhelper.TestEnv, automationID int64) []externalapi.AutomationPathFigures {
	t.Helper()
	return automationReport(t, env, automationID).Paths
}

// Each path of a Branch, its unknown path included, counts the Enrollments that took it and those
// of them that reached the goal; a path none took is not listed. ForkFirst has the Tag of the first
// path and reaches the goal at the call after the Branch; Bob has no Tag and takes otherwise;
// ForkSecond has the Tag of the second path, whose open test is unknown for her untracked address, so
// she takes the unknown path.
func TestTheReportCountsEachBranchPathsEnrollmentsAndGoals(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	track := env.DB.Scoped(fixtures.JcTrackID)
	automationID := int64(fixtures.AutomationJbBranchGoalID)
	branch := definitionOf(t, env, automationID).Steps[0]
	forks := branchOf(t, branch)
	first, otherwise, unknown := forks.Paths[0].ID, forks.Otherwise.ID, forks.Unknown.ID
	// The queued Steps run up to the HTTP call after the Branch, whose job they leave queued: each
	// Enrollment stays active there, for the goal.
	standingOn(t, env, automationID, fixtures.ContactJcTrackForkFirstID)
	standingOn(t, env, automationID, fixtures.ContactJcTrackBobID)
	standingOn(t, env, automationID, fixtures.ContactJcTrackForkSecondID)
	stepper := stepperOf(env, resolvingTo(&fakeSender{}))
	env.RunQueuedSteps(t, stepper)

	// test writes: the goal Event of ForkFirst, after its Branch, is the change the report counts as GoalReached.
	err := testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, track, automations.OnEventInput{
		ContactID: fixtures.ContactJcTrackForkFirstID, Event: automations.Event{Action: forkGoal, OccurredAt: time.Now()},
	})
	require.NoError(t, err)
	env.RunQueuedSteps(t, stepper)
	paths := pathFigures(t, env, automationID)

	assert.Equal(t, []externalapi.AutomationPathFigures{
		{StepId: externalapi.StepId(branch.ID), PathId: externalapi.StepId(first), Enrollments: 1, GoalReached: 1},
		{StepId: externalapi.StepId(branch.ID), PathId: externalapi.StepId(otherwise), Enrollments: 1},
		{StepId: externalapi.StepId(branch.ID), PathId: externalapi.StepId(unknown), Enrollments: 1},
	}, paths)
}

// A path kept across versions keeps its figures: the report sums it over every version that had
// it. Fixture AutomationJbSplitKept: version 1 holds the pinned Split at 50/50, and Alice's
// Enrollment drew the variant; version 2 keeps the Split and its paths' ids at 97/3, and Bob's
// drew the variant too. Nobody took the holdout.
func TestASplitPathKeptAcrossVersionsKeepsItsFigures(t *testing.T) {
	env := testhelper.Setup(t)
	auto := int64(fixtures.AutomationJbSplitKeptID)
	figures := pathFigures(t, env, auto)

	assert.Equal(t, []externalapi.AutomationPathFigures{
		{StepId: externalapi.StepId(pinnedSplitID), PathId: externalapi.StepId(variantPathID), Enrollments: 2},
	}, figures)
}
