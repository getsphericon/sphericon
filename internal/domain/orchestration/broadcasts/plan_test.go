package broadcasts_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// recipientIDs are the ids of the Broadcast's recipient rows.
func (d *delivery) recipientIDs(id int64) []int64 {
	ids, err := d.env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).IDs(d.t.Context())
	require.NoError(d.t, err)
	return ids
}

// requireScheduledAudience fails the test unless the schedule holds one send for each recipient row
// of the Broadcast, and the rows are the given Contacts': three sends to space apart.
func (d *delivery) requireScheduledAudience(sched *recordingScheduler, id int64, contacts ...int64) {
	d.t.Helper()
	rows, err := d.env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).All(d.t.Context())
	require.NoError(d.t, err)
	rowIDs := lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ID })
	scheduled := sched.recipientIDs()
	require.ElementsMatch(d.t, rowIDs, scheduled, "one send for each recipient")
	require.ElementsMatch(d.t, contacts, lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID }), "the audience is the three Contacts of the Workspace")
}

// fixedNow is the clock of every pacing test: Pace is handed the time, and a plan starts at Outbound
// send's clock (atFixedNow), so no test reads or waits for the real one.
var fixedNow = time.Date(2030, time.March, 4, 10, 0, 0, 0, time.UTC)

// atFixedNow is Outbound send's clock standing still at fixedNow, so the Provider limit's
// buckets refill nothing between the sends of a test.
func atFixedNow() func() time.Time {
	return func() time.Time { return fixedNow }
}

// recordingScheduler is the scheduling seam recording what it is asked, so a test asserts
// the pacing times without waiting for them.
type recordingScheduler struct {
	workspaceID int64
	broadcastID int64
	sends       []broadcasts.Send
}

func (r *recordingScheduler) Schedule(_ context.Context, workspaceID, broadcastID int64, sends []broadcasts.Send) error {
	r.workspaceID = workspaceID
	r.broadcastID = broadcastID
	r.sends = append(r.sends, sends...)
	return nil
}

func (r *recordingScheduler) recipientIDs() []int64 {
	return lo.Map(r.sends, func(s broadcasts.Send, _ int) int64 { return s.RecipientID })
}

func (r *recordingScheduler) times() []time.Time {
	out := make([]time.Time, len(r.sends))
	for i, s := range r.sends {
		out[i] = s.At
	}
	return out
}

// run plans, paces and schedules the draft Broadcast and returns what the scheduler saw of this run.
func (d *delivery) run(id int64) (*recordingScheduler, error) {
	*d.sched = recordingScheduler{}
	err := d.del.Run(d.t.Context(), d.s, id)
	return d.sched, err
}

// A late or retried plan on a finished Broadcast must not move it back to sending.
func TestPlanIsRefusedFromSentAndFailed(t *testing.T) {
	d := newDelivery(t, time.Now)

	for id, want := range map[int64]broadcast.SendState{
		fixtures.BroadcastSentID:   broadcast.SendStateSent,
		fixtures.BroadcastFailedID: broadcast.SendStateFailed,
	} {
		_, err := d.del.Plan(d.t.Context(), d.s, id)
		require.ErrorIs(t, err, lifecycle.ErrInvalidTransition, "broadcast %d", id)
		status := d.env.Unscoped.Broadcast.GetX(d.t.Context(), id).SendState
		assert.Equal(t, want, status, "broadcast %d", id)
	}
}

func TestPlanCreatesOnePendingRecipientPerEligibleContact(t *testing.T) {
	d := newDelivery(t, time.Now)

	ids, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastDraftID)
	require.NoError(t, err)

	require.NotEmpty(t, ids)
	b := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID)
	assert.Equal(t, broadcast.SendStateSending, b.SendState)
	planned := d.recipientIDs(fixtures.BroadcastDraftID)
	assert.ElementsMatch(t, ids, planned)

	again, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastDraftID)
	require.NoError(t, err)
	assert.ElementsMatch(t, ids, again, "a re-plan converges on the same rows")
}

