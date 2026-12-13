package jobs_test

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/deferralcause"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// driveRecipients works the recipient jobs the way river does: a snoozed job is not run again before
// its wake time, so the simulated clock jumps to the earliest wake time. It returns the time at which
// the last job was sent.
func driveRecipients(t *testing.T, e *riverEnv, w *jobs.SendRecipientWorker, ids []int64, now time.Time) time.Time {
	t.Helper()
	ctx := e.workCtx()
	wake := map[int64]time.Time{}
	for _, id := range ids {
		wake[id] = now
	}
	for len(wake) > 0 {
		next := now.Add(24 * time.Hour)
		for _, at := range wake {
			if at.Before(next) {
				next = at
			}
		}
		synctest.Sleep(next.Sub(now))
		now = time.Now()
		for _, id := range ids {
			at, queued := wake[id]
			if !queued || at.After(now) {
				continue
			}
			err := w.Work(ctx, job(jobs.SendRecipientArgs{RecipientID: id, BroadcastID: fixtures.BroadcastDraftID}))
			if err == nil {
				delete(wake, id)
				continue
			}
			var snooze *river.JobSnoozeError
			require.ErrorAs(t, err, &snooze, "a Deferral is a snooze, never a failure")
			assert.GreaterOrEqual(t, snooze.Duration, time.Second, "the wait is floored")
			wake[id] = now.Add(snooze.Duration)
		}
		assert.Nil(t, e.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).HoldReason, "busy is not a hold")
	}
	return now
}

// recipientEmails is the email of the Contact of each Broadcast recipient of ids, in the order of ids.
func recipientEmails(t *testing.T, env *testhelper.TestEnv, ids []int64) []string {
	t.Helper()
	return lo.Map(recipientContacts(t, env, ids), func(contactID int64, _ int) string {
		return lo.FromPtr(env.Unscoped.Contact.GetX(t.Context(), contactID).Email)
	})
}

// A Broadcast through an Integration limited to 2 per second: recipient jobs past the
// limit snooze (no attempt consumed, no hold reason), and every recipient is still
// sent exactly once as capacity returns.
func TestBroadcastThroughALimitedIntegrationLosesNoRecipient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := riverEnvOf(t, testhelper.Setup(t, testhelper.WithoutLicense()))
		ctx := e.workCtx()
		now := time.Now()
		mod := outboundmessages.New(e.Bus, testhelper.Module[*holds.Holds](e.TestEnv), resolvingTo(e.sender), messagetoken.New("test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](e.TestEnv), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)
		e.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(2).ExecX(ctx)

		ids, err := planAudience(ctx, e.TestEnv, mod, fixtures.BroadcastDraftID)
		require.NoError(t, err)
		audience := recipientContacts(t, e.TestEnv, ids)
		require.Subset(t, audience, []int64{fixtures.ContactAliceID, fixtures.ContactCarolID, fixtures.ContactLiamID},
			"the fixture audience must outgrow one second of capacity")
		w := jobs.NewSendRecipientWorker(e.Unscoped, deliveryOf(e.TestEnv, mod))

		start := now
		now = driveRecipients(t, e, w, ids, now)

		// At 2 per second the Broadcast takes about N/2 seconds: the snoozes track the
		// limit instead of running far below it or bursting past it.
		elapsed := now.Sub(start)
		n := float64(len(ids))
		assert.GreaterOrEqual(t, elapsed.Seconds(), n/2-1, "never faster than the limit")
		assert.LessOrEqual(t, elapsed.Seconds(), n/2*1.2+2, "close to the limit, not far below it")
		planned := recipientEmails(t, e.TestEnv, ids)
		assert.ElementsMatch(t, planned, e.sender.recipients(), "every recipient sent exactly once")
		assert.Equal(t, broadcast.SendStateSent, e.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState)
	})
}

