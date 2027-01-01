package jobs_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// standingOn is the fixture Enrollment of the Contact in the Automation, standing on the Step it reached as it began, with that
// Step's job queued as the enroll would have queued it.
func standingOn(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) int64 {
	t.Helper()
	runID := enrollmentOf(t, env, automationID, contactID)
	queueStep(t, env, runID)
	return runID
}

// tagContact applies the Tag to the Contact of the Workspace.
func tagContact(t *testing.T, env *testhelper.TestEnv, ws, contactID int64, name string) {
	t.Helper()
	// test writes: the Tag applied after the Branch took its path is the late change the redelivery test must survive: a fresh decision would now take another path
	_, err := testhelper.Module[*contacts.Module](env).ApplyTag(t.Context(), scoped.New(env.DB, ws), contactID, name)
	require.NoError(t, err)
}

// recordOf is what the Enrollment kept of the Step of the id; it fails the test when there is none.
func recordOf(t *testing.T, env *testhelper.TestEnv, runID int64, stepID automationstep.ID) *ent.AutomationStepRecord {
	t.Helper()
	rec, ok := lo.Find(stepRecordsOf(t, env, runID), func(r *ent.AutomationStepRecord) bool { return r.StepID == stepID })
	require.True(t, ok, "the Enrollment reached step %s", stepID)
	return rec
}

// tookPath is the path a fork's record says the Enrollment took, "" for none.
func tookPath(rec *ent.AutomationStepRecord) automationstep.ID { return lo.FromPtr(rec.PathID) }

// The first path whose Condition holds is taken, top to bottom; none holding takes otherwise; the
// Step after the Branch runs whichever path was taken. The Branch's record keeps each path's
// outcome, never a value it tested.
func TestABranchTakesTheFirstPathWhoseConditionHolds(t *testing.T) {
	// The paths are the Branch's first, second and otherwise, by index.
	// Each case's Contact is a JcFlow fixture holding the Tags of its case.
	cases := []struct {
		name     string
		contact  int64
		want     int
		outcomes [2]conditiontree.Truth
	}{
		{"both hold", fixtures.ContactJcFlowBranchBothID, 0, [2]conditiontree.Truth{conditiontree.TruthTrue, conditiontree.TruthTrue}},
		{"only the second holds", fixtures.ContactJcFlowBranchOnlyBID, 1, [2]conditiontree.Truth{conditiontree.TruthFalse, conditiontree.TruthTrue}},
		{"neither holds", fixtures.ContactJcFlowBranchNoneID, 2, [2]conditiontree.Truth{conditiontree.TruthFalse, conditiontree.TruthFalse}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			def := definitionOf(t, env, fixtures.AutomationJbBranchFirstPathID)
			branch, after := def.Steps[0], def.Steps[1]
			paths := branchOf(t, branch)
			a, b, otherwise := paths.Paths[0].ID, paths.Paths[1].ID, paths.Otherwise.ID
			runID := standingOn(t, env, fixtures.AutomationJbBranchFirstPathID, tc.contact)

			env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

			rec := recordOf(t, env, runID, branch.ID)
			run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
			assert.Equal(t, automationstep.OutcomePath, lo.FromPtr(rec.Outcome))
			assert.Equal(t, []automationstep.ID{a, b, otherwise}[tc.want], tookPath(rec))
			assert.Equal(t, map[automationstep.ID]conditiontree.Truth{a: tc.outcomes[0], b: tc.outcomes[1]}, rec.PathOutcomes)
			afterRec := recordOf(t, env, runID, after.ID)
			assert.NotNil(t, afterRec.LeftAt, "the Step after the Branch ran")
			assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
		})
	}
}