// The audience is reached at its Channel's Destination: on email a Contact without an address is
// not frozen as a recipient, so no row waits for a send that can never happen.
func TestPlanLeavesOutAContactWithoutADestination(t *testing.T) {
	d := newDelivery(t, time.Now)

	_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastDraftID)
	require.NoError(t, err)
	frozen, err := d.s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastDraftID), broadcastrecipient.ContactID(fixtures.ContactJobsNoEmailID)).
		Exist(d.t.Context())
	require.NoError(t, err)

	assert.False(t, frozen)
}

// A Broadcast pinned to a From whose domain has no verified sending domain is held at plan
// time, before any recipient row exists, not failed: it keeps its status, records why, and
// plans again once the domain is verified.
func TestPlanHoldsOnUnverifiedFromDomain(t *testing.T) {
	d := newRelayDelivery(t, time.Now)
	// Relay's draft is from news.relay.test, an *unverified* sending domain.
	draft := int64(fixtures.BroadcastBcRelayDraftNewsID)

	_, err := d.del.Plan(d.t.Context(), d.s, draft)
	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.UnverifiedDomain, held.Reason)

	got := d.env.Unscoped.Broadcast.GetX(d.t.Context(), draft)
	assert.Equal(t, broadcast.SendStateDraft, got.SendState, "a hold is not a failure: the status is unchanged")
	require.NotNil(t, got.HoldReason)
	assert.Equal(t, holdreason.UnverifiedDomain, *got.HoldReason)
	planned := d.recipientIDs(draft)
	assert.Empty(t, planned, "no recipient rows while held")

	// Reversible: once the From is on a verified domain the same plan goes through and the
	// hold is cleared.
	ctx := d.t.Context()
	// test writes: the From moving to a verified domain is the transition under test: the same plan then goes through and the hold clears
	_, err = testhelper.Module[*broadcasts.Module](d.env).UpdateOn(ctx, d.s, broadcasts.OnChannel{Channel: channels.Email, ID: draft},
		broadcasts.UpdateInput{Revision: new(testhelper.BroadcastRevisionIn(ctx, t, d.s, draft)), Content: broadcasts.EmailContentPatch{FromEmail: patch.Set("noreply@" + fixtures.SendingDomainBcRelayDomain)}})
	require.NoError(t, err)
	ids, err := d.del.Plan(d.t.Context(), d.s, draft)
	require.NoError(t, err)
	assert.NotEmpty(t, ids)
	hold := d.env.Unscoped.Broadcast.GetX(d.t.Context(), draft).HoldReason
	assert.Nil(t, hold)
}

// A template that cannot render affects every recipient, so it is caught at plan time
// (ADR 0015): the Broadcast fails as a whole, before any recipient row exists.
func TestPlanFailsTheWholeBroadcastOnABrokenTemplate(t *testing.T) {
	d := newRelayDelivery(t, time.Now)

	_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastBcRelayDraftBrokenID)

	require.Error(t, err)
	require.NotErrorIs(t, err, outboundmessages.ErrInProgress)
	b := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftBrokenID)
	assert.Equal(t, broadcast.SendStateFailed, b.SendState)
	assert.NotNil(t, b.FailedAt, "the move to failed stamps when it failed")
	planned := d.recipientIDs(fixtures.BroadcastBcRelayDraftBrokenID)
	assert.Empty(t, planned, "no recipient rows for a Broadcast that cannot render")
}

func TestPlanFailsOnABrokenSegment(t *testing.T) {
	// A draft takes the copy of its Segment's Condition as it leaves draft (ADR 0065): a Segment it
	// cannot read refuses the move, and the draft stays a draft.
	t.Run("segment of another workspace", func(t *testing.T) {
		// No Broadcast can point at another Workspace's Segment: the database refuses the write,
		// whatever client makes it (ADR 0017's composite foreign keys), so no plan meets one.
		d := newDelivery(t, time.Now)
		// test writes: the write is under test: the database refuses a Segment of another Workspace, whatever client writes it.
		err := d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetSegmentID(fixtures.SegmentGlobexID).Exec(d.t.Context())

		require.Error(t, err)
		assert.True(t, ent.IsConstraintError(err), "a foreign key refuses it: %v", err)
	})

	t.Run("sending broadcast whose condition was never copied", func(t *testing.T) {
		d := newRelayDelivery(t, time.Now)

		_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastBcRelaySendingNoConditionID)

		require.Error(t, err)
		status := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelaySendingNoConditionID).SendState
		assert.Equal(t, broadcast.SendStateFailed, status)
	})
}

