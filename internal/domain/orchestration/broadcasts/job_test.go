package broadcasts_test

import (
	"context"
	"errors"
	"github.com/getsphericon/sphericon/internal/kernel/emailaddress"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
)

// runQueued runs the plan job queued for a Broadcast (at the schedule given, nil for a send now)
// and returns its outcome with what the scheduler saw.
func (d *delivery) runQueued(id int64, scheduledAt *time.Time) (jobrun.Outcome, *recordingScheduler) {
	*d.sched = recordingScheduler{}
	out := d.del.RunQueued(d.t.Context(), d.s, broadcasts.SendArgs{BroadcastID: id, ScheduledAt: scheduledAt})
	return out, d.sched
}

// firstAttempt and lastAttempt are a recipient job's runs under a budget of three.
var (
	firstAttempt = jobrun.Attempt{Number: 1, Limit: 3}
	lastAttempt  = jobrun.Attempt{Number: 3, Limit: 3}
)

// deliver runs one attempt at a recipient's send job.
func (d *delivery) deliver(recipientID int64, attempt jobrun.Attempt) jobrun.Outcome {
	return d.del.DeliverRecipient(d.t.Context(), d.s, recipientID, attempt)
}

func (d *delivery) status(id int64) broadcast.SendState {
	return d.env.Unscoped.Broadcast.GetX(d.t.Context(), id).SendState
}

// A queued job runs only a Broadcast that was claimed for it (scheduled or sending). One that an
// unschedule returned to draft after the job was queued stays a draft: the job is done with
// nothing planned.
func TestAQueuedPlanOfADraftIsDoneWithNothingPlanned(t *testing.T) {
	d := newDelivery(t, time.Now)

	out, sched := d.runQueued(fixtures.BroadcastDraftID, nil)

	assert.Equal(t, jobrun.Outcome{}, out, "draft: unscheduled after the job was queued")
	assert.Empty(t, sched.sends)
	assert.Equal(t, broadcast.SendStateDraft, d.status(fixtures.BroadcastDraftID))
	planned := d.recipientIDs(fixtures.BroadcastDraftID)
	assert.Empty(t, planned)
}

func TestAQueuedPlanPlansAScheduledBroadcast(t *testing.T) {
	d := newDelivery(t, time.Now)

	out, sched := d.runQueued(fixtures.BroadcastScheduledID, nil)

	assert.Equal(t, jobrun.Outcome{}, out)
	assert.NotEmpty(t, sched.sends)
	assert.Equal(t, broadcast.SendStateSending, d.status(fixtures.BroadcastScheduledID))
}

// A delayed job is bound to the schedule it was enqueued for: after a reschedule (or unschedule
// + schedule) the superseded job must not send the Broadcast early. Relay's scheduled Broadcast is
// the one rescheduled: the job queued for the schedule it had 48 hours earlier is the superseded one.
func TestAQueuedPlanOfASupersededScheduleIsDoneWithNothingPlanned(t *testing.T) {
	d := newRelayDelivery(t, time.Now)
	newAt := *d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayScheduledID).ScheduledAt
	oldAt := newAt.Add(-48 * time.Hour)

	superseded, sched := d.runQueued(fixtures.BroadcastBcRelayScheduledID, &oldAt)

	assert.Equal(t, jobrun.Outcome{}, superseded)
	assert.Empty(t, sched.sends, "job for the old schedule is superseded")
	assert.Equal(t, broadcast.SendStateScheduled, d.status(fixtures.BroadcastBcRelayScheduledID))

	current, sched := d.runQueued(fixtures.BroadcastBcRelayScheduledID, &newAt)

	assert.Equal(t, jobrun.Outcome{}, current)
	assert.NotEmpty(t, sched.sends, "job for the current schedule runs")
}

// A delayed job is also superseded by an immediate send (which clears scheduled_at), while a
// retry of the job that legitimately started the send (sending, same scheduled_at) runs.
func TestAQueuedPlanOfADelayedJobAcrossSendAndRetry(t *testing.T) {
	d := newRelayDelivery(t, time.Now)
	// Relay's scheduled sending Broadcast is sending with the schedule it started at; its sent-now one has none.
	at := *d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayScheduledSendingID).ScheduledAt

	retry, sched := d.runQueued(fixtures.BroadcastBcRelayScheduledSendingID, &at)

	assert.Equal(t, jobrun.Outcome{}, retry)
	assert.NotEmpty(t, sched.sends, "retry of the job that started the send")

	sentNow, sched := d.runQueued(fixtures.BroadcastBcRelaySendingNowID, &at)

	assert.Equal(t, jobrun.Outcome{}, sentNow)
	assert.Empty(t, sched.sends, "sent now: the delayed job is superseded")
}

