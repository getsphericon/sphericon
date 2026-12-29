package site_test

import (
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
	newestFirst := contactEntityIDs(20106, 20103, 20102, 20105, 20104, 20101, 20100,
		20056, 20055, 20054, 20053, 20052, 20051, 20050, 20049)
	list := func(direction siteapi.OptSortDirection) []siteapi.EntityID {
		return sortedContactPages(t, c, siteapi.SiteContactsListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GothamID),
			PageSize:    siteapi.NewOptInt32(4), Sort: sortByCreation, Direction: direction,
		})
	}

	assert.Equal(t, newestFirst, list(siteapi.OptSortDirection{}), "by a time the default is the newest first")
	assert.Equal(t, lo.Reverse(contactEntityIDs(20106, 20103, 20102, 20105, 20104, 20101, 20100,
		20056, 20055, 20054, 20053, 20052, 20051, 20050, 20049)), list(sortAscending))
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

	assert.Equal(t, contactEntityIDs(7712, 7711, 7710, 7709, 7708, 7707, 7706, 7705, 7704, 7703, 7702, 7701, 7700), list(sortDescending))
	assert.Equal(t, contactEntityIDs(7700, 7701, 7702, 7703, 7704, 7705, 7706, 7707, 7708, 7709, 7710, 7711, 7712), list(sortAscending))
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
	aToZ := contactEntityIDs(7704, 7710, 7708, 7705, 7702, 7709, 7706, 7707, 7701, 7700, 7703, 7711, 7712)
	zToA := contactEntityIDs(7703, 7700, 7701, 7707, 7706, 7709, 7702, 7705, 7708, 7710, 7704, 7712, 7711)

	assert.Equal(t, aToZ, list(siteapi.OptSortDirection{}, ""), "by email the default is A to Z")
	assert.Equal(t, zToA, list(sortDescending, ""))
	assert.Equal(t, contactEntityIDs(7700, 7701, 7702), list(sortDescending, "@filter.test"), "the search stands with the order")
}
