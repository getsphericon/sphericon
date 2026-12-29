package site_test

import (
	"testing"

	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The ordinary app test build has the fixture code in its dependency but the
// Provider only becomes visible after configuring an executor that serves it.
func TestSiteRemoteProviderInstallation(t *testing.T) {
	installed := integrationstest.InstalledEmail()
	t.Run("before deployment", func(t *testing.T) {
		env := testhelper.Setup(t)
		owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
		entries, err := owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()})
		require.NoError(t, err)
		proofEntries := lo.Filter(entries, func(entry siteapi.SiteProviderCatalogEntry, _ int) bool {
			return entry.ProviderID == installed.ID || entry.ProviderID == remoteFeedID
		})
		require.Empty(t, proofEntries)
	})
	t.Run("configured deployment", func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.ConfiguredProviderExecution(t, installed.Provider()), testhelper.WorkspaceMailThroughExecutor())
		emailJourney(t, env, installed, "mailbox", "byline")
	})
}
