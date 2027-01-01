package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Segments of a Contact are the ones whose own list of Contacts holds it, by name, and no archived
// one is among them.
func TestSiteContactSegmentsListHoldsTheSegmentsOfTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactSegmentsListParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}

	segments, err := john.SiteContactSegmentsList(t.Context(), params)

	require.NoError(t, err)
	names := segmentNames(segments)
	assert.Contains(t, segments.Items, siteapi.SiteContactSegment{ID: eid(fixtures.SegmentProPlanID), Name: fixtures.SegmentProPlanName})
	assert.NotContains(t, names, fixtures.SegmentArchivedName)
	assert.IsIncreasing(t, names, "by name")
}

// Noah is on another plan, so the Segment of the pro plan is not one of his.
func TestSiteContactSegmentsListLeavesOutASegmentOfOtherContacts(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactSegmentsListParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactNoahID)}

	segments, err := john.SiteContactSegmentsList(t.Context(), params)

	require.NoError(t, err)
	names := segmentNames(segments)
	assert.NotContains(t, names, fixtures.SegmentProPlanName)
}

// segmentNames is the names of a Contact's Segments, in the list's order.
func segmentNames(segments *siteapi.SiteContactSegmentsListOK) []string {
	return lo.Map(segments.Items, func(s siteapi.SiteContactSegment, _ int) string { return s.Name })
}

// A Contact's Enrollments are every Automation's, newest first, each with the name of its Automation.
func TestSiteContactEnrollmentsListNamesTheAutomations(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactEnrollmentsListParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}

	enrollments, err := john.SiteContactEnrollmentsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(enrollments.Items, func(e siteapi.SiteContactEnrollment, _ int) int64 { return testhelper.Key(e.ID) })
	assert.IsDecreasing(t, ids, "newest first")
	welcome, found := lo.Find(enrollments.Items, func(e siteapi.SiteContactEnrollment) bool {
		return e.ID == eid(fixtures.AutomationRunWelcomeCompletedID)
	})
	require.True(t, found)
	assert.Equal(t, fixtures.AutomationWelcomeSeriesName, welcome.AutomationName)
	assert.Equal(t, siteapi.EnrollmentProgressStateCompleted, welcome.ProgressState)
}

func TestSiteContactEnrollmentsListNamesAnArchivedAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	owen := env.SiteActor(t, fixtures.InitechCoOwnerOwenEmail)
	params := siteapi.SiteContactEnrollmentsListParams{WorkspaceID: eid(fixtures.InitechID), ContactID: eid(fixtures.ContactErasableID)}

	enrollments, err := owen.SiteContactEnrollmentsList(t.Context(), params)

	require.NoError(t, err)
	names := lo.SliceToMap(enrollments.Items, func(e siteapi.SiteContactEnrollment) (siteapi.EntityID, string) { return e.ID, e.AutomationName })
	assert.Equal(t, fixtures.AutomationInitechArchivedName, names[eid(fixtures.AutomationRunArchivedErasableID)])
}

// The Messages list of one Contact holds its own messages, on every Channel.
func TestSiteMessagesListOfOneContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	liam := eid(fixtures.ContactLiamID)
	params := siteapi.SiteMessagesListParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: siteapi.NewOptEntityID(liam)}

	messages, err := john.SiteMessagesList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(messages.Items, func(m siteapi.SiteMessageResource, _ int) siteapi.EntityID { return m.ID })
	assert.Contains(t, ids, eid(fixtures.OutboundMessageWelcomeID))
	assert.Contains(t, ids, eid(fixtures.OutboundMessageHandedOverLapsedID))
	assert.Contains(t, ids, eid(fixtures.OutboundMessageTelegramLiamStopID))
	contacts := lo.UniqMap(messages.Items, func(m siteapi.SiteMessageResource, _ int) siteapi.NilEntityID { return m.ContactID })
	assert.Equal(t, []siteapi.NilEntityID{siteapi.NewNilEntityID(liam)}, contacts)
}

func TestSiteMessagesListOfAContactOfAnotherWorkspaceIsEmpty(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteMessagesListParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: siteapi.NewOptEntityID(eid(fixtures.ContactGlobexID))}

	messages, err := john.SiteMessagesList(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, messages.Items)
}

func TestSiteContactSegmentsListFindsNoContactOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactSegmentsListParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactGlobexID)}

	_, err := john.SiteContactSegmentsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteContactEnrollmentsListFindsNoContactOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactEnrollmentsListParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactGlobexID)}

	_, err := john.SiteContactEnrollmentsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
