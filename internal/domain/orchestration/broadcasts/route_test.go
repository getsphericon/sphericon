package broadcasts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// A draft may name a disabled Integration, but Schedule arms the send, so it is refused while the
// Send route cannot send: the Broadcast stays a draft with no time and no job.
func TestScheduleIsRefusedWhileTheBroadcastsIntegrationCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*broadcasts.Module](env)
	// The module call is the thing checked first: a save that names a disabled Integration is accepted.
	_, err := m.UpdateOn(ctx, s, broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID}, broadcasts.UpdateInput{Revision: new(testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastDraftID)), IntegrationID: patch.Set[int64](fixtures.IntegrationAcmeSesID)})
	require.NoError(t, err, "a draft may name a disabled Integration")

	_, err = m.Schedule(ctx, s, fixtures.BroadcastDraftID, broadcasts.ScheduleInput{Revision: testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastDraftID), Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})

	require.ErrorIs(t, err, outboundmessages.ErrRouteHeld)
	got := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, sendstate.Draft, got.SendState)
	assert.Nil(t, got.ScheduledAt)
	queued := env.JobsOf(t, sendKind)
	assert.Empty(t, queued, "no send job is queued")
}

// A Broadcast whose Integration is disabled after it was scheduled is held by the plan, never sent
// through the default in its place: the plan records the same reason a send would.
func TestPlanHoldsABroadcastWhoseNamedIntegrationCannotSend(t *testing.T) {
	d := newRelayDelivery(t, time.Now)

	_, err := d.del.Plan(d.t.Context(), d.s, fixtures.BroadcastBcRelayDraftOffID)

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Equal(t, holdreason.NoIntegration, held.Reason)
	b := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftOffID)
	require.NotNil(t, b.HoldReason)
	assert.Equal(t, holdreason.NoIntegration, *b.HoldReason)
	planned := d.recipientIDs(fixtures.BroadcastBcRelayDraftOffID)
	assert.Empty(t, planned)
	assert.Empty(t, d.box.sent)
}

// The pace and the hold agree: a Broadcast whose Send route cannot send is not paced at once (as
// an unlimited one would be) but held with the reason a send through that route gets.
func TestPaceHoldsABroadcastWhoseRouteCannotSend(t *testing.T) {
	d := newRelayDelivery(t, time.Now)

	times, err := d.del.Pace(d.t.Context(), d.s, fixtures.BroadcastBcRelayDraftOffID, make([]int64, 3))

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Nil(t, times)
	route, err := d.out.Route(d.t.Context(), d.s, channels.Email, new(int64(fixtures.IntegrationBcRelayOffID)))
	require.NoError(t, err)
	assert.Equal(t, route.Hold, held.Reason, "the pace holds for the reason the route gives")
	hold := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftOffID).HoldReason
	require.NotNil(t, hold)
	assert.Equal(t, holdreason.NoIntegration, *hold)
}

// A sending Broadcast whose route cannot send has no estimate: it is blocked, not busy.
func TestProgressHasNoEstimateWhileTheRouteCannotSend(t *testing.T) {
	// Relay's Broadcast through the stopped Integration, which is limited to 2 per second.
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcRelayID, fixtures.BroadcastBcRelayOffID)
	d.recipient(fixtures.ContactBcRelayAliceID)

	detail, err := d.detail()

	require.NoError(t, err)
	require.NotNil(t, detail.Progress)
	assert.Nil(t, detail.Progress.EstimatedCompletion)
}

// An Integration whose configuration builds no sender (messaging.ErrUnusableConfig) holds the route
// like one that cannot send: the pace holds the Broadcast with the reason recorded, never fails
// and retries the job.
func TestPaceHoldsABroadcastWhoseIntegrationConfigBuildsNoSender(t *testing.T) {
	d := newRelayDelivery(t, time.Now)
	d.res.err = messaging.ErrUnusableConfig

	times, err := d.del.Pace(d.t.Context(), d.s, fixtures.BroadcastBcRelayDraftID, make([]int64, 3))

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Nil(t, times)
	assert.Equal(t, holdreason.NoIntegration, held.Reason)
	hold := d.env.Unscoped.Broadcast.GetX(d.t.Context(), fixtures.BroadcastBcRelayDraftID).HoldReason
	require.NotNil(t, hold)
	assert.Equal(t, holdreason.NoIntegration, *hold)
}

// The progress read of a sending Broadcast whose Integration config builds no sender returns, with
// no estimate, instead of failing.
func TestProgressReadsWhileTheIntegrationConfigBuildsNoSender(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcPacerID, fixtures.BroadcastBcPacerSendingID) // a route that sends: the estimate exists unless the config is unusable
	d.res.err = messaging.ErrUnusableConfig

	detail, err := d.detail()

	require.NoError(t, err)
	require.NotNil(t, detail.Progress)
	assert.Nil(t, detail.Progress.EstimatedCompletion)
}
