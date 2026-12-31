package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The frontend cancels a sending Broadcast (ADR 0150): the answer names how many were left unsent,
// its figures count them cancelled with none pending, and the list finds it by its new status.
func TestSiteBroadcastCancelEndsASendingBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.DispatchOwnerEmail)

	b, err := c.SiteBroadcastsCancel(ctx, siteapi.SiteBroadcastsCancelParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DispatchID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastDispatchAID)})
	require.NoError(t, err)
	listed, err := c.SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DispatchID),
		SendState:   []siteapi.BroadcastSendState{siteapi.BroadcastSendStateCancelled},
	})
	require.NoError(t, err)

	assert.Equal(t, siteapi.BroadcastSendStateCancelled, b.SendState)
	assert.Equal(t, siteapi.NewOptInt32(1), b.Unsent)
	assert.EqualValues(t, 1, b.Stats.CancelledCount)
	assert.Zero(t, b.Stats.PendingCount)
	ids := lo.Map(listed.Items, func(b siteapi.SiteBroadcastSummary, _ int) int64 { return testhelper.Key(b.ID) })
	assert.Equal(t, []int64{fixtures.BroadcastDispatchAID}, ids, "the Workspace's one cancelled Broadcast")
}
