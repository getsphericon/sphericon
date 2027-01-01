package jobs_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/engagement"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// scanner is the user agent of a scanner of links, whose hit on a message is a machine's; a
// person's is browserUA.
const scanner = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"

// paragraphDoc is an email document of one paragraph holding text, as a Step stores it: a Step is
// its document of Email blocks, which the save renders to the body (ADR 0218).
func paragraphDoc(text string) json.RawMessage {
	return json.RawMessage(testhelper.ParagraphBlocks(text))
}

// openedBranch is a Branch on whether the message of the send Step was opened: took-a when it was,
// took-b when it was not, took-u when that is unknown. Its paths are the ids the fixture holds.
type openedBranch struct {
	step                       automationstep.Step
	opened, otherwise, unknown automationstep.ID
}

// openedBranchOf reads the opened Branch from the Step of the fixture Automation.
func openedBranchOf(t *testing.T, step automationstep.Step) openedBranch {
	t.Helper()
	b := branchOf(t, step)
	return openedBranch{step: step, opened: b.Paths[0].ID, otherwise: b.Otherwise.ID, unknown: b.Unknown.ID}
}

// openAs records a hit with the browser's user agent on the open pixel of the message, and stamps
// what it records on the message, as the message's consumer does.
func openAs(t *testing.T, env *testhelper.TestEnv, messageID int64, userAgent string) {
	t.Helper()
	token, err := env.Tracker.Token(env.Tracked(t, messageID))
	require.NoError(t, err)
	hit := engagement.Hit{UserAgent: userAgent, Address: "192.0.2.10", MayRecord: func() bool { return true }}
	require.NoError(t, testhelper.Module[*engagement.Recorder](env).Open(t.Context(), token, hit))
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
}

// refuseTracking records that the Contact's address refused tracking, and runs the reach-back that
// withdraws the tracking of its messages already sent (ADR 0120). A test that calls it asserts what
// follows that withdrawal.
func refuseTracking(t *testing.T, env *testhelper.TestEnv, ws int64, address string) {
	t.Helper()
	refuseTrackingOn(t, env, ws, channels.Email, address)
}

// refuseTrackingOn is refuseTracking for a Destination of any Channel.
func refuseTrackingOn(t *testing.T, env *testhelper.TestEnv, ws int64, channel channels.Channel, destination string) {
	t.Helper()
	// test writes: the address's refusal of tracking, with the reach-back it queues, is the operation under test in every caller: each asserts what the Automation's message carries after the withdrawal
	_, err := testhelper.Module[*engagementtracking.Module](env).Record(t.Context(), scoped.New(env.DB, ws), engagementtracking.RecordInput{
		Channel: channel, Destination: destination, State: engagementtracking.Denied, Provenance: engagementtracking.Manual,
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
}

// sentMessageOf is the message the Enrollment's run of the send Step left.
func sentMessageOf(t *testing.T, env *testhelper.TestEnv, runID int64, step automationstep.ID) int64 {
	t.Helper()
	id, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.AutomationRunID(runID), outboundmessage.AutomationStepID(step)).
		OnlyID(t.Context())
	require.NoError(t, err)
	return id
}

// A Branch on whether the Enrollment's own email was opened reads the message that Step sent it,
// once its open is stamped: opened takes the path, sent tracked and not opened by a person (a
// scanner's hit is not an open) takes otherwise (ADR 0122).
func TestABranchOnTheEnrollmentsOwnEmailReadsItsOpen(t *testing.T) {
	cases := []struct {
		name  string
		after func(t *testing.T, env *testhelper.TestEnv, messageID int64)
		took  func(b openedBranch) automationstep.ID
		truth conditiontree.Truth
	}{
		{"opened by a person", func(t *testing.T, env *testhelper.TestEnv, id int64) {
			t.Helper()
			openAs(t, env, id, browserUA)
		},
			func(b openedBranch) automationstep.ID { return b.opened }, conditiontree.TruthTrue},
		{"not opened", func(*testing.T, *testhelper.TestEnv, int64) {},
			func(b openedBranch) automationstep.ID { return b.otherwise }, conditiontree.TruthFalse},
		{"opened by a scanner", func(t *testing.T, env *testhelper.TestEnv, id int64) {
			t.Helper()
			openAs(t, env, id, scanner)
		},
			func(b openedBranch) automationstep.ID { return b.otherwise }, conditiontree.TruthFalse},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			auto := int64(fixtures.AutomationJbOpenBranchID)
			def := definitionOf(t, env, auto)
			email, b := def.Steps[0], openedBranchOf(t, def.Steps[1])
			runID := standingOn(t, env, auto, fixtures.ContactJcTrackAliceID)
			stepper := stepperOf(env, resolvingTo(acceptingSender()))
			ran := env.RunNextStep(t, stepper)
			require.True(t, ran, "the email Step ran")
			messageID := sentMessageOf(t, env, runID, email.ID)
			tc.after(t, env, messageID)
			want := tc.took(b)

			env.RunQueuedSteps(t, stepper)

			rec := recordOf(t, env, runID, b.step.ID)
			took := tookPath(rec)
			assert.Equal(t, want, took)
			assert.Equal(t, map[automationstep.ID]conditiontree.Truth{b.opened: tc.truth}, rec.PathOutcomes)
		})
	}
}

