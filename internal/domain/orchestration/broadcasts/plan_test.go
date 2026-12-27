package broadcasts_test

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/connectionlimiter"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// recipientIDs are the ids of the Broadcast's recipient rows.
func (d *delivery) recipientIDs(id int64) []int64 {
	ids, err := d.env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).IDs(d.t.Context())
	require.NoError(d.t, err)
	return ids
}

// owe leaves the per-second bucket of the Workspace's Connection short by tokens messages, as
// Transactional traffic does.
func (d *delivery) owe(tokens float64) {
	d.t.Helper()
	// test writes: the debt is the start of the caller's scenario
	d.env.Unscoped.ConnectionLimiter.Update().Where(connectionlimiter.WorkspaceID(d.s.WorkspaceID())).SetSecondTokens(-tokens).ExecX(d.t.Context())
}

// requireScheduledAudience fails the test unless the schedule holds one send for each recipient row
// of the Broadcast, and the rows are the given Contacts': three sends to space apart.
func (d *delivery) requireScheduledAudience(sched *queuedSends, id int64, contacts ...int64) {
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

// queuedSends is the persisted schedule of one Broadcast, ordered by job ID.
type queuedSends struct {
	workspaceID int64
	broadcastID int64
	sends       []queuedSend
}

// queuedSend is one recipient job: whom it sends to and when it runs.
type queuedSend struct {
	RecipientID int64
	At          time.Time
}

func (d *delivery) queued(id int64) *queuedSends {
	d.t.Helper()
	result := &queuedSends{}
	for _, row := range d.env.JobRowsOf(d.t, broadcasts.SendRecipientArgs{}.Kind()) {
		var args broadcasts.SendRecipientArgs
		require.NoError(d.t, json.Unmarshal(row.EncodedArgs, &args))
		if args.BroadcastID != id {
			continue
		}
		result.workspaceID = args.WorkspaceID
		result.broadcastID = args.BroadcastID
		// A job due at once is given no time and river stamps it with the database's, which reads here
		// as the delivery's now.
		at := row.ScheduledAt
		if !at.After(time.Now()) {
			at = d.now()
		}
		result.sends = append(result.sends, queuedSend{RecipientID: args.RecipientID, At: at})
	}
	return result
}

func (r *queuedSends) recipientIDs() []int64 {
	return lo.Map(r.sends, func(s queuedSend, _ int) int64 { return s.RecipientID })
}

func (r *queuedSends) times() []time.Time {
	out := make([]time.Time, len(r.sends))
	for i, s := range r.sends {
		out[i] = s.At
	}
	return out
}

// run plans, paces and schedules the draft Broadcast and returns the jobs in River.
func (d *delivery) run(id int64) (*queuedSends, error) {
	// test writes: Run is the operation under test: every caller asserts what it plans and schedules
	err := d.del.Run(d.t.Context(), d.s, id)
	return d.queued(id), err
}

// A late or retried plan on a finished Broadcast must not move it back to sending.
func TestPlanIsRefusedFromSentAndFailed(t *testing.T) {
	d := newDelivery(t, time.Now)

	for id, want := range map[int64]sendstate.State{
		fixtures.BroadcastSentID:   sendstate.Sent,
		fixtures.BroadcastFailedID: sendstate.Failed,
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
	assert.Equal(t, sendstate.Sending, b.SendState)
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
	assert.Equal(t, sendstate.Draft, got.SendState, "a hold is not a failure: the status is unchanged")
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

	require.ErrorContains(t, err, "content does not render")
	require.NotErrorIs(t, err, outboundmessages.ErrInProgress)
	b := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftBrokenID)
	assert.Equal(t, sendstate.Failed, b.SendState)
	assert.NotNil(t, b.FailedAt, "the move to failed stamps when it failed")
	planned := d.recipientIDs(fixtures.BroadcastBcRelayDraftBrokenID)
	assert.Empty(t, planned, "no recipient rows for a Broadcast that cannot render")
}

func TestPlanFailsOnABrokenSegment(t *testing.T) {
	// A draft pins its Segment's latest version as it leaves draft (ADR 0316): a Segment it
	// cannot read refuses the move, and the draft stays a draft.
	t.Run("segment of another workspace", func(t *testing.T) {
		// No Broadcast can point at another Workspace's Segment: the database refuses the write,
		// whatever client makes it (ADR 0017's composite foreign keys), so no plan meets one.
		d := newDelivery(t, time.Now)
		// test writes: the write is under test: the database refuses a Segment of another Workspace, whatever client writes it.
		err := d.env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastDraftID).SetSegmentID(fixtures.SegmentGlobexID).Exec(d.t.Context())

		assert.True(t, ent.IsConstraintError(err), "a foreign key refuses it: %v", err)
	})

	t.Run("sending broadcast that pinned no segment version", func(t *testing.T) {
		d := newRelayDelivery(t, time.Now)

		_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastBcRelaySendingNoConditionID)

		require.ErrorContains(t, err, "the audience of the broadcast cannot be resolved")
		status := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelaySendingNoConditionID).SendState
		assert.Equal(t, sendstate.Failed, status)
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
	assert.Equal(t, sendstate.Sent, got.SendState)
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
	require.Equal(t, sendstate.Sent, first.SendState)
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

	first := slices.Sorted(slices.Values(d.recipientIDs(fixtures.BroadcastBcPacerDraftID)))[:2]
	assert.ElementsMatch(t, first, sched.recipientIDs(), "the queue holds what two a second take")
	for _, send := range sched.sends {
		assert.True(t, fixedNow.Equal(send.At), "due at once: the limit is kept where each send spends it")
	}
	assert.EqualValues(t, fixtures.BroadcastBcPacerDraftID, sched.broadcastID)
	assert.EqualValues(t, fixtures.BcPacerID, sched.workspaceID, "the sends are named by the Broadcast's Workspace")
	b := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcPacerDraftID)
	require.NotNil(t, b.LastScheduledAt)
	assert.WithinDuration(t, fixedNow.Add(time.Second), *b.LastScheduledAt, time.Millisecond, "three sends 500ms apart, for the estimate")
	assert.Equal(t, sendstate.Sending, b.SendState, "pacing adds no status")
}

