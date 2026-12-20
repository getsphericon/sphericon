package site_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type failStoreOrderEffects struct{ events.JobQueue }

func (q failStoreOrderEffects) InsertManyTx(ctx context.Context, tx *sql.Tx, params []river.InsertManyParams) ([]*rivertype.JobInsertResult, error) {
	_, err := q.JobQueue.InsertManyTx(ctx, tx, params)
	if err != nil {
		return nil, err
	}
	return nil, errors.New("fixture failure after inserting the order's effects")
}

func TestShopifyOrderSubscriptionAcceptsOnePurchaseAndReportsConflict(t *testing.T) {
	exerciseStoreOrderRecovery(t)
}

func exerciseStoreOrderRecovery(t *testing.T) []string {
	t.Helper()
	var target string
	interruptRegistration := true
	clock := testhelper.NewClock(time.Now())
	var occurredAt, reconciliationPurchaseAt string
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
		response := httptest.NewRecorder()
		if req.URL.Path == "/admin/oauth/access_token" {
			_, writeErr := response.WriteString(`{"access_token":"fixture-access","refresh_token":"fixture-refresh","expires_in":3600,"refresh_token_expires_in":7200,"scope":"read_orders,read_customers"}`)
			assert.NoError(t, writeErr)
			return response.Result(), nil
		}
		var operation struct {
			Query     string            `json:"query"`
			Variables map[string]string `json:"variables"`
		}
		assert.NoError(t, json.NewDecoder(req.Body).Decode(&operation))
		assert.Equal(t, "fixture-access", req.Header.Get("X-Shopify-Access-Token"))
		switch {
		case strings.Contains(operation.Query, "query Orders"):
			assert.Contains(t, operation.Variables["filter"], "updated_at:>=")
			_, _ = fmt.Fprintf(response, `{"data":{"orders":{"nodes":[{"id":"gid://shopify/Order/42","processedAt":%q,"email":%q,"totalPriceSet":{"shopMoney":{"amount":"19.00","currencyCode":"USD"}},"lineItems":{"nodes":[]}},{"id":"gid://shopify/Order/44","processedAt":%q,"email":%q,"totalPriceSet":{"shopMoney":{"amount":"8.00","currencyCode":"USD"}},"lineItems":{"nodes":[]}}],"pageInfo":{"hasNextPage":false}}}}`,
				occurredAt, fixtures.ContactCappedDanEmail, reconciliationPurchaseAt, fixtures.ContactCappedDanEmail)
		case strings.Contains(operation.Query, "webhookSubscriptionCreate"):
			target = operation.Variables["uri"]
			if interruptRegistration {
				interruptRegistration = false
				return nil, errors.New("provider response lost after creating the subscription")
			}
			_, writeErr := response.WriteString(`{"data":{"webhookSubscriptionCreate":{"webhookSubscription":{"id":"gid://shopify/WebhookSubscription/8"}}}}`)
			assert.NoError(t, writeErr)
		case strings.Contains(operation.Query, "webhookSubscriptionDelete"):
			assert.Equal(t, "gid://shopify/WebhookSubscription/8", operation.Variables["id"])
			_, writeErr := response.WriteString(`{"data":{"webhookSubscriptionDelete":{"deletedWebhookSubscriptionId":"gid://shopify/WebhookSubscription/8"}}}`)
			assert.NoError(t, writeErr)
			target = ""
		default:
			nodes := ""
			if target != "" {
				nodes = fmt.Sprintf(`{"id":"gid://shopify/WebhookSubscription/8","uri":%q,"topic":"ORDERS_PAID"}`, target)
			}
			_, _ = fmt.Fprintf(response, `{"data":{"webhookSubscriptions":{"nodes":[%s]}}}`, nodes)
		}
		return response.Result(), nil
	})})))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry), testhelper.WithClock(clock.Now),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.AppURL = origin.HTTPS("app.example.com")
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
		}))
	owner := env.SiteActor(t, fixtures.CappedOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.CappedID)
	ctx := t.Context()

	// test writes: establish the OAuth state for the store whose events this test subscribes to.
	start, err := owner.SiteConnectionsStartOAuth(ctx, &siteapi.SiteStartConnectionOAuthInput{
		ProviderId: "shopify", Name: "Purchase source", Account: shopifyFixtureShop,
	}, siteapi.SiteConnectionsStartOAuthParams{WorkspaceId: workspace})
	require.NoError(t, err)
	startURL, err := url.Parse(start.AuthorizationUrl)
	require.NoError(t, err)
	// test writes: the OAuth flow creates the Connection on which this test activates and releases the paid order subscription.
	row, err := owner.SiteConnectionsCompleteOAuth(ctx, &siteapi.SiteCompleteConnectionOAuthInput{
		CallbackQuery: shopifyCallback(t, shopifyFixtureShop, startURL.Query().Get("state")),
	}, siteapi.SiteConnectionsCompleteOAuthParams{WorkspaceId: workspace})
	require.NoError(t, err)
	params := siteapi.SiteConnectionsSetOrderSubscriptionParams{WorkspaceId: workspace, ConnectionId: row.ID}
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	// test writes: a Connection in another Workspace cannot subscribe to order deliveries.
	_, err = jane.SiteConnectionsSetOrderSubscription(ctx, &siteapi.SetOrderSubscriptionInput{Active: true},
		siteapi.SiteConnectionsSetOrderSubscriptionParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ConnectionId: row.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	// test writes: Shopify creates the subscription but the response is lost before the Connection can confirm it.
	_, err = owner.SiteConnectionsSetOrderSubscription(ctx, &siteapi.SetOrderSubscriptionInput{Active: true}, params)
	require.Error(t, err)
	dependencyParams := siteapi.SiteConnectionsDependenciesParams{WorkspaceId: workspace, ConnectionId: row.ID}
	require.NotEmpty(t, target)
	assertPendingSubscription(t, owner, dependencyParams)
	// test writes: retry the activation and all test requests below drive its financial acceptance.
	row, err = owner.SiteConnectionsSetOrderSubscription(ctx, &siteapi.SetOrderSubscriptionInput{Active: true}, params)
	require.NoError(t, err)
	require.Equal(t, siteapi.OrderSubscriptionStateActive, row.OrderSubscriptionState)
	callback, err := url.Parse(target)
	require.NoError(t, err)
	require.NotEmpty(t, callback.Path)

	occurredAt = clock.Now().UTC().Format(time.RFC3339)
	post := func(orderID, shop, total string, authentic bool) int {
		t.Helper()
		at := occurredAt
		if orderID == "44" {
			at = reconciliationPurchaseAt
		}
		// test writes: attempt delivery of the signed purchase.
		return postShopifyPurchase(t, env, callback.Path, orderID, shop, total, at, authentic)
	}
	assert.Equal(t, http.StatusForbidden, post("42", shopifyFixtureShop, "19.00", false))
	assert.Equal(t, http.StatusForbidden, post("42", "other.myshopify.com", "19.00", true))
	assert.Equal(t, http.StatusOK, post("42", shopifyFixtureShop, "19.00", true))
	assert.Equal(t, http.StatusOK, post("42", shopifyFixtureShop, "19.00", true))
	assert.Equal(t, http.StatusOK, post("42", shopifyFixtureShop, "50.00", true))
	env.PerformEnqueuedJobs(t, jobs.ProcessStoreOrderArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	enrolled := shopifyEnrollments(t, owner, workspace)
	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.ContactCappedDanID)}, enrolled)
	got := revenueOf(t, owner, workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.EqualValues(t, 1900, got.Current.Total)
	assert.EqualValues(t, 1, got.Current.Orders)
	read, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceId: workspace, ConnectionId: row.ID})
	require.NoError(t, err)
	assert.True(t, read.LastOrderConflictAt.IsSet())

	historyParams := siteapi.SiteConnectionsListStoreOrderEventsParams{WorkspaceId: workspace, ConnectionId: row.ID}
	assertStoreOrderHistory(t, owner, jane, historyParams)

	// test writes: an interruption after inserting effect jobs must roll the fact and jobs back.
	assert.Equal(t, http.StatusOK, post("45", shopifyFixtureShop, "10.00", true))
	exerciseStoreOrderReplay(t, env, owner, historyParams)

	// test writes: reconciliation records a recent purchase before its webhook can be processed.
	clock.Advance(time.Hour + time.Minute)
	reconciliationPurchaseAt = clock.Now().UTC().Format(time.RFC3339)
	clock.Advance(5 * time.Minute)
	env.EnqueueJob(t, jobs.SweepStoreOrdersArgs{})
	assert.Equal(t, http.StatusOK, post("42", shopifyFixtureShop, "19.00", true))
	env.PerformEnqueuedJobs(t, jobs.SweepStoreOrdersArgs{}, jobs.ReconcileStoreOrdersArgs{}, jobs.ProcessStoreOrderArgs{},
		jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	assert.Equal(t, http.StatusOK, post("44", shopifyFixtureShop, "8.00", true))
	env.PerformEnqueuedJobs(t, jobs.ProcessStoreOrderArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	got = revenueOf(t, owner, workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.Equal(t, int64(3700), got.Current.Total)
	assert.EqualValues(t, 3, got.Current.Orders)
	afterRecovery := shopifyEnrollments(t, owner, workspace)
	assert.Equal(t, append(enrolled, enrolled...), afterRecovery)

	// test writes: an authoritative forwarded feed prevents unrelated direct purchases from enrolling a Contact.
	_, err = owner.SiteWorkspacesUpdateRevenueSettings(ctx, &siteapi.SiteUpdateRevenueSettingsInput{
		AuthoritativeOrderFeeds: []siteapi.SiteOrderFeedRuleInput{{
			System: "shopify", Store: shopifyFixtureShop, Feed: siteapi.OrderFeedForwarded,
		}},
	}, siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceId: workspace})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, post("43", shopifyFixtureShop, "12.00", true))
	env.PerformEnqueuedJobs(t, jobs.ProcessStoreOrderArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	got = revenueOf(t, owner, workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.Equal(t, int64(3700), got.Current.Total)

	// test writes: releasing removes the provider subscription and closes its callback.
	row, err = owner.SiteConnectionsSetOrderSubscription(ctx, &siteapi.SetOrderSubscriptionInput{Active: false}, params)
	require.NoError(t, err)
	assert.Equal(t, siteapi.OrderSubscriptionStateInactive, row.OrderSubscriptionState)
	assert.Empty(t, target)
	dependencies, err := owner.SiteConnectionsDependencies(ctx, dependencyParams)
	require.NoError(t, err)
	assert.False(t, dependencies.OrderSubscription)
	assert.Equal(t, http.StatusNotFound, post("42", shopifyFixtureShop, "19.00", true))
	return assertStoreOrderRetryAudit(t, env)
}

func assertStoreOrderRetryAudit(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	var recoveryActions []string
	for _, entry := range testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry) {
		if entry.Action == events.ActionConnectionOrderEventRetry {
			recoveryActions = append(recoveryActions, entry.Action)
		}
	}
	assert.Equal(t, []string{events.ActionConnectionOrderEventRetry}, recoveryActions)
	return recoveryActions
}

func assertStoreOrderHistory(t *testing.T, owner, other *siteapi.Client, historyParams siteapi.SiteConnectionsListStoreOrderEventsParams) {
	t.Helper()
	ctx := t.Context()
	history, err := owner.SiteConnectionsListStoreOrderEvents(ctx, historyParams)
	require.NoError(t, err)
	require.Equal(t, []siteapi.StoreOrderEventOutcome{siteapi.StoreOrderEventOutcomeConflict, siteapi.StoreOrderEventOutcomeApplied}, storeOrderOutcomes(history))
	assert.Equal(t, "order.paid", history.Items[0].Kind)
	olderParams := historyParams
	olderParams.Before = siteapi.NewOptEntityId(history.Items[0].ID)
	older, err := owner.SiteConnectionsListStoreOrderEvents(ctx, olderParams)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityId{history.Items[1].ID}, lo.Map(older.Items,
		func(item siteapi.StoreOrderEvent, _ int) siteapi.EntityId { return item.ID }))
	_, err = other.SiteConnectionsListStoreOrderEvents(ctx, siteapi.SiteConnectionsListStoreOrderEventsParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ConnectionId: historyParams.ConnectionId,
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	encoded, err := json.Marshal(history)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), fixtures.ContactCappedDanEmail)
	assert.NotContains(t, string(encoded), shopifyFixtureSecret)
}

