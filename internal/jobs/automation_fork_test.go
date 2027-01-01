package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// An End inside a fork's path completes the Enrollment there (ADR 0124): the Steps after the fork
// never run for it. The JcFlow Contact with the Tag takes the path that ends; the one without takes otherwise and
// goes on to the Step after the Branch.
func TestAnEndInAForksPathCompletesTheEnrollmentBeforeTheStepsAfterTheFork(t *testing.T) {
	env := testhelper.Setup(t)
	auto := int64(fixtures.AutomationJbBranchEndsID)
	def := definitionOf(t, env, auto)
	after := def.Steps[1]
	ends := branchOf(t, def.Steps[0]).Paths[0]
	end := ends.Steps[len(ends.Steps)-1]
	alice := standingOn(t, env, auto, fixtures.ContactJcFlowEndsTaggedID)
	bob := standingOn(t, env, auto, fixtures.ContactJcFlowEndsUntaggedID)

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

	aliceRun := env.Unscoped.AutomationRun.GetX(t.Context(), alice)
	assert.Equal(t, runstate.ProgressStateCompleted, aliceRun.ProgressState)
	assert.Equal(t, end.ID, lo.FromPtr(aliceRun.CurrentStepID), "it ended on the End inside the path")
	aliceEnd := recordOf(t, env, alice, end.ID)
	assert.NotNil(t, aliceEnd.LeftAt, "the End is left as it completes the Enrollment")
	aliceReached := reachedSteps(t, env, alice)
	assert.NotContains(t, aliceReached, after.ID, "the Step after the fork does not run")
	bobAfter := recordOf(t, env, bob, after.ID)
	assert.NotNil(t, bobAfter.LeftAt, "the path without an End goes on after the fork")
}

// reachedSteps is the ids of the Steps the Enrollment reached, in order.
func reachedSteps(t *testing.T, env *testhelper.TestEnv, runID int64) []automationstep.ID {
	t.Helper()
	return lo.Map(stepRecordsOf(t, env, runID), func(r *ent.AutomationStepRecord, _ int) automationstep.ID { return r.StepID })
}

// kept is what a Step record says of the Enrollment's way through the Step.
type kept struct {
	step      automationstep.ID
	path      automationstep.ID
	outcomes  map[automationstep.ID]conditiontree.Truth
	reachedAt time.Time
	leftAt    time.Time
}

// place is where the Enrollment stands and what it kept of every Step it reached.
type place struct {
	status  runstate.ProgressState
	current automationstep.ID
	records []kept
	queued  []map[string]any
}

// placeOf reads the Enrollment's place, its Step records and the step jobs queued.
func placeOf(t *testing.T, env *testhelper.TestEnv, runID int64) place {
	t.Helper()
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	records := lo.Map(stepRecordsOf(t, env, runID), func(r *ent.AutomationStepRecord, _ int) kept {
		return kept{r.StepID, lo.FromPtr(r.PathID), r.PathOutcomes, r.ReachedAt, lo.FromPtr(r.LeftAt)}
	})
	return place{run.ProgressState, lo.FromPtr(run.CurrentStepID), records, queuedSteps(t, env)}
}

// A Branch's job delivered again for the same Enrollment does not decide it again (#1564): Alice,
// without the Tag, took otherwise; she has the Tag by the time the job comes again, and still her
// record, her place on otherwise and the queued jobs are as they were.
func TestABranchDeliveredAgainKeepsThePathTaken(t *testing.T) {
	env := testhelper.Setup(t)
	auto := int64(fixtures.AutomationJbBranchRedeliveredID)
	branch := definitionOf(t, env, auto).Steps[0]
	otherwise := branchOf(t, branch).Otherwise.ID
	alice := standingOn(t, env, auto, fixtures.ContactJcTrackAliceID)
	stepper := stepperOf(env, resolvingTo(acceptingSender()))
	stepped := env.RunNextStep(t, stepper)
	require.True(t, stepped, "the Branch's job")
	before := placeOf(t, env, alice)
	rec := recordOf(t, env, alice, branch.ID)
	require.Equal(t, otherwise, tookPath(rec))
	// test writes: the Tag that would send a fresh decision down another path, applied after the Branch took its path, is the
	// change under test: the redelivered job must keep the path taken.
	tagContact(t, env, fixtures.JcTrackID, fixtures.ContactJcTrackAliceID, "redelivered")

	// test writes: the redelivered Branch job is the operation under test: the test asserts the record, the place and the queue stay as they were though the Tag now holds
	require.NoError(t, stepper.Step(t.Context(), scoped.New(env.DB, fixtures.JcTrackID), alice, branch.ID))

	after := placeOf(t, env, alice)
	assert.Equal(t, before, after)
}

// A Split's job delivered again for the same Enrollment draws nothing again (#1564, a retry never
// changes the path taken): Alice's record of the Split, her place on the variant and the queued jobs
// are as they were.
func TestASplitDeliveredAgainKeepsThePathTaken(t *testing.T) {
	env := testhelper.Setup(t)
	auto := int64(fixtures.AutomationJbSplitRedeliveredID)
	split := definitionOf(t, env, auto).Steps[0]
	variant := splitOf(t, split).Paths[0].ID
	alice := standingOn(t, env, auto, fixtures.ContactAliceID)
	stepper := stepperOf(env, resolvingTo(acceptingSender()))
	stepped := env.RunNextStep(t, stepper)
	require.True(t, stepped, "the Split's job")
	before := placeOf(t, env, alice)
	rec := recordOf(t, env, alice, split.ID)
	require.Equal(t, variant, tookPath(rec))

	// test writes: the redelivered Split job is the operation under test: the test asserts it draws nothing again and leaves the record, the place and the queue as they were
	require.NoError(t, stepper.Step(t.Context(), scoped.New(env.DB, fixtures.AcmeID), alice, split.ID))

	after := placeOf(t, env, alice)
	assert.Equal(t, before, after)
}
