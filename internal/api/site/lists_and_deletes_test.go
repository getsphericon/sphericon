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

// SqLists holds three webhook endpoints.
func TestSiteListsHonorPagination(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SqOwnerEmail)
	params := siteapi.SiteWebhooksListParams{WorkspaceID: eid(fixtures.SqListsID), Page: siteapi.NewOptInt32(1), PageSize: siteapi.NewOptInt32(1)}

	page, err := owner.SiteWebhooksList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(page.Items, func(webhook siteapi.SiteWebhookEndpointResource, _ int) siteapi.EntityID { return webhook.ID })
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.WebhookSqListsOneID)}, ids, "the first page of one holds the first endpoint")
	assert.Equal(t, int32(1), page.PageSize)
	assert.Equal(t, int32(3), page.TotalItems)
}
