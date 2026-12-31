package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Suppression id of another Workspace is invisible: deleting it is a 404 and the
// row survives.
func TestSiteSuppressionsDeleteForeignIDIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSuppressionsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), SuppressionID: eid(fixtures.SuppressionGlobexID)}

	err := john.SiteSuppressionsDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	untouched := env.Unscoped.Suppression.GetX(t.Context(), fixtures.SuppressionGlobexID)
	assert.Nil(t, untouched.LiftedAt, "the other Workspace's row is untouched")
}