// An empty audience settles the Broadcast at once, so it never hangs in "sending" with no
// recipient to complete it. Fixture broadcast 104 targets a segment that matches nobody.
func TestEmptyAudienceFinalizes(t *testing.T) {
	d := newDelivery(t, time.Now)

	sched, err := d.run(fixtures.BroadcastEmptyAudienceID)
	require.NoError(t, err)

	assert.Empty(t, sched.sends, "nothing to schedule")
	got := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastEmptyAudienceID)
	assert.Equal(t, broadcast.SendStateSent, got.SendState)
	figures, err := d.broadcasts().StatsOf(d.t.Context(), d.s, fixtures.BroadcastEmptyAudienceID)
	require.NoError(t, err)
	assert.Zero(t, figures[fixtures.BroadcastEmptyAudienceID])
	assert.NotNil(t, got.SentAt)
}

// Finalizing a sent Broadcast again is a no-op: sent_at stays put across concurrent or
// repeated finalizers.
func TestFinalizeIsIdempotent(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchAID)
	id := d.recipient(fixtures.ContactDispatchAliceID)
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))
	first := d.broadcastRow()
	require.Equal(t, broadcast.SendStateSent, first.SendState)
	require.NotNil(t, first.SentAt)

	require.NoError(t, d.broadcasts().Finalize(d.t.Context(), d.s, d.broadcastID))

	assert.True(t, first.SentAt.Equal(*d.broadcastRow().SentAt))
}

// A Broadcast through an Integration limited to 2 per second is paced at one over the rate:
// the sends are spread 500ms apart from now by Outbound send's clock, and the last time is
// recorded for the estimate.
func TestPaceSpreadsSendsAtTheEffectiveRate(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcPacerID, fixtures.BroadcastBcPacerDraftID) // Pacer's default Integration is limited to 2 per second

	sched, err := d.run(fixtures.BroadcastBcPacerDraftID)
	require.NoError(t, err)

	d.requireScheduledAudience(sched, fixtures.BroadcastBcPacerDraftID, fixtures.ContactBcPacerAliceID, fixtures.ContactBcPacerCarolID, fixtures.ContactBcPacerLiamID)
	times := sched.times()
	assert.EqualValues(t, fixtures.BroadcastBcPacerDraftID, sched.broadcastID)
	assert.EqualValues(t, fixtures.BcPacerID, sched.workspaceID, "the sends are named by the Broadcast's Workspace")
	assert.True(t, fixedNow.Equal(times[0]), "starts now")
	for i := 1; i < len(times); i++ {
		assert.Equal(t, 500*time.Millisecond, times[i].Sub(times[i-1]), "one over the rate")
	}
	b := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcPacerDraftID)
	require.NotNil(t, b.LastScheduledAt)
	assert.WithinDuration(t, times[len(times)-1], *b.LastScheduledAt, time.Millisecond)
	assert.Equal(t, broadcast.SendStateSending, b.SendState, "pacing adds no status")
}

// A Broadcast that names an Integration is paced by that Integration's limit, not the default's.
func TestPaceUsesTheBroadcastsOwnIntegration(t *testing.T) {
	d := newRelayDelivery(t, time.Now) // Relay's draft names the Integration limited to 2 per second

	sched, err := d.run(fixtures.BroadcastBcRelayDraftSlow2ID)
	require.NoError(t, err)

	d.requireScheduledAudience(sched, fixtures.BroadcastBcRelayDraftSlow2ID, fixtures.ContactBcRelayAliceID, fixtures.ContactBcRelayCarolID, fixtures.ContactBcRelayLiamID)
	times := sched.times()
	gap := times[1].Sub(times[0])
	assert.Equal(t, 500*time.Millisecond, gap)
}

// The plan's Preflight asks about the Broadcast's own Integration: one that is disabled holds
// the plan rather than falling back to the default.
func TestPlanIsHeldWhenTheBroadcastsIntegrationIsDisabled(t *testing.T) {
	d := newRelayDelivery(t, time.Now)

	_, err := d.run(fixtures.BroadcastBcRelayDraftOffID)

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.NoIntegration, held.Reason)
}

