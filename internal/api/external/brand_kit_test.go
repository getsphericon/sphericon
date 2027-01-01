package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Acme's saved Brand kit (fixtures/brand_kits.yml), not another Workspace's.
func TestExternalBrandKitGetReadsTheWorkspacesBrandKit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)

	kit, err := c.BrandKitGet(t.Context())

	require.NoError(t, err)
	assert.Equal(t, "#1a73e8", kit.Response.AccentColor)
	assert.False(t, kit.Response.UpdatedAt.Null, "a saved Brand kit carries when it was saved")
}

func TestExternalBrandKitGetNeedsTemplatesRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.BrandKitGet(t.Context())

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}
