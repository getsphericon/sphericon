package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// contactPages reads the Contact list of c a page of size at a time, and returns the ids of each page.
func contactPages(t *testing.T, c *externalapi.Client, size int32) [][]externalapi.EntityID {
	t.Helper()
	var pages [][]externalapi.EntityID
	for page, totalPages := int32(1), int32(1); page <= totalPages; page++ {
		got, err := c.ContactsList(t.Context(), externalapi.ContactsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(size)})
		require.NoError(t, err)
		totalPages = got.TotalPages
		pages = append(pages, lo.Map(got.Items, func(it externalapi.ContactResource, _ int) externalapi.EntityID { return it.ID }))
	}
	return pages
}

func TestExternalContactsListRequiresTheReadScope(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ContactsList(t.Context(), externalapi.ContactsListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Dunder's nine Contacts are listed ascending by id, the order of the console (ADR 0342), a page of
// four at a time with the totals of the whole list.
func TestExternalContactsListPagesByNumberInTheOrderOfTheConsole(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DunderID, apitokens.ScopeContactsRead))

	pages := contactPages(t, c, 4)

	assert.Equal(t, [][]externalapi.EntityID{
		{entityIDString(fixtures.DunderPreviewTargetID), entityIDString(fixtures.DunderEventPreviewID), entityIDString(fixtures.DunderPricingClickerID), entityIDString(fixtures.DunderBlogClickerID)},
		{entityIDString(fixtures.DunderPromoClickerID), entityIDString(fixtures.DunderArchivedClickerID), entityIDString(fixtures.DunderPaidBuyerID), entityIDString(fixtures.DunderPendingBuyerID)},
		{entityIDString(fixtures.DunderStatuslessBuyerID)},
	}, pages)

	got, err := c.ContactsList(t.Context(), externalapi.ContactsListParams{PageSize: externalapi.NewOptInt32(4)})
	require.NoError(t, err)
	assert.Equal(t, int32(9), got.TotalItems)
	assert.Equal(t, int32(3), got.TotalPages)
}

// /api and /site list the same Contacts in the same order for the same page (ADR 0342): both read
// the module's one list.
func TestExternalContactsListIsInTheOrderOfTheConsole(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	console := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for _, page := range []int32{1, 2, 3} {
		fromAPI, err := api.ContactsList(t.Context(), externalapi.ContactsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(5)})
		require.NoError(t, err)
		fromConsole, err := console.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
			Page:        siteapi.NewOptInt32(page), PageSize: siteapi.NewOptInt32(5),
		})
		require.NoError(t, err)

		assert.Equal(t,
			lo.Map(fromAPI.Items, func(it externalapi.ContactResource, _ int) string { return string(it.ID) }),
			lo.Map(fromConsole.Items, func(it siteapi.SiteContactListItem, _ int) string { return string(it.ID) }), "page %d", page)
		assert.Equal(t, int(fromConsole.TotalItems), int(fromAPI.TotalItems))
		assert.Equal(t, int(fromConsole.TotalPages), int(fromAPI.TotalPages))
	}
}
