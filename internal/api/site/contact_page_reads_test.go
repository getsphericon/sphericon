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
func TestSiteContactSegmentsAreTheOnesThatListTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	liam, err := c.SiteContactSegmentsList(ctx, siteapi.SiteContactSegmentsListParams{WorkspaceID: acme, ContactID: idStr(fixtures.ContactLiamID)})
	require.NoError(t, err)
	noah, err := c.SiteContactSegmentsList(ctx, siteapi.SiteContactSegmentsListParams{WorkspaceID: acme, ContactID: idStr(fixtures.ContactNoahID)})
	require.NoError(t, err)

	names := func(res *siteapi.SiteContactSegmentsListOK) []string {
		return lo.Map(res.Items, func(s siteapi.SiteContactSegment, _ int) string { return s.Name })
	}
	assert.Contains(t, liam.Items, siteapi.SiteContactSegment{ID: idStr(fixtures.SegmentProPlanID), Name: fixtures.SegmentProPlanName})
	assert.NotContains(t, names(noah), fixtures.SegmentProPlanName, "a contact on another plan is outside the segment")
	assert.NotContains(t, names(liam), fixtures.SegmentArchivedName)
	assert.IsIncreasing(t, names(liam), "by name")
}

// A Contact's Enrollments are every Automation's, newest first, each with the name of its Automation,
// an archived one's too.
func TestSiteContactEnrollmentsNameTheirAutomations(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	liam, err := acme.SiteContactEnrollmentsList(ctx, siteapi.SiteContactEnrollmentsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactLiamID),
	})
	require.NoError(t, err)
	initech := env.SiteActor(t, fixtures.InitechCoOwnerOwenEmail)
	erasable, err := initech.SiteContactEnrollmentsList(ctx, siteapi.SiteContactEnrollmentsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID), ContactID: idStr(fixtures.ContactErasableID),
	})
	require.NoError(t, err)

	assert.IsDecreasing(t, lo.Map(liam.Items, func(e siteapi.SiteContactEnrollment, _ int) int64 { return testhelper.Key(e.ID) }), "newest first")
	welcome, found := lo.Find(liam.Items, func(e siteapi.SiteContactEnrollment) bool {
		return e.ID == idStr(fixtures.AutomationRunWelcomeCompletedID)
	})
	require.True(t, found)
	assert.Equal(t, fixtures.AutomationWelcomeSeriesName, welcome.AutomationName)
	assert.Equal(t, siteapi.EnrollmentProgressStateCompleted, welcome.ProgressState)
	archived, found := lo.Find(erasable.Items, func(e siteapi.SiteContactEnrollment) bool {
		return e.ID == idStr(fixtures.AutomationRunArchivedErasableID)
	})
	require.True(t, found)
	assert.NotEmpty(t, archived.AutomationName)
}

// The Messages list of one Contact holds its own messages, on every Channel, and another Workspace's
// Contact has none.
func TestSiteMessagesListOfOneContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	of := func(contactID int64) []siteapi.SiteMessageResource {
		res, err := c.SiteMessagesList(t.Context(), siteapi.SiteMessagesListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
			ContactID:   siteapi.NewOptEntityID(idStr(contactID)),
		})
		require.NoError(t, err)
		return res.Items
	}

	liam := of(fixtures.ContactLiamID)
	ids := lo.Map(liam, func(m siteapi.SiteMessageResource, _ int) siteapi.EntityID { return m.ID })
	assert.Subset(t, ids, []siteapi.EntityID{idStr(fixtures.OutboundMessageWelcomeID), idStr(fixtures.OutboundMessageHandedOverLapsedID), idStr(fixtures.OutboundMessageTelegramLiamStopID)})
	assert.Empty(t, lo.Reject(liam, func(m siteapi.SiteMessageResource, _ int) bool {
		return m.ContactID == siteapi.NewNilEntityID(idStr(fixtures.ContactLiamID))
	}))
	assert.Empty(t, of(fixtures.ContactGlobexID))
}

// Another Workspace's Contact is not found by either read of a Contact's page.
func TestSiteContactReadsFindNoContactOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme, foreign := testhelper.EID[siteapi.EntityID](fixtures.AcmeID), idStr(fixtures.ContactGlobexID)

	_, err := c.SiteContactSegmentsList(t.Context(), siteapi.SiteContactSegmentsListParams{WorkspaceID: acme, ContactID: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteContactEnrollmentsList(t.Context(), siteapi.SiteContactEnrollmentsListParams{WorkspaceID: acme, ContactID: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
