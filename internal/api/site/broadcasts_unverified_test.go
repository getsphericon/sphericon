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

// The review's number of the unverified and the list its link opens (the test below) are the same
// people: the Segment's Contacts whose email is Not verified (ADR 0428).
func TestSiteBroadcastsReviewCountsTheUnverifiedOfTheSegment(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ConfirmingOwnerEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.ConfirmingID), BroadcastID: eid(fixtures.BroadcastConfirmingDraftID)}

	review, err := owner.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(3), review.LeftOutUnverified)
	// The Segment the number is of, which the frontend's link opens.
	assert.Equal(t, siteapi.NewOptEntityID(eid(fixtures.SegmentConfirmingAllID)), review.SegmentID)
}

func TestSiteSegmentContactsListTheUnverifiedTheReviewCounts(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ConfirmingOwnerEmail)
	params := siteapi.SiteSegmentContactsListParams{
		WorkspaceID: eid(fixtures.ConfirmingID), SegmentID: eid(fixtures.SegmentConfirmingAllID),
		Channel:      siteapi.NewOptChannelStateChannel(siteapi.ChannelStateChannelEmail),
		ChannelState: []siteapi.ChannelState{siteapi.ChannelStateNotVerified},
	}

	contacts, err := owner.SiteSegmentContactsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(contacts.Items, func(contact siteapi.SiteContactResource, _ int) siteapi.EntityID { return contact.ID })
	assert.ElementsMatch(t, []siteapi.EntityID{
		eid(fixtures.ConfirmingVerifiedCapturedID), eid(fixtures.ConfirmingUnverifiedID), eid(fixtures.ConfirmingServiceConfirmedID),
	}, ids)
}
