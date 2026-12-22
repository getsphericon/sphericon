package site_test

import (
	"net/http"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func TestSiteConnectionEditDuringAnImportLeavesTheStreamsAlone(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	upstream := &orderImportFixture{importedAt: clock.Now().Add(-24 * time.Hour)}
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
		return upstream.reply(t, req)
	})})))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(accountCapabilityExecutor(t, registry, false)), testhelper.WithClock(clock.Now),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(shopify.ID): {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
		}))
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.CappedOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.CappedID)
	// test writes: the two streams of one store account are configured and imported independently.
	account := connectShopifyImport(t, owner, workspace, shopify.ID, shopifyFixtureShop, siteapi.OptEntityID{})

	customers := siteapi.SiteConnectionsUpdateCustomerImportParams{WorkspaceID: workspace, ConnectionID: account.ID, StreamID: "customers"}
	// test writes: the customers stream takes chosen fields, which the orders stream has no notion of.
	saved, err := owner.SiteConnectionsUpdateCustomerImport(ctx, &siteapi.SetCustomerImportInput{
		Mode: siteapi.CustomerImportModeManual, SyncMode: "manual", Parameters: siteapi.ImportStreamParameters{}, Fields: []string{"email"},
	}, customers)
	require.NoError(t, err)

	run := siteapi.SiteConnectionsRunOrderImportParams{WorkspaceID: workspace, ConnectionID: account.ID, StreamID: "orders"}
	input := &siteapi.RunOrderImportInput{SyncMode: "backfill", Parameters: siteapi.ImportStreamParameters{}}
	// test writes: the orders stream stops after its first page.
	_, err = owner.SiteConnectionsRunOrderImport(ctx, input, run)
	require.NoError(t, err)
	interrupted, err := owner.SiteConnectionsRunOrderImport(ctx, input, run)
	require.NoError(t, err)
	require.True(t, interrupted.Failed)

	// test writes: a Member renames the Connection and limits it while the resumed page is being read.
	upstream.onResume = func() {
		_, err := owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
			Name: "Renamed store", MaxPerDay: siteapi.NewOptNilMaxPerDay(500),
		}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: workspace, ConnectionID: account.ID})
		assert.NoError(t, err)
	}
	resumed, err := owner.SiteConnectionsRunOrderImport(ctx, input, run)
	require.NoError(t, err)
	assert.Equal(t, &siteapi.OrderImportProgress{SyncMode: "backfill", Parameters: siteapi.ImportStreamParameters{}, Started: true, Complete: true, Processed: 2}, resumed)

	edited, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: account.ID})
	require.NoError(t, err)
	assert.EqualValues(t, "Renamed store", edited.Name)
	assert.EqualValues(t, 500, edited.MaxPerDay.Value)
	kept, err := owner.SiteConnectionsGetCustomerImport(ctx, siteapi.SiteConnectionsGetCustomerImportParams(customers))
	require.NoError(t, err)
	assert.Equal(t, saved, kept)
}
