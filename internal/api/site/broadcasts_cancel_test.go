package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The frontend cancels a sending Broadcast (ADR 0150): the answer names how many were left unsent,
// and its figures count them cancelled with none pending.
func TestSiteBroadcastsCancel(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DispatchOwnerEmail)
	params := siteapi.SiteBroadcastsCancelParams{WorkspaceID: eid(fixtures.DispatchID), BroadcastID: eid(fixtures.BroadcastDispatchAID)}

	cancelled, err := owner.SiteBroadcastsCancel(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateCancelled, cancelled.SendState)
	assert.Equal(t, siteapi.NewOptInt32(1), cancelled.Unsent)
	assert.Equal(t, int32(1), cancelled.Stats.CancelledCount)
	assert.Equal(t, int32(0), cancelled.Stats.PendingCount)
}
