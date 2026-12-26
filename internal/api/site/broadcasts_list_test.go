package site_test

import (
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func listedBroadcastIDs(t *testing.T, c *siteapi.Client, params siteapi.SiteBroadcastsListParams) []siteapi.EntityID {
	t.Helper()
	params.WorkspaceID = testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	res, err := c.SiteBroadcastsList(t.Context(), params)
	require.NoError(t, err)
	list := res
	return lo.Map(list.Items, func(b siteapi.SiteBroadcastSummary, _ int) siteapi.EntityID { return b.ID })
}

// Fixtures: Acme's Broadcasts scheduled in 3, 4 and 5 days, and one sending with no schedule.
func TestTheListNarrowsToStatusesAndPutsTheSoonestScheduleFirst(t *testing.T) {
	env := testhelper.Setup(t)

	ids := listedBroadcastIDs(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.SiteBroadcastsListParams{
		SendState: []siteapi.BroadcastSendState{siteapi.BroadcastSendStateScheduled, siteapi.BroadcastSendStateSending},
		Order:     siteapi.NewOptSiteBroadcastsOrder(siteapi.SiteBroadcastsOrderScheduledSoonest),
	})

	assert.Equal(t, []siteapi.EntityID{
		testhelper.EID[siteapi.EntityID](fixtures.BroadcastScheduledID), testhelper.EID[siteapi.EntityID](fixtures.BroadcastScheduledRenewalID),
		testhelper.EID[siteapi.EntityID](fixtures.BroadcastScheduledFromLaunchDomainID), testhelper.EID[siteapi.EntityID](fixtures.BroadcastSendingID),
	}, ids)
}

// Fixtures: Acme's Broadcasts sent 1, 3 and 9 days ago are its last three.
func TestTheListPutsTheLastSentFirst(t *testing.T) {
	env := testhelper.Setup(t)

	ids := listedBroadcastIDs(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.SiteBroadcastsListParams{
		SendState: []siteapi.BroadcastSendState{siteapi.BroadcastSendStateSent},
		Order:     siteapi.NewOptSiteBroadcastsOrder(siteapi.SiteBroadcastsOrderSentLatest),
		PageSize:  siteapi.NewOptInt32(3),
	})

	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.BroadcastSentUntrackedID), testhelper.EID[siteapi.EntityID](fixtures.BroadcastSentID), testhelper.EID[siteapi.EntityID](fixtures.BroadcastSentNineDaysAgoID)}, ids)
}

// The name search keeps the Broadcasts whose name contains the text, ignoring case: "SPRING" finds
// Acme's "Spring promo (stopped)" and no Broadcast without "spring" in its name.
func TestTheListNarrowsToANameIgnoringCase(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteBroadcastsList(t.Context(), siteapi.SiteBroadcastsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		Search:      siteapi.NewOptString("SPRING"),
	})
	require.NoError(t, err)
	names := lo.Map(res.Items, func(b siteapi.SiteBroadcastSummary, _ int) string { return string(b.Name) })

	assert.Contains(t, names, fixtures.BroadcastCancelledName)
	for _, name := range names {
		assert.Contains(t, strings.ToLower(name), "spring")
	}
}

// The list names each Broadcast's audience (ADR 0316): the Segment's id, its current name read live
// and its archive time, and null for a draft whose audience is not chosen.
func TestSiteBroadcastListNamesTheAudience(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	segmentOf := func(id int64) siteapi.SiteBroadcastSummary {
		list, err := c.SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{WorkspaceID: ws, PageSize: siteapi.NewOptInt32(100)})
		require.NoError(t, err)
		byID := lo.KeyBy(list.Items, func(b siteapi.SiteBroadcastSummary) int64 { return testhelper.Key(b.ID) })
		listed, ok := byID[id]
		require.True(t, ok, "broadcast %d is listed", id)
		return listed
	}

	named := segmentOf(fixtures.BroadcastProSegmentID).Segment
	require.False(t, named.Null, "the broadcast has an audience")
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.SegmentProPlanID), named.Value.ID)
	assert.Equal(t, siteapi.Name(fixtures.SegmentProPlanName), named.Value.Name)
	assert.True(t, named.Value.ArchivedAt.Null, "a live Segment is not archived")

	_, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Name: siteapi.NewOptName("Renamed audience")},
		siteapi.SiteSegmentsUpdateParams{WorkspaceID: ws, SegmentID: idStr(fixtures.SegmentProPlanID)})
	require.NoError(t, err)
	renamed := segmentOf(fixtures.BroadcastProSegmentID).Segment
	assert.Equal(t, siteapi.Name("Renamed audience"), renamed.Value.Name, "a rename shows at once")

	_, err = c.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceID: ws, SegmentID: idStr(fixtures.SegmentProPlanID)})
	require.NoError(t, err)
	archived := segmentOf(fixtures.BroadcastProSegmentID).Segment
	assert.False(t, archived.Value.ArchivedAt.Null, "an archived Segment is marked")

	created, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:     "No audience yet",
		Variants: testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{}),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	assert.True(t, segmentOf(testhelper.Key(created.ID)).Segment.Null, "a draft without an audience names none")
}