// A Broadcast that names an Integration is paced by that Integration's limit, not the default's.
func TestPaceUsesTheBroadcastsOwnIntegration(t *testing.T) {
	d := newRelayDelivery(t, atFixedNow()) // Relay's draft names the Integration limited to 2 per second

	sched, err := d.run(fixtures.BroadcastBcRelayDraftSlow2ID)
	require.NoError(t, err)

	first := slices.Sorted(slices.Values(d.recipientIDs(fixtures.BroadcastBcRelayDraftSlow2ID)))[:2]
	assert.ElementsMatch(t, first, sched.recipientIDs())
	last := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftSlow2ID).LastScheduledAt
	require.NotNil(t, last)
	assert.WithinDuration(t, fixedNow.Add(time.Second), *last, time.Millisecond)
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
	d := newRelayDelivery(t, atFixedNow()) // Relay's draft names the Integration limited to 100 per second, the provider's ceiling 4

	sched, err := d.run(fixtures.BroadcastBcRelayDraftFastID)
	require.NoError(t, err)

	d.requireScheduledAudience(sched, fixtures.BroadcastBcRelayDraftFastID, fixtures.ContactBcRelayAliceID, fixtures.ContactBcRelayCarolID, fixtures.ContactBcRelayLiamID)
	last := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftFastID).LastScheduledAt
	require.NotNil(t, last)
	assert.WithinDuration(t, fixedNow.Add(500*time.Millisecond), *last, time.Millisecond, "one over the provider's 4 per second apart")
}

