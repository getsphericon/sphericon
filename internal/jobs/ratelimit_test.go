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

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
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
			err := w.Work(ctx, job(broadcasts.SendRecipientArgs{WorkspaceID: e.Unscoped.BroadcastRecipient.GetX(ctx, id).WorkspaceID, RecipientID: id, BroadcastID: fixtures.BroadcastDraftID}))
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
	return time.Now() // a send short of a token by a moment waits for it in its job
}

// recipientEmails is the email of the Contact of each Broadcast recipient of ids, in the order of ids.
func recipientEmails(t *testing.T, env *testhelper.TestEnv, ids []int64) []string {
	t.Helper()
	return lo.Map(recipientContacts(t, env, ids), func(contactID int64, _ int) string {
		return lo.FromPtr(env.Unscoped.Contact.GetX(t.Context(), contactID).Email).String()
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
		mod := outboundmessages.New(
			outboundmessages.NewRouting(resolvingTo(e.sender.sender), nil, nil, testhelper.Module[*integrations.Module](e.TestEnv), testhelper.Module[*sendingdomains.Module](e.TestEnv), testhelper.Module[*integrations.Standing](e.TestEnv)),
			outboundmessages.NewLinks(e.Tracker, testhelper.Module[*trackingdomains.Module](e.TestEnv), testhelper.Module[*integrations.StartLinks](e.TestEnv)),
			outboundmessages.NewClaims(e.Bus, testhelper.Module[*frequencycap.Module](e.TestEnv), testhelper.Module[*providerlimit.Module](e.TestEnv), outboundmessages.Config{}, time.Now),
			testhelper.Module[*outboundmessages.Recipients](e.TestEnv),
			outboundmessages.NewTestDelivery(nil, nil, testhelper.Module[*users.Module](e.TestEnv), time.Now),
			testhelper.Module[*outboundmessages.WorkspacePolicy](e.TestEnv),
		)
		ids, err := planAudience(ctx, e.TestEnv, mod, fixtures.BroadcastPacedTwoID)
		require.NoError(t, err)
		audience := recipientContacts(t, e.TestEnv, ids)
		require.Subset(t, audience, []int64{fixtures.ContactPacedAnnID, fixtures.ContactPacedBenID, fixtures.ContactPacedCatID},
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
		assert.Equal(t, sendstate.Sent, e.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastPacedTwoID).SendState)
	})
}

