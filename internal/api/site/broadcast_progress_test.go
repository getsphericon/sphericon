package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A sending Broadcast reports progress, an ETA derived from its last scheduled time or its
// Workspace's Send cap, whichever is later, and which of the two limits it; a draft has no progress
// at all.
func TestSiteBroadcastProgressAndETA(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DispatchOwnerEmail)
	ctx := t.Context()
	id := int64(fixtures.BroadcastDispatchBobSentID)
	getOf := func(id int64) siteapi.SiteEmailBroadcastResource {
		got, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DispatchID), BroadcastID: testhelper.EID[siteapi.EntityID](id)})
		require.NoError(t, err)
		res := got
		return *res
	}
	get := func() siteapi.SiteEmailBroadcastResource { return getOf(id) }

	assert.True(t, getOf(fixtures.BroadcastDispatchDraftID).Progress.IsNull(), "a draft has no progress")

	// The fixture Broadcast was last scheduled two hours after FixturesNow. Bob's recipient is decided by
	// its Outbound message (ADR 0015); the other two are pending.
	eta := env.FixturesNow().Add(2 * time.Hour)

	progress, ok := get().Progress.Get()
	require.True(t, ok)
	assert.Equal(t, int32(1), progress.ProcessedCount)
	assert.Equal(t, int32(2), progress.RemainingCount)
	got, ok := progress.EstimatedCompletionAt.Get()
	require.True(t, ok)
	assert.WithinDuration(t, eta, time.Time(got), time.Second, "timestamps are served to the second")
	assert.Equal(t, siteapi.NewNilSiteBroadcastLimit(siteapi.SiteBroadcastLimitProviderLimit), progress.LimitedBy, "the planner paced it by the Provider limit")
}

// A Send cap of one a day outlasts the schedule: the Broadcast reports the cap as its limit and
// finishes a day on. Fixture: Throttled, whose second Recipient waits for the next day.
func TestSiteBroadcastProgressUnderASendCap(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	c := env.SiteActor(t, fixtures.ThrottledOwnerEmail)
	ctx := t.Context()

	res, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ThrottledID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastThrottledBobSentID)})
	require.NoError(t, err)

	progress, ok := res.Progress.Get()
	require.True(t, ok)
	assert.Equal(t, siteapi.NewNilSiteBroadcastLimit(siteapi.SiteBroadcastLimitSendCap), progress.LimitedBy, "a Send cap of one a day outlasts the schedule")
	got, ok := progress.EstimatedCompletionAt.Get()
	require.True(t, ok)
	assert.WithinDuration(t, dayAfter(env), time.Time(got), time.Second, "the second recipient waits a day")
	assert.True(t, progress.ResumesAt.IsNull(), "the first has not gone yet, so nothing waits")
}

// dayAfter is when a message sent at the fixtures' now stops counting against a maximum per 24 hours.
func dayAfter(env *testhelper.TestEnv) time.Time {
	return env.FixturesNow().Truncate(time.Hour).Add(25 * time.Hour)
}

// Fixture: Ceiling, whose Send cap of one a day is spent: its Broadcast is sending and says when it goes on.
func TestSiteBroadcastProgressSaysWhenSendingGoesOn(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	c := env.SiteActor(t, fixtures.CeilingOwnerEmail)

	res, err := c.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.CeilingID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastCeilingACID)})
	require.NoError(t, err)

	assert.Equal(t, siteapi.BroadcastSendStateSending, res.SendState)
	progress, ok := res.Progress.Get()
	require.True(t, ok)
	assert.Equal(t, siteapi.NewNilSiteBroadcastLimit(siteapi.SiteBroadcastLimitSendCap), progress.LimitedBy)
	got, ok := progress.ResumesAt.Get()
	require.True(t, ok)
	assert.WithinDuration(t, dayAfter(env), time.Time(got), time.Second)
}

// A held Broadcast reports its progress but no ETA and no limit: a hold is not a busy source.
// Fixture: Throttled's held Broadcast, whose first Recipient went out.
func TestSiteHeldBroadcastProgressHasNoETAAndNoLimit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.ThrottledOwnerEmail)

	res, err := c.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ThrottledID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastThrottledHeldID)})
	require.NoError(t, err)

	got := *res
	assert.Equal(t, siteapi.HoldReasonUnverifiedDomain, got.HoldReason.Value)
	progress, ok := got.Progress.Get()
	require.True(t, ok)
	assert.Equal(t, int32(2), progress.RemainingCount, "recipients stay intact under a hold")
	_, hasETA := progress.EstimatedCompletionAt.Get()
	assert.False(t, hasETA, "no ETA while held")
	assert.True(t, progress.LimitedBy.IsNull(), "a hold is not a limit")
}