// A ceiling discovered from the provider paces a Broadcast just like a manual one: the
// effective rate is the lower of the two (ADR 0023).
func TestPaceByTheProviderDiscoveredRate(t *testing.T) {
	d := newRelayDelivery(t, time.Now) // Relay's draft names the Integration limited to 100 per second, the provider's ceiling 4

	sched, err := d.run(fixtures.BroadcastBcRelayDraftFastID)
	require.NoError(t, err)

	d.requireScheduledAudience(sched, fixtures.BroadcastBcRelayDraftFastID, fixtures.ContactBcRelayAliceID, fixtures.ContactBcRelayCarolID, fixtures.ContactBcRelayLiamID)
	times := sched.times()
	assert.Equal(t, 250*time.Millisecond, times[1].Sub(times[0]), "one over the provider's 4 per second")
	last := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftFastID).LastScheduledAt
	assert.NotNil(t, last)
}

// A Broadcast scheduled for later starts pacing at its scheduled time, not at now.
func TestPaceStartsAtTheScheduledTimeWhenLater(t *testing.T) {
	d := newRelayDelivery(t, time.Now) // Relay's draft is scheduled for 12:00 on 2030-03-04, through the Integration limited to 86400 a day
	start := fixedNow.Add(2 * time.Hour)

	sched, err := d.run(fixtures.BroadcastBcRelayDraftDailyID)
	require.NoError(t, err)

	d.requireScheduledAudience(sched, fixtures.BroadcastBcRelayDraftDailyID, fixtures.ContactBcRelayAliceID, fixtures.ContactBcRelayCarolID, fixtures.ContactBcRelayLiamID)
	times := sched.times()
	assert.True(t, start.Equal(times[0]))
	assert.Equal(t, time.Second, times[1].Sub(times[0]), "86400 a day is one a second")
}

// With no limit the Broadcast is planned unpaced: every send at once, no pacing recorded.
func TestPaceLeavesAnUnlimitedBroadcastUnpaced(t *testing.T) {
	d := newRelayDelivery(t, time.Now)

	sched, err := d.run(fixtures.BroadcastBcRelayDraftID)
	require.NoError(t, err)

	d.requireScheduledAudience(sched, fixtures.BroadcastBcRelayDraftID, fixtures.ContactBcRelayAliceID, fixtures.ContactBcRelayCarolID, fixtures.ContactBcRelayLiamID)
	for _, send := range sched.sends {
		assert.True(t, send.At.IsZero(), "as soon as possible")
	}
	last := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftID).LastScheduledAt
	assert.Nil(t, last)
}

// Another Workspace's limit never paces this one: the ceiling lives on the Integration (Throttle's
// default is limited to 1 per second, Relay's is not).
func TestAnotherWorkspacesLimitDoesNotPaceThisBroadcast(t *testing.T) {
	d := newRelayDelivery(t, time.Now)

	times, err := d.del.Pace(d.t.Context(), d.s, fixtures.BroadcastBcRelayDraftID, make([]int64, 50))

	require.NoError(t, err)
	assert.Nil(t, times)
}

// The progress estimate and the planner pace by the same interval: with the planned jobs
// behind us, the estimate is the remaining recipients at the planner's step.
func TestProgressEstimateUsesThePlannersInterval(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcPacerID, fixtures.BroadcastBcPacerSendingID) // Pacer's default is limited to 2 per second
	now := fixedNow

	detail, err := d.detail()

	require.NoError(t, err)
	p := detail.Progress
	require.NotNil(t, p.EstimatedCompletion)
	assert.Equal(t, 2*500*time.Millisecond, p.EstimatedCompletion.Sub(now))
}

// The estimate follows the Broadcast's own Integration too, not the default's.
func TestProgressEstimateUsesTheBroadcastsOwnIntegration(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcRelayID, fixtures.BroadcastBcRelaySlow2ID) // Relay's default is unlimited, the Integration it names 2 per second

	detail, err := d.detail()

	require.NoError(t, err)
	require.NotNil(t, detail.Progress.EstimatedCompletion)
	eta := detail.Progress.EstimatedCompletion.Sub(fixedNow)
	assert.Equal(t, 2*500*time.Millisecond, eta)
}

