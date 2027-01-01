package external_test

import (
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

// dunderPages are Dunder's nine Contacts, ascending by id (ADR 0342), four to a page. /api and a /ui
// request that names no order list the same Contacts for the same page: both surfaces are held to this
// one table.
var dunderPages = map[string]struct {
	page int32
	ids  []int64
}{
	"first":  {1, []int64{fixtures.DunderPreviewTargetID, fixtures.DunderEventPreviewID, fixtures.DunderPricingClickerID, fixtures.DunderBlogClickerID}},
	"second": {2, []int64{fixtures.DunderPromoClickerID, fixtures.DunderArchivedClickerID, fixtures.DunderPaidBuyerID, fixtures.DunderPendingBuyerID}},
	"third":  {3, []int64{fixtures.DunderStatuslessBuyerID}},
}

func TestExternalContactsListPagesByNumberInTheOrderOfTheFrontend(t *testing.T) {
	for name, tc := range dunderPages {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DunderID, apitokens.ScopeContactsRead))
			params := externalapi.ContactsListParams{Page: externalapi.NewOptInt32(tc.page), PageSize: externalapi.NewOptInt32(4)}

			page, err := c.ContactsList(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(page.Items, func(it externalapi.ContactResource, _ int) externalapi.EntityID { return it.ID })
			want := lo.Map(tc.ids, func(id int64, _ int) externalapi.EntityID { return entityIDString(id) })
			assert.Equal(t, want, ids)
			assert.Equal(t, int32(9), page.TotalItems)
			assert.Equal(t, int32(3), page.TotalPages)
		})
	}
}

func TestExternalContactsListPagesOfTheFrontend(t *testing.T) {
	for name, tc := range dunderPages {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
			params := siteapi.SiteContactsListParams{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DunderID),
				Page:        siteapi.NewOptInt32(tc.page), PageSize: siteapi.NewOptInt32(4),
			}

			page, err := owner.SiteContactsList(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(page.Items, func(it siteapi.SiteContactListItem, _ int) siteapi.EntityID { return it.ID })
			want := lo.Map(tc.ids, func(id int64, _ int) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](id) })
			assert.Equal(t, want, ids)
			assert.Equal(t, int32(9), page.TotalItems)
			assert.Equal(t, int32(3), page.TotalPages)
		})
	}
}