func storeOrderOutcomes(history *siteapi.StoreOrderEventHistory) []siteapi.StoreOrderEventOutcome {
	return lo.Map(history.Items, func(item siteapi.StoreOrderEvent, _ int) siteapi.StoreOrderEventOutcome { return item.Outcome })
}

func exerciseStoreOrderReplay(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client, historyParams siteapi.SiteConnectionsListStoreOrderEventsParams) {
	t.Helper()
	ctx := t.Context()
	queue := testhelper.RiverClientOn(t, env.SQLDB)
	env.Bus.UseJobs(failStoreOrderEffects{JobQueue: queue})
	for attempt := range 5 {
		env.TryPerformEnqueuedJobs(t, jobs.ProcessStoreOrderArgs{})
		if attempt < 4 {
			env.RetryJobs(t, jobs.ProcessStoreOrderArgs{})
		}
	}
	env.Bus.UseJobs(queue)
	history, err := owner.SiteConnectionsListStoreOrderEvents(ctx, historyParams)
	require.NoError(t, err)
	require.Equal(t, []siteapi.StoreOrderEventOutcome{
		siteapi.StoreOrderEventOutcomeFailed, siteapi.StoreOrderEventOutcomeConflict, siteapi.StoreOrderEventOutcomeApplied,
	}, storeOrderOutcomes(history))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	got := revenueOf(t, owner, historyParams.WorkspaceId, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.Equal(t, int64(1900), got.Current.Total)

	retry := siteapi.SiteConnectionsRetryStoreOrderEventParams{WorkspaceId: historyParams.WorkspaceId, ConnectionId: historyParams.ConnectionId, OrderEventId: history.Items[0].ID}
	// test writes: only one retry is queued when the same request is sent twice.
	require.NoError(t, owner.SiteConnectionsRetryStoreOrderEvent(ctx, retry))
	// test writes: the same request while the delivery is pending.
	require.NoError(t, owner.SiteConnectionsRetryStoreOrderEvent(ctx, retry))
	env.PerformEnqueuedJobs(t, jobs.ProcessStoreOrderArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	// test writes: retrying a completed delivery leaves the accepted fact alone.
	require.NoError(t, owner.SiteConnectionsRetryStoreOrderEvent(ctx, retry))
	env.RetryJobs(t, jobs.ProcessStoreOrderArgs{})
	env.PerformEnqueuedJobs(t, jobs.ProcessStoreOrderArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	got = revenueOf(t, owner, historyParams.WorkspaceId, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.Equal(t, int64(2900), got.Current.Total)
}

func assertPendingSubscription(t *testing.T, owner *siteapi.Client, dependencyParams siteapi.SiteConnectionsDependenciesParams) {
	t.Helper()
	ctx := t.Context()
	dependencies, err := owner.SiteConnectionsDependencies(ctx, dependencyParams)
	require.NoError(t, err)
	assert.True(t, dependencies.OrderSubscription)
	assert.Equal(t, siteapi.NewNilConnectionDeleteBlocker(siteapi.ConnectionDeleteBlockerOrderSubscription), dependencies.DeleteBlockedBy)
	assert.Empty(t, dependencies.Senders)
	deleteParams := siteapi.SiteConnectionsDeleteParams(dependencyParams)
	// test writes: an incomplete registration must block deletion until released.
	testhelper.SiteRefusal(t, owner.SiteConnectionsDelete(ctx, deleteParams), http.StatusConflict)
	pending, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams(dependencyParams))
	require.NoError(t, err)
	assert.Equal(t, siteapi.OrderSubscriptionStateRegistering, pending.OrderSubscriptionState)
}

func postShopifyPurchase(t *testing.T, env *testhelper.TestEnv, path, orderID, shop, total, at string, authentic bool) int {
	t.Helper()
	body := fmt.Sprintf(`{"admin_graphql_api_id":%q,"processed_at":%q,"currency":"USD","total_price":%q,"email":%q,"financial_status":"paid","line_items":[]}`,
		"gid://shopify/Order/"+orderID, at, total, fixtures.ContactCappedDanEmail)
	mac := hmac.New(sha256.New, []byte(shopifyFixtureSecret))
	if authentic {
		_, _ = mac.Write([]byte(body))
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("X-Shopify-Topic", "orders/paid")
	req.Header.Set("X-Shopify-Event-Id", orderID+"-"+total)
	req.Header.Set("X-Shopify-Shop-Domain", shop)
	req.Header.Set("X-Shopify-Hmac-Sha256", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	// test writes: deliveries attempt to record the claimed purchase.
	return env.Serve(req).Code
}

func shopifyEnrollments(t *testing.T, owner *siteapi.Client, workspace siteapi.EntityId) []siteapi.EntityId {
	t.Helper()
	enrollments, err := owner.SiteEnrollmentsList(t.Context(), siteapi.SiteEnrollmentsListParams{
		WorkspaceId: workspace, AutomationId: testhelper.EID[siteapi.EntityId](fixtures.AutomationCappedShopifyOrdersID),
	})
	require.NoError(t, err)
	return lo.Map(enrollments.Items, func(item siteapi.EnrollmentResource, _ int) siteapi.EntityId { return item.ContactId })
}