// A Workspace freeze holds the plan: the Broadcast keeps its status, records why and no
// recipient row exists; it resumes once the freeze lifts (story 6). OrRelayFrozen is suspended by
// its fixture: only the lift is made by the test.
func TestPlanHoldsOnAWorkspaceFreezeAndResumes(t *testing.T) {
	d := newDeliveryOf(t, time.Now, fixtures.OrRelayFrozenID, fixtures.BroadcastOrRelayFrozenDraftID)

	_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastOrRelayFrozenDraftID)

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.WorkspaceSuspended, held.Reason)
	b := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastOrRelayFrozenDraftID)
	assert.Equal(t, broadcast.SendStateDraft, b.SendState)
	require.NotNil(t, b.HoldReason)
	assert.Equal(t, holdreason.WorkspaceSuspended, *b.HoldReason)
	planned := d.recipientIDs(fixtures.BroadcastOrRelayFrozenDraftID)
	assert.Empty(t, planned)

	// test writes: the lift of the freeze is the operation under test: the same plan holds before it and goes through after it
	_, err = testhelper.Module[*suspension.Suspender](d.env).Unsuspend(d.t.Context(), fixtures.OrRelayFrozenID, suspension.System)
	require.NoError(t, err)
	ids, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastOrRelayFrozenDraftID)
	require.NoError(t, err)
	rows, err := d.env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.IDIn(ids...)).All(d.t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{fixtures.ContactOrRelayFrozenAliceID, fixtures.ContactOrRelayFrozenCarolID, fixtures.ContactOrRelayFrozenLiamID},
		lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID }), "Alice, Carol and Liam")
	hold := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastOrRelayFrozenDraftID).HoldReason
	assert.Nil(t, hold, "the hold clears once the plan goes through")
}

// A Workspace with no usable Integration holds the plan the same way.
func TestPlanHoldsWithNoIntegration(t *testing.T) {
	d := newDelivery(t, time.Now)
	d.res.err = messaging.ErrNoProvider

	_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastDraftID)

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.NoIntegration, held.Reason)
	b := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID)
	assert.Equal(t, broadcast.SendStateDraft, b.SendState)
	require.NotNil(t, b.HoldReason)
	planned := d.recipientIDs(fixtures.BroadcastDraftID)
	assert.Empty(t, planned)
}

// A plan that fails the Broadcast is recorded once and finishes cleanly: Run returns nil, so
// no queue retries it, and the Broadcast is failed with no recipient row.
func TestRunFinishesCleanlyWhenThePlanFailsTheBroadcast(t *testing.T) {
	d := newRelayDelivery(t, time.Now)

	sched, err := d.run(fixtures.BroadcastBcRelayDraftBrokenID)

	require.NoError(t, err)
	assert.Empty(t, sched.sends)
	status := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftBrokenID).SendState
	assert.Equal(t, broadcast.SendStateFailed, status)
	planned := d.recipientIDs(fixtures.BroadcastBcRelayDraftBrokenID)
	assert.Empty(t, planned)

	again, err := d.run(fixtures.BroadcastBcRelayDraftBrokenID)
	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition, "a re-run of the failed Broadcast is a stale job")
	assert.Empty(t, again.sends)
}

// A plan that was refused leaves a held Broadcast's hold alone: a stale job records nothing.
func TestStalePlanLeavesTheHoldReasonAlone(t *testing.T) {
	d := newFrozenDelivery(t)

	_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastFrozenSentHeldID)

	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	hold := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastFrozenSentHeldID).HoldReason
	require.NotNil(t, hold)
	assert.Equal(t, holdreason.NoIntegration, *hold)
}

