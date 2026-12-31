package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/segmentsaving"
)

func broadcastNames(items []siteapi.SiteBroadcastSummary) []string {
	return lo.Map(items, func(b siteapi.SiteBroadcastSummary, _ int) string { return string(b.Name) })
}

// Acme's Broadcasts scheduled in 3, 4 and 5 days, and one sending with no schedule.
func TestTheListNarrowsToStatusesAndPutsTheSoonestScheduleFirst(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteBroadcastsListParams{
		WorkspaceID: eid(fixtures.AcmeID),
		SendState:   []siteapi.BroadcastSendState{siteapi.BroadcastSendStateScheduled, siteapi.BroadcastSendStateSending},
		Order:       siteapi.NewOptSiteBroadcastsOrder(siteapi.SiteBroadcastsOrderScheduledSoonest),
	}

	list, err := mary.SiteBroadcastsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []int64{
		fixtures.BroadcastScheduledID, fixtures.BroadcastScheduledRenewalID, fixtures.BroadcastScheduledFromLaunchDomainID, fixtures.BroadcastSendingID,
	}, broadcastIDs(list.Items))
}

// Acme's one cancelled Broadcast.
func TestTheListNarrowsToTheCancelled(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteBroadcastsListParams{
		WorkspaceID: eid(fixtures.AcmeID),
		SendState:   []siteapi.BroadcastSendState{siteapi.BroadcastSendStateCancelled},
	}

	list, err := mary.SiteBroadcastsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.BroadcastCancelledID}, broadcastIDs(list.Items))
}

// Acme's Broadcasts sent 1, 3 and 9 days ago are its last three.
func TestTheListPutsTheLastSentFirst(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteBroadcastsListParams{
		WorkspaceID: eid(fixtures.AcmeID),
		SendState:   []siteapi.BroadcastSendState{siteapi.BroadcastSendStateSent},
		Order:       siteapi.NewOptSiteBroadcastsOrder(siteapi.SiteBroadcastsOrderSentLatest),
		PageSize:    siteapi.NewOptInt32(3),
	}

	list, err := mary.SiteBroadcastsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.BroadcastSentUntrackedID, fixtures.BroadcastSentID, fixtures.BroadcastSentNineDaysAgoID}, broadcastIDs(list.Items))
}

// The search keeps the Broadcasts whose name contains the text, ignoring case: SqLists holds "Sq email
// one" and "Sq email two" beside a Telegram and three SMS ones.
func TestTheListNarrowsToANameIgnoringCase(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	params := siteapi.SiteBroadcastsListParams{WorkspaceID: eid(fixtures.SqListsID), Search: siteapi.NewOptString("EMAIL")}

	list, err := owner.SiteBroadcastsList(t.Context(), params)

	require.NoError(t, err)
	assert.ElementsMatch(t, []string{fixtures.BroadcastSqListsEmailOneName, fixtures.BroadcastSqListsEmailTwoName}, broadcastNames(list.Items))
}

// The list names each Broadcast's audience (ADR 0316): the Segment's id, its current name read live
// and its archive time, and null for a draft whose audience is not chosen.
func TestSiteBroadcastsListNamesTheAudience(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsListParams{WorkspaceID: eid(fixtures.AcmeID), PageSize: siteapi.NewOptInt32(100)}

	list, err := john.SiteBroadcastsList(t.Context(), params)

	require.NoError(t, err)
	audience := audienceOf(list.Items, fixtures.BroadcastProSegmentID)
	assert.Equal(t, eid(fixtures.SegmentProPlanID), audience.Value.ID)
	assert.Equal(t, siteapi.Name(fixtures.SegmentProPlanName), audience.Value.Name)
	assert.True(t, audience.Value.ArchivedAt.Null)
}

func TestSiteBroadcastsListNamesARenamedAudience(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the list reads the name live, so the Segment is renamed after its Broadcast was made
	_, err := testhelper.Module[*segmentsaving.UseCase](env).Update(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.SegmentProPlanID,
		segments.UpdateInput{Name: patch.Set("Renamed audience")})
	require.NoError(t, err)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsListParams{WorkspaceID: eid(fixtures.AcmeID), PageSize: siteapi.NewOptInt32(100)}

	list, err := john.SiteBroadcastsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name("Renamed audience"), audienceOf(list.Items, fixtures.BroadcastProSegmentID).Value.Name)
}

// BroadcastArchived went to a Segment that is archived too.
func TestSiteBroadcastsListMarksAnArchivedAudience(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsListParams{WorkspaceID: eid(fixtures.AcmeID), Archived: siteapi.NewOptBool(true)}

	list, err := john.SiteBroadcastsList(t.Context(), params)

	require.NoError(t, err)
	audience := audienceOf(list.Items, fixtures.BroadcastArchivedID)
	assert.Equal(t, siteapi.Name(fixtures.SegmentArchivedName), audience.Value.Name)
	assert.False(t, audience.Value.ArchivedAt.Null)
}

// No draft of SqLists has its audience chosen.
func TestSiteBroadcastsListNamesNoAudienceOfADraftWithoutOne(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	params := siteapi.SiteBroadcastsListParams{WorkspaceID: eid(fixtures.SqListsID)}

	list, err := owner.SiteBroadcastsList(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, audienceOf(list.Items, fixtures.BroadcastSqListsEmailOneID).Null)
}

// audienceOf is the Segment the list names for the Broadcast id.
func audienceOf(items []siteapi.SiteBroadcastSummary, id int64) siteapi.NilSegmentRef {
	return lo.KeyBy(items, func(b siteapi.SiteBroadcastSummary) int64 { return testhelper.Key(b.ID) })[id].Segment
}
