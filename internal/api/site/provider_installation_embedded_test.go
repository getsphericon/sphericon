//go:build provider_installation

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

// The installation script rebuilds the app against a catalog with new adapters.
func TestSiteEmbeddedProviderInstallation(t *testing.T) {
	t.Run("email", func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WorkspaceMailThroughExecutor())
		emailJourney(t, env, integrationstest.InstalledEmail(), "mailbox", "byline")
	})
	t.Run("event source", func(t *testing.T) {
		env := testhelper.Setup(t)
		eventSourceJourney(t, env)
	})
	t.Run("support desk", func(t *testing.T) {
		env := testhelper.Setup(t)
		owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
		workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
		catalog, err := owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: workspace})
		require.NoError(t, err)
		source, found := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool {
			return entry.ProviderID == integrationstest.SupportDeskProviderID
		})
		require.True(t, found)
		require.True(t, source.DataSource.Value.ReceiveEvents.IsSet())
		require.NotEmpty(t, source.DataSource.Value.SubscriptionTopics)
		require.NotEmpty(t, source.DataSource.Value.ImportStreams)
		// test writes: connect through the provider installed by the module rebuild.
		_, err = owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
			ProviderID: source.ProviderID, Name: "Support desk",
			Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
		require.NoError(t, err)
	})
}
