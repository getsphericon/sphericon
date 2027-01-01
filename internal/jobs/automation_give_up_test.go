package jobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// An Enrollment whose Step job gives up must end: no other job stands behind it, so one left
// `active` would wait on its Step for good.

// workStep works the job of the Step the Enrollment stands on as river's attempt-th try; the last
// one is river.MaxAttemptsDefault, the budget of the job.
func workStep(t *testing.T, env *testhelper.TestEnv, steps *automations.StepExecution, runID int64, attempt int) error {
	t.Helper()
	// test writes: the attempt is the operation under test: every caller asserts the Enrollment and the message it leaves
	return jobs.NewRunStepWorker(env.Unscoped, steps).Work(t.Context(), &river.Job[automations.RunStepArgs]{
		JobRow: &rivertype.JobRow{Attempt: attempt, MaxAttempts: river.MaxAttemptsDefault, CreatedAt: time.Now()},
		Args:   automations.RunStepArgs{WorkspaceID: env.Unscoped.AutomationRun.GetX(t.Context(), runID).WorkspaceID, RunID: runID, StepID: env.CurrentStepID(t, runID)},
	})
}

// messageOf is the one Outbound message of the Enrollment.
func messageOf(t *testing.T, env *testhelper.TestEnv, runID int64) *ent.OutboundMessage {
	t.Helper()
	return env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
}

func TestASendStepFailsTheEnrollmentWhenRetriesAreSpent(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagAliceID)
	steps := stepperWith(env, newMod(env, resolvingTo(erroringSender())))

	err := workStep(t, env, steps, runID, river.MaxAttemptsDefault-1)
	require.ErrorContains(t, err, "smtp unavailable")
	assert.Equal(t, runstate.ProgressStateActive, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState, "a retry is still to come")

	err = workStep(t, env, steps, runID, river.MaxAttemptsDefault)

	require.ErrorContains(t, err, "smtp unavailable", "river discards the job with its cause")
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	assert.Equal(t, runstate.ProgressStateFailed, run.ProgressState)
	assert.Equal(t, runstate.FailureKindExecution, lo.FromPtr(run.FailureKind))
	message := messageOf(t, env, runID)
	assert.Equal(t, deliverystate.Failed, message.DeliveryState)
	queued := queuedSteps(t, env)
	assert.Empty(t, queued, "a failed Enrollment queues no next step")
}

// A refusal is the same on every attempt, and the job runner cancels the job on the first (ADR 0107).
func TestAStepRefusedForGoodFailsTheEnrollmentAtOnce(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagAliceID)
	steps := stepperWith(env, newMod(env, failingResolver(errRefused)))

	err := workStep(t, env, steps, runID, 1)

	require.ErrorIs(t, err, errRefused)
	assert.Equal(t, runstate.ProgressStateFailed, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
}

// Another attempt holds the claim and may still reach the provider: the last attempt waits out its
// lease and fails nothing.
func TestTheLastAttemptOfASendStepWaitsOutALiveClaim(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagAliceID)
	steps := stepperWith(env, newMod(env, resolvingTo(takenOverMailbox(env, time.Now).sender)))

	err := workStep(t, env, steps, runID, river.MaxAttemptsDefault)

	var snooze *river.JobSnoozeError
	require.ErrorAs(t, err, &snooze)
	assert.Equal(t, runstate.ProgressStateActive, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	message := messageOf(t, env, runID)
	assert.Equal(t, deliverystate.Pending, message.DeliveryState)
}

// An attempt that died after it handed the message over may have sent it (ADR 0245): giving up
// leaves the message Unconfirmed, and the Enrollment goes on to its next Step.
func TestGivingUpAMessageHandedToTheProviderMovesTheEnrollmentOn(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagHandedOverID)
	steps := stepperWith(env, newMod(env, failingResolver(errors.New("database is down"))))

	err := workStep(t, env, steps, runID, river.MaxAttemptsDefault)

	require.ErrorContains(t, err, "database is down")
	message := messageOf(t, env, runID)
	assert.Equal(t, deliverystate.Unconfirmed, message.DeliveryState)
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
	nextStep := env.StepIDAt(t, runID, 1)
	assert.Equal(t, nextStep, lo.FromPtr(run.CurrentStepID))
	nextJob := stepJob(t, env, runID, 1)
	queued := queuedSteps(t, env)
	assert.Equal(t, []map[string]any{nextJob}, queued)
}

// An exit that wins while the last attempt fails keeps the Enrollment exited, and the message is
// settled all the same: no other job would.
func TestAnExitDuringTheLastAttemptStillSettlesTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagAliceID)
	sender := erroringSender()
	send := sender.SendFunc
	sender.SendFunc = func(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
		// test writes: the exit while the last attempt is in flight is the operation under test
		_, err := env.ExitEnrollment(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationJobsEmailsThenTagID, fixtures.ContactAliceID)
		require.NoError(t, err)
		return send(ctx, msg)
	}

	err := workStep(t, env, stepperWith(env, newMod(env, resolvingTo(sender))), runID, river.MaxAttemptsDefault)

	require.ErrorContains(t, err, "smtp unavailable")
	assert.Equal(t, runstate.ProgressStateExited, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	message := messageOf(t, env, runID)
	assert.Equal(t, deliverystate.Failed, message.DeliveryState)
}

