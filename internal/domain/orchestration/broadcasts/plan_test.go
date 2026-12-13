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
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// recipientIDs are the ids of the Broadcast's recipient rows.
func (d *delivery) recipientIDs(id int64) []int64 {
	ids, err := d.env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).IDs(d.t.Context())
	require.NoError(d.t, err)
	return ids
}

// requireScheduledAudience fails the test unless the schedule holds one send for each recipient row
// of the Broadcast, Alice's, Carol's and Liam's among them: enough sends to space apart.
func (d *delivery) requireScheduledAudience(sched *recordingScheduler, id int64) {
	d.t.Helper()
	rows, err := d.env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).All(d.t.Context())
	require.NoError(d.t, err)
	rowIDs := lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ID })
	scheduled := sched.recipientIDs()
	require.ElementsMatch(d.t, rowIDs, scheduled, "one send for each recipient")
	contactIDs := lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID })
	require.Subset(d.t, contactIDs, []int64{fixtures.ContactAliceID, fixtures.ContactCarolID, fixtures.ContactLiamID},
		"the audience holds enough Contacts to pace")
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
	d := newDelivery(t, time.Now)
	// news.acme.com exists as an *unverified* sending domain (fixture id 2).
	d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetFromEmail("noreply@news.acme.com").ExecX(d.t.Context())

	_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastDraftID)
	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.UnverifiedDomain, held.Reason)

	got := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID)
	assert.Equal(t, broadcast.SendStateDraft, got.SendState, "a hold is not a failure: the status is unchanged")
	require.NotNil(t, got.HoldReason)
	assert.Equal(t, holdreason.UnverifiedDomain, *got.HoldReason)
	planned := d.recipientIDs(fixtures.BroadcastDraftID)
	assert.Empty(t, planned, "no recipient rows while held")

	// Reversible: once the From is on a verified domain the same plan goes through and the
	// hold is cleared.
	d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetFromEmail("noreply@mail.acme.com").ExecX(d.t.Context())
	ids, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastDraftID)
	require.NoError(t, err)
	assert.NotEmpty(t, ids)
	hold := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID).HoldReason
	assert.Nil(t, hold)
}

// A template that cannot render affects every recipient, so it is caught at plan time
// (ADR 0015): the Broadcast fails as a whole, before any recipient row exists.
func TestPlanFailsTheWholeBroadcastOnABrokenTemplate(t *testing.T) {
	d := newDelivery(t, time.Now)
	d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetSubject("{% if %}broken").ExecX(d.t.Context())

	_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastDraftID)

	require.Error(t, err)
	require.NotErrorIs(t, err, outboundmessages.ErrInProgress)
	b := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID)
	assert.Equal(t, broadcast.SendStateFailed, b.SendState)
	assert.NotNil(t, b.FailedAt, "the move to failed stamps when it failed")
	planned := d.recipientIDs(fixtures.BroadcastDraftID)
	assert.Empty(t, planned, "no recipient rows for a Broadcast that cannot render")
}

func TestPlanFailsOnABrokenSegment(t *testing.T) {
	// A draft takes the copy of its Segment's Condition as it leaves draft (ADR 0065): a Segment it
	// cannot read refuses the move, and the draft stays a draft.
	t.Run("segment of another workspace", func(t *testing.T) {
		// No Broadcast can point at another Workspace's Segment: the database refuses the write,
		// whatever client makes it (ADR 0017's composite foreign keys), so no plan meets one.
		d := newDelivery(t, time.Now)
		err := d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetSegmentID(fixtures.SegmentGlobexID).Exec(d.t.Context())

		require.Error(t, err)
		assert.True(t, ent.IsConstraintError(err), "a foreign key refuses it: %v", err)
	})

	t.Run("sending broadcast whose condition was never copied", func(t *testing.T) {
		d := newDelivery(t, time.Now)
		d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastSendingID).ClearCondition().ExecX(d.t.Context())

		_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastSendingID)

		require.Error(t, err)
		status := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastSendingID).SendState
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
	d := newDelivery(t, time.Now)
	id := d.recipient(fixtures.ContactAliceID)
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))
	first := d.broadcastRow()
	require.Equal(t, broadcast.SendStateSent, first.SendState)
	require.NotNil(t, first.SentAt)

	require.NoError(t, d.broadcasts().Finalize(d.t.Context(), d.s, fixtures.BroadcastSendingID))

	assert.True(t, first.SentAt.Equal(*d.broadcastRow().SentAt))
}