// A Broadcast larger than its Workspace's Send cap is not refused and not held: the planner paces it
// by the Provider limit alone (none here, so all at once), the recipients the Send cap lets out go
// at once, the rest snooze within the Send cap's bound, the progress names the Send cap with an
// estimate a day away, and the Broadcast stays sending until the window frees up and it finishes.
func TestBroadcastLargerThanTheSendCapStaysSendingAndFinishesAsTheWindowFreesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := riverEnvOf(t, testhelper.Setup(t, testhelper.WithoutLicense()))
		ctx := e.workCtx()
		now := time.Now()
		mod := outboundmessages.New(
			outboundmessages.NewRouting(resolvingTo(e.sender.sender), nil, nil, testhelper.Module[*integrations.Module](e.TestEnv), testhelper.Module[*sendingdomains.Module](e.TestEnv), testhelper.Module[*integrations.Standing](e.TestEnv)),
			outboundmessages.NewLinks(e.Tracker, testhelper.Module[*trackingdomains.Module](e.TestEnv), testhelper.Module[*integrations.StartLinks](e.TestEnv)),
			outboundmessages.NewClaims(e.Bus, testhelper.Module[*frequencycap.Module](e.TestEnv), testhelper.Module[*providerlimit.Module](e.TestEnv), outboundmessages.Config{SendCaps: true}, time.Now),
			testhelper.Module[*outboundmessages.Recipients](e.TestEnv),
			outboundmessages.NewTestDelivery(nil, nil, testhelper.Module[*users.Module](e.TestEnv), time.Now),
			testhelper.Module[*outboundmessages.WorkspacePolicy](e.TestEnv),
		)

		ids, err := planAudience(ctx, e.TestEnv, mod, fixtures.BroadcastPacedPlainID)
		require.NoError(t, err)
		audience := recipientContacts(t, e.TestEnv, ids)
		require.Subset(t, audience, []int64{fixtures.ContactPacedAnnID, fixtures.ContactPacedBenID, fixtures.ContactPacedCatID},
			"the fixture audience must outgrow a Send cap of more than one")
		// Paced's Send cap is 3.
		require.ElementsMatch(t, []int64{fixtures.ContactPacedAnnID, fixtures.ContactPacedBenID, fixtures.ContactPacedCatID, fixtures.ContactPacedDanID}, audience,
			"the audience outgrows the Send cap by one")
		// A cap under 10 has no Daily headroom, and the bubble's clock starts on the hour.
		const comesBack = 25 * time.Hour

		conditions := condition.New(mod.Now)
		detail, err := broadcasts.New(e.Bus, mod, conditions, broadcasts.ArmingOwners{Hosts: testhelper.Module[*knownhosts.Module](e.TestEnv), Rates: testhelper.Module[*reputation.Module](e.TestEnv), Segments: segments.New(e.Bus, conditions, mod.Now)}, mod.Now).
			Detail(ctx, scoped.New(e.DB, fixtures.PacedID), e.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastPacedPlainID))
		require.NoError(t, err)
		require.NotNil(t, detail.Progress)
		assert.Equal(t, broadcasts.LimitSendCap, detail.Progress.LimitedBy)
		require.NotNil(t, detail.Progress.EstimatedCompletion)
		assert.WithinDuration(t, now.Add(comesBack), *detail.Progress.EstimatedCompletion, time.Second, "the one beyond the cap waits for the first three")
		assert.Nil(t, detail.Progress.ResumesAt, "nothing waits yet")

		w := jobs.NewSendRecipientWorker(e.Unscoped, deliveryOf(e.TestEnv, mod))
		start := now
		now = driveRecipients(t, e, w, ids, now)

		elapsed := now.Sub(start)
		assert.GreaterOrEqual(t, elapsed, comesBack, "never faster than the Send cap")
		assert.LessOrEqual(t, elapsed, comesBack+10*time.Minute, "the last one goes within the bound of the messages that come back")
		finished := e.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastPacedPlainID)
		planned := recipientEmails(t, e.TestEnv, ids)
		assert.ElementsMatch(t, planned, e.sender.recipients(), "every recipient sent exactly once")
		assert.Equal(t, sendstate.Sent, finished.SendState)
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
		fs := newMailbox()
		mod := emailOutbound(env, resolvingTo(fs.sender), env.Tracker, outboundmessages.Config{}, time.Now)
		runID := standingOn(t, env, fixtures.AutomationCappedStepID, fixtures.ContactCappedDanID)

		for _, key := range []string{"tx:1", "tx:2", "tx:3"} {
			// test writes: the transactional sends are the traffic that spends the Integration's limit: the test asserts the Automation step then defers and sends once when capacity returns
			res, err := mod.Send(ctx, scoped.New(env.DB, fixtures.CappedID), outboundmessages.Request{
				Ref: outboundmessages.TransactionalRef{}, Key: key, Destination: "a@example.com",
				Content: outboundmessages.EmailContent{Subject: "Receipt", Body: "<p>Hi</p>"},
			})
			require.NoError(t, err)
			require.Equal(t, outboundmessages.Sent, res.Outcome, "Transactional is never delayed: %+v", res)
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
		queues := stepQueues(t, env)
		assert.Equal(t, []string{automations.QueueSends}, queues, "among the sends")
		schedules := env.JobSchedules(t, automations.RunStepArgs{}.Kind())
		assert.GreaterOrEqual(t, schedules[0].Sub(before), 3*time.Second, "pushed out by the Transactional debt")
		run := env.Unscoped.AutomationRun.GetX(ctx, runID)
		emailStep := env.StepIDAt(t, runID, 0)
		assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
		assert.Equal(t, emailStep, lo.FromPtr(run.CurrentStepID), "the enrollment keeps its place")
		assert.Equal(t, transactional, fs.recipients(), "the step has not sent")

		synctest.Sleep(3 * time.Second)
		ran = env.RunNextStep(t, step)
		require.True(t, ran)
		withStep := slices.Concat(transactional, []string{fixtures.ContactCappedDanEmail})
		assert.Equal(t, withStep, fs.recipients(), "the step sends once capacity returns")
		assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState, "and leaves its one Step")
	})
}