// Pacing only decides when a send runs: an unsubscribe or Suppression that lands after
// planning is honoured when the send runs, and the recipient is skipped, never mailed.
func TestSuppressionDuringPacingIsHonouredAtSendTime(t *testing.T) {
	d := newDeliveryOf(t, time.Now, fixtures.BcThrottleID, fixtures.BroadcastBcThrottleDraftID) // Throttle's default is limited to 1 per second
	_, err := d.run(fixtures.BroadcastBcThrottleDraftID)
	require.NoError(t, err)

	alice := d.env.Unscoped.Contact.GetX(d.t.Context(), fixtures.ContactBcThrottleAliceID)
	// test writes: the Suppression lands after the plan wrote Alice's Recipient and before her send, the race this test
	// checks; a fixture Suppression would keep her out of the plan altogether.
	err = d.s.Suppression().Create().SetChannel(channels.Email).SetDestination(alice.Email.String()).SetReason(suppression.ReasonManual).Exec(d.t.Context())
	require.NoError(t, err)
	rec := d.env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastBcThrottleDraftID), broadcastrecipient.ContactID(alice.ID)).OnlyX(d.t.Context())

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, rec.ID))

	assert.Equal(t, outboundmessage.DeliveryStateSkipped, d.messageOf(rec.ID).DeliveryState)
	for _, m := range d.box.sent {
		assert.NotEqual(t, alice.Email.String(), m.To)
	}
}

// Lowering the limit after a Broadcast was planned takes effect through Deferral: the sends
// already planned are deferred instead of exceeding the new ceiling. The token bucket reads
// Outbound send's clock, which stands still between the sends.
func TestLoweringTheLimitMidSendDefersTheRemainingRecipients(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcRelayID, fixtures.BroadcastBcRelayDraftID)
	sched, err := d.run(fixtures.BroadcastBcRelayDraftID) // planned unlimited: every send due now
	require.NoError(t, err)
	d.requireScheduledAudience(sched, fixtures.BroadcastBcRelayDraftID, fixtures.ContactBcRelayAliceID, fixtures.ContactBcRelayCarolID, fixtures.ContactBcRelayLiamID)
	// test writes: the limit is lowered after the plan, before the sends, the change this test checks.
	d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationBcRelayDefaultID).SetMaxPerSecond(1).ExecX(d.t.Context())

	results := make([]error, len(sched.sends))
	for i, send := range sched.sends {
		results[i] = d.del.SendRecipient(d.t.Context(), d.s, send.RecipientID)
	}

	require.NoError(t, results[0], "the first takes the second's one token")
	for _, err := range results[1:] {
		var de *broadcasts.DeferredError
		require.ErrorAs(t, err, &de)
	}
	first := d.env.Unscoped.Contact.GetX(d.t.Context(), d.recipientRow(sched.sends[0].RecipientID).ContactID)
	sentTo := d.box.recipients()
	assert.Equal(t, []string{first.Email.String()}, sentTo, "one second's worth went out")
	hold := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftID).HoldReason
	assert.Nil(t, hold, "busy is not a hold")
}

// A deferred recipient waits behind only the recipients that are awake and ahead of it: one
// asleep on its own Deferral is not queueing for a token, so it must not stretch the wait
// of later ones (ADR 0023, "scaled by the backlog ahead"). On a clock that stands still, as above.
func TestDeferralBacklogIgnoresRecipientsAsleepOnTheirOwnDeferral(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcThrottleID, fixtures.BroadcastBcThrottleDraftID) // Throttle's default is limited to 1 per second
	sched, err := d.run(fixtures.BroadcastBcThrottleDraftID)
	require.NoError(t, err)
	d.requireScheduledAudience(sched, fixtures.BroadcastBcThrottleDraftID, fixtures.ContactBcThrottleAliceID, fixtures.ContactBcThrottleCarolID, fixtures.ContactBcThrottleLiamID)
	ids := make([]int64, len(sched.sends))
	for i, send := range sched.sends {
		ids[i] = send.RecipientID
	}
	slices.Sort(ids)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, ids[0])) // spends the second's one token
	var first *broadcasts.DeferredError
	require.ErrorAs(t, d.del.SendRecipient(d.t.Context(), d.s, ids[1]), &first) // now asleep

	var second *broadcasts.DeferredError
	require.ErrorAs(t, d.del.SendRecipient(d.t.Context(), d.s, ids[2]), &second)
	// Recipient 1 is pending with a lower id but asleep: nobody is ahead, so the wait is
	// about a second plus jitter, not the two tokens' worth it would be.
	assert.LessOrEqual(t, second.Delay, 1300*time.Millisecond)
}

// pacedDraft is a draft of BcRelay that names an Integration limited to perSecond sends a second.
type pacedDraft struct {
	id        int64
	perSecond int
}

