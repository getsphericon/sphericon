package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// An Enrollment written but not yet committed holds the Automation's row share-locked, so a
// Deactivate of the Automation waits for it, then finds it active and ends it (ADR 0212): the
// Automation is never left inactive with an active Enrollment.
func TestADeactivateWhileAnEnrollmentCommitsEndsThatEnrollment(t *testing.T) {
	e := newRealEnv(t)
	ctx := t.Context()
	// test writes: publish the occurrence before the queue holds the Enrollment write.
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, e.env, fixtures.AcmeID, automations.OnEventInput{ContactID: fixtures.ContactAliceID, Event: automations.Event{Action: "payment_failed", OccurredAt: time.Now().Add(-time.Minute)}})
	hold := newHoldingQueue()
	t.Cleanup(hold.release) // a failed assertion must not leave the enrollment blocked
	e.queueThrough(t, func(q events.JobQueue) events.JobQueue {
		hold.JobQueue = q
		return hold
	})
	mod := testhelper.Module[*automations.Module](e.env)

	enrolled := make(chan error, 1)
	go func() {
		// test writes: the payment_failed trigger is the Enrollment write held uncommitted while the Deactivate is raced against it
		enrolled <- e.enrollments().OnEvent(ctx, e.scoped, occurrence)
	}()
	testhelper.Receive(t, hold.reached, "the held write is reached")
	type answer struct {
		off automations.Deactivated
		err error
	}
	deactivated, done := make(chan answer, 1), make(chan struct{})
	go func() {
		// test writes: the Deactivate is the operation under test, raced against the uncommitted Enrollment
		off, err := mod.Deactivate(ctx, e.scoped, fixtures.AutomationPaymentRecoveryID)
		deactivated <- answer{off, err}
		close(done)
	}()
	require.Eventually(t, func() bool {
		waiting, err := testhelper.LockWaiters(ctx, e.env.SQLDB)
		return settled(done) || (err == nil && waiting > 0)
	}, 10*time.Second, 5*time.Millisecond, "the Deactivate waits for the Enrollment")
	require.False(t, settled(done), "the Deactivate waits for the Enrollment's share lock")
	hold.release()
	enrollErr := testhelper.Receive(t, enrolled, "the enrollment finishes")
	require.NoError(t, enrollErr)
	got := testhelper.Receive(t, deactivated, "the deactivation finishes")
	require.NoError(t, got.err)

	enrolledRun := e.env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationPaymentRecoveryID), automationrun.ContactID(fixtures.ContactAliceID)).
		OnlyX(ctx)
	assert.Equal(t, runstate.ProgressStateExited, enrolledRun.ProgressState, "the Enrollment that was committing is ended")
	assert.Equal(t, 2, got.off.Ended, "the new Enrollment and the one the fixtures hold")
	assert.Equal(t, definitionstate.ActivityStateInactive, e.env.Unscoped.Automation.GetX(ctx, fixtures.AutomationPaymentRecoveryID).ActivityState)
	stillActive := e.env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationPaymentRecoveryID), automationrun.ProgressStateEQ(runstate.ProgressStateActive)).
		ExistX(ctx)
	assert.False(t, stillActive, "no Enrollment is left active in the inactive Automation")
}

// A step job of an Enrollment Deactivate ended, which comes due afterwards, sends nothing and leaves
// the Enrollment exited on its Step (ADR 0046, ADR 0212).
func TestAStepJobOfAnEnrollmentDeactivateEndedSendsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunPublishGreetingCarolID)
	queueStep(t, env, runID)
	// test writes: the Deactivate is the operation under test: the queued step job must find the Enrollment ended
	_, err := testhelper.Module[*automations.Module](env).Deactivate(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.AutomationJeGreetingDraftedID)
	require.NoError(t, err)
	fs := newMailbox()

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	assert.Empty(t, fs.sent(), "nothing is sent after Deactivate")
	run := env.Unscoped.AutomationRun.GetX(ctx, runID)
	assert.Equal(t, runstate.ProgressStateExited, run.ProgressState)
	firstStep := env.StepIDAt(t, runID, 0)
	assert.Equal(t, firstStep, lo.FromPtr(run.CurrentStepID))
	queued := queuedSteps(t, env)
	assert.Empty(t, queued, "no later step is queued")
}

// Deactivating an Automation that is inactive already still takes its row, and decides on the state
// it reads under the lock: a Publish that commits meanwhile makes it active, so the Deactivate
// deactivates it again (ending the Enrollments made since) rather than leaving it active, which
// ending the Enrollments of an Automation it left active would be.
func TestDeactivatingAnInactiveAutomationWaitsForTheRowOfItsWriter(t *testing.T) {
	e := newRealEnv(t)
	ctx := t.Context()
	mod := testhelper.Module[*automations.Module](e.env)
	// test writes: the first Deactivate leaves the Automation inactive, the state under test
	_, err := mod.Deactivate(ctx, e.scoped, fixtures.AutomationPaymentRecoveryID)
	require.NoError(t, err)
	// the writer of the row, mid-way: a Publish that has written the Automation and not committed
	writer, err := e.env.SQLDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = writer.Rollback() })
	// raw sql: a Publish's write held uncommitted by a transaction of its own, which ent's client of the env cannot hold open beside the Deactivate under test
	_, err = writer.ExecContext(ctx, "UPDATE automations SET activity_state = 'active' WHERE id = $1", fixtures.AutomationPaymentRecoveryID)
	require.NoError(t, err)

	type answer struct {
		off automations.Deactivated
		err error
	}
	deactivated, done := make(chan answer, 1), make(chan struct{})
	go func() {
		// test writes: the Deactivate is the operation under test, raced against the uncommitted Publish
		off, err := mod.Deactivate(ctx, e.scoped, fixtures.AutomationPaymentRecoveryID)
		deactivated <- answer{off, err}
		close(done)
	}()
	require.Eventually(t, func() bool {
		waiting, err := testhelper.LockWaiters(ctx, e.env.SQLDB)
		return settled(done) || (err == nil && waiting > 0)
	}, 10*time.Second, 5*time.Millisecond, "the Deactivate waits for the row")
	require.False(t, settled(done), "the Deactivate of an inactive Automation waits for the row's writer")
	require.NoError(t, writer.Commit())
	got := testhelper.Receive(t, deactivated, "the deactivation finishes")

	require.NoError(t, got.err)
	assert.Equal(t, definitionstate.ActivityStateInactive, got.off.Automation.ActivityState, "decided on the state the writer committed")
	assert.Equal(t, definitionstate.ActivityStateInactive, e.env.Unscoped.Automation.GetX(ctx, fixtures.AutomationPaymentRecoveryID).ActivityState, "not left active by the Publish it decided before")
}