// A Broadcast scheduled for later starts pacing at its scheduled time, not at now.
func TestPaceStartsAtTheScheduledTimeWhenLater(t *testing.T) {
	start := fixedNow.Add(2 * time.Hour)
	// Relay's draft is scheduled for 12:00 on 2030-03-04, through the Integration limited to 1 a
	// second and 864 a day, and is planned a moment early, so that its sends are within the queue's horizon.
	d := newRelayDelivery(t, func() time.Time { return start.Add(-5 * time.Second) })

	sched, err := d.run(fixtures.BroadcastBcRelayDraftDailyID)
	require.NoError(t, err)

	first := slices.Sorted(slices.Values(d.recipientIDs(fixtures.BroadcastBcRelayDraftDailyID)))[:1]
	require.Equal(t, first, sched.recipientIDs(), "one a second")
	times := sched.times()
	assert.True(t, start.Equal(times[0]))
	last := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftDailyID).LastScheduledAt
	require.NotNil(t, last)
	assert.WithinDuration(t, start.Add(2*time.Second), *last, time.Millisecond, "the rate per second alone paces, the maximum per 24 hours does not")
}

// With no limit the Broadcast is planned unpaced: every send at once, no pacing recorded.
func TestPaceLeavesAnUnlimitedBroadcastUnpaced(t *testing.T) {
	d := newRelayDelivery(t, time.Now)

	sched, err := d.run(fixtures.BroadcastBcRelayDraftID)
	require.NoError(t, err)

	d.requireScheduledAudience(sched, fixtures.BroadcastBcRelayDraftID, fixtures.ContactBcRelayAliceID, fixtures.ContactBcRelayCarolID, fixtures.ContactBcRelayLiamID)
	for _, send := range sched.sends {
		assert.False(t, send.At.After(time.Now()), "as soon as possible")
	}
	last := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftID).LastScheduledAt
	assert.Nil(t, last)
}

// Another Workspace's limit never paces this one: the ceiling lives on the Integration (Throttle's
// default is limited to 1 per second, Relay's is not).
func TestAnotherWorkspacesLimitDoesNotPaceThisBroadcast(t *testing.T) {
	d := newRelayDelivery(t, time.Now)

	err := d.del.Pace(d.t.Context(), d.s, fixtures.BroadcastBcRelayDraftID, make([]int64, 50))

	require.NoError(t, err)
	assert.Nil(t, d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftID).LastScheduledAt)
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

// The estimate follows the Broadcast's own Integration too, not the default's, and counts what the other
// sending Broadcast through it has left: two Recipients here and three of BroadcastBcRelayCeilManual.
func TestProgressEstimateUsesTheBroadcastsOwnIntegration(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcRelayID, fixtures.BroadcastBcRelaySlow2ID) // Relay's default is unlimited, the Integration it names 2 per second

	detail, err := d.detail()

	require.NoError(t, err)
	require.NotNil(t, detail.Progress.EstimatedCompletion)
	eta := detail.Progress.EstimatedCompletion.Sub(fixedNow)
	assert.Equal(t, 5*500*time.Millisecond, eta)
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
	assert.Equal(t, sendstate.Draft, b.SendState)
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
	assert.Equal(t, sendstate.Draft, b.SendState)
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
	assert.Equal(t, sendstate.Failed, status)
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
// planning is honoured when the send runs, and the recipient is skipped, never mailed. Dina's
// recipient is planned and pending in BcThrottle's sending Broadcast, with a Suppression standing.
func TestSuppressionDuringPacingIsHonouredAtSendTime(t *testing.T) {
	d := newDeliveryOf(t, time.Now, fixtures.BcThrottleID, fixtures.BroadcastBcThrottleSendingID) // Throttle's default is limited to 1 per second
	dina := d.env.Unscoped.Contact.GetX(d.t.Context(), fixtures.ContactBcThrottleSuppressedID)
	rec := d.env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastBcThrottleSendingID), broadcastrecipient.ContactID(dina.ID)).OnlyX(d.t.Context())

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, rec.ID))

	assert.Equal(t, deliverystate.Skipped, d.messageOf(rec.ID).DeliveryState)
	for _, m := range d.box.sent {
		assert.NotEqual(t, dina.Email.String(), m.To)
	}
}

