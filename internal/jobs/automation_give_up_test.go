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
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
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
		Args:   automations.RunStepArgs{RunID: runID, StepID: env.CurrentStepID(t, runID)},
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
	require.Error(t, err)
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
		_, err := env.ExitEnrollment(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.AutomationJobsEmailsThenTagID, fixtures.ContactAliceID)
		require.NoError(t, err)
		return send(ctx, msg)
	}

	err := workStep(t, env, stepperWith(env, newMod(env, resolvingTo(sender))), runID, river.MaxAttemptsDefault)

	require.Error(t, err)
	assert.Equal(t, runstate.ProgressStateExited, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	message := messageOf(t, env, runID)
	assert.Equal(t, deliverystate.Failed, message.DeliveryState)
}

// waitingFor is a provider lookup that ends only when the attempt's context does, after begun.
func waitingFor(begun func()) *SendersMock {
	return &SendersMock{EmailSenderFunc: func(ctx context.Context, _ *ent.Scoped, _ *ent.Integration) (messaging.EmailSender, error) {
		begun()
		<-ctx.Done()
		return nil, ctx.Err()
	}}
}

// aliceStep is the job of the Step Alice's Enrollment stands on.
func aliceStep(t *testing.T, env *testhelper.TestEnv) automations.RunStepArgs {
	t.Helper()
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagAliceID)
	return automations.RunStepArgs{RunID: runID, StepID: env.CurrentStepID(t, runID)}
}

// An attempt that ran out of time fails with its context ended: the give-up still writes.
func TestALastAttemptOutOfTimeFailsTheEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	args := aliceStep(t, env)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	// test writes: the attempt is the operation under test: the Enrollment it leaves is asserted below
	out := stepperWith(env, newMod(env, waitingFor(func() {}))).RunQueued(ctx, env.DB.Scoped(fixtures.AcmeID), args, jobrun.Attempt{Number: 1, Limit: 1})

	require.ErrorIs(t, out.Err, context.DeadlineExceeded)
	assert.Zero(t, out.Wait)
	assert.Equal(t, runstate.ProgressStateFailed, env.Unscoped.AutomationRun.GetX(t.Context(), args.RunID).ProgressState)
}

// A shutdown cancels the attempt, which is no failure: the job runs again and nothing is given up.
func TestALastAttemptAShutdownInterruptsYields(t *testing.T) {
	env := testhelper.Setup(t)
	args := aliceStep(t, env)
	ctx, shutDown := context.WithCancel(t.Context())

	// test writes: the attempt is the operation under test: the Enrollment it leaves is asserted below
	out := stepperWith(env, newMod(env, waitingFor(shutDown))).RunQueued(ctx, env.DB.Scoped(fixtures.AcmeID), args, jobrun.Attempt{Number: 1, Limit: 1})

	assert.True(t, out.Yield)
	assert.Equal(t, runstate.ProgressStateActive, env.Unscoped.AutomationRun.GetX(t.Context(), args.RunID).ProgressState)
}