// A Branch is decided on the Contact's live data when the Enrollment reaches it: a purchase recorded
// during the wait before it sends the Contact down the path of buyers.
func TestABranchReadsAPurchaseRecordedDuringTheWaitBeforeIt(t *testing.T) {
	env := testhelper.Setup(t)
	auto := int64(fixtures.AutomationJbBranchBoughtDuringWaitID)
	branch := definitionOf(t, env, auto).Steps[1]
	bought := branchOf(t, branch).Paths[0].ID
	runID := standingOn(t, env, auto, fixtures.ContactJcTrackAliceID)

	// test writes: the purchase recorded while the Enrollment waits is the change under test: the Branch must read it live.
	err := testhelper.Module[*eventrecording.Module](env).Record(t.Context(), scoped.New(env.DB, fixtures.JcTrackID), []eventrecording.Input{
		{SubjectID: "alice-buys", Email: new(fixtures.ContactJcTrackAliceEmail), Action: "bought_during_wait"},
	})
	require.NoError(t, err)
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

	rec := recordOf(t, env, runID, branch.ID)
	assert.Equal(t, bought, tookPath(rec))
}

// An empty path goes on to the Step after its Branch, and a Branch nested in a path is a Branch like
// any: the Contact with both Tags goes down both nested paths; the one with neither, down the empty
// otherwise; both reach the Step after the outer Branch.
func TestAnEmptyPathGoesOnAndANestedBranchWorks(t *testing.T) {
	env := testhelper.Setup(t)
	auto := int64(fixtures.AutomationJbBranchNestedID)
	def := definitionOf(t, env, auto)
	branch, after := def.Steps[0], def.Steps[1]
	outer := branchOf(t, branch)
	nested := outer.Paths[0].Steps[0]
	inner := branchOf(t, nested).Paths[0].ID
	alice := standingOn(t, env, auto, fixtures.ContactJcFlowNestedBothID)
	bob := standingOn(t, env, auto, fixtures.ContactJcFlowNestedNoneID)

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

	aliceBranch := recordOf(t, env, alice, branch.ID)
	assert.Equal(t, outer.Paths[0].ID, tookPath(aliceBranch))
	aliceNested := recordOf(t, env, alice, nested.ID)
	assert.Equal(t, inner, tookPath(aliceNested))
	aliceAfter := recordOf(t, env, alice, after.ID)
	assert.NotNil(t, aliceAfter.LeftAt)
	bobBranch := recordOf(t, env, bob, branch.ID)
	assert.Equal(t, outer.Otherwise.ID, tookPath(bobBranch))
	bobAfter := recordOf(t, env, bob, after.ID)
	assert.NotNil(t, bobAfter.LeftAt, "the empty otherwise goes on to the Step after the Branch")
}

// A Contact whose address is not tracked has an unknown open count (ADR 0123): the first path not
// false is unknown, so the Enrollment takes the unknown path, even when a later path holds, and the
// record keeps unknown for it. Vic (JcTrack) refused tracking and has the Tag VIP.
func TestAnUnknownConditionTakesTheUnknownPathBeforeALaterTrueOne(t *testing.T) {
	env := testhelper.Setup(t)
	cases := []struct {
		name       string
		automation int64
		// outcomes are the truth of the Branch's paths, by index.
		outcomes []conditiontree.Truth
	}{
		{"one path", fixtures.AutomationJbMassiveBranchOnePathID, []conditiontree.Truth{conditiontree.TruthUnknown}},
		{"a later path holds", fixtures.AutomationJbMassiveBranchLaterPathID, []conditiontree.Truth{conditiontree.TruthUnknown, conditiontree.TruthTrue}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			branch := definitionOf(t, env, tc.automation).Steps[0]
			paths := branchOf(t, branch)
			wantOutcomes := map[automationstep.ID]conditiontree.Truth{}
			for i, truth := range tc.outcomes {
				wantOutcomes[paths.Paths[i].ID] = truth
			}
			runID := standingOn(t, env, tc.automation, fixtures.ContactJcTrackVipDeniedID)

			env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

			rec := recordOf(t, env, runID, branch.ID)
			assert.Equal(t, paths.Unknown.ID, tookPath(rec))
			assert.Equal(t, wantOutcomes, rec.PathOutcomes)
		})
	}
}
