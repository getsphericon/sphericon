//go:build provider_installation

package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The installation script rebuilds the app against a catalog with new adapters.
func TestSiteEmbeddedProviderInstallation(t *testing.T) {
	t.Run("email is offered", func(t *testing.T) {
		env := testhelper.Setup(t)
		assertInstalledProviderIsOffered(t, env)
	})
	t.Run("email is connected", func(t *testing.T) {
		env := testhelper.Setup(t)
		assertInstalledProviderIsConnected(t, env)
	})
	t.Run("email is sent", func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WorkspaceMailThroughExecutor())
		assertInstalledProviderSends(t, env)
	})
	t.Run("event source is offered", func(t *testing.T) {
		env := testhelper.Setup(t)
		assertEventFeedIsOffered(t, env)
	})
	t.Run("event source records a message", func(t *testing.T) {
		env := testhelper.Setup(t)
		assertEventFeedRecordsAMessage(t, env, "tidefeedback", fixtures.EventInputTidewaterFeedBackendID)
	})
	t.Run("support desk is offered", func(t *testing.T) {
		env := testhelper.Setup(t)
		pia := env.SiteActor(t, fixtures.PressOwnerEmail)
		params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.PressID)}

		catalog, err := pia.SiteConnectionsCatalog(t.Context(), params)

		require.NoError(t, err)
		source, found := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool {
			return entry.ProviderID == integrationstest.SupportDeskProviderID
		})
		require.True(t, found)
		assert.True(t, source.DataSource.Value.ReceiveEvents.IsSet())
		assert.NotEmpty(t, source.DataSource.Value.SubscriptionTopics)
		assert.NotEmpty(t, source.DataSource.Value.ImportStreams)
	})
	t.Run("support desk is connected", func(t *testing.T) {
		env := testhelper.Setup(t)
		pia := env.SiteActor(t, fixtures.PressOwnerEmail)
		params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.PressID)}
		form := &siteapi.SiteCreateConnectionInput{
			ProviderID: integrationstest.SupportDeskProviderID, Name: siteapi.Name(gofakeit.New(1).Company()),
			Authorization: testhelper.SiteAccess(nil, map[string]string{"apiKey": "desk-key"}),
		}

		account, err := pia.SiteConnectionsCreate(t.Context(), form, params)

		require.NoError(t, err)
		assert.Equal(t, integrationstest.SupportDeskProviderID, account.ProviderID)
		stored, err := env.Unscoped.Connection.Get(t.Context(), testhelper.Key(account.ID))
		require.NoError(t, err)
		assert.Equal(t, int64(fixtures.PressID), stored.WorkspaceID)
		assert.Equal(t, integrationstest.SupportDeskProviderID, string(stored.ProviderID))
	})
}
