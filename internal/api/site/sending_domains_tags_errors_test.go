package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Workspace's Tags are listed in pages: a page of one holds the first Tag and counts them all.
func TestSiteTagsListPages(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagsListParams{WorkspaceID: eid(fixtures.AcmeID), Page: siteapi.NewOptInt32(1), PageSize: siteapi.NewOptInt32(1)}

	page, err := john.SiteTagsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{"vip"}, siteTagNames(page.Items))
	assert.Equal(t, int32(4), page.TotalItems)
}
