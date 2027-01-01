package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The frontend takes a scheduled Broadcast back: it is a draft again, with no schedule and no pinned
// Segment version.
func TestSiteBroadcastsUnschedule(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsUnscheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastScheduledID)}

	draft, err := john.SiteBroadcastsUnschedule(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, draft.SendState)
	assert.True(t, draft.Schedule.Null)
	assert.True(t, draft.SegmentVersion.Null)
}

// Only a scheduled Broadcast has a schedule to take back: a draft has none, and a sending one is
// past taking back, its way out being Cancel (ADR 0150).
func TestSiteBroadcastsUnscheduleRefusesWhatIsNotScheduled(t *testing.T) {
	for name, id := range map[string]int64{"draft": fixtures.BroadcastDraftID, "sending": fixtures.BroadcastSendingID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsUnscheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)}

			_, err := john.SiteBroadcastsUnschedule(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
		})
	}
}

// A scheduled Broadcast of another Workspace, and one that is not there, have nothing to take back.
func TestSiteBroadcastsUnscheduleDoesNotFindABroadcastTheWorkspaceLacks(t *testing.T) {
	for name, id := range map[string]int64{"another Workspace's": fixtures.BroadcastScheduledID, "no such Broadcast": 999999} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
			params := siteapi.SiteBroadcastsUnscheduleParams{WorkspaceID: eid(fixtures.GlobexID), BroadcastID: eid(id)}

			_, err := jane.SiteBroadcastsUnschedule(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastScheduledID)
			assert.Equal(t, sendstate.Scheduled, stored.SendState)
		})
	}
}
