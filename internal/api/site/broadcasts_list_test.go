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

func listedBroadcastIDs(t *testing.T, c *siteapi.Client, params siteapi.SiteBroadcastsListParams) []siteapi.EntityId {
	t.Helper()
	params.WorkspaceId = testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	res, err := c.SiteBroadcastsList(t.Context(), params)
	require.NoError(t, err)
	list := res
	return lo.Map(list.Items, func(b siteapi.SiteBroadcastSummary, _ int) siteapi.EntityId { return b.ID })
}

// Fixtures: Acme's Broadcasts scheduled in 3, 4 and 5 days, and one sending with no schedule.
func TestTheListNarrowsToStatusesAndPutsTheSoonestScheduleFirst(t *testing.T) {
	env := testhelper.Setup(t)

	ids := listedBroadcastIDs(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.SiteBroadcastsListParams{
		SendState: []siteapi.BroadcastSendState{siteapi.BroadcastSendStateScheduled, siteapi.BroadcastSendStateSending},
		Order:     siteapi.NewOptSiteBroadcastsOrder(siteapi.SiteBroadcastsOrderScheduledSoonest),
	})

	assert.Equal(t, []siteapi.EntityId{
		testhelper.EID[siteapi.EntityId](fixtures.BroadcastScheduledID), testhelper.EID[siteapi.EntityId](fixtures.BroadcastScheduledRenewalID),
		testhelper.EID[siteapi.EntityId](fixtures.BroadcastScheduledFromLaunchDomainID), testhelper.EID[siteapi.EntityId](fixtures.BroadcastSendingID),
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

	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.BroadcastSentUntrackedID), testhelper.EID[siteapi.EntityId](fixtures.BroadcastSentID), testhelper.EID[siteapi.EntityId](fixtures.BroadcastSentNineDaysAgoID)}, ids)
}

// The name search keeps the Broadcasts whose name contains the text, ignoring case: "SPRING" finds
// Acme's "Spring promo (stopped)" and no Broadcast without "spring" in its name.
func TestTheListNarrowsToANameIgnoringCase(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteBroadcastsList(t.Context(), siteapi.SiteBroadcastsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		Search:      siteapi.NewOptString("SPRING"),
	})
	require.NoError(t, err)
	names := lo.Map(res.Items, func(b siteapi.SiteBroadcastSummary, _ int) string { return string(b.Name) })

	assert.Contains(t, names, fixtures.BroadcastCancelledName)
	for _, name := range names {
		assert.Contains(t, strings.ToLower(name), "spring")
	}
}