// The Enrollment ended while its message waited for a retry: the retry sends nothing and gives the
// message up, which would stay pending for good.
func TestARetryAfterAnExitSettlesTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	mailbox := newMailbox()
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagExitedID)

	err := workStep(t, env, stepperWith(env, newMod(env, resolvingTo(mailbox.sender))), runID, 2)

	require.NoError(t, err)
	assert.Empty(t, mailbox.sent())
	message := messageOf(t, env, runID)
	assert.Equal(t, deliverystate.Failed, message.DeliveryState)
	assert.Equal(t, messagefailure.EnrollmentEnded, lo.FromPtr(message.Failure))
	assert.Equal(t, runstate.ProgressStateExited, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
}

// exitingFence is a Fencer that ends the Enrollment run just before the effect, which it then refuses, or
// right after it.
func exitingFence(t *testing.T, env *testhelper.TestEnv, run *ent.AutomationRun, before bool) automations.Fencer {
	t.Helper()
	exit := func(ctx context.Context, s *scoped.Scoped) {
		// test writes: the exit that overtakes the retry is the operation under test: the caller asserts the Enrollment and the message it leaves
		exited, err := env.ExitEnrollment(ctx, s, run.AutomationID, run.ContactID)
		require.NoError(t, err)
		require.True(t, exited)
	}
	return func(ctx context.Context, s *scoped.Scoped, _ int64, effect automations.Effect) error {
		if before {
			exit(ctx, s)
			return lifecycle.ErrInvalidTransition
		}
		err := effect(ctx, nil)
		exit(ctx, s)
		return err
	}
}

// stepperFenced is the Step execution over mod behind fence, on the clock now.
func stepperFenced(env *testhelper.TestEnv, mod *outboundmessages.Module, fence automations.Fencer, now func() time.Time) *automations.StepExecution {
	effects := automations.NewStepEffects(testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil)
	return automations.NewStepExecution(env.Bus, mod, effects, fence, now)
}

// The exit may also come after the retry read the Enrollment as active: its fence then refuses the send.
func TestARetryAnExitOvertakesSettlesTheMessage(t *testing.T) {
	env := testhelper.Setup(t)
	mailbox := newMailbox()
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagRetryingID)
	fence := exitingFence(t, env, env.Unscoped.AutomationRun.GetX(t.Context(), runID), true)

	err := workStep(t, env, stepperFenced(env, newMod(env, resolvingTo(mailbox.sender)), fence, time.Now), runID, 2)

	require.NoError(t, err)
	assert.Empty(t, mailbox.sent())
	message := messageOf(t, env, runID)
	assert.Equal(t, deliverystate.Failed, message.DeliveryState)
	assert.Equal(t, runstate.ProgressStateExited, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
}

// A retry the Sending window defers waits with its message still pending. An exit before the wait is
// recorded leaves nothing queued, so the message is settled then.
func TestADeferredRetryAnExitOvertakesSettlesTheMessage(t *testing.T) {
	night := testhelper.NewClock(tomorrowAt(lo.Must(time.LoadLocation("America/Los_Angeles")), 22))
	env := testhelper.Setup(t, testhelper.WithClock(night.Now))
	runID := int64(fixtures.AutomationRunJcWindowAutoHiThenTagWrenID)
	fence := exitingFence(t, env, env.Unscoped.AutomationRun.GetX(t.Context(), runID), false)

	err := workStep(t, env, stepperFenced(env, testhelper.Module[*outboundmessages.Module](env), fence, night.Now), runID, 2)

	require.NoError(t, err)
	assert.Empty(t, env.SMS.Texts())
	message := messageOf(t, env, runID)
	assert.Equal(t, deliverystate.Failed, message.DeliveryState)
	queued := queuedSteps(t, env)
	assert.Empty(t, queued)
}

// aliceStep is the job of the Step Alice's Enrollment stands on.
func aliceStep(t *testing.T, env *testhelper.TestEnv) automations.RunStepArgs {
	t.Helper()
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagAliceID)
	return automations.RunStepArgs{WorkspaceID: fixtures.AcmeID, RunID: runID, StepID: env.CurrentStepID(t, runID)}
}

// An attempt that ran out of time fails with its context ended: the give-up still writes.
func TestALastAttemptOutOfTimeFailsTheEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	args := aliceStep(t, env)
	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()

	// test writes: the attempt is the operation under test: the Enrollment it leaves is asserted below
	out := stepperWith(env, newMod(env, resolvingTo(acceptingSender()))).RunQueued(ctx, scoped.New(env.DB, fixtures.AcmeID), args, jobrun.Attempt{Number: 1, Limit: 1})

	require.ErrorIs(t, out.Err, context.DeadlineExceeded)
	assert.Zero(t, out.Wait)
	assert.Equal(t, runstate.ProgressStateFailed, env.Unscoped.AutomationRun.GetX(t.Context(), args.RunID).ProgressState)
}

// A shutdown cancels the attempt, which is no failure: nothing is given up and the error is the
// cancellation, which the queue puts the job back for.
func TestALastAttemptAShutdownInterruptsGivesNothingUp(t *testing.T) {
	env := testhelper.Setup(t)
	args := aliceStep(t, env)
	ctx, shutDown := context.WithCancel(t.Context())
	shutDown()

	// test writes: the attempt is the operation under test: the Enrollment it leaves is asserted below
	out := stepperWith(env, newMod(env, resolvingTo(acceptingSender()))).RunQueued(ctx, scoped.New(env.DB, fixtures.AcmeID), args, jobrun.Attempt{Number: 1, Limit: 1})

	require.ErrorIs(t, out.Err, context.Canceled)
	assert.False(t, out.Yield, "the queue puts the job back itself")
	assert.Equal(t, runstate.ProgressStateActive, env.Unscoped.AutomationRun.GetX(t.Context(), args.RunID).ProgressState)
}