// A Broadcast through an Integration limited to 2 per second is paced at one over the rate:
// the sends are spread 500ms apart from now by Outbound send's clock, and the last time is
// recorded for the estimate.
func TestPaceSpreadsSendsAtTheEffectiveRate(t *testing.T) {
	d := newDelivery(t, atFixedNow())
	d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(2).ExecX(d.t.Context())

	sched, err := d.run(fixtures.BroadcastDraftID)
	require.NoError(t, err)

	d.requireScheduledAudience(sched, fixtures.BroadcastDraftID)
	times := sched.times()
	assert.EqualValues(t, fixtures.BroadcastDraftID, sched.broadcastID)
	assert.EqualValues(t, fixtures.AcmeID, sched.workspaceID, "the sends are named by the Broadcast's Workspace")
	assert.True(t, fixedNow.Equal(times[0]), "starts now")
	for i := 1; i < len(times); i++ {
		assert.Equal(t, 500*time.Millisecond, times[i].Sub(times[i-1]), "one over the rate")
	}
	b := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID)
	require.NotNil(t, b.LastScheduledAt)
	assert.WithinDuration(t, times[len(times)-1], *b.LastScheduledAt, time.Millisecond)
	assert.Equal(t, broadcast.SendStateSending, b.SendState, "pacing adds no status")
}

// A Broadcast that names an Integration is paced by that Integration's limit, not the default's.
func TestPaceUsesTheBroadcastsOwnIntegration(t *testing.T) {
	d := newDelivery(t, time.Now)
	d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeMailgunID).SetMaxPerSecond(2).ExecX(d.t.Context())
	d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetIntegrationID(fixtures.IntegrationAcmeMailgunID).ExecX(d.t.Context())

	sched, err := d.run(fixtures.BroadcastDraftID)
	require.NoError(t, err)

	d.requireScheduledAudience(sched, fixtures.BroadcastDraftID)
	times := sched.times()
	gap := times[1].Sub(times[0])
	assert.Equal(t, 500*time.Millisecond, gap)
}

// The plan's Preflight asks about the Broadcast's own Integration: one that is disabled holds
// the plan rather than falling back to the default.
func TestPlanIsHeldWhenTheBroadcastsIntegrationIsDisabled(t *testing.T) {
	d := newDelivery(t, time.Now)
	d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeMailgunID).SetEnabled(false).ExecX(d.t.Context())
	d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetIntegrationID(fixtures.IntegrationAcmeMailgunID).ExecX(d.t.Context())

	_, err := d.run(fixtures.BroadcastDraftID)

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.NoIntegration, held.Reason)
}

// A ceiling discovered from the provider paces a Broadcast just like a manual one: the
// effective rate is the lower of the two (ADR 0023).
func TestPaceByTheProviderDiscoveredRate(t *testing.T) {
	d := newDelivery(t, time.Now)
	d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(100).ExecX(d.t.Context())
	d.env.Unscoped.IntegrationProviderState.Update().Where(integrationproviderstate.IntegrationID(fixtures.IntegrationAcmeDefaultID)).SetProviderMaxPerSecond(4).ExecX(d.t.Context())

	sched, err := d.run(fixtures.BroadcastDraftID)
	require.NoError(t, err)

	d.requireScheduledAudience(sched, fixtures.BroadcastDraftID)
	times := sched.times()
	assert.Equal(t, 250*time.Millisecond, times[1].Sub(times[0]), "one over the provider's 4 per second")
	last := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID).LastScheduledAt
	assert.NotNil(t, last)
}

// A Broadcast scheduled for later starts pacing at its scheduled time, not at now.
func TestPaceStartsAtTheScheduledTimeWhenLater(t *testing.T) {
	d := newDelivery(t, time.Now)
	d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerDay(86400).ExecX(d.t.Context())
	start := fixedNow.Add(2 * time.Hour)
	d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetScheduledAt(start).ExecX(d.t.Context())

	sched, err := d.run(fixtures.BroadcastDraftID)
	require.NoError(t, err)

	d.requireScheduledAudience(sched, fixtures.BroadcastDraftID)
	times := sched.times()
	assert.True(t, start.Equal(times[0]))
	assert.Equal(t, time.Second, times[1].Sub(times[0]), "86400 a day is one a second")
}

