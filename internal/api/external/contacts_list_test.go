package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// contactPages reads the Contact list of c a page of limit at a time, and returns the ids of each page.
func contactPages(t *testing.T, c *externalapi.Client, limit int32) [][]externalapi.EntityId {
	t.Helper()
	pages := cursorPages(t, func(cursor externalapi.OptString) (*externalapi.ContactList, error) {
		return testhelper.ResponseOf(c.ContactsList(t.Context(), externalapi.ContactsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
	})
	return lo.Map(pages, func(page []externalapi.ContactResource, _ int) []externalapi.EntityId {
		return lo.Map(page, func(it externalapi.ContactResource, _ int) externalapi.EntityId { return it.ID })
	})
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

	pages := contactPages(t, c, 4)

	assert.Equal(t, [][]externalapi.EntityId{
		{entityIDString(fixtures.DunderStatuslessBuyerID), entityIDString(fixtures.DunderPendingBuyerID), entityIDString(fixtures.DunderPaidBuyerID), entityIDString(fixtures.DunderArchivedClickerID)},
		{entityIDString(fixtures.DunderPromoClickerID), entityIDString(fixtures.DunderBlogClickerID), entityIDString(fixtures.DunderPricingClickerID), entityIDString(fixtures.DunderEventPreviewID)},
		{entityIDString(fixtures.DunderPreviewTargetID)},
	}, pages)
}

// Acme's Contacts were created over months: the newest lead the list, and those created at one
// instant follow each other by id, highest first.
func TestExternalContactsListPutsTheNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	pages := contactPages(t, c, 5)
	ids := lo.Flatten(pages)

	assert.Empty(t, lo.FindDuplicates(ids), "no Contact is read twice")
	assert.Equal(t, []externalapi.EntityId{
		entityIDString(fixtures.ContactLiamID), entityIDString(fixtures.ContactEmmaID), entityIDString(fixtures.ContactNoahID), entityIDString(fixtures.ContactJobsNoEmailID),
	}, ids[:4], "the newest first")
	assert.Equal(t, []externalapi.EntityId{
		entityIDString(fixtures.ContactTexterOptedOutID), entityIDString(fixtures.ContactTexterConfirmedID), entityIDString(fixtures.ContactTexterID), entityIDString(fixtures.ContactExportSubjectID),
		entityIDString(fixtures.ContactCarolID), entityIDString(fixtures.ContactBobID), entityIDString(fixtures.ContactAliceID),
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
