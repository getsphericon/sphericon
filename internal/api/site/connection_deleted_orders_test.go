package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// Deleting a store Connection settles the order it kept: the one whose job is still queued ends once,
// discarded and without the customer, and no Order is recorded and no Automation starts.
func TestSiteDeletingAStoreConnectionDiscardsTheOrdersItKept(t *testing.T) {
	for name, paused := range map[string]bool{"paused": true, "with the job still queued": false} {
		t.Run(name, func(t *testing.T) { exerciseDeletedStoreConnection(t, paused) })
	}
}

func exerciseDeletedStoreConnection(t *testing.T, paused bool) {
	t.Helper()
	webhooks := &testhelper.ShopifyWebhooks{}
	orderStub := &shopifyOrders{}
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
			err := orderStub.reply(response, id)
			return response.Result(), err
		case strings.Contains(operation.Query, "currentAppInstallation"):
			return storeAccessScopeResponse(response)
		default:
			handled, replyErr := webhooks.Reply(response, operation.Query, operation.Variables)
			assert.True(t, handled, "unexpected call %s", operation.Query)
			assert.NoError(t, replyErr)
		}
		return response.Result(), nil
	})})))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry), testhelper.WithClock(clock.Now),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.AppURL = origin.HTTPS("app.example.com")
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
		}))
	owner := env.SiteActor(t, fixtures.CappedOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.CappedID)
	ctx := t.Context()

	store := connectShopifyImport(t, owner, workspace, "shopify", shopifyFixtureShop, siteapi.OptEntityID{})
	subscription := siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: workspace, ConnectionID: store.ID, TopicID: "orders"}
	// test writes: the store's order subscription is what makes the Connection receive deliveries.
	_, err := owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}}, subscription)
	require.NoError(t, err)
	callback, err := url.Parse(webhooks.URI)
	require.NoError(t, err)
	purchaseAt := clock.Now().UTC().Format(time.RFC3339)
	if paused {
		// test writes: a paused Connection keeps the order with no job to process it.
		_, err = owner.SiteConnectionsPause(ctx, siteapi.SiteConnectionsPauseParams{WorkspaceID: workspace, ConnectionID: store.ID})
		require.NoError(t, err)
	}
	// test writes: the store delivers its signed purchase.
	status := orderStub.post(t, env, callback.Path, "42", shopifyFixtureShop, "19.00", purchaseAt, fixtures.ContactCappedDanEmail, true)
	require.Equal(t, http.StatusOK, status)
	// test writes: a store with a live subscription cannot be deleted.
	_, err = owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Active: false, Parameters: siteapi.ConnectionSettings{}}, subscription)
	require.NoError(t, err)

	// test writes: the deletion is the operation under test.
	require.NoError(t, owner.SiteConnectionsDelete(ctx, siteapi.SiteConnectionsDeleteParams{WorkspaceID: workspace, ConnectionID: store.ID}))
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})

	kept, err := env.DB.Scoped(fixtures.CappedID).BusinessEventDelivery().Query().All(ctx)
	require.NoError(t, err)
	states := lo.Map(kept, func(d *ent.BusinessEventDelivery, _ int) businesseventprocessing.State { return d.ProcessingState })
	assert.Equal(t, []businesseventprocessing.State{businesseventprocessing.Discarded}, states)
	digests := lo.FlatMap(kept, func(d *ent.BusinessEventDelivery, _ int) []string { return d.PersonDigests })
	assert.Empty(t, digests)
	bodies := lo.FlatMap(kept, func(d *ent.BusinessEventDelivery, _ int) []byte { return d.NormalizedDelivery })
	assert.Empty(t, bodies)
	revenue := revenueOf(t, owner, workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.EqualValues(t, 0, revenue.Current.Orders)
	enrolled := shopifyEnrollments(t, owner, workspace)
	assert.Empty(t, enrolled)
}