// An Automation step that finds the Workspace's Send cap spent reschedules through its Enrollment
// like any Deferral, but asks again within the Send cap's bound (about 10 minutes) rather than
// after the day the messages take to come back, so a Send cap a Staff member raises is noticed within minutes.
func TestAutomationStepDeferredBySendCapAsksAgainWithinTheBound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WithoutLicense())
		ctx := t.Context()
		fs := newMailbox()
		mod := emailOutbound(env, resolvingTo(fs.sender), env.Tracker, outboundmessages.Config{SendCaps: true}, time.Now)
		// JcDrained's Send cap of one a day is spent in the first hour of the bubble.
		runID := standingOn(t, env, fixtures.AutomationJcDrainedStepID, fixtures.ContactJcDrainedDanID)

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
		assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
		assert.Equal(t, emailStep, lo.FromPtr(run.CurrentStepID), "the enrollment keeps its place")
		assert.Empty(t, fs.sent(), "the step has not sent")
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
		fs := newMailbox()
		mod := emailOutbound(env, resolvingTo(fs.sender), env.Tracker, outboundmessages.Config{SendCaps: true}, time.Now)
		// JcDrained's Send cap of one a day is spent in the first hour of the bubble.
		runID := standingOn(t, env, fixtures.AutomationJcDrainedStepID, fixtures.ContactJcDrainedDanID)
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
		assert.Empty(t, fs.sent(), "the step has not sent")

		// test writes: the Send cap's message coming back while the step waits is the change under test: the step's next retry
		// finds room and sends, and the Enrollment's wait is cleared.
		env.Unscoped.SendCapLimiter.UpdateOneID(fixtures.SendCapLimiterJcDrainedID).ClearSentByHour().ExecX(ctx)
		synctest.Sleep(time.Until(*again.ResumeAt))
		ran = env.RunNextStep(t, step)
		require.True(t, ran)
		require.Equal(t, []string{fixtures.ContactJcDrainedDanEmail}, fs.recipients(), "the step sends")
		sent := env.Unscoped.AutomationRun.GetX(ctx, runID)
		assert.Equal(t, runstate.ProgressStateCompleted, sent.ProgressState)
		assert.Nil(t, sent.DeferredSince, "the Enrollment no longer waits")
		assert.Nil(t, sent.DeferralCause)
		msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
		assert.Equal(t, deliverystate.Sent, msg.DeliveryState)
		require.NotNil(t, msg.DeferredSince)
		assert.WithinDuration(t, first, *msg.DeferredSince, time.Microsecond, "the message keeps since when it waited")
		assert.Equal(t, deferralcause.SendCap, lo.FromPtr(msg.DeferralCause), "and why")
	})
}

// A send that never waited leaves no wait on its Outbound message.
func TestAnAutomationSendThatNeverWaitedRecordsNoWait(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	ctx := t.Context()
	fs := newMailbox()
	mod := emailOutbound(env, resolvingTo(fs.sender), env.Tracker, outboundmessages.Config{}, time.Now)
	runID := standingOn(t, env, fixtures.AutomationHoldDemoEnrolledID, fixtures.ContactHoldDemoID)

	ran := env.RunNextStep(t, stepperWith(env, mod))
	require.True(t, ran)

	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(ctx)
	assert.Equal(t, deliverystate.Sent, msg.DeliveryState)
	assert.Nil(t, msg.DeferredSince)
	assert.Nil(t, msg.DeferralCause)
}

// Automation steps and Broadcast recipients draw on one Integration's limit.
func TestAutomationStepAndBroadcastRecipientShareTheLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := riverEnvOf(t, testhelper.Setup(t, testhelper.WithoutLicense()))
		ctx := e.workCtx()
		mod := outboundmessages.New(
			outboundmessages.NewRouting(resolvingTo(e.sender.sender), nil, nil, testhelper.Module[*integrations.Module](e.TestEnv), testhelper.Module[*sendingdomains.Module](e.TestEnv), testhelper.Module[*integrations.Standing](e.TestEnv)),
			outboundmessages.NewLinks(e.Tracker, testhelper.Module[*trackingdomains.Module](e.TestEnv), testhelper.Module[*integrations.StartLinks](e.TestEnv)),
			outboundmessages.NewClaims(e.Bus, testhelper.Module[*frequencycap.Module](e.TestEnv), testhelper.Module[*providerlimit.Module](e.TestEnv), outboundmessages.Config{}, time.Now),
			testhelper.Module[*outboundmessages.Recipients](e.TestEnv),
			outboundmessages.NewTestDelivery(nil, nil, testhelper.Module[*users.Module](e.TestEnv), time.Now),
			testhelper.Module[*outboundmessages.WorkspacePolicy](e.TestEnv),
		)
		runID := standingOn(t, e.TestEnv, fixtures.AutomationCappedStepID, fixtures.ContactCappedDanID)
		ran := e.RunNextStep(t, stepperWith(e.TestEnv, mod))
		require.True(t, ran)
		require.Equal(t, runstate.ProgressStateCompleted, e.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState, "the first send takes the only token and the Enrollment moves on")
		require.Equal(t, []string{fixtures.ContactCappedDanEmail}, e.sender.recipients())

		ids := e.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastCappedHelloID)).IDsX(ctx) // Eli's pending recipient
		w := jobs.NewSendRecipientWorker(e.Unscoped, deliveryOf(e.TestEnv, mod))
		before := time.Now()
		require.NoError(t, w.Work(ctx, job(broadcasts.SendRecipientArgs{WorkspaceID: fixtures.CappedID, RecipientID: ids[0], BroadcastID: fixtures.BroadcastCappedHelloID})))
		waited := time.Since(before)
		assert.Equal(t, time.Second, waited, "the Broadcast recipient waits out the Automation's spend")
	})
}