// A Broadcast larger than its Workspace's Send cap is not refused and not held: the planner paces it
// by the Provider limit alone (none here, so all at once), the recipients the Send cap lets out go
// at once, the rest snooze within the Send cap's bound, the progress names the Send cap with an
// estimate a token away, and the Broadcast stays sending until the window frees up and it finishes.
func TestBroadcastLargerThanTheSendCapStaysSendingAndFinishesAsTheWindowFreesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := riverEnvOf(t, testhelper.Setup(t, testhelper.WithoutLicense()))
		ctx := e.workCtx()
		now := time.Now()
		mod := outboundmessages.New(e.Bus, testhelper.Module[*holds.Holds](e.TestEnv), resolvingTo(e.sender), messagetoken.New("test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](e.TestEnv), outboundmessages.Deps{}, outboundmessages.Config{SendCaps: true}, time.Now)

		ids, err := planAudience(ctx, e.TestEnv, mod, fixtures.BroadcastDraftID)
		require.NoError(t, err)
		audience := recipientContacts(t, e.TestEnv, ids)
		require.Subset(t, audience, []int64{fixtures.ContactAliceID, fixtures.ContactCarolID, fixtures.ContactLiamID},
			"the fixture audience must outgrow a Send cap of more than one")
		sendCap := len(ids) - 1
		e.DB.Workspace.UpdateOneID(fixtures.AcmeID).SetSendCap(sendCap).ExecX(ctx)
		perToken := 24 * time.Hour / time.Duration(sendCap)

		detail, err := broadcasts.New(e.Bus, mod, linkclick.New(), testhelper.Module[*providerlimit.Module](e.TestEnv), testhelper.Module[*knownhosts.Module](e.TestEnv)).
			Detail(ctx, e.DB.Scoped(fixtures.AcmeID), e.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID))
		require.NoError(t, err)
		require.NotNil(t, detail.Progress)
		assert.Equal(t, deferralcause.SendCap, detail.Progress.LimitedBy)
		require.NotNil(t, detail.Progress.EstimatedCompletion)
		assert.WithinDuration(t, now.Add(perToken), *detail.Progress.EstimatedCompletion, time.Second, "the one beyond the bucket waits a token")

		w := jobs.NewSendRecipientWorker(e.Unscoped, deliveryOf(e.TestEnv, mod))
		start := now
		now = driveRecipients(t, e, w, ids, now)

		elapsed := now.Sub(start)
		assert.GreaterOrEqual(t, elapsed, perToken-time.Second, "never faster than the Send cap")
		assert.LessOrEqual(t, elapsed, perToken+10*time.Minute, "the last one goes within the bound of its token")
		finished := e.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
		planned := recipientEmails(t, e.TestEnv, ids)
		assert.ElementsMatch(t, planned, e.sender.recipients(), "every recipient sent exactly once")
		assert.Equal(t, broadcast.SendStateSent, finished.SendState)
	})
}

// An Automation step that finds the Integration's limit spent defers: the enrollment
// stays active at the same step, asks to be rescheduled via ResumeAt, and the step
// sends exactly once when capacity returns. Transactional traffic is what spends the
// capacity here, and is itself never slowed.
func TestAutomationStepDefersWhenTransactionalTrafficSpendsTheLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WithoutLicense())
		ctx := t.Context()
		fs := &fakeSender{}
		mod := outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), resolvingTo(fs), messagetoken.New("test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)
		env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(1).ExecX(ctx)

		require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, env.DB.Scoped(fixtures.AcmeID), automations.OnEventInput{ContactID: fixtures.ContactHoldDemoID, Event: automations.Event{Action: "hold_demo", OccurredAt: time.Now()}}))
		runID := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationHoldDemoID)).OnlyIDX(ctx)

		for _, key := range []string{"tx:1", "tx:2", "tx:3"} {
			res, err := mod.Send(ctx, env.DB.Scoped(fixtures.AcmeID), outboundmessages.Request{
				Ref: outboundmessages.TransactionalRef{}, Key: key, Destination: "a@example.com",
				Content: outboundmessages.EmailContent{Subject: "Receipt", Body: "<p>Hi</p>"},
			})
			require.NoError(t, err)
			require.Equal(t, outboundmessages.Sent, res.Outcome, "Transactional is never delayed")
		}
		transactional := []string{"a@example.com", "a@example.com", "a@example.com"}
		require.Equal(t, transactional, fs.recipients())

		before := time.Now()
		step := stepperWith(env, mod)
		ran := env.RunNextStep(t, step)
		require.True(t, ran, "a Deferral is not a failure, so no attempt is consumed")
		waitJob := stepJob(t, env, runID, 0)
		queued := queuedSteps(t, env)
		require.Equal(t, []map[string]any{waitJob}, queued, "the same step is queued again")
		schedules := env.JobSchedules(t, automations.RunStepArgs{}.Kind())
		assert.GreaterOrEqual(t, schedules[0].Sub(before), 3*time.Second, "pushed out by the Transactional debt")
		run := env.Unscoped.AutomationRun.GetX(ctx, runID)
		emailStep := env.StepIDAt(t, runID, 0)
		assert.Equal(t, automationrun.ProgressStateActive, run.ProgressState)
		assert.Equal(t, emailStep, lo.FromPtr(run.CurrentStepID), "the enrollment keeps its place")
		assert.Equal(t, transactional, fs.recipients(), "the step has not sent")

		synctest.Sleep(3 * time.Second)
		ran = env.RunNextStep(t, step)
		require.True(t, ran)
		withStep := slices.Concat(transactional, []string{fixtures.ContactHoldDemoEmail})
		assert.Equal(t, withStep, fs.recipients(), "the step sends once capacity returns")
		assert.Equal(t, automationrun.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState, "and leaves its one Step")
	})
}

