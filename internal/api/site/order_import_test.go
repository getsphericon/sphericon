package site_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// The same store protocol is available under an operator-supplied Provider ID.
type remoteStore struct {
	shopify providerexec.Provider
	id      string
}

func (store remoteStore) Provider() providerexec.Provider {
	provider := store.shopify
	provider.Manifest = store.Manifest()
	return provider
}

func (store remoteStore) Manifest() *v1.ProviderManifest {
	manifest := proto.CloneOf(store.shopify.Manifest)
	manifest.ProviderId = store.id
	manifest.DisplayName = "Example Commerce"
	return manifest
}

func storeAccessScopeResponse(response *httptest.ResponseRecorder) (*http.Response, error) {
	_, err := response.WriteString(`{"data":{"currentAppInstallation":{"accessScopes":[{"handle":"read_orders"},{"handle":"read_customers"}]}}}`)
	return response.Result(), err
}

type orderImportFixture struct {
	importedAt  time.Time
	webhooks    testhelper.ShopifyWebhooks
	cutoff      string
	interrupted bool
	onResume    func()
	orders      shopifyOrders
}

func (f *orderImportFixture) reply(t *testing.T, req *http.Request) (*http.Response, error) {
	t.Helper()
	response := httptest.NewRecorder()
	if req.URL.Path == "/admin/oauth/access_token" {
		_, err := response.WriteString(`{"access_token":"fixture-access","refresh_token":"fixture-refresh","expires_in":3600,"refresh_token_expires_in":7200,"scope":"read_orders,read_customers"}`)
		return response.Result(), err
	}
	var operation struct {
		Query     string         `json:"query"`
		Variables map[string]any `json:"variables"`
	}
	if err := json.NewDecoder(req.Body).Decode(&operation); err != nil {
		return nil, err
	}
	switch {
	case strings.Contains(operation.Query, "query Order("):
		id, _ := operation.Variables["id"].(string)
		err := f.orders.reply(response, id)
		return response.Result(), err
	case strings.Contains(operation.Query, "currentAppInstallation"):
		return storeAccessScopeResponse(response)
	case strings.Contains(operation.Query, "query Customers"):
		_, err := response.WriteString(`{"data":{"customers":{"nodes":[],"pageInfo":{"hasNextPage":false}}}}`)
		return response.Result(), err
	default:
		handled, err := f.webhooks.Reply(response, operation.Query, operation.Variables)
		if handled || err != nil {
			return response.Result(), err
		}
		f.replyOrders(t, req.URL.Host, operation.Variables, response)
	}
	return response.Result(), nil
}

func (f *orderImportFixture) replyOrders(t *testing.T, shop string, variables map[string]any, response *httptest.ResponseRecorder) {
	t.Helper()
	next := shop == shopifyFixtureShop && variables["after"] == nil
	if next {
		f.cutoff, _ = variables["filter"].(string)
		assert.Contains(t, f.cutoff, "processed_at:<'")
	}
	if variables["after"] != nil {
		assert.Equal(t, "saved-page", variables["after"])
		assert.Equal(t, f.cutoff, variables["filter"], "resuming preserves the historical cutoff")
		if !f.interrupted {
			f.interrupted = true
			response.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		f.onResume()
	}
	at := f.importedAt.Format(time.RFC3339)
	_, _ = fmt.Fprintf(response, `{"data":{"orders":{"nodes":[%s],"pageInfo":{"hasNextPage":%t,"endCursor":"saved-page"}}}}`,
		shopifyOrderNode(t, "42", at, at, fixtures.ContactCappedDanEmail, "19.00"), next)
}

func connectShopifyImport(t *testing.T, owner *siteapi.Client, workspace siteapi.EntityID, provider, shop string, id siteapi.OptEntityID) *siteapi.ConnectionResource {
	t.Helper()
	ctx := t.Context()
	// test writes: start the OAuth authorization whose completed Connection owns the import.
	start, err := owner.SiteConnectionsCreateOAuthAttempt(ctx, &siteapi.SiteStartConnectionOAuthInput{
		ProviderID: provider, Name: shop, Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"shop": shop}), ConnectionID: id,
	}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: workspace})
	require.NoError(t, err)
	redirect, err := url.Parse(start.AuthorizationURL)
	require.NoError(t, err)
	// test writes: a store authorizes its historical order import.
	account, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(ctx, &siteapi.SiteCompleteConnectionOAuthInput{
		CallbackQuery: testhelper.ShopifyCallback(t, shop, redirect.Query().Get("state")),
	}, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: workspace})
	require.NoError(t, err)
	return account
}