// With no limit the Broadcast is planned unpaced: every send at once, no pacing recorded.
func TestPaceLeavesAnUnlimitedBroadcastUnpaced(t *testing.T) {
	d := newDelivery(t, time.Now)

	sched, err := d.run(fixtures.BroadcastDraftID)
	require.NoError(t, err)

	d.requireScheduledAudience(sched, fixtures.BroadcastDraftID)
	for _, send := range sched.sends {
		assert.True(t, send.At.IsZero(), "as soon as possible")
	}
	last := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID).LastScheduledAt
	assert.Nil(t, last)
}

// Another Workspace's limit never paces this one: the ceiling lives on the Integration.
func TestAnotherWorkspacesLimitDoesNotPaceThisBroadcast(t *testing.T) {
	d := newDelivery(t, time.Now)
	d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationGlobexID).SetMaxPerSecond(1).ExecX(d.t.Context())

	times, err := d.del.Pace(d.t.Context(), d.s, fixtures.BroadcastDraftID, make([]int64, 50))

	require.NoError(t, err)
	assert.Nil(t, times)
}

// The progress estimate and the planner pace by the same interval: with the planned jobs
// behind us, the estimate is the remaining recipients at the planner's step.
func TestProgressEstimateUsesThePlannersInterval(t *testing.T) {
	d := newDelivery(t, atFixedNow())
	d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(2).ExecX(d.t.Context())
	d.recipient(fixtures.ContactAliceID)
	d.recipient(fixtures.ContactBobID)
	now := fixedNow

	detail, err := d.detail()

	require.NoError(t, err)
	p := detail.Progress
	require.NotNil(t, p.EstimatedCompletion)
	assert.Equal(t, 2*500*time.Millisecond, p.EstimatedCompletion.Sub(now))
}

// The estimate follows the Broadcast's own Integration too, not the default's.
func TestProgressEstimateUsesTheBroadcastsOwnIntegration(t *testing.T) {
	d := newDelivery(t, atFixedNow())
	d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeMailgunID).SetMaxPerSecond(2).ExecX(d.t.Context())
	d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastSendingID).SetIntegrationID(fixtures.IntegrationAcmeMailgunID).ExecX(d.t.Context())
	d.recipient(fixtures.ContactAliceID)
	d.recipient(fixtures.ContactBobID)

	detail, err := d.detail()

	require.NoError(t, err)
	require.NotNil(t, detail.Progress.EstimatedCompletion)
	eta := detail.Progress.EstimatedCompletion.Sub(fixedNow)
	assert.Equal(t, 2*500*time.Millisecond, eta)
}

// A Workspace freeze holds the plan: the Broadcast keeps its status, records why and no
// recipient row exists; it resumes once the freeze lifts (story 6).
func TestPlanHoldsOnAWorkspaceFreezeAndResumes(t *testing.T) {
	d := newDelivery(t, time.Now)
	d.env.SuspendWorkspace(d.t.Context(), fixtures.AcmeID, fixedNow)

	_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastDraftID)

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.WorkspaceSuspended, held.Reason)
	b := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID)
	assert.Equal(t, broadcast.SendStateDraft, b.SendState)
	require.NotNil(t, b.HoldReason)
	assert.Equal(t, holdreason.WorkspaceSuspended, *b.HoldReason)
	planned := d.recipientIDs(fixtures.BroadcastDraftID)
	assert.Empty(t, planned)

	d.env.UnsuspendWorkspace(d.t.Context(), fixtures.AcmeID)
	ids, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastDraftID)
	require.NoError(t, err)
	assert.NotEmpty(t, ids)
	hold := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID).HoldReason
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
	d := newDelivery(t, time.Now)
	d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetSubject("{% if %}broken").ExecX(d.t.Context())

	sched, err := d.run(fixtures.BroadcastDraftID)

	require.NoError(t, err)
	assert.Empty(t, sched.sends)
	status := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID).SendState
	assert.Equal(t, broadcast.SendStateFailed, status)
	planned := d.recipientIDs(fixtures.BroadcastDraftID)
	assert.Empty(t, planned)

	again, err := d.run(fixtures.BroadcastDraftID)
	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition, "a re-run of the failed Broadcast is a stale job")
	assert.Empty(t, again.sends)
}