// An Automation step that finds the Workspace's Send cap spent reschedules through its Enrollment
// like any Deferral, but asks again within the Send cap's bound (about 10 minutes) rather than
// after the day the bucket needs, so a Send cap a Staff member raises is noticed within minutes.
func TestAutomationStepDeferredBySendCapAsksAgainWithinTheBound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WithoutLicense())
		ctx := t.Context()
		fs := &fakeSender{}
		mod := outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), resolvingTo(fs), messagetoken.New("test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{SendCaps: true}, time.Now)
		env.DB.Workspace.UpdateOneID(fixtures.AcmeID).SetSendCap(1).ExecX(ctx)
		// The day's one token went to another send just now.
		env.Unscoped.SendCapLimiter.UpdateOneID(fixtures.SendCapLimiterAcmeID).SetDayTokens(0).SetRefilledAt(time.Now()).ExecX(ctx)

		require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, env.DB.Scoped(fixtures.AcmeID), automations.OnEventInput{ContactID: fixtures.ContactHoldDemoID, Event: automations.Event{Action: "hold_demo", OccurredAt: time.Now()}}))
		runID := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationHoldDemoID)).OnlyIDX(ctx)

		before := time.Now()
		ran := env.RunNextStep(t, stepperWith(env, mod))
		require.True(t, ran, "a Deferral is not a failure")
		queued := queuedSteps(t, env)
		waitJob := stepJob(t, env, runID, 0)
		require.Equal(t, []map[string]any{waitJob}, queued, "the same step is queued again")
		wait := env.JobSchedules(t, automations.RunStepArgs{}.Kind())[0].Sub(before)
		assert.Positive(t, wait)
		assert.LessOrEqual(t, wait, 10*time.Minute, "asks again within the bound, not after a day")
		run := env.Unscoped.AutomationRun.GetX(ctx, runID)
		emailStep := env.StepIDAt(t, runID, 0)
		assert.Equal(t, automationrun.ProgressStateActive, run.ProgressState)
		assert.Equal(t, emailStep, lo.FromPtr(run.CurrentStepID), "the enrollment keeps its place")
		assert.Empty(t, fs.sent, "the step has not sent")
	})
}

// An Automation send the Send cap defers records its wait on the Enrollment (ADR 0178): since when
// it waits at the step, the cause and until when. A second Deferral at the step keeps the first
// moment and moves the until. Once the send goes, the Enrollment's record is cleared and the
// Outbound message keeps since when and why it waited.
func TestAnAutomationSendTheSendCapDefersRecordsItsWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WithoutLicense())
		ctx := t.Context()
		fs := &fakeSender{}
		mod := outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), resolvingTo(fs), messagetoken.New("test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{SendCaps: true}, time.Now)
		env.DB.Workspace.UpdateOneID(fixtures.AcmeID).SetSendCap(1).ExecX(ctx)
		// The day's one token went to another send just now.
		env.Unscoped.SendCapLimiter.UpdateOneID(fixtures.SendCapLimiterAcmeID).SetDayTokens(0).SetRefilledAt(time.Now()).ExecX(ctx)
		require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, env.DB.Scoped(fixtures.AcmeID), automations.OnEventInput{ContactID: fixtures.ContactHoldDemoID, Event: automations.Event{Action: "hold_demo", OccurredAt: time.Now()}}))
		runID := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationHoldDemoID)).OnlyIDX(ctx)
		step := stepperWith(env, mod)

		first := time.Now()
		ran := env.RunNextStep(t, step)
		require.True(t, ran)
		deferred := env.Unscoped.AutomationRun.GetX(ctx, runID)
		firstRetry := env.JobSchedules(t, automations.RunStepArgs{}.Kind())[0]
		require.NotNil(t, deferred.DeferredSince)
		assert.WithinDuration(t, first, *deferred.DeferredSince, time.Microsecond, "since the first Deferral at the step")
		assert.Equal(t, deferralcause.SendCap, lo.FromPtr(deferred.DeferralCause))
		require.NotNil(t, deferred.ResumeAt)
		assert.WithinDuration(t, firstRetry, *deferred.ResumeAt, time.Microsecond, "until it is tried again")

		synctest.Sleep(time.Until(firstRetry))
		ran = env.RunNextStep(t, step)
		require.True(t, ran)
		again := env.Unscoped.AutomationRun.GetX(ctx, runID)
		require.NotNil(t, again.DeferredSince)
		assert.WithinDuration(t, first, *again.DeferredSince, time.Microsecond, "a second Deferral keeps the first moment")
		assert.Equal(t, deferralcause.SendCap, lo.FromPtr(again.DeferralCause))
		require.NotNil(t, again.ResumeAt)
		assert.True(t, again.ResumeAt.After(firstRetry), "and waits until its own retry")
		assert.Empty(t, fs.sent, "the step has not sent")

		// A token is back.
		env.Unscoped.SendCapLimiter.UpdateOneID(fixtures.SendCapLimiterAcmeID).SetDayTokens(1).SetRefilledAt(time.Now()).ExecX(ctx)
		synctest.Sleep(time.Until(*again.ResumeAt))
		ran = env.RunNextStep(t, step)
		require.True(t, ran)
		require.Equal(t, []string{fixtures.ContactHoldDemoEmail}, fs.recipients(), "the step sends")
		sent := env.Unscoped.AutomationRun.GetX(ctx, runID)
		assert.Equal(t, automationrun.ProgressStateCompleted, sent.ProgressState)
		assert.Nil(t, sent.DeferredSince, "the Enrollment no longer waits")
		assert.Nil(t, sent.DeferralCause)
		msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
		assert.Equal(t, outboundmessage.DeliveryStateSent, msg.DeliveryState)
		require.NotNil(t, msg.DeferredSince)
		assert.WithinDuration(t, first, *msg.DeferredSince, time.Microsecond, "the message keeps since when it waited")
		assert.Equal(t, deferralcause.SendCap, lo.FromPtr(msg.DeferralCause), "and why")
	})
}