// A queued plan job that fires after its Broadcast has finished is stale: it is done (so the
// queue does not retry it) and leaves the status alone.
func TestAQueuedPlanOfAFinishedBroadcastIsDone(t *testing.T) {
	d := newDelivery(t, time.Now)

	sent, sentSched := d.runQueued(fixtures.BroadcastSentID, nil)
	failed, failedSched := d.runQueued(fixtures.BroadcastFailedID, nil)

	assert.Equal(t, jobrun.Outcome{}, sent)
	assert.Equal(t, jobrun.Outcome{}, failed)
	assert.Empty(t, sentSched.sends)
	assert.Empty(t, failedSched.sends)
	assert.Equal(t, broadcast.SendStateSent, d.status(fixtures.BroadcastSentID))
	assert.Equal(t, broadcast.SendStateFailed, d.status(fixtures.BroadcastFailedID))
}

// A held plan is no failure: the job waits the hold's backoff without spending an attempt.
func TestAQueuedPlanOfAHeldBroadcastWaitsTheHoldBackoff(t *testing.T) {
	d := newFrozenDelivery(t)

	out, sched := d.runQueued(fixtures.BroadcastFrozenScheduledID, nil)

	assert.Equal(t, outboundmessages.HoldBackoff, out.Wait, "a hold asks again after the hold backoff")
	var held *broadcasts.HeldError
	require.ErrorAs(t, out.Err, &held)
	assert.Equal(t, holdreason.WorkspaceSuspended, held.Reason)
	assert.Empty(t, sched.sends)
}

// A fault of the plan, such as a provider that cannot be resolved, spends an attempt: it is no
// wait.
func TestAQueuedPlanFaultSpendsAnAttempt(t *testing.T) {
	d := newDelivery(t, time.Now)
	d.res.err = errors.New("no integration")

	out, _ := d.runQueued(fixtures.BroadcastScheduledID, nil)

	require.Error(t, out.Err)
	assert.Zero(t, out.Wait, "a failure is not a wait")
}

// A failed send before the last attempt spends the attempt: the recipient stays pending for the
// next one.
func TestAFailedSendBeforeTheLastAttemptLeavesTheRecipientPending(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchAID)
	d.box.err = errors.New("smtp unavailable")
	id := d.recipient(fixtures.ContactDispatchAliceID)

	out := d.deliver(id, firstAttempt)

	require.ErrorContains(t, out.Err, "smtp unavailable")
	assert.Zero(t, out.Wait, "a failure spends an attempt: it is not a wait")
	assert.True(t, d.pending(id))
	assert.Equal(t, broadcast.SendStateSending, d.broadcastRow().SendState)
}

// On the last attempt a failed send gives the recipient up with its cause, and the Broadcast
// settles instead of hanging in sending; the failure still ends the job.
func TestAFailedLastAttemptGivesTheRecipientUpAndSettlesTheBroadcast(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchAID)
	d.box.err = errors.New("smtp unavailable")
	id := d.recipient(fixtures.ContactDispatchAliceID)

	out := d.deliver(id, lastAttempt)

	require.ErrorContains(t, out.Err, "smtp unavailable")
	assert.Zero(t, out.Wait)
	assert.False(t, d.pending(id))
	assert.Equal(t, broadcast.SendStateSent, d.broadcastRow().SendState)
	assert.Equal(t, broadcasts.Stats{Recipients: 1, Failed: 1}, d.stats())
	msg := d.messageOf(id)
	assert.Equal(t, outboundmessage.DeliveryStateFailed, msg.DeliveryState)
	require.NotNil(t, msg.Failure)
	assert.Contains(t, *msg.Failure, "smtp unavailable")
}

// A recipient whose send another attempt is making waits that attempt out, even on its last
// attempt: nothing is sent or failed meanwhile.
func TestARecipientWithALiveClaimWaits(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	d := newDispatchDelivery(t, clock.Now, fixtures.BroadcastDispatchBID)
	id := d.recipient(fixtures.ContactDispatchBobID)
	d.atBobsClaim(clock)

	out := d.deliver(id, lastAttempt)

	require.ErrorIs(t, out.Err, outboundmessages.ErrInProgress)
	assert.Positive(t, out.Wait)
	assert.True(t, d.pending(id))
	assert.Equal(t, outboundmessage.DeliveryStatePending, d.messageOf(id).DeliveryState)
	assert.Equal(t, broadcast.SendStateSending, d.broadcastRow().SendState)
	assert.Empty(t, d.box.sent)
}

// takeover fails the send after another attempt took over the claim, as one that outlived its
// lease would find: the failure cannot release a claim that is no longer its own.
type takeover struct{ db *ent.Client }

func (takeover) DefaultFrom() (address emailaddress.Address, name string) {
	return "hello@mail.dispatch.test", "Dispatch"
}

var _ messaging.DefaultFromer = (*takeover)(nil)

