package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The frontend takes a scheduled Broadcast back: it is a draft again, with no schedule and no pinned
// Segment version.
func TestSiteBroadcastUnscheduleReturnsAScheduledBroadcastToDraft(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id := testhelper.EID[siteapi.EntityID](fixtures.BroadcastScheduledID)

	b, err := c.SiteBroadcastsUnschedule(ctx, siteapi.SiteBroadcastsUnscheduleParams{WorkspaceID: ws, BroadcastID: id})
	require.NoError(t, err)
	read, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceID: ws, BroadcastID: id})
	require.NoError(t, err)

	assert.Equal(t, siteapi.BroadcastSendStateDraft, b.SendState)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, read.SendState)
	assert.True(t, read.Schedule.IsNull())
	assert.True(t, read.SegmentVersion.IsNull())
}

// Only a scheduled Broadcast has a schedule to take back: a draft has none, and a sending one is
// past taking back, its way out being Cancel (ADR 0150).
func TestSiteBroadcastUnscheduleRefusesWhatIsNotScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for _, id := range []int64{fixtures.BroadcastDraftID, fixtures.BroadcastSendingID} {
		// test writes: the unschedule of a Broadcast that is not scheduled is refused
		_, err := c.SiteBroadcastsUnschedule(t.Context(), siteapi.SiteBroadcastsUnscheduleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](id)})
		testhelper.SiteRefusal(t, err, http.StatusConflict, "broadcast %d", id)
	}
}