// A send that never waited leaves no wait on its Outbound message.
func TestAnAutomationSendThatNeverWaitedRecordsNoWait(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	ctx := t.Context()
	fs := &fakeSender{}
	mod := outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), resolvingTo(fs), messagetoken.New("test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, env.DB.Scoped(fixtures.AcmeID), automations.OnEventInput{ContactID: fixtures.ContactHoldDemoID, Event: automations.Event{Action: "hold_demo", OccurredAt: time.Now()}}))
	runID := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationHoldDemoID)).OnlyIDX(ctx)

	ran := env.RunNextStep(t, stepperWith(env, mod))
	require.True(t, ran)

	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, outboundmessage.DeliveryStateSent, msg.DeliveryState)
	assert.Nil(t, msg.DeferredSince)
	assert.Nil(t, msg.DeferralCause)
}

// Automation steps and Broadcast recipients draw on one Integration's limit.
func TestAutomationStepAndBroadcastRecipientShareTheLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := riverEnvOf(t, testhelper.Setup(t, testhelper.WithoutLicense()))
		ctx := e.workCtx()
		mod := outboundmessages.New(e.Bus, testhelper.Module[*holds.Holds](e.TestEnv), resolvingTo(e.sender), messagetoken.New("test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](e.TestEnv), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)
		e.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(1).ExecX(ctx)

		require.NoError(t, testhelper.Module[*automations.StepExecution](e.TestEnv).OnEvent(ctx, e.DB.Scoped(fixtures.AcmeID), automations.OnEventInput{ContactID: fixtures.ContactHoldDemoID, Event: automations.Event{Action: "hold_demo", OccurredAt: time.Now()}}))
		runID := e.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationHoldDemoID)).OnlyIDX(ctx)
		ran := e.RunNextStep(t, stepperWith(e.TestEnv, mod))
		require.True(t, ran)
		require.Equal(t, automationrun.ProgressStateCompleted, e.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState, "the first send takes the only token and the Enrollment moves on")
		require.Equal(t, []string{fixtures.ContactHoldDemoEmail}, e.sender.recipients())

		ids, err := planAudience(ctx, e.TestEnv, mod, fixtures.BroadcastDraftID)
		require.NoError(t, err)
		w := jobs.NewSendRecipientWorker(e.Unscoped, deliveryOf(e.TestEnv, mod))
		err = w.Work(ctx, job(jobs.SendRecipientArgs{RecipientID: ids[0], BroadcastID: fixtures.BroadcastDraftID}))
		var snooze *river.JobSnoozeError
		require.ErrorAs(t, err, &snooze, "the Broadcast recipient finds the Automation's spend")
	})
}