// Lowering the limit after a Broadcast was planned takes effect through Deferral: the sends
// already planned are deferred instead of exceeding the new ceiling. The token bucket reads
// Outbound send's clock, which stands still between the sends. Lowered's Integration is
// limited to 1 per second, and its three recipients are pending and due.
func TestLoweringTheLimitMidSendDefersWhatNoSlotReaches(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcRelayID, fixtures.BroadcastBcRelayLoweredID)
	ids := slices.Sorted(slices.Values(d.recipientIDs(fixtures.BroadcastBcRelayLoweredID)))
	expected := []int64{d.recipient(fixtures.ContactBcRelayAliceID), d.recipient(fixtures.ContactBcRelayCarolID), d.recipient(fixtures.ContactBcRelayLiamID)}
	require.ElementsMatch(t, expected, ids)

	results := make([]error, len(ids))
	for i, id := range ids {
		results[i] = d.del.SendRecipient(d.t.Context(), d.s, id)
	}

	require.NoError(t, results[0], "the first takes the second's one token")
	require.NoError(t, results[1], "the second waits for the next one")
	var de *broadcasts.DeferredError
	require.ErrorAs(t, results[2], &de)
	reached := lo.Map(ids[:2], func(id int64, _ int) string {
		return d.env.Unscoped.Contact.GetX(d.t.Context(), d.recipientRow(id).ContactID).Email.String()
	})
	sentTo := d.box.recipients()
	assert.Equal(t, reached, sentTo, "no more than the slots a send waits for")
	hold := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayLoweredID).HoldReason
	assert.Nil(t, hold, "busy is not a hold")
}

// A deferred recipient waits behind only the recipients that are awake and ahead of it: one
// asleep on its own Deferral is not queueing for a token, so it must not stretch the wait
// of later ones (ADR 0023, "scaled by the backlog ahead"). On a clock that stands still, as above.
func TestDeferralBacklogIgnoresRecipientsAsleepOnTheirOwnDeferral(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcThrottleID, fixtures.BroadcastBcThrottleDraftID) // Throttle's default is limited to 1 per second
	_, err := d.run(fixtures.BroadcastBcThrottleDraftID)
	require.NoError(t, err)
	ids := slices.Sorted(slices.Values(d.recipientIDs(fixtures.BroadcastBcThrottleDraftID)))
	audience := []int64{d.recipient(fixtures.ContactBcThrottleAliceID), d.recipient(fixtures.ContactBcThrottleCarolID), d.recipient(fixtures.ContactBcThrottleLiamID)}
	require.ElementsMatch(t, audience, ids)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, ids[0])) // spends the second's one token
	d.owe(1)
	var first *broadcasts.DeferredError
	require.ErrorAs(t, d.del.SendRecipient(d.t.Context(), d.s, ids[1]), &first) // now asleep

	var second *broadcasts.DeferredError
	require.ErrorAs(t, d.del.SendRecipient(d.t.Context(), d.s, ids[2]), &second)
	// Recipient 1 is pending with a lower id but asleep: nobody is ahead, so the wait is
	// about two seconds plus jitter, not the three tokens' worth it would be.
	assert.LessOrEqual(t, second.Delay, 2500*time.Millisecond)
}

// A Broadcast scheduled for a moment later than now is paced from that moment: its sends go one step
// (one over the rate, 3 a second here) apart from it, and the last one is recorded on the Broadcast.
func TestPaceStartsAScheduledBroadcastAtItsMoment(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcRelayID, fixtures.BroadcastBcRelayDraftScheduled3ID)
	step := time.Second / 3
	const n = 5

	// test writes: Pace is the operation under test: it stores the last of the times it assigns
	err := d.del.Pace(d.t.Context(), d.s, fixtures.BroadcastBcRelayDraftScheduled3ID, make([]int64, n))

	require.NoError(t, err)
	last := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftScheduled3ID).LastScheduledAt
	require.NotNil(t, last)
	assert.WithinDuration(t, scheduledStart.Add((n-1)*step), *last, time.Microsecond)
}

// scheduledStart is the moment the scheduled drafts of BcRelay start at (scheduled_at in broadcasts.yml), a
// day and two hours after fixedNow.
var scheduledStart = time.Date(2030, time.March, 5, 12, 0, 0, 0, time.UTC)
