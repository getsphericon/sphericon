package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/suppression"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Suppression id of another Workspace is invisible: deleting it is a 404 and the
// row survives.
func TestSiteSuppressionsDeleteForeignIDIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	err := c.SiteSuppressionsDelete(ctx, siteapi.SiteSuppressionsDeleteParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SuppressionId: testhelper.EID[siteapi.EntityId](int64(fixtures.SuppressionGlobexID)),
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	exists, err := env.Unscoped.Suppression.Query().Where(suppression.ID(fixtures.SuppressionGlobexID)).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, exists, "the other Workspace's row is untouched")
}
