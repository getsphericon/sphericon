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

// The review's number and the list its link opens, the Segment's Contacts whose email is Not
// verified, are the same people (ADR 0428).
func TestTheReviewsUnverifiedAreTheSegmentsContactsInThatChannelState(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.ConfirmingOwnerEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.ConfirmingID)

	review, err := c.SiteBroadcastsReview(t.Context(), siteapi.SiteBroadcastsReviewParams{
		WorkspaceID: workspaceID, BroadcastID: idStr(fixtures.BroadcastConfirmingDraftID),
	})
	require.NoError(t, err)
	listed, err := c.SiteSegmentContactsList(t.Context(), siteapi.SiteSegmentContactsListParams{
		WorkspaceID: workspaceID, SegmentID: idStr(fixtures.SegmentConfirmingAllID),
		Channel:      siteapi.NewOptChannelStateChannel(siteapi.ChannelStateChannelEmail),
		ChannelState: []siteapi.ChannelState{siteapi.ChannelStateNotVerified},
	})
	require.NoError(t, err)

	assert.Equal(t, siteapi.NewOptInt32(3), review.LeftOutUnverified)
	// The Segment the number is of, which the console's link opens.
	assert.Equal(t, siteapi.NewOptEntityID(idStr(fixtures.SegmentConfirmingAllID)), review.SegmentID)
	assert.ElementsMatch(t, []siteapi.EntityID{
		idStr(fixtures.ConfirmingVerifiedCapturedID), idStr(fixtures.ConfirmingUnverifiedID), idStr(fixtures.ConfirmingServiceConfirmedID),
	}, lo.Map(listed.Items, func(r siteapi.SiteContactResource, _ int) siteapi.EntityID { return r.ID }))
}