// A plan that was refused leaves a held Broadcast's hold alone: a stale job records nothing.
func TestStalePlanLeavesTheHoldReasonAlone(t *testing.T) {
	d := newDelivery(t, time.Now)
	d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastSentID).SetHoldReason(holdreason.NoIntegration).ExecX(d.t.Context())
	d.env.SuspendWorkspace(d.t.Context(), fixtures.AcmeID, fixedNow)

	_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastSentID)

	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	hold := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastSentID).HoldReason
	require.NotNil(t, hold)
	assert.Equal(t, holdreason.NoIntegration, *hold)
}

// Pacing only decides when a send runs: an unsubscribe or Suppression that lands after
// planning is honoured when the send runs, and the recipient is skipped, never mailed.
func TestSuppressionDuringPacingIsHonouredAtSendTime(t *testing.T) {
	d := newDelivery(t, time.Now)
	d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(1).ExecX(d.t.Context())
	_, err := d.run(fixtures.BroadcastDraftID)
	require.NoError(t, err)

	alice := d.env.Unscoped.Contact.GetX(d.t.Context(), fixtures.ContactAliceID)
	d.env.SuppressDestination(d.t.Context(), *alice.Email)
	rec := d.env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastDraftID), broadcastrecipient.ContactID(alice.ID)).OnlyX(d.t.Context())

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, rec.ID))

	assert.Equal(t, outboundmessage.DeliveryStateSkipped, d.messageOf(rec.ID).DeliveryState)
	for _, m := range d.box.sent {
		assert.NotEqual(t, *alice.Email, m.To)
	}
}

// Lowering the limit after a Broadcast was planned takes effect through Deferral: the sends
// already planned are deferred instead of exceeding the new ceiling. The token bucket reads
// Outbound send's clock, which stands still between the sends.
func TestLoweringTheLimitMidSendDefersTheRemainingRecipients(t *testing.T) {
	d := newDelivery(t, atFixedNow())
	sched, err := d.run(fixtures.BroadcastDraftID) // planned unlimited: every send due now
	require.NoError(t, err)
	d.requireScheduledAudience(sched, fixtures.BroadcastDraftID)
	d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(1).ExecX(d.t.Context())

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
	assert.Equal(t, []string{*first.Email}, sentTo, "one second's worth went out")
	hold := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID).HoldReason
	assert.Nil(t, hold, "busy is not a hold")
}

// A deferred recipient waits behind only the recipients that are awake and ahead of it: one
// asleep on its own Deferral is not queueing for a token, so it must not stretch the wait
// of later ones (ADR 0023, "scaled by the backlog ahead"). On a clock that stands still, as above.
func TestDeferralBacklogIgnoresRecipientsAsleepOnTheirOwnDeferral(t *testing.T) {
	d := newDelivery(t, atFixedNow())
	sched, err := d.run(fixtures.BroadcastDraftID)
	require.NoError(t, err)
	d.requireScheduledAudience(sched, fixtures.BroadcastDraftID)
	d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(1).ExecX(d.t.Context())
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

// Whatever the rate, the start and the number of sends, pacing starts at the start, puts the
// sends exactly one step (one over the rate) apart and records the last one on the Broadcast.
func TestPaceSpreadsEverySendOneStepApartFromTheStart(t *testing.T) {
	d := newDelivery(t, atFixedNow())
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(1, 500).Draw(rt, "n")
		perSecond := rapid.IntRange(1, 1000).Draw(rt, "perSecond")
		later := time.Duration(rapid.Int64Range(0, int64(24*time.Hour/time.Microsecond)).Draw(rt, "later")) * time.Microsecond
		start := fixedNow.Add(later)
		d.env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(perSecond).ExecX(d.t.Context())
		d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetScheduledAt(start).ExecX(d.t.Context())
		step := time.Second / time.Duration(perSecond)

		times, err := d.del.Pace(d.t.Context(), d.s, fixtures.BroadcastDraftID, make([]int64, n))

		require.NoError(rt, err)
		require.Equal(rt, lo.Times(n, func(i int) time.Duration { return time.Duration(i) * step }), sinceStart(times, start))
		last := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastDraftID).LastScheduledAt
		require.NotNil(rt, last)
		assert.WithinDuration(rt, times[n-1], *last, time.Microsecond)
	})
}

// sinceStart is how long after start each time is.
func sinceStart(times []time.Time, start time.Time) []time.Duration {
	return lo.Map(times, func(at time.Time, _ int) time.Duration { return at.Sub(start) })
}
