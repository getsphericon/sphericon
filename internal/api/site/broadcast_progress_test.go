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
// Workspace's Send cap, whichever is later, and which of the two limits it. The fixture Broadcast was
// last scheduled two hours after FixturesNow. Bob's recipient is decided by its Outbound message
// (ADR 0015); the other two are pending.
func TestSiteBroadcastProgressAndETA(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DispatchOwnerEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.DispatchID), BroadcastID: eid(fixtures.BroadcastDispatchBobSentID)}

	sending, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	progress := sending.Progress.Value
	assert.Equal(t, int32(1), progress.ProcessedCount)
	assert.Equal(t, int32(2), progress.RemainingCount)
	eta := env.FixturesNow().Add(2 * time.Hour).Truncate(time.Second)
	assert.True(t, eta.Equal(time.Time(progress.EstimatedCompletionAt.Value)), "timestamps are served to the second")
	assert.Equal(t, siteapi.NewNilSiteBroadcastLimit(siteapi.SiteBroadcastLimitProviderLimit), progress.LimitedBy, "the planner paced it by the Provider limit")
}

func TestSiteBroadcastDraftHasNoProgress(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DispatchOwnerEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.DispatchID), BroadcastID: eid(fixtures.BroadcastDispatchDraftID)}

	draft, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, draft.Progress.Null)
}

// dayAfter is when a message sent at the fixtures' now stops counting against a maximum per 24 hours.
func dayAfter(env *testhelper.TestEnv) time.Time {
	return env.FixturesNow().Truncate(time.Hour).Add(25 * time.Hour)
}

// A Send cap of one a day outlasts the schedule: the Broadcast reports the cap as its limit and
// finishes a day on. Fixture: Throttled, whose second Recipient waits for the next day.
func TestSiteBroadcastProgressUnderASendCap(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	owner := env.SiteActor(t, fixtures.ThrottledOwnerEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.ThrottledID), BroadcastID: eid(fixtures.BroadcastThrottledBobSentID)}

	sending, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	progress := sending.Progress.Value
	assert.Equal(t, siteapi.NewNilSiteBroadcastLimit(siteapi.SiteBroadcastLimitSendCap), progress.LimitedBy, "a Send cap of one a day outlasts the schedule")
	assert.WithinDuration(t, dayAfter(env), time.Time(progress.EstimatedCompletionAt.Value), time.Second, "the second recipient waits a day")
	assert.True(t, progress.ResumesAt.Null, "the first has not gone yet, so nothing waits")
}

// Fixture: Ceiling, whose Send cap of one a day is spent: its Broadcast is sending and says when it goes on.
func TestSiteBroadcastProgressSaysWhenSendingGoesOn(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	owner := env.SiteActor(t, fixtures.CeilingOwnerEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.CeilingID), BroadcastID: eid(fixtures.BroadcastCeilingACID)}

	sending, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateSending, sending.SendState)
	progress := sending.Progress.Value
	assert.Equal(t, siteapi.NewNilSiteBroadcastLimit(siteapi.SiteBroadcastLimitSendCap), progress.LimitedBy)
	assert.WithinDuration(t, dayAfter(env), time.Time(progress.ResumesAt.Value), time.Second)
}

// A held Broadcast reports its progress but no ETA and no limit: a hold is not a busy source.
// Fixture: Throttled's held Broadcast, whose first Recipient went out.
func TestSiteHeldBroadcastProgressHasNoETAAndNoLimit(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ThrottledOwnerEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.ThrottledID), BroadcastID: eid(fixtures.BroadcastThrottledHeldID)}

	held, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.HoldReasonUnverifiedDomain, held.HoldReason.Value)
	progress := held.Progress.Value
	assert.Equal(t, int32(2), progress.RemainingCount, "recipients stay intact under a hold")
	assert.True(t, progress.EstimatedCompletionAt.Null, "no ETA while held")
	assert.True(t, progress.LimitedBy.Null, "a hold is not a limit")
}
