package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A Member renames the Connection and limits it while a page of its orders is being read: the run goes on to
// its end, and the customers stream keeps the fields it was given.
func TestSiteConnectionsUpdateDuringAnImportLeavesTheStreamsAlone(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	upstream := &orderImportFixture{importedAt: clock.Now().Add(-24 * time.Hour)}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
		// The store's script gives a second page to one shop alone.
		scripted := req.Clone(req.Context())
		scripted.URL.Host = shopifyFixtureShop
		return upstream.reply(t, scripted)
	})})))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry), testhelper.WithClock(clock.Now),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(shopify.ID): {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
		}))
	module, storefront := testhelper.Module[*connections.Module](env), scoped.New(env.DB, fixtures.StorefrontID)
	customers, orders := streamOf(fixtures.ConnectionStorefrontImportingID, "customers"), streamOf(fixtures.ConnectionStorefrontImportingID, "orders")
	saved, err := module.ReadStreamImport(t.Context(), storefront, customers)
	require.NoError(t, err)
	// test writes: a sequence under test, the import whose reading the edit falls into.
	_, err = module.StartStreamImport(t.Context(), storefront, orders)
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	owner := env.SiteActor(t, fixtures.StorefrontOwnerEmail)
	params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.StorefrontID), ConnectionID: eid(fixtures.ConnectionStorefrontImportingID)}
	form := fakeConnectionForm(gofakeit.New(1))
	form.MaxPerDay = siteapi.NewOptNilMaxPerDay(500)

	var edited *siteapi.ConnectionResource
	var editErr error
	upstream.onResume = func() {
		edited, editErr = owner.SiteConnectionsUpdate(context.WithoutCancel(t.Context()), form, params)
	}
	env.RunScheduledJobs(t, connections.StreamReadArgs{})
	env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})

	require.NoError(t, editErr)
	assert.Equal(t, form.Name, edited.Name)
	assert.Equal(t, siteapi.NewNilInt32(500), edited.MaxPerDay)
	run, err := module.ReadStreamImport(t.Context(), storefront, orders)
	require.NoError(t, err)
	assert.Equal(t, importstream.Complete, run.State)
	assert.Equal(t, int64(2), run.Progress.Processed)
	kept, err := module.ReadStreamImport(t.Context(), storefront, customers)
	require.NoError(t, err)
	assert.Equal(t, saved, kept)
}
