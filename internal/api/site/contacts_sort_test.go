package site_test

import (
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// sortedContactPages reads the list params asks for a page at a time, and returns the ids in the
// order the pages gave them.
func sortedContactPages(t *testing.T, c *siteapi.Client, params siteapi.SiteContactsListParams) []siteapi.EntityID {
	t.Helper()
	var ids []siteapi.EntityID
	for page, totalPages := int32(1), int32(1); page <= totalPages; page++ {
		params.Page = siteapi.NewOptInt32(page)
		got, err := c.SiteContactsList(t.Context(), params)
		require.NoError(t, err)
		totalPages = got.TotalPages
		ids = append(ids, lo.Map(got.Items, func(it siteapi.SiteContactListItem, _ int) siteapi.EntityID { return it.ID })...)
	}
	return ids
}

func contactEntityIDs(ids ...int64) []siteapi.EntityID {
	return lo.Map(ids, func(id int64, _ int) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](id) })
}

var (
	sortByCreation = siteapi.NewOptSiteContactsSort(siteapi.SiteContactsSortCreatedAt)
	sortByEmail    = siteapi.NewOptSiteContactsSort(siteapi.SiteContactsSortEmail)
	sortAscending  = siteapi.NewOptSortDirection(siteapi.SortDirectionAsc)
	sortDescending = siteapi.NewOptSortDirection(siteapi.SortDirectionDesc)
)

// Gotham's Contacts were created at different moments, eight of them in one.
func TestSiteContactsListSortsByCreationTheNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
	newestFirst := contactEntityIDs(fixtures.ContactGothamEventSourceID,
		fixtures.ContactGothamSignupLateID,
		fixtures.ContactGothamSignupTrackerID,
		fixtures.ContactGothamImportedID,
		fixtures.ContactGothamSignupNoonID,
		fixtures.ContactGothamSignupAPIID,
		fixtures.ContactGothamSignupManualID,
		fixtures.ContactGothamEdgeEighthID,
		fixtures.ContactGothamEdgeSeventhID,
		fixtures.ContactGothamEdgeSixthID,
		fixtures.ContactGothamEdgeFifthID,
		fixtures.ContactGothamEdgeFourthID,
		fixtures.ContactGothamEdgeThirdID,
		fixtures.ContactGothamEdgeSecondID,
		fixtures.ContactGothamEdgeFirstID)
	list := func(direction siteapi.OptSortDirection) []siteapi.EntityID {
		return sortedContactPages(t, c, siteapi.SiteContactsListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GothamID),
			PageSize:    siteapi.NewOptInt32(4), Sort: sortByCreation, Direction: direction,
		})
	}

	oldestFirst := slices.Clone(newestFirst)
	slices.Reverse(oldestFirst)

	assert.Equal(t, newestFirst, list(siteapi.OptSortDirection{}), "by a time the default is the newest first")
	assert.Equal(t, oldestFirst, list(sortAscending))
}

// Duff's thirteen Contacts were created in one moment, as an import makes them: a page boundary
// falls among them, and the id keeps their order.
func TestSiteContactsListKeepsOneOrderAmongContactsCreatedInOneMoment(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	list := func(direction siteapi.OptSortDirection) []siteapi.EntityID {
		return sortedContactPages(t, c, siteapi.SiteContactsListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DuffID),
			PageSize:    siteapi.NewOptInt32(5), Sort: sortByCreation, Direction: direction,
		})
	}

	assert.Equal(t, contactEntityIDs(fixtures.ContactDuffOneChatID,
		fixtures.ContactDuffTwoChatsID,
		fixtures.ContactDuffDatedID,
		fixtures.ContactDuffSecondID,
		fixtures.ContactDuffFirstID,
		fixtures.ContactDuffUnixID,
		fixtures.ContactDuffTextID,
		fixtures.ContactDuffLocalID,
		fixtures.ContactDuffBareID,
		fixtures.ContactDuffZuluID,
		fixtures.ContactDuffPlainGbID,
		fixtures.ContactDuffVipDeID,
		fixtures.ContactDuffVipGbID), list(sortDescending))
	assert.Equal(t, contactEntityIDs(fixtures.ContactDuffVipGbID,
		fixtures.ContactDuffVipDeID,
		fixtures.ContactDuffPlainGbID,
		fixtures.ContactDuffZuluID,
		fixtures.ContactDuffBareID,
		fixtures.ContactDuffLocalID,
		fixtures.ContactDuffTextID,
		fixtures.ContactDuffUnixID,
		fixtures.ContactDuffFirstID,
		fixtures.ContactDuffSecondID,
		fixtures.ContactDuffDatedID,
		fixtures.ContactDuffTwoChatsID,
		fixtures.ContactDuffOneChatID), list(sortAscending))
}

// Two of Duff's Contacts have no email: they come last in both directions.
func TestSiteContactsListSortsByEmailWithoutOneLast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	list := func(direction siteapi.OptSortDirection, search string) []siteapi.EntityID {
		params := siteapi.SiteContactsListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DuffID),
			PageSize:    siteapi.NewOptInt32(5), Sort: sortByEmail, Direction: direction,
		}
		if search != "" {
			params.Search = siteapi.NewOptString(search)
		}
		return sortedContactPages(t, c, params)
	}
	// bare, dated, first, local, plain-gb, second, text, unix, vip-de, vip-gb, zulu, then the two
	// without an email.
	aToZ := contactEntityIDs(fixtures.ContactDuffBareID,
		fixtures.ContactDuffDatedID,
		fixtures.ContactDuffFirstID,
		fixtures.ContactDuffLocalID,
		fixtures.ContactDuffPlainGbID,
		fixtures.ContactDuffSecondID,
		fixtures.ContactDuffTextID,
		fixtures.ContactDuffUnixID,
		fixtures.ContactDuffVipDeID,
		fixtures.ContactDuffVipGbID,
		fixtures.ContactDuffZuluID,
		fixtures.ContactDuffTwoChatsID,
		fixtures.ContactDuffOneChatID)
	zToA := contactEntityIDs(fixtures.ContactDuffZuluID,
		fixtures.ContactDuffVipGbID,
		fixtures.ContactDuffVipDeID,
		fixtures.ContactDuffUnixID,
		fixtures.ContactDuffTextID,
		fixtures.ContactDuffSecondID,
		fixtures.ContactDuffPlainGbID,
		fixtures.ContactDuffLocalID,
		fixtures.ContactDuffFirstID,
		fixtures.ContactDuffDatedID,
		fixtures.ContactDuffBareID,
		fixtures.ContactDuffOneChatID,
		fixtures.ContactDuffTwoChatsID)

	assert.Equal(t, aToZ, list(siteapi.OptSortDirection{}, ""), "by email the default is A to Z")
	assert.Equal(t, zToA, list(sortDescending, ""))
	assert.Equal(t, contactEntityIDs(fixtures.ContactDuffVipGbID,
		fixtures.ContactDuffVipDeID,
		fixtures.ContactDuffPlainGbID), list(sortDescending, "@filter.test"), "the search stands with the order")
}
