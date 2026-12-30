package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	integrationexecutor "github.com/getsphericon/integrations/executor"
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
	registry := integrationexecutor.NewRegistry()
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

	customers := streamImportAt{WorkspaceID: workspace, ConnectionID: account.ID, StreamID: "customers"}
	// test writes: the customers stream takes chosen fields, which the orders stream has no notion of.
	saved := saveStreamImport(t, owner, customers, &siteapi.SetStreamImportInput{
		Mode: siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeManual), SyncMode: "manual",
		Parameters: siteapi.ImportStreamParameters{}, Fields: []string{"email"},
	})

	orders := streamImportAt{WorkspaceID: workspace, ConnectionID: account.ID, StreamID: "orders"}
	saveStreamImport(t, owner, orders, &siteapi.SetStreamImportInput{SyncMode: "backfill", Parameters: siteapi.ImportStreamParameters{}})
	// The orders stream waits after its first page.
	interrupted := runStreamImport(t, env, owner, orders)
	require.Equal(t, siteapi.StreamImportStateRunning, interrupted.State)

	// test writes: a Member renames the Connection and limits it while the next page is being read.
	upstream.onResume = func() {
		_, err := owner.SiteConnectionsUpdate(context.WithoutCancel(ctx), &siteapi.SiteUpdateConnectionInput{
			Name: "Renamed store", MaxPerDay: siteapi.NewOptNilMaxPerDay(500),
		}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: workspace, ConnectionID: account.ID})
		assert.NoError(t, err)
	}
	resumed := retryStreamImport(t, env, owner, orders)
	assert.Equal(t, siteapi.StreamImportStateComplete, resumed.State)
	assert.EqualValues(t, 2, resumed.Progress.Processed)

	edited, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: account.ID})
	require.NoError(t, err)
	assert.EqualValues(t, "Renamed store", edited.Name)
	assert.EqualValues(t, 500, edited.MaxPerDay.Value)
	now1 := readStreamImport(t, owner, customers)
	assert.Equal(t, saved, now1)
}
