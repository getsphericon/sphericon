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

func contactEntityIDs(ids ...int64) []siteapi.EntityID {
	return lo.Map(ids, func(id int64, _ int) siteapi.EntityID { return eid(id) })
}

// listedContactIDs is the ids of the listed Contacts, in the list's order.
func listedContactIDs(contacts *siteapi.SiteContactsListOK) []siteapi.EntityID {
	return lo.Map(contacts.Items, func(contact siteapi.SiteContactListItem, _ int) siteapi.EntityID { return contact.ID })
}

var (
	sortAscending  = siteapi.NewOptSortDirection(siteapi.SortDirectionAsc)
	sortDescending = siteapi.NewOptSortDirection(siteapi.SortDirectionDesc)
)

// Gotham's Contacts were created at different moments: by a time the default is the newest first.
func TestSiteContactsListSortsByCreationTheNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	gus := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
	for name, tc := range map[string]struct {
		direction siteapi.OptSortDirection
		page      int32
		want      []siteapi.EntityID
	}{
		"the newest by default": {siteapi.OptSortDirection{}, 1, contactEntityIDs(fixtures.ContactGothamEventSourceID, fixtures.ContactGothamSignupLateID, fixtures.ContactGothamSignupTrackerID, fixtures.ContactGothamImportedID)},
		"the oldest":            {sortAscending, 1, contactEntityIDs(fixtures.ContactGothamEdgeFirstID, fixtures.ContactGothamEdgeSecondID, fixtures.ContactGothamEdgeThirdID, fixtures.ContactGothamEdgeFourthID)},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteContactsListParams{
				WorkspaceID: eid(fixtures.GothamID),
				Sort:        siteapi.NewOptSiteContactsSort(siteapi.SiteContactsSortCreatedAt),
				Direction:   tc.direction,
				Page:        siteapi.NewOptInt32(tc.page),
				PageSize:    siteapi.NewOptInt32(4),
			}

			contacts, err := gus.SiteContactsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, listedContactIDs(contacts))
		})
	}
}

// Duff's thirteen Contacts were created in one moment, as an import makes them: a page boundary
// falls among them, and the id keeps their order.
func TestSiteContactsListKeepsOneOrderAmongContactsCreatedInOneMoment(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	for name, tc := range map[string]struct {
		direction siteapi.OptSortDirection
		page      int32
		want      []siteapi.EntityID
	}{
		"first page":  {sortDescending, 1, contactEntityIDs(fixtures.ContactDuffOneChatID, fixtures.ContactDuffTwoChatsID, fixtures.ContactDuffDatedID, fixtures.ContactDuffSecondID, fixtures.ContactDuffFirstID)},
		"second page": {sortDescending, 2, contactEntityIDs(fixtures.ContactDuffUnixID, fixtures.ContactDuffTextID, fixtures.ContactDuffLocalID, fixtures.ContactDuffBareID, fixtures.ContactDuffZuluID)},
		"last page":   {sortDescending, 3, contactEntityIDs(fixtures.ContactDuffPlainGbID, fixtures.ContactDuffVipDeID, fixtures.ContactDuffVipGbID)},
		"the oldest":  {sortAscending, 1, contactEntityIDs(fixtures.ContactDuffVipGbID, fixtures.ContactDuffVipDeID, fixtures.ContactDuffPlainGbID, fixtures.ContactDuffZuluID, fixtures.ContactDuffBareID)},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteContactsListParams{
				WorkspaceID: eid(fixtures.DuffID),
				Sort:        siteapi.NewOptSiteContactsSort(siteapi.SiteContactsSortCreatedAt),
				Direction:   tc.direction,
				Page:        siteapi.NewOptInt32(tc.page),
				PageSize:    siteapi.NewOptInt32(5),
			}

			contacts, err := dan.SiteContactsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, listedContactIDs(contacts))
		})
	}
}

// Two of Duff's Contacts have no email: they come last in both directions. By email the default is A to Z.
func TestSiteContactsListSortsByEmailWithoutOneLast(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	for name, tc := range map[string]struct {
		direction siteapi.OptSortDirection
		page      int32
		want      []siteapi.EntityID
	}{
		"A to Z by default": {siteapi.OptSortDirection{}, 1, contactEntityIDs(fixtures.ContactDuffBareID, fixtures.ContactDuffDatedID, fixtures.ContactDuffFirstID, fixtures.ContactDuffLocalID, fixtures.ContactDuffPlainGbID)},
		"the end of A to Z": {siteapi.OptSortDirection{}, 3, contactEntityIDs(fixtures.ContactDuffZuluID, fixtures.ContactDuffTwoChatsID, fixtures.ContactDuffOneChatID)},
		"Z to A":            {sortDescending, 1, contactEntityIDs(fixtures.ContactDuffZuluID, fixtures.ContactDuffVipGbID, fixtures.ContactDuffVipDeID, fixtures.ContactDuffUnixID, fixtures.ContactDuffTextID)},
		"the end of Z to A": {sortDescending, 3, contactEntityIDs(fixtures.ContactDuffBareID, fixtures.ContactDuffOneChatID, fixtures.ContactDuffTwoChatsID)},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteContactsListParams{
				WorkspaceID: eid(fixtures.DuffID),
				Sort:        siteapi.NewOptSiteContactsSort(siteapi.SiteContactsSortEmail),
				Direction:   tc.direction,
				Page:        siteapi.NewOptInt32(tc.page),
				PageSize:    siteapi.NewOptInt32(5),
			}

			contacts, err := dan.SiteContactsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, listedContactIDs(contacts))
		})
	}
}
