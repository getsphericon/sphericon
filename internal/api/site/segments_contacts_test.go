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

// memberEmails is the emails of the Contacts, in their order.
func memberEmails(contacts []siteapi.SiteContactResource) []string {
	return lo.Map(contacts, func(c siteapi.SiteContactResource, _ int) string { return c.Email })
}

// The list pages by number, ascending by Contact id, and its total is the Segment's member count
// whatever the page (ADR 0342).
func TestSiteSegmentContactsListPagesByNumber(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for name, tc := range map[string]struct {
		page, pageSize, totalPages int32
		emails                     []string
	}{
		"the first page":       {page: 1, pageSize: 2, totalPages: 7, emails: []string{fixtures.ContactLiamEmail, fixtures.ContactAvaEmail}},
		"the second page":      {page: 2, pageSize: 1, totalPages: 13, emails: []string{fixtures.ContactAvaEmail}},
		"a page past the last": {page: 1000, pageSize: 1, totalPages: 13, emails: []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteSegmentContactsListParams{
				WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentProPlanID),
				Page: siteapi.NewOptInt32(tc.page), PageSize: siteapi.NewOptInt32(tc.pageSize),
			}

			page, err := john.SiteSegmentContactsList(t.Context(), params)

			require.NoError(t, err)
			emails := memberEmails(page.Items)
			assert.Equal(t, tc.emails, emails)
			assert.Equal(t, int32(13), page.TotalItems)
			assert.Equal(t, tc.totalPages, page.TotalPages)
		})
	}
}

// The count an Erasure of the Segment asks to confirm is the total the member list pages over.
func TestSiteSegmentErasurePreviewCountsTheMembersOfTheList(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentErasurePreviewsGetParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentProPlanID)}

	preview, err := john.SiteSegmentErasurePreviewsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(13), preview.Count)
}

// Search is applied to the Segment before its page is cut, and finds none outside the Segment.
func TestSiteSegmentContactsSearchBeforePaging(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for name, tc := range map[string]struct {
		search string
		found  []string
	}{
		"a member":                 {fixtures.ContactLiamEmail, []string{fixtures.ContactLiamEmail}},
		"a member of a later page": {fixtures.ContactAvaEmail, []string{fixtures.ContactAvaEmail}},
		"a Contact outside it":     {fixtures.ContactNoahEmail, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteSegmentContactsListParams{
				WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentProPlanID),
				PageSize: siteapi.NewOptInt32(1), Search: siteapi.NewOptString(tc.search),
			}

			page, err := john.SiteSegmentContactsList(t.Context(), params)

			require.NoError(t, err)
			emails := memberEmails(page.Items)
			assert.Equal(t, tc.found, emails)
		})
	}
}

func TestSiteSegmentContactsOfAnotherWorkspaceAreNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentContactsListParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentGlobexID)}

	_, err := john.SiteSegmentContactsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
