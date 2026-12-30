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
	var purchaseAt string
	webhooks := &testhelper.ShopifyWebhooks{}
	fixtureOrders := &shopifyOrders{}
	clock := testhelper.NewClock(time.Now())
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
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
			err := fixtureOrders.reply(response, id)
			return response.Result(), err
		case strings.Contains(operation.Query, "currentAppInstallation"):
			return storeAccessScopeResponse(response)
		case strings.Contains(operation.Query, "query Orders"):
			assert.Contains(t, operation.Variables["filter"], "updated_at:>='")
			assert.Contains(t, operation.Variables["filter"], "updated_at:<'")
			_, _ = fmt.Fprintf(response, `{"data":{"orders":{"nodes":[%s,%s],"pageInfo":{"hasNextPage":false}}}}`,
				shopifyOrderNode("42", purchaseAt, purchaseAt, fixtures.ContactCappedDanEmail, "99.00"),
				shopifyOrderNode("43", purchaseAt, purchaseAt, fixtures.ContactCappedEliEmail, "7.00"))
		default:
			handled, replyErr := webhooks.Reply(response, operation.Query, operation.Variables)
			assert.True(t, handled, "unexpected call %s", operation.Query)
			assert.NoError(t, replyErr)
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
	callback, err := url.Parse(webhooks.URI)
	require.NoError(t, err)
	purchaseAt = clock.Now().UTC().Format(time.RFC3339)
	post := func(authentic bool) int {
		t.Helper()
		// test writes: the store delivers its signed purchase.
		return fixtureOrders.post(t, env, callback.Path, "42", shopifyFixtureShop, "19.00", purchaseAt, fixtures.ContactCappedDanEmail, authentic)
	}
	get := func() *siteapi.ConnectionDetails {
		t.Helper()
		details, getErr := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: store.ID})
		require.NoError(t, getErr)
		return details
	}
	history := siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: workspace, ConnectionID: store.ID}
	orders := func() int32 {
		return revenueOf(t, owner, workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)).Current.Orders
	}

	// test writes: pausing the Connection must not drop what the store sends meanwhile.
	_, err = owner.SiteConnectionsPause(ctx, siteapi.SiteConnectionsPauseParams{WorkspaceID: workspace, ConnectionID: store.ID})
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, post(false), "an unverified delivery is refused while paused")
	assert.Equal(t, http.StatusOK, post(true))
	assert.Equal(t, http.StatusOK, post(true), "a redelivery is acknowledged and kept once")
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	waiting, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, history)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomePending}, deliveryOutcomes(waiting))
	assert.EqualValues(t, 1, get().WaitingDeliveries)
	assert.EqualValues(t, 0, orders())

	// test writes: a delivery that waits is kept however old it grows, and the sweep ends only settled ones.
	waitingSince := clock.Now()
	clock.Advance(31 * 24 * time.Hour)
	env.EnqueueJob(t, jobs.PruneBusinessEventDeliveriesArgs{})
	env.PerformEnqueuedJobs(t, jobs.PruneBusinessEventDeliveriesArgs{})
	clock.Set(waitingSince)
	stillWaiting, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, history)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomePending}, deliveryOutcomes(stillWaiting))

	// test writes: resuming queues what waited.
	_, err = owner.SiteConnectionsResume(ctx, siteapi.SiteConnectionsResumeParams{WorkspaceID: workspace, ConnectionID: store.ID})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	processed, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, history)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeApplied}, deliveryOutcomes(processed))
	assert.EqualValues(t, 0, get().WaitingDeliveries)
	assert.EqualValues(t, 1, orders())
	enrolled := shopifyEnrollments(t, owner, workspace)
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.ContactCappedDanID)}, enrolled)

	// test writes: the resumed reconciliation sees a conflicting amount and a missed live purchase.
	clock.Advance(time.Hour + 6*time.Minute)
	env.ReconcileStreams(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	reconciled := revenueOf(t, owner, workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.EqualValues(t, 2, reconciled.Current.Orders)
	assert.EqualValues(t, "26.00", reconciled.Current.Total)
	afterReconciliation := shopifyEnrollments(t, owner, workspace)
	assert.ElementsMatch(t, []siteapi.EntityID{
		testhelper.EID[siteapi.EntityID](fixtures.ContactCappedDanID),
		testhelper.EID[siteapi.EntityID](fixtures.ContactCappedEliID),
	}, afterReconciliation)
}