// checkPacing paces n recipients of the draft from start and checks the sends are one step (one over the rate)
// apart from it, the last one recorded on the Broadcast.
func checkPacing(rt *rapid.T, d *delivery, draft pacedDraft, n int, start time.Time) {
	step := time.Second / time.Duration(draft.perSecond)

	times, err := d.del.Pace(d.t.Context(), d.s, draft.id, make([]int64, n))

	require.NoError(rt, err)
	require.Equal(rt, lo.Times(n, func(i int) time.Duration { return time.Duration(i) * step }), sinceStart(times, start))
	last := d.env.Unscoped.Broadcast.GetX(d.t.Context(), draft.id).LastScheduledAt
	require.NotNil(rt, last)
	assert.WithinDuration(rt, times[n-1], *last, time.Microsecond)
}

// Whatever the rate (some, like 3 and 7, do not divide a second, so the step is rounded), the start and the
// number of sends, pacing starts now, puts the sends exactly one step (one over the rate) apart and records
// the last one on the Broadcast.
func TestPaceSpreadsEverySendOneStepApartFromNow(t *testing.T) {
	clock := testhelper.NewClock(fixedNow)
	d := newDeliveryOf(t, clock.Now, fixtures.BcRelayID, fixtures.BroadcastBcRelayDraftSlow1ID)
	// Relay's drafts that name an Integration limited to each rate that matters for how the step rounds: 1, 2 and 40
	// divide a second, the others (3, 6, 7, 13, 99, 250, 999) do not, and 1000 is the highest.
	drafts := []pacedDraft{
		{fixtures.BroadcastBcRelayDraftSlow1ID, 1},
		{fixtures.BroadcastBcRelayDraftSlow2ID, 2},
		{fixtures.BroadcastBcRelayDraftRate3ID, 3},
		{fixtures.BroadcastBcRelayDraftRate6ID, 6},
		{fixtures.BroadcastBcRelayDraftRate7ID, 7},
		{fixtures.BroadcastBcRelayDraftRate13ID, 13},
		{fixtures.BroadcastBcRelayDraftSlow40ID, 40},
		{fixtures.BroadcastBcRelayDraftRate99ID, 99},
		{fixtures.BroadcastBcRelayDraftRate250ID, 250},
		{fixtures.BroadcastBcRelayDraftRate999ID, 999},
		{fixtures.BroadcastBcRelayDraftRate1000ID, 1000},
	}
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(1, 500).Draw(rt, "n")
		draft := rapid.SampledFrom(drafts).Draw(rt, "draft")
		later := time.Duration(rapid.Int64Range(0, int64(24*time.Hour/time.Microsecond)).Draw(rt, "later")) * time.Microsecond
		start := fixedNow.Add(later)
		clock.Set(start)

		checkPacing(rt, d, draft, n, start)
	})
}

// scheduledStart is the moment the two scheduled drafts of BcRelay start at (scheduled_at in broadcasts.yml), a
// day and two hours after fixedNow.
var scheduledStart = time.Date(2030, time.March, 5, 12, 0, 0, 0, time.UTC)

// A Broadcast scheduled for a moment later than now is paced from that moment, whatever the rate (3 does not
// divide a second) and the number of sends.
func TestPaceSpreadsEverySendOneStepApartFromTheScheduledStart(t *testing.T) {
	clock := testhelper.NewClock(fixedNow)
	d := newDeliveryOf(t, clock.Now, fixtures.BcRelayID, fixtures.BroadcastBcRelayDraftScheduled3ID)
	drafts := []pacedDraft{
		{fixtures.BroadcastBcRelayDraftScheduled3ID, 3},
		{fixtures.BroadcastBcRelayDraftScheduled1000ID, 1000},
	}
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(1, 500).Draw(rt, "n")
		draft := rapid.SampledFrom(drafts).Draw(rt, "draft")
		early := time.Duration(rapid.Int64Range(0, int64(24*time.Hour/time.Microsecond)).Draw(rt, "early")) * time.Microsecond
		clock.Set(fixedNow.Add(early))

		checkPacing(rt, d, draft, n, scheduledStart)
	})
}

// sinceStart is how long after start each time is.
func sinceStart(times []time.Time, start time.Time) []time.Duration {
	return lo.Map(times, func(at time.Time, _ int) time.Duration { return at.Sub(start) })
}