func (s takeover) Send(ctx context.Context, _ messaging.EmailMessage) (messaging.Receipt, error) {
	// test writes: another attempt taking over the claim while this send is in flight is the race this test simulates.
	testhelper.UnscopedOf(s.db).OutboundMessage.Update().
		Where(outboundmessage.DeliveryStateEQ(outboundmessage.DeliveryStatePending)).
		AddAttempt(1).SetLeaseEndsAt(time.Now().Add(time.Hour)).ExecX(ctx)
	return messaging.Receipt{}, errors.New("smtp unavailable")
}

// On the last attempt a recipient whose claim another attempt took over is not given up: that
// attempt may yet reach the provider, so the job waits (which spends no attempt) and gives up once
// the lease is out.
func TestALastAttemptWaitsInsteadOfGivingUpOnALiveClaim(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchAID)
	d.res.sender = takeover{db: d.env.DB}
	id := d.recipient(fixtures.ContactDispatchAliceID)

	out := d.deliver(id, lastAttempt)

	require.ErrorIs(t, out.Err, outboundmessages.ErrInProgress)
	assert.Positive(t, out.Wait)
	assert.True(t, d.pending(id), "nothing is failed while the claim is live")
	assert.Equal(t, outboundmessage.DeliveryStatePending, d.messageOf(id).DeliveryState)
	assert.Equal(t, broadcast.SendStateSending, d.broadcastRow().SendState)
}

// A claim past its lease is no other attempt's any more: the last attempt takes it over and, its
// send failing, gives the recipient up.
func TestALastAttemptGivesUpOverAnExpiredClaim(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	d := newDispatchDelivery(t, clock.Now, fixtures.BroadcastDispatchAID)
	d.box.err = errors.New("smtp unavailable")
	id := d.recipient(fixtures.ContactDispatchAliceID)
	first := d.deliver(id, firstAttempt) // leaves the recipient's message pending
	require.Error(t, first.Err)
	clock.Advance(time.Hour) // the claim of the first attempt is past its lease

	out := d.deliver(id, lastAttempt)

	require.Error(t, out.Err, "the give-up still ends the job with its failure")
	assert.False(t, d.pending(id))
	assert.Equal(t, outboundmessage.DeliveryStateFailed, d.messageOf(id).DeliveryState)
}

// A send that reached the provider but whose job did not finish is sent, whatever the attempts
// that followed found: the recipient follows its message, and a last attempt that would fail it
// leaves it sent.
func TestALateLastAttemptAfterTheMailLeftKeepsTheRecipientSent(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchAID)
	id := d.recipient(fixtures.ContactDispatchAliceID)
	b := d.broadcastRow()
	rec := d.recipientRow(id)
	c := d.env.Unscoped.Contact.GetX(d.t.Context(), fixtures.ContactDispatchAliceID)
	req, err := outboundmessages.BroadcastRecipient(b, rec, c)
	require.NoError(d.t, err)
	// test writes: the first attempt's Send, whose mail leaves through the fake, is the step under test: the late last attempt must keep the recipient sent and mail no one again
	res, err := d.out.Send(d.t.Context(), d.s, req)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	d.box.err = errors.New("late failure")

	out := d.deliver(id, lastAttempt)

	assert.Equal(t, jobrun.Outcome{}, out)
	assert.False(t, d.pending(id))
	assert.Equal(t, outboundmessage.DeliveryStateSent, d.messageOf(id).DeliveryState)
	sentTo := d.box.recipients()
	assert.Equal(t, []string{fixtures.ContactDispatchAliceEmail}, sentTo)
}

// A recipient that is already decided keeps its outcome: a late attempt neither fails it nor
// rewrites its message.
func TestALateLastAttemptAfterTheSendKeepsItsOutcome(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchAID)
	id := d.recipient(fixtures.ContactDispatchAliceID)
	sent := d.deliver(id, firstAttempt)
	require.Equal(t, jobrun.Outcome{}, sent)
	d.box.err = errors.New("late")

	out := d.deliver(id, lastAttempt)

	assert.Equal(t, jobrun.Outcome{}, out)
	assert.Equal(t, outboundmessage.DeliveryStateSent, d.messageOf(id).DeliveryState)
	assert.Equal(t, broadcasts.Stats{Recipients: 1, Sent: 1}, d.stats())
}

// A held recipient waits the hold backoff and stays pending, even on its last attempt.
func TestAHeldRecipientWaitsTheHoldBackoff(t *testing.T) {
	d := newFrozenDelivery(t)
	id := int64(fixtures.BroadcastRecipientFrozenPendingID)

	out := d.deliver(id, lastAttempt)

	assert.Equal(t, outboundmessages.HoldBackoff, out.Wait)
	var held *broadcasts.HeldError
	require.ErrorAs(t, out.Err, &held)
	assert.True(t, d.pending(id))
}

// An erased recipient has nothing to send: its job is done.
func TestAnUnknownRecipientsJobIsDone(t *testing.T) {
	d := newDelivery(t, time.Now)

	out := d.deliver(424242, lastAttempt)

	assert.Equal(t, jobrun.Outcome{}, out)
}
