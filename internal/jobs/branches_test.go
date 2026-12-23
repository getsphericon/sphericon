package jobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

func runStatus(ctx context.Context, t *testing.T, env *testhelper.TestEnv, id int64) runstate.ProgressState {
	t.Helper()
	return env.Unscoped.AutomationRun.GetX(ctx, id).ProgressState
}

// systemMailRecipients is the address of every message the System sender sent, in order.
func systemMailRecipients(env *testhelper.TestEnv) []string {
	return lo.Map(env.SystemMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.To })
}

func TestRunStepOutcomes(t *testing.T) {
	t.Run("a finished run stays finished and the step ends quietly", func(t *testing.T) {
		env := testhelper.Setup(t)
		id := int64(fixtures.AutomationRunGoneFailedID)
		queueStep(t, env, id)
		env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))
		status := runStatus(t.Context(), t, env, id)
		assert.Equal(t, runstate.ProgressStateFailed, status)
		queued := queuedSteps(t, env)
		assert.Empty(t, queued)
	})

	t.Run("a contact without an email completes the run", func(t *testing.T) {
		env := testhelper.Setup(t)
		id := int64(fixtures.AutomationRunJobsNoEmailID)
		queueStep(t, env, id)
		env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))
		status := runStatus(t.Context(), t, env, id)
		assert.Equal(t, runstate.ProgressStateCompleted, status)
		queued := queuedSteps(t, env)
		assert.Empty(t, queued)
	})

	t.Run("a template that cannot render fails the run", func(t *testing.T) {
		env := testhelper.Setup(t)
		id := int64(fixtures.AutomationRunJobsBrokenTemplateID)
		err := stepOnce(t, env, stepperOf(env, resolvingTo(acceptingSender())), id)
		require.ErrorContains(t, err, `unterminated "if" block`)
		status := runStatus(t.Context(), t, env, id)
		assert.Equal(t, runstate.ProgressStateFailed, status)
	})

	t.Run("a held workspace waits and asks again later", func(t *testing.T) {
		env := testhelper.Setup(t)
		// JtHeld is suspended by the system in the fixtures, and its Enrollment stands on an email step.
		id := int64(fixtures.AutomationRunJtHeldID)
		queueStep(t, env, id)
		fs := newMailbox()
		ran := env.RunNextStep(t, stepperOf(env, resolvingTo(fs.sender)))
		require.True(t, ran)
		current := stepAt(t, env, id)
		queued := queuedSteps(t, env)
		assert.Equal(t, []map[string]any{current}, queued, "the same step is queued again")
		schedules := env.JobSchedules(t, automations.RunStepArgs{}.Kind())
		require.NotEmpty(t, schedules)
		assert.True(t, schedules[0].After(time.Now().Add(10*time.Minute)))
		assert.Empty(t, fs.sent())
		status := runStatus(t.Context(), t, env, id)
		assert.Equal(t, runstate.ProgressStateActive, status, "the enrollment is unchanged")
	})

	// A run that is gone was erased with its Contact (ADR 0021) after its job was
	// queued: the job is finished, not retried.
	t.Run("an unknown run is finished", func(t *testing.T) {
		env := testhelper.Setup(t)
		env.EnqueueJob(t, automations.RunStepArgs{RunID: 424242})
		env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))
		queued := queuedSteps(t, env)
		assert.Empty(t, queued)
	})
}

func TestEvaluateTriggerEnrollsOnlyMatchingActiveAutomations(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// The greeting's trigger is shared by an active and an inactive automation; Bob is in neither.
	trigger := triggerOf(t, env, fixtures.AutomationJobsGreetingID)
	// test writes: the trigger Event enrolling Bob, in the active Automation only, is the operation under test.
	require.NoError(t, env.Publisher().Publish(ctx, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactBobID, Action: trigger, OccurredAt: time.Now(),
	}))
	// test writes: execute the Trigger evaluations that decide which Automation enrolls Bob.
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})

	enrolled, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.ContactID(fixtures.ContactBobID), automationrun.AutomationIDIn(fixtures.AutomationJobsGreetingID, fixtures.AutomationJobsGreetingInactiveID)).
		Only(ctx)
	require.NoError(t, err, "Bob is enrolled once")
	assert.EqualValues(t, fixtures.AutomationJobsGreetingID, enrolled.AutomationID)
	assert.False(t, env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationJobsGreetingInactiveID)).ExistX(ctx), "the inactive one enrolled nobody")
}

// A failing System sender leaves the owners' notice waiting for its next attempt, and a healthy
// one then delivers it: the suspension stands either way.
func TestOwnerNoticeIsRetriedWhenTheSystemSenderFails(t *testing.T) {
	env := testhelper.Setup(t)
	env.SystemMail.SetErr(errors.New("smtp down"))
	env.EnqueueJob(t, jobs.SendNoticeArgs{EventID: "suspension-notice", To: fixtures.OwnerJohnEmail, Subject: "Your Workspace is suspended", Text: "Your Workspace was suspended."})
	assert.Empty(t, env.SystemMail.Messages(), "the send failed")

	env.SystemMail.SetErr(nil)
	env.RetryJobs(t, jobs.SendNoticeArgs{})
	recipients := systemMailRecipients(env)
	assert.Equal(t, []string{fixtures.OwnerJohnEmail}, recipients)
}

// A re-check that flips a domain to unverified tells the owner, and a failed send never fails
// the check.
func TestSendingDomainVerifyNotifiesOnFlip(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	gone := dnstest.Resolver(t, nil).LookupTXT
	w := jobs.NewVerifySendingDomainWorker(env.Unscoped, sendingdomains.New(env.Bus, nil, gone, testhelper.Module[domainname.MXLookup](env), testhelper.Module[*integrations.EmailProvider](env), time.Now))

	err := testhelper.Work(ctx, t, w, jobs.VerifySendingDomainArgs{WorkspaceID: fixtures.GoneID, SendingDomainID: fixtures.SendingDomainGoneAID})
	require.NoError(t, err)
	alerted := systemMailRecipients(env)
	require.Equal(t, []string{fixtures.GoneOwnerEmail}, alerted)

	// Already unverified now: no second alert.
	err = testhelper.Work(ctx, t, w, jobs.VerifySendingDomainArgs{WorkspaceID: fixtures.GoneID, SendingDomainID: fixtures.SendingDomainGoneAID})
	require.NoError(t, err)
	alertedAgain := systemMailRecipients(env)
	assert.Equal(t, []string{fixtures.GoneOwnerEmail}, alertedAgain)

	// A failing send on a fresh flip (the other Domain, still verified) leaves the check done.
	env.SystemMail.SetErr(errors.New("smtp down"))
	err = testhelper.Work(ctx, t, w, jobs.VerifySendingDomainArgs{WorkspaceID: fixtures.GoneID, SendingDomainID: fixtures.SendingDomainGoneBID})
	require.NoError(t, err)

	err = testhelper.Work(ctx, t, w, jobs.VerifySendingDomainArgs{WorkspaceID: fixtures.AcmeID, SendingDomainID: 424242})
	require.ErrorContains(t, err, "sending_domain not found")
}
