package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// contactPages reads the Contact list of c a page of limit at a time, following each page's
// nextCursor until a page answers none, and returns the ids of each page and the last page.
func contactPages(t *testing.T, c *externalapi.Client, limit int32) ([][]externalapi.EntityId, *externalapi.ContactList) {
	t.Helper()
	params := externalapi.ContactsListParams{Limit: externalapi.NewOptInt32(limit)}
	var pages [][]externalapi.EntityId
	for range 100 {
		page, err := c.ContactsList(t.Context(), params)
		require.NoError(t, err)
		pages = append(pages, lo.Map(page.Response.Items, func(it externalapi.ContactResource, _ int) externalapi.EntityId { return it.ID }))
		if page.Response.NextCursor.Null {
			return pages, &page.Response
		}
		params.Cursor = externalapi.NewOptString(page.Response.NextCursor.Value)
	}
	require.FailNow(t, "the list never ends")
	return nil, nil
}

func TestExternalContactsListRequiresTheReadScope(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ContactsList(t.Context(), externalapi.ContactsListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Dunder's nine Contacts were all created at one instant, so their id alone orders them, newest
// (highest) first.
func TestExternalContactsListPagesByCursorUntilTheLastPage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DunderID, apitokens.ScopeContactsRead))

	pages, last := contactPages(t, c, 4)

	assert.Equal(t, [][]externalapi.EntityId{
		{testhelper.EID[externalapi.EntityId](fixtures.DunderStatuslessBuyerID), testhelper.EID[externalapi.EntityId](fixtures.DunderPendingBuyerID), testhelper.EID[externalapi.EntityId](fixtures.DunderPaidBuyerID), testhelper.EID[externalapi.EntityId](fixtures.DunderArchivedClickerID)},
		{testhelper.EID[externalapi.EntityId](fixtures.DunderPromoClickerID), testhelper.EID[externalapi.EntityId](fixtures.DunderBlogClickerID), testhelper.EID[externalapi.EntityId](fixtures.DunderPricingClickerID), testhelper.EID[externalapi.EntityId](fixtures.DunderEventPreviewID)},
		{testhelper.EID[externalapi.EntityId](fixtures.DunderPreviewTargetID)},
	}, pages)
	assert.True(t, last.NextCursor.Null, "the last page answers nextCursor null")
}

// Acme's Contacts were created over months: the newest lead the list, and those created at one
// instant follow each other by id, highest first.
func TestExternalContactsListPutsTheNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	pages, _ := contactPages(t, c, 5)
	ids := lo.Flatten(pages)

	assert.Empty(t, lo.FindDuplicates(ids), "no Contact is read twice")
	assert.Equal(t, []externalapi.EntityId{
		testhelper.EID[externalapi.EntityId](fixtures.ContactLiamID), testhelper.EID[externalapi.EntityId](fixtures.ContactEmmaID), testhelper.EID[externalapi.EntityId](fixtures.ContactNoahID), testhelper.EID[externalapi.EntityId](fixtures.ContactJobsNoEmailID),
	}, ids[:4], "the newest first")
	assert.Equal(t, []externalapi.EntityId{
		testhelper.EID[externalapi.EntityId](fixtures.ContactTexterOptedOutID), testhelper.EID[externalapi.EntityId](fixtures.ContactTexterConfirmedID), testhelper.EID[externalapi.EntityId](fixtures.ContactTexterID), testhelper.EID[externalapi.EntityId](fixtures.ContactExportSubjectID),
		testhelper.EID[externalapi.EntityId](fixtures.ContactCarolID), testhelper.EID[externalapi.EntityId](fixtures.ContactBobID), testhelper.EID[externalapi.EntityId](fixtures.ContactAliceID),
	}, ids[len(ids)-7:], "the oldest last, by id within one instant")
}

func TestExternalContactsListRefusesALimitOverTheMaximum(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.ContactsList(t.Context(), externalapi.ContactsListParams{Limit: externalapi.NewOptInt32(101)})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

func TestExternalContactsListRefusesACursorItDidNotHandOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.ContactsList(t.Context(), externalapi.ContactsListParams{Cursor: externalapi.NewOptString("not a cursor")})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}