// A message whose tracking was withdrawn after the send takes unknown whatever was stamped, as one
// sent untracked does (ADR 0122). Wanda's message was opened, and the address's refusal withdrew its tracking.
func TestABranchOnAMessageWhoseTrackingWasWithdrawnTakesUnknown(t *testing.T) {
	env := testhelper.Setup(t)
	auto := int64(fixtures.AutomationJbOpenBranchID)
	b := openedBranchOf(t, definitionOf(t, env, auto).Steps[1])
	runID := standingOn(t, env, auto, fixtures.ContactJcTrackWithdrawnID)

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

	rec := recordOf(t, env, runID, b.step.ID)
	took := tookPath(rec)
	assert.Equal(t, b.unknown, took)
	assert.Equal(t, map[automationstep.ID]conditiontree.Truth{b.opened: conditiontree.TruthUnknown}, rec.PathOutcomes)
}

// The test is unknown, never false, when the message went out untracked (the address refused
// tracking before the send, or the Workspace tracks no address that granted nothing), when the send Step was skipped (the address is suppressed), and when
// the Enrollment never passed the send Step (it sits on a path of an earlier Branch the Enrollment
// did not take). Each case's Contact and Workspace is a fixture already in its state.
func TestABranchOnAMessageTheEnrollmentWasNotSentTrackedTakesUnknown(t *testing.T) {
	cases := []struct {
		name       string
		automation int64
		contact    int64
	}{
		{"sent untracked", fixtures.AutomationJbOpenBranchID, fixtures.ContactJcTrackDeniedID},
		{"sent untracked by the Workspace's dont_track default", fixtures.AutomationJcNoTrackOpenBranchID, fixtures.ContactJcNoTrackAliceID},
		{"skipped", fixtures.AutomationJbOpenBranchID, fixtures.ContactJcTrackSuppressedID},
		{"never passed", fixtures.AutomationJbOpenBranchNeverPassedID, fixtures.ContactJcTrackAliceID},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			def := definitionOf(t, env, tc.automation)
			b := openedBranchOf(t, def.Steps[len(def.Steps)-1])
			runID := standingOn(t, env, tc.automation, tc.contact)

			env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

			rec := recordOf(t, env, runID, b.step.ID)
			took := tookPath(rec)
			assert.Equal(t, b.unknown, took)
			assert.Equal(t, map[automationstep.ID]conditiontree.Truth{b.opened: conditiontree.TruthUnknown}, rec.PathOutcomes)
		})
	}
}