func TestSiteOrderImportResumesAndCountsEachStoreOnce(t *testing.T) {
	for _, scenario := range []struct {
		mode, provider string
		remote         bool
	}{
		{mode: "embedded", provider: shopify.ID},
		{mode: "grpc", provider: "example-commerce", remote: true},
	} {
		t.Run(scenario.mode, func(t *testing.T) {
			provider := scenario.provider
			fixture := &orderImportFixture{}
			clock := testhelper.NewClock(time.Now())
			registry := integrationexecutor.NewRegistry()
			require.NoError(t, registry.Register(remoteStore{id: provider, shopify: shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
				return fixture.reply(t, req)
			})})}.Provider()))
			executor := accountCapabilityExecutor(t, registry, scenario.remote)
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor), testhelper.WithClock(clock.Now),
				testhelper.WithConfig(func(cfg *config.Config) {
					cfg.AppURL = origin.HTTPS("app.example.com")
					cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(provider): {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
				}))
			fixture.importedAt = clock.Now().Add(-24 * time.Hour)
			ctx := t.Context()
			owner := env.SiteActor(t, fixtures.CappedOwnerEmail)
			workspace := testhelper.EID[siteapi.EntityID](fixtures.CappedID)

			// test writes: import checkpoints span interruption and reauthorization, and order IDs span stores.
			account := connectShopifyImport(t, owner, workspace, provider, shopifyFixtureShop, siteapi.OptEntityID{})
			// test writes: the live subscription shares this store with the historical import.
			active, err := owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}},
				siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: workspace, ConnectionID: account.ID, TopicID: "orders"})
			require.NoError(t, err)
			require.Equal(t, siteapi.TopicSubscriptionStateActive, active.State)
			callback, err := url.Parse(fixture.webhooks.URI)
			require.NoError(t, err)
			require.NotEmpty(t, callback.Path)
			run := streamImportAt{WorkspaceID: workspace, ConnectionID: account.ID, StreamID: "orders"}
			other := env.SiteActor(t, fixtures.OwnerJaneEmail)
			_, err = other.SiteStreamImportsGet(ctx, streamImportAt{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), ConnectionID: account.ID, StreamID: "orders",
			})
			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			now1 := readStreamImport(t, owner, run)
			assert.Equal(t, siteapi.StreamImportStateIdle, now1.State)
			summary := func() siteapi.SiteDataSourceSummary {
				t.Helper()
				rows, err := owner.SiteDataSourcesList(ctx, siteapi.SiteDataSourcesListParams{WorkspaceID: workspace})
				require.NoError(t, err)
				require.Equal(t, []string{account.ProviderID}, lo.Map(rows, dataSourceProviderID))
				return rows[0]
			}
			assert.True(t, summary().LastActivityAt.Null, "authorizing a store and registering live orders is not activity")
			assert.Equal(t, []siteapi.ServiceUse{siteapi.ServiceUseEvents}, summary().Uses, "no import was started yet")
			clock.Advance(2 * time.Minute)
			_, err = owner.SiteStreamImportsUpdate(ctx, &siteapi.SetStreamImportInput{SyncMode: "unknown", Parameters: siteapi.ImportStreamParameters{}},
				siteapi.SiteStreamImportsUpdateParams(run))
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			input := &siteapi.SetStreamImportInput{SyncMode: "backfill", Parameters: siteapi.ImportStreamParameters{}}
			saveStreamImport(t, owner, run, input)
			waiting := runStreamImport(t, env, owner, run)
			assert.Equal(t, siteapi.StreamImportStateRunning, waiting.State, "the second page is unavailable")
			assert.Equal(t, siteapi.StreamImportProgress{Processed: 1}, waiting.Progress)
			assert.Equal(t, []siteapi.ServiceUse{siteapi.ServiceUseImports, siteapi.ServiceUseEvents}, summary().Uses)
			assert.WithinDuration(t, clock.Now().Truncate(time.Second), time.Time(summary().LastActivityAt.Value), 0)
			// test writes: a different stream completes while the Order page waits to be tried again.
			customers := streamImportAt{WorkspaceID: workspace, ConnectionID: account.ID, StreamID: "customers"}
			saveStreamImport(t, owner, customers, &siteapi.SetStreamImportInput{
				Mode: siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll), SyncMode: "all", Parameters: siteapi.ImportStreamParameters{},
			})
			now2 := runStreamImport(t, env, owner, customers)
			require.Equal(t, siteapi.StreamImportStateComplete, now2.State)
			now3 := readStreamImport(t, owner, run)
			assert.Equal(t, waiting, now3)
			reconnected := connectShopifyImport(t, owner, workspace, provider, shopifyFixtureShop, siteapi.NewOptEntityID(account.ID))
			assert.Equal(t, account.ID, reconnected.ID)
			clock.Advance(time.Minute)
			liveAt := clock.Now().UTC().Format(time.RFC3339)
			fixture.onResume = func() {
				code := fixture.orders.post(t, env, callback.Path, "44", shopifyFixtureShop, "8.00", liveAt, fixtures.ContactCappedDanEmail, true)
				assert.Equal(t, http.StatusOK, code, "Shopify delivers a live purchase during the resumed page read")
			}
			completed := retryStreamImport(t, env, owner, run)
			assert.Equal(t, siteapi.StreamImportStateComplete, completed.State)
			assert.Equal(t, siteapi.StreamImportProgress{Processed: 2}, completed.Progress)
			now4 := readStreamImport(t, owner, customers)
			assert.Equal(t, siteapi.StreamImportStateComplete, now4.State)
			second := connectShopifyImport(t, owner, workspace, provider, "another-store.myshopify.com", siteapi.OptEntityID{})
			secondOrders := streamImportAt{WorkspaceID: workspace, ConnectionID: second.ID, StreamID: "orders"}
			saveStreamImport(t, owner, secondOrders, input)
			now5 := runStreamImport(t, env, owner, secondOrders)
			require.Equal(t, siteapi.StreamImportStateComplete, now5.State)
			storeSummary := summary()
			assert.EqualValues(t, 2, storeSummary.ConnectionCount)
			assert.EqualValues(t, 2, storeSummary.EnabledCount)
			assert.Zero(t, storeSummary.AttentionCount)
			assert.ElementsMatch(t, []siteapi.EntityID{account.ID, second.ID}, lo.Map(storeSummary.ConnectionActivity, func(store siteapi.SiteConnectionActivity, _ int) siteapi.EntityID {
				return store.ConnectionID
			}))
			// test writes: duplicate delivery is accepted and produces the live effects only once.
			duplicate := fixture.orders.post(t, env, callback.Path, "44", shopifyFixtureShop, "8.00", liveAt, fixtures.ContactCappedDanEmail, true)
			assert.Equal(t, http.StatusOK, duplicate)
			env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
			revenue := revenueOf(t, owner, workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
			assert.EqualValues(t, "46.00", revenue.Current.Total)
			assert.EqualValues(t, 3, revenue.Current.Orders)
			matches := previewCountIn(t, owner, fixtures.CappedID, orderCount(t, siteapi.EventCountOperatorAtLeast, 2, within(7)))
			assert.EqualValues(t, 1, matches)
			enrollments := shopifyEnrollments(t, owner, workspace)
			assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.ContactCappedDanID)}, enrollments)
		})
	}
}
