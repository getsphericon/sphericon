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
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A paused store Connection acknowledges what its store sends, keeps it waiting and processes it on
// resume in order of receipt. Reconciliation preserves the accepted fact and recovers a missed live purchase (ADR 0324).
func TestSitePausedStoreConnectionKeepsDeliveriesUntilResume(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) { exercisePausedStoreConnection(t, mode) })
	}
}

func exercisePausedStoreConnection(t *testing.T, mode string) {
	t.Helper()
	var target, purchaseAt string
	clock := testhelper.NewClock(time.Now())
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
		response := httptest.NewRecorder()
		if req.URL.Path == "/admin/oauth/access_token" {
			_, err := response.WriteString(`{"access_token":"fixture-access","refresh_token":"fixture-refresh","expires_in":3600,"refresh_token_expires_in":7200,"scope":"read_orders,read_customers"}`)
			return response.Result(), err
		}
		var operation struct {
			Query     string            `json:"query"`
			Variables map[string]string `json:"variables"`
		}
		if err := json.NewDecoder(req.Body).Decode(&operation); err != nil {
			return nil, err
		}
		switch {
		case strings.Contains(operation.Query, "currentAppInstallation"):
			return storeAccessScopeResponse(response)
		case strings.Contains(operation.Query, "query Orders"):
			assert.Contains(t, operation.Variables["filter"], "updated_at:>='")
			assert.Contains(t, operation.Variables["filter"], "updated_at:<'")
			_, _ = fmt.Fprintf(response, `{"data":{"orders":{"nodes":[
				{"id":"gid://shopify/Order/42","processedAt":%q,"email":%q,"totalPriceSet":{"shopMoney":{"amount":"99.00","currencyCode":"USD"}},"lineItems":{"nodes":[]}},
				{"id":"gid://shopify/Order/43","processedAt":%q,"email":%q,"totalPriceSet":{"shopMoney":{"amount":"7.00","currencyCode":"USD"}},"lineItems":{"nodes":[]}}
			],"pageInfo":{"hasNextPage":false}}}}`,
				purchaseAt, fixtures.ContactCappedDanEmail, purchaseAt, fixtures.ContactCappedEliEmail)
		case strings.Contains(operation.Query, "webhookSubscriptionCreate"):
			target = operation.Variables["uri"]
			_, _ = fmt.Fprint(response, `{"data":{"webhookSubscriptionCreate":{"webhookSubscription":{"id":"gid://shopify/WebhookSubscription/8"}}}}`)
		default:
			nodes := ""
			if target != "" {
				nodes = fmt.Sprintf(`{"id":"gid://shopify/WebhookSubscription/8","uri":%q,"topic":"ORDERS_PAID"}`, target)
			}
			_, _ = fmt.Fprintf(response, `{"data":{"webhookSubscriptions":{"nodes":[%s]}}}`, nodes)
		}
		return response.Result(), nil
	})})))
	var executor providerexec.Executor = registry
	if mode == "grpc" {
		executor = integrationstest.Remote(t, registry)
	}
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor), testhelper.WithClock(clock.Now),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.AppURL = origin.HTTPS("app.example.com")
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
		}))
	owner := env.SiteActor(t, fixtures.CappedOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.CappedID)
	ctx := t.Context()

	store := connectShopifyImport(t, owner, workspace, "shopify", shopifyFixtureShop, siteapi.OptEntityID{})
	// test writes: the store's order subscription is what makes the Connection receive deliveries.
	_, err := owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}},
		siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: workspace, ConnectionID: store.ID, TopicID: "orders"})
	require.NoError(t, err)
	callback, err := url.Parse(target)
	require.NoError(t, err)
	purchaseAt = clock.Now().UTC().Format(time.RFC3339)
	post := func(authentic bool) int {
		t.Helper()
		// test writes: the store delivers its signed purchase.
		return postShopifyPurchase(t, env, callback.Path, "42", shopifyFixtureShop, "19.00", purchaseAt, authentic)
	}
	get := func() *siteapi.ConnectionDetails {
		t.Helper()
		details, getErr := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: store.ID})
		require.NoError(t, getErr)
		return details
	}
	history := siteapi.SiteConnectionsListStoreOrderEventsParams{WorkspaceID: workspace, ConnectionID: store.ID}
	orders := func() int32 {
		return revenueOf(t, owner, workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)).Current.Orders
	}

	// test writes: pausing the Connection must not drop what the store sends meanwhile.
	_, err = owner.SiteConnectionsPause(ctx, siteapi.SiteConnectionsPauseParams{WorkspaceID: workspace, ConnectionID: store.ID})
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, post(false), "an unverified delivery is refused while paused")
	assert.Equal(t, http.StatusOK, post(true))
	assert.Equal(t, http.StatusOK, post(true), "a redelivery is acknowledged and kept once")
	env.PerformEnqueuedJobs(t, jobs.ProcessStoreOrderArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	waiting, err := owner.SiteConnectionsListStoreOrderEvents(ctx, history)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.StoreOrderEventOutcome{siteapi.StoreOrderEventOutcomePending}, storeOrderOutcomes(waiting))
	assert.EqualValues(t, 1, get().WaitingOrderEvents)
	assert.EqualValues(t, 0, orders())

	// test writes: a delivery that waits is kept however old it grows, and the sweep ends only settled ones.
	waitingSince := clock.Now()
	clock.Advance(31 * 24 * time.Hour)
	env.EnqueueJob(t, jobs.PruneStoreOrderEventsArgs{})
	env.PerformEnqueuedJobs(t, jobs.PruneStoreOrderEventsArgs{})
	clock.Set(waitingSince)
	stillWaiting, err := owner.SiteConnectionsListStoreOrderEvents(ctx, history)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.StoreOrderEventOutcome{siteapi.StoreOrderEventOutcomePending}, storeOrderOutcomes(stillWaiting))

	// test writes: resuming queues what waited.
	_, err = owner.SiteConnectionsResume(ctx, siteapi.SiteConnectionsResumeParams{WorkspaceID: workspace, ConnectionID: store.ID})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.ProcessStoreOrderArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	processed, err := owner.SiteConnectionsListStoreOrderEvents(ctx, history)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.StoreOrderEventOutcome{siteapi.StoreOrderEventOutcomeApplied}, storeOrderOutcomes(processed))
	assert.EqualValues(t, 0, get().WaitingOrderEvents)
	assert.EqualValues(t, 1, orders())
	enrolled := shopifyEnrollments(t, owner, workspace)
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.ContactCappedDanID)}, enrolled)

	// test writes: the resumed reconciliation sees a conflicting amount and a missed live purchase.
	clock.Advance(time.Hour + 6*time.Minute)
	env.EnqueueJob(t, jobs.SweepStoreOrdersArgs{})
	env.PerformEnqueuedJobs(t, jobs.SweepStoreOrdersArgs{}, jobs.ReconcileStoreOrdersArgs{}, jobs.ProcessStoreOrderArgs{},
		jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	reconciled := revenueOf(t, owner, workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.EqualValues(t, 2, reconciled.Current.Orders)
	assert.EqualValues(t, 2600, reconciled.Current.Total)
	afterReconciliation := shopifyEnrollments(t, owner, workspace)
	assert.ElementsMatch(t, []siteapi.EntityID{
		testhelper.EID[siteapi.EntityID](fixtures.ContactCappedDanID),
		testhelper.EID[siteapi.EntityID](fixtures.ContactCappedEliID),
	}, afterReconciliation)
}
