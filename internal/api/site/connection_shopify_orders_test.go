package site_test

import (
	"context"
	"database/sql"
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
	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/go-faster/jx"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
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
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) { exerciseStoreOrderRecoveryMode(t, mode) })
	}
}

func TestLiveOrderCreatesAContactWhoReceivesTransactionalEmail(t *testing.T) {
	fixture := &orderImportFixture{}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
		return fixture.reply(t, req)
	})})))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.AppURL = origin.HTTPS("app.example.com")
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
		}))
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := acme()
	account := authorizeOrderSubscription(t, owner, workspace)
	// test writes: subscribe to the delivery that will introduce the new purchaser.
	subscription, err := owner.SiteConnectionsPutTopicSubscription(ctx,
		&siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}},
		siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: workspace, ConnectionID: account.ID, TopicID: "orders"})
	require.NoError(t, err)
	require.Equal(t, siteapi.TopicSubscriptionStateActive, subscription.State)
	callback, err := url.Parse(fixture.webhooks.URI)
	require.NoError(t, err)
	require.NotEmpty(t, callback.Path)

	const email = "new-purchaser@example.com"
	occurredAt := time.Now().UTC().Format(time.RFC3339)
	// test writes: replay the live purchase for a new Contact through the signed callback.
	for range 2 {
		status := fixture.orders.post(t, env, callback.Path, "48", shopifyFixtureShop, "19.00", occurredAt, email, true)
		require.Equal(t, http.StatusOK, status)
		env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{})
	}
	preview, err := owner.SiteSegmentsPreview(ctx, &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"new-purchaser@example.com"}}]}`)),
		Channel: siteapi.NewOptBroadcastChannel(siteapi.BroadcastChannelEmail),
	}, siteapi.SiteSegmentsPreviewParams{WorkspaceID: workspace})
	require.NoError(t, err)
	assert.EqualValues(t, 1, preview.Count)
	require.True(t, preview.Recipients.Set)
	assert.Zero(t, preview.Recipients.Value)
	assert.Empty(t, env.CustomerMail.Messages())

	// test writes: a receipt to the purchaser is eligible in Transactional mode.
	_, err = env.ExternalScoped(t, apitokens.ScopeEmailsSend).EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateID:  testhelper.EID[externalapi.EntityID](fixtures.TemplateReviewHostsID),
		Destination: email,
		Variables:   externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`), "code": jx.Raw(`1`)}),
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	assert.Equal(t, []string{email}, testhelper.MailRecipients(env.CustomerMail.Messages()))
}

func authorizeOrderSubscription(t *testing.T, owner *siteapi.Client, workspace siteapi.EntityID) *siteapi.ConnectionResource {
	t.Helper()
	ctx := t.Context()
	// test writes: establish the OAuth state for the store whose events this test subscribes to.
	start, err := owner.SiteConnectionsCreateOAuthAttempt(ctx, &siteapi.SiteStartConnectionOAuthInput{
		ProviderID: "shopify", Name: "Purchase source", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"shop": shopifyFixtureShop}),
	}, siteapi.SiteConnectionsCreateOAuthAttemptParams{WorkspaceID: workspace})
	require.NoError(t, err)
	startURL, err := url.Parse(start.AuthorizationURL)
	require.NoError(t, err)
	// test writes: the OAuth flow creates the Connection on which this test activates and releases the paid order subscription.
	row, err := owner.SiteConnectionsCreateOAuthAttemptCompletion(ctx, &siteapi.SiteCompleteConnectionOAuthInput{
		CallbackQuery: testhelper.ShopifyCallback(t, shopifyFixtureShop, startURL.Query().Get("state")),
	}, siteapi.SiteConnectionsCreateOAuthAttemptCompletionParams{WorkspaceID: workspace})
	require.NoError(t, err)
	return row
}

func exerciseStoreOrderRecovery(t *testing.T) []auditaction.Action {
	t.Helper()
	return exerciseStoreOrderRecoveryMode(t, "embedded")
}

func exerciseStoreOrderRecoveryMode(t *testing.T, mode string) []auditaction.Action {
	t.Helper()
	webhooks := &testhelper.ShopifyWebhooks{}
	interruptRegistration := true
	clock := testhelper.NewClock(time.Now())
	var occurredAt, reconciliationPurchaseAt string
	orders := &shopifyOrders{}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
		response := httptest.NewRecorder()
		if req.URL.Path == "/admin/oauth/access_token" {
			_, writeErr := response.WriteString(`{"access_token":"fixture-access","refresh_token":"fixture-refresh","expires_in":3600,"refresh_token_expires_in":7200,"scope":"read_orders,read_customers"}`)
			assert.NoError(t, writeErr)
			return response.Result(), nil
		}
		var operation struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		assert.NoError(t, json.NewDecoder(req.Body).Decode(&operation))
		assert.Equal(t, "fixture-access", req.Header.Get("X-Shopify-Access-Token"))
		switch {
		case strings.Contains(operation.Query, "query Order("):
			id, _ := operation.Variables["id"].(string)
			assert.NoError(t, orders.reply(response, id))
		case strings.Contains(operation.Query, "currentAppInstallation"):
			return storeAccessScopeResponse(response)
		case strings.Contains(operation.Query, "query Orders"):
			assert.Contains(t, operation.Variables["filter"], "updated_at:>=")
			_, _ = fmt.Fprintf(response, `{"data":{"orders":{"nodes":[%s,%s],"pageInfo":{"hasNextPage":false}}}}`,
				shopifyOrderNode("42", occurredAt, occurredAt, fixtures.ContactCappedDanEmail, "19.00"),
				shopifyOrderNode("44", reconciliationPurchaseAt, reconciliationPurchaseAt, fixtures.ContactCappedDanEmail, "8.00"))
		default:
			handled, replyErr := webhooks.Reply(response, operation.Query, operation.Variables)
			assert.True(t, handled, "unexpected call %s", operation.Query)
			assert.NoError(t, replyErr)
			if interruptRegistration && strings.Contains(operation.Query, "webhookSubscriptionCreate") {
				interruptRegistration = false
				return nil, errors.New("provider response lost after creating the subscription")
			}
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

	row := authorizeOrderSubscription(t, owner, workspace)
	params := siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: workspace, ConnectionID: row.ID, TopicID: "orders"}
	activate := &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}}
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	// test writes: a Connection in another Workspace cannot subscribe to order deliveries.
	_, err := jane.SiteConnectionsPutTopicSubscription(ctx, activate,
		siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), ConnectionID: row.ID, TopicID: "orders"})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	// test writes: Shopify creates the subscription but the response is lost before the Connection can confirm it.
	failed, err := owner.SiteConnectionsPutTopicSubscription(ctx, activate, params)
	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateFailed, failed.State)
	assert.True(t, failed.DesiredActive)
	assert.False(t, failed.Active)
	dependencyParams := siteapi.SiteConnectionsDependenciesParams{WorkspaceID: workspace, ConnectionID: row.ID}
	require.NotEmpty(t, webhooks.URI)
	assertPendingSubscription(t, owner, dependencyParams)
	// test writes: retry the activation and all test requests below drive its financial acceptance.
	subscription, err := owner.SiteConnectionsPutTopicSubscription(ctx, activate, params)
	require.NoError(t, err)
	require.Equal(t, siteapi.TopicSubscriptionStateActive, subscription.State)
	callback, err := url.Parse(webhooks.URI)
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
		return orders.post(t, env, callback.Path, orderID, shop, total, at, fixtures.ContactCappedDanEmail, authentic)
	}
	assert.Equal(t, http.StatusForbidden, post("42", shopifyFixtureShop, "19.00", false))
	assert.Equal(t, http.StatusForbidden, post("42", "other.myshopify.com", "19.00", true))
	assert.Equal(t, http.StatusOK, post("42", shopifyFixtureShop, "19.00", true))
	assert.Equal(t, http.StatusOK, post("42", shopifyFixtureShop, "19.00", true))
	// An order is read when its delivery is processed, so the first is processed before the order changes.
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	// An order keeps the currency it was paid in: a report in another one is a Conflict a Member settles.
	orders.currency = "EUR"
	assert.Equal(t, http.StatusOK, post("42", shopifyFixtureShop, "50.00", true))
	orders.currency = ""
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	enrolled := shopifyEnrollments(t, owner, workspace)
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.ContactCappedDanID)}, enrolled)
	got := revenueOf(t, owner, workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.EqualValues(t, "19.00", got.Current.Total)
	assert.EqualValues(t, 1, got.Current.Orders)

	historyParams := siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: workspace, ConnectionID: row.ID}
	assertStoreOrderHistory(t, owner, jane, historyParams)
	acknowledgeStoreOrderConflict(t, owner, jane, member, historyParams)

	// test writes: an interruption after inserting effect jobs must roll the fact and jobs back.
	assert.Equal(t, http.StatusOK, post("45", shopifyFixtureShop, "10.00", true))
	exerciseStoreOrderReplay(t, env, owner, historyParams)

	// test writes: a delivery that fails again is discarded, and the order it carried is never applied.
	assert.Equal(t, http.StatusOK, post("46", shopifyFixtureShop, "7.00", true))
	assertFailedStoreOrderDiscarded(t, env, owner, jane, member, historyParams)

	// test writes: reconciliation records a recent purchase before its webhook can be processed.
	clock.Advance(time.Hour + time.Minute)
	reconciliationPurchaseAt = clock.Now().UTC().Format(time.RFC3339)
	clock.Advance(5 * time.Minute)
	assert.Equal(t, http.StatusOK, post("42", shopifyFixtureShop, "19.00", true))
	env.ReconcileStreams(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	assert.Equal(t, http.StatusOK, post("44", shopifyFixtureShop, "8.00", true))
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	got = revenueOf(t, owner, workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.EqualValues(t, "37.00", got.Current.Total)
	assert.EqualValues(t, 3, got.Current.Orders)
	afterRecovery := shopifyEnrollments(t, owner, workspace)
	assert.Equal(t, append(enrolled, enrolled...), afterRecovery)

	assertSettledStoreOrdersEndAfterThirtyDays(t, env, owner, clock, orders, post, historyParams)

	assertAuthoritativeForwardedFeed(t, env, owner, workspace, post)

	// test writes: releasing removes the provider subscription and closes its callback.
	subscription, err = owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Parameters: siteapi.ConnectionSettings{}}, params)
	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateInactive, subscription.State)
	assert.Empty(t, webhooks.URI)
	dependencies, err := owner.SiteConnectionsDependencies(ctx, dependencyParams)
	require.NoError(t, err)
	assert.False(t, dependencies.TopicSubscriptions)
	assert.Equal(t, http.StatusNotFound, post("42", shopifyFixtureShop, "19.00", true))
	return assertStoreOrderRetryAudit(t, env)
}

// assertStoreOrderRetryAudit asserts the Audit entries of the recovery of Business event deliveries, each
// written once, and returns their actions for the test that lists every explicit Audit action.
func assertStoreOrderRetryAudit(t *testing.T, env *testhelper.TestEnv) []auditaction.Action {
	t.Helper()
	recovery := []auditaction.Action{auditaction.ConnectionBusinessEventDeliveryAcknowledge, auditaction.ConnectionBusinessEventDeliveryRetry, auditaction.ConnectionBusinessEventDeliveryDiscard}
	written := lo.Map(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(entry *events.AuditEntry, _ int) auditaction.Action { return entry.Action })
	actions := lo.Intersect(written, recovery)
	assert.ElementsMatch(t, recovery, actions)
	return actions
}

func assertStoreOrderHistory(t *testing.T, owner, other *siteapi.Client, historyParams siteapi.SiteConnectionsListBusinessEventDeliveriesParams) {
	t.Helper()
	ctx := t.Context()
	history, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, historyParams)
	require.NoError(t, err)
	require.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeConflict, siteapi.BusinessEventDeliveryOutcomeApplied}, deliveryOutcomes(history))
	assert.Equal(t, "notification_reference", history.Items[0].Kind)
	assert.Equal(t, int32(2), history.TotalItems, "the total is counted for this Connection")
	assert.Equal(t, int32(1), history.TotalPages)
	firstParams := historyParams
	firstParams.PageSize = siteapi.NewOptInt32(1)
	first, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, firstParams)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{history.Items[0].ID}, businessEventDeliveryIDs(first), "newest first")
	assert.Equal(t, int32(2), first.TotalItems)
	assert.Equal(t, int32(2), first.TotalPages)
	olderParams := firstParams
	olderParams.Page = siteapi.NewOptInt32(2)
	older, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, olderParams)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{history.Items[1].ID}, businessEventDeliveryIDs(older))
	assert.Equal(t, int32(2), older.TotalItems)
	pastParams := firstParams
	pastParams.Page = siteapi.NewOptInt32(3)
	past, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, pastParams)
	require.NoError(t, err)
	assert.Empty(t, past.Items, "a page past the end is empty")
	assert.Equal(t, int32(2), past.TotalItems, "and carries the total")
	_, err = other.SiteConnectionsListBusinessEventDeliveries(ctx, siteapi.SiteConnectionsListBusinessEventDeliveriesParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), ConnectionID: historyParams.ConnectionID,
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	encoded, err := json.Marshal(history)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), fixtures.ContactCappedDanEmail)
	assert.NotContains(t, string(encoded), shopifyFixtureSecret)
}

func businessEventDeliveryIDs(history *siteapi.SiteConnectionsListBusinessEventDeliveriesOK) []siteapi.EntityID {
	return lo.Map(history.Items, func(item siteapi.BusinessEventDelivery, _ int) siteapi.EntityID { return item.ID })
}

func deliveryOutcomes(history *siteapi.SiteConnectionsListBusinessEventDeliveriesOK) []siteapi.BusinessEventDeliveryOutcome {
	return lo.Map(history.Items, func(item siteapi.BusinessEventDelivery, _ int) siteapi.BusinessEventDeliveryOutcome {
		return item.Outcome
	})
}

func exerciseStoreOrderReplay(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client, historyParams siteapi.SiteConnectionsListBusinessEventDeliveriesParams) {
	t.Helper()
	ctx := t.Context()
	exhaustDeliveryProcessing(t, env)
	history, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, historyParams)
	require.NoError(t, err)
	require.Equal(t, []siteapi.BusinessEventDeliveryOutcome{
		siteapi.BusinessEventDeliveryOutcomeFailed, siteapi.BusinessEventDeliveryOutcomeConflict, siteapi.BusinessEventDeliveryOutcomeApplied,
	}, deliveryOutcomes(history))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	got := revenueOf(t, owner, historyParams.WorkspaceID, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.EqualValues(t, "19.00", got.Current.Total)

	retry := siteapi.SiteConnectionsRetryBusinessEventDeliveryParams{WorkspaceID: historyParams.WorkspaceID, BusinessEventDeliveryID: history.Items[0].ID}
	// test writes: a retry requeues the failed delivery.
	require.NoError(t, owner.SiteConnectionsRetryBusinessEventDelivery(ctx, retry))
	// test writes: the same request while the delivery is pending is refused, so only one retry is queued.
	testhelper.SiteRefusal(t, owner.SiteConnectionsRetryBusinessEventDelivery(ctx, retry), http.StatusConflict)
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	// test writes: retrying a delivery that is not failed is refused and leaves the accepted fact alone.
	testhelper.SiteRefusal(t, owner.SiteConnectionsRetryBusinessEventDelivery(ctx, retry), http.StatusConflict)
	env.RetryJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	got = revenueOf(t, owner, historyParams.WorkspaceID, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.EqualValues(t, "29.00", got.Current.Total)
}

// exhaustDeliveryProcessing fails every attempt to process the queued deliveries, so each ends Failed.
func exhaustDeliveryProcessing(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	queue := testhelper.RiverClientOn(t, env.SQLDB)
	env.Bus.UseJobs(failStoreOrderEffects{JobQueue: queue})
	for attempt := range 5 {
		env.TryPerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
		if attempt < 4 {
			env.RetryJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
		}
	}
	env.Bus.UseJobs(queue)
}

func assertFailedStoreOrderDiscarded(t *testing.T, env *testhelper.TestEnv, owner, other, member *siteapi.Client, historyParams siteapi.SiteConnectionsListBusinessEventDeliveriesParams) {
	t.Helper()
	exhaustDeliveryProcessing(t, env)
	assertShopifyAttention(t, owner, historyParams.WorkspaceID, 1, "a failed delivery needs attention")
	discardFailedStoreOrder(t, env, owner, other, member, historyParams)
	assertShopifyAttention(t, owner, historyParams.WorkspaceID, 0, "a discarded delivery no longer does")
	got := revenueOf(t, owner, historyParams.WorkspaceID, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.EqualValues(t, "29.00", got.Current.Total)
}

// assertShopifyAttention asserts how many Shopify stores the Data sources page says need attention.
func assertShopifyAttention(t *testing.T, owner *siteapi.Client, workspace siteapi.EntityID, want int32, msg string) {
	t.Helper()
	row := shopifyDataSource(t, owner, workspace)
	assert.Equal(t, want, row.AttentionCount, msg)
}

// shopifyDataSource is the row the Data sources page shows for the Shopify stores.
func shopifyDataSource(t *testing.T, owner *siteapi.Client, workspace siteapi.EntityID) siteapi.SiteDataSourceSummary {
	t.Helper()
	rows, err := owner.SiteDataSourcesList(t.Context(), siteapi.SiteDataSourcesListParams{WorkspaceID: workspace})
	require.NoError(t, err)
	row, found := lo.Find(rows, func(row siteapi.SiteDataSourceSummary) bool { return row.ProviderID == "shopify" })
	require.True(t, found, "Shopify missing from Data sources")
	return row
}

func acknowledgeStoreOrderConflict(t *testing.T, owner, other, member *siteapi.Client, historyParams siteapi.SiteConnectionsListBusinessEventDeliveriesParams) {
	t.Helper()
	ctx := t.Context()
	assertShopifyAttention(t, owner, historyParams.WorkspaceID, 1, "an unacknowledged Conflict needs attention")
	history, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, historyParams)
	require.NoError(t, err)
	conflict, found := lo.Find(history.Items, func(item siteapi.BusinessEventDelivery) bool {
		return item.Outcome == siteapi.BusinessEventDeliveryOutcomeConflict
	})
	require.True(t, found)
	assert.False(t, conflict.AcknowledgedAt.IsSet())
	params := siteapi.SiteConnectionsAcknowledgeBusinessEventDeliveryParams{WorkspaceID: historyParams.WorkspaceID, BusinessEventDeliveryID: conflict.ID}
	// test writes: a member of another Workspace cannot settle this store's deliveries.
	testhelper.SiteRefusal(t, other.SiteConnectionsAcknowledgeBusinessEventDelivery(ctx, siteapi.SiteConnectionsAcknowledgeBusinessEventDeliveryParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), BusinessEventDeliveryID: params.BusinessEventDeliveryID,
	}), http.StatusNotFound)
	// test writes: a member without the right to manage Integrations cannot acknowledge a Conflict.
	testhelper.SiteRefusal(t, member.SiteConnectionsAcknowledgeBusinessEventDelivery(ctx, siteapi.SiteConnectionsAcknowledgeBusinessEventDeliveryParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), BusinessEventDeliveryID: params.BusinessEventDeliveryID,
	}), http.StatusForbidden)
	// test writes: acknowledging twice keeps one acknowledgement.
	require.NoError(t, owner.SiteConnectionsAcknowledgeBusinessEventDelivery(ctx, params))
	// test writes: the second acknowledgement of the same Conflict changes nothing.
	require.NoError(t, owner.SiteConnectionsAcknowledgeBusinessEventDelivery(ctx, params))
	history, err = owner.SiteConnectionsListBusinessEventDeliveries(ctx, historyParams)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeConflict, siteapi.BusinessEventDeliveryOutcomeApplied}, deliveryOutcomes(history))
	assert.True(t, history.Items[0].AcknowledgedAt.IsSet())
	assert.Equal(t, siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.CappedOwnerID)), history.Items[0].AcknowledgedBy, "the Conflict records who acknowledged it")
	assertShopifyAttention(t, owner, historyParams.WorkspaceID, 0, "an acknowledged Conflict no longer does")
}

func discardFailedStoreOrder(t *testing.T, env *testhelper.TestEnv, owner, other, member *siteapi.Client, historyParams siteapi.SiteConnectionsListBusinessEventDeliveriesParams) {
	t.Helper()
	ctx := t.Context()
	history, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, historyParams)
	require.NoError(t, err)
	require.Equal(t, siteapi.BusinessEventDeliveryOutcomeFailed, history.Items[0].Outcome)
	params := siteapi.SiteConnectionsDiscardBusinessEventDeliveryParams{WorkspaceID: historyParams.WorkspaceID, BusinessEventDeliveryID: history.Items[0].ID}
	// test writes: a member of another Workspace cannot discard this store's deliveries.
	testhelper.SiteRefusal(t, other.SiteConnectionsDiscardBusinessEventDelivery(ctx, siteapi.SiteConnectionsDiscardBusinessEventDeliveryParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), BusinessEventDeliveryID: params.BusinessEventDeliveryID,
	}), http.StatusNotFound)
	// test writes: a member without the right to manage Integrations cannot discard a delivery.
	testhelper.SiteRefusal(t, member.SiteConnectionsDiscardBusinessEventDelivery(ctx, siteapi.SiteConnectionsDiscardBusinessEventDeliveryParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), BusinessEventDeliveryID: params.BusinessEventDeliveryID,
	}), http.StatusForbidden)
	// test writes: discarding twice settles it once.
	require.NoError(t, owner.SiteConnectionsDiscardBusinessEventDelivery(ctx, params))
	// test writes: the second discard of the same delivery changes nothing.
	require.NoError(t, owner.SiteConnectionsDiscardBusinessEventDelivery(ctx, params))
	history, err = owner.SiteConnectionsListBusinessEventDeliveries(ctx, historyParams)
	require.NoError(t, err)
	assert.Equal(t, siteapi.BusinessEventDeliveryOutcomeDiscarded, history.Items[0].Outcome)
	// test writes: a discarded delivery cannot be retried back into an Order.
	testhelper.SiteRefusal(t, owner.SiteConnectionsRetryBusinessEventDelivery(ctx, siteapi.SiteConnectionsRetryBusinessEventDeliveryParams(params)), http.StatusConflict)
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	history, err = owner.SiteConnectionsListBusinessEventDeliveries(ctx, historyParams)
	require.NoError(t, err)
	assert.Equal(t, siteapi.BusinessEventDeliveryOutcomeDiscarded, history.Items[0].Outcome)
	actions := lo.Map(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(entry *events.AuditEntry, _ int) auditaction.Action { return entry.Action })
	assert.Equal(t, 1, lo.Count(actions, auditaction.ConnectionBusinessEventDeliveryAcknowledge), "the acknowledgement is audited once")
	assert.Equal(t, 1, lo.Count(actions, auditaction.ConnectionBusinessEventDeliveryDiscard), "the discard is audited once")
}

func assertPendingSubscription(t *testing.T, owner *siteapi.Client, dependencyParams siteapi.SiteConnectionsDependenciesParams) {
	t.Helper()
	ctx := t.Context()
	dependencies, err := owner.SiteConnectionsDependencies(ctx, dependencyParams)
	require.NoError(t, err)
	assert.True(t, dependencies.TopicSubscriptions)
	assert.Equal(t, siteapi.NewNilConnectionDeleteBlocker(siteapi.ConnectionDeleteBlockerTopicSubscriptions), dependencies.DeleteBlockedBy)
	assert.Empty(t, dependencies.Senders)
	deleteParams := siteapi.SiteConnectionsDeleteParams(dependencyParams)
	// test writes: an incomplete registration must block deletion until released.
	testhelper.SiteRefusal(t, owner.SiteConnectionsDelete(ctx, deleteParams), http.StatusConflict)
}

func shopifyEnrollments(t *testing.T, owner *siteapi.Client, workspace siteapi.EntityID) []siteapi.EntityID {
	t.Helper()
	enrollments, err := owner.SiteEnrollmentsList(t.Context(), siteapi.SiteEnrollmentsListParams{
		WorkspaceID: workspace, AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationCappedShopifyOrdersID),
	})
	require.NoError(t, err)
	return lo.Map(enrollments.Items, func(item siteapi.EnrollmentResource, _ int) siteapi.EntityID { return item.ContactID })
}

// assertSettledStoreOrdersEndAfterThirtyDays asserts the daily sweep (ADR 0324): applied, discarded and acknowledged
// deliveries go 30 days after they settled, a younger one, a failed one and an unacknowledged Conflict stay, and the
// Data sources page keeps its failed state and last delivery.
func assertSettledStoreOrdersEndAfterThirtyDays(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client, clock *testhelper.Clock,
	orders *shopifyOrders, post func(orderID, shop, total string, authentic bool) int, historyParams siteapi.SiteConnectionsListBusinessEventDeliveriesParams) {
	t.Helper()
	ctx := t.Context()
	// test writes: a second Conflict and a delivery that fails stay unsettled for as long as it takes.
	orders.currency = "EUR"
	assert.Equal(t, http.StatusOK, post("42", shopifyFixtureShop, "60.00", true))
	orders.currency = ""
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	assert.Equal(t, http.StatusOK, post("47", shopifyFixtureShop, "3.00", true))
	exhaustDeliveryProcessing(t, env)
	assertShopifyAttention(t, owner, historyParams.WorkspaceID, 1, "a failed delivery and an unacknowledged Conflict")

	history, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, historyParams)
	require.NoError(t, err)
	kept := lo.Map(history.Items, func(item siteapi.BusinessEventDelivery, _ int) siteapi.EntityID { return item.ID })
	require.Equal(t, siteapi.BusinessEventDeliveryOutcomeFailed, history.Items[0].Outcome)
	require.Equal(t, siteapi.BusinessEventDeliveryOutcomeConflict, history.Items[1].Outcome)
	before := shopifyLastDelivery(t, owner, historyParams.WorkspaceID)
	sweep := func() {
		env.EnqueueJob(t, jobs.PruneBusinessEventDeliveriesArgs{})
		env.PerformEnqueuedJobs(t, jobs.PruneBusinessEventDeliveriesArgs{})
	}
	// The outcome each delivery shows says whether it settled; the row records when.
	settledByOutcome := map[int64]bool{}
	for i := range history.Items {
		item := &history.Items[i]
		settledByOutcome[testhelper.Key(item.ID)] = item.Outcome == siteapi.BusinessEventDeliveryOutcomeApplied ||
			item.Outcome == siteapi.BusinessEventDeliveryOutcomeDiscarded ||
			(item.Outcome == siteapi.BusinessEventDeliveryOutcomeConflict && item.AcknowledgedAt.IsSet())
	}
	assert.Subset(t, deliveryOutcomes(history), []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeApplied,
		siteapi.BusinessEventDeliveryOutcomeDiscarded, siteapi.BusinessEventDeliveryOutcomeFailed, siteapi.BusinessEventDeliveryOutcomeConflict})
	assert.True(t, lo.SomeBy(history.Items, func(item siteapi.BusinessEventDelivery) bool { return item.AcknowledgedAt.IsSet() }),
		"the flow holds an acknowledged Conflict beside the unacknowledged one")
	rows, err := env.Unscoped.BusinessEventDelivery.Query().Where(businesseventdelivery.IDIn(lo.Keys(settledByOutcome)...)).All(ctx)
	require.NoError(t, err)
	settledByRow := lo.SliceToMap(rows, func(row *ent.BusinessEventDelivery) (int64, bool) { return row.ID, row.SettledAt != nil })
	assert.Equal(t, settledByOutcome, settledByRow, "a delivery records when it settled exactly when it has")

	// The rest of the flow runs on the day it began: the sweep runs on days after it.
	defer clock.Set(clock.Now())
	// test writes: 29 days after they settled the deliveries all stay.
	clock.Advance(29 * 24 * time.Hour)
	sweep()
	history, err = owner.SiteConnectionsListBusinessEventDeliveries(ctx, historyParams)
	require.NoError(t, err)
	younger := lo.Map(history.Items, func(item siteapi.BusinessEventDelivery, _ int) siteapi.EntityID { return item.ID })
	assert.Equal(t, kept, younger)
	// test writes: a settled delivery written again keeps the moment it settled, and the sweep reads that moment.
	_, err = env.Unscoped.BusinessEventDelivery.Update().Where(businesseventdelivery.ConnectionID(testhelper.Key(historyParams.ConnectionID)),
		businesseventdelivery.SettledAtNotNil()).SetUpdatedAt(clock.Now()).Save(ctx)
	require.NoError(t, err)

	// test writes: 31 days after, the settled ones are gone; the failed one and the unacknowledged Conflict stay.
	clock.Advance(2 * 24 * time.Hour)
	sweep()
	history, err = owner.SiteConnectionsListBusinessEventDeliveries(ctx, historyParams)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeFailed, siteapi.BusinessEventDeliveryOutcomeConflict}, deliveryOutcomes(history))
	assert.False(t, history.Items[1].AcknowledgedAt.IsSet(), "the Conflict left is the one nobody acknowledged")
	assertShopifyAttention(t, owner, historyParams.WorkspaceID, 1, "the same failed state as before the sweep")
	after := shopifyLastDelivery(t, owner, historyParams.WorkspaceID)
	assert.Equal(t, before, after, "the last delivery is the failed one, still kept")
}

// shopifyLastDelivery is the last activity the Data sources page shows for the Shopify stores.
func shopifyLastDelivery(t *testing.T, owner *siteapi.Client, workspace siteapi.EntityID) time.Time {
	t.Helper()
	return time.Time(shopifyDataSource(t, owner, workspace).LastActivityAt.Value)
}

func assertAuthoritativeForwardedFeed(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client, workspace siteapi.EntityID, post func(string, string, string, bool) int) {
	t.Helper()
	ctx := t.Context()
	// test writes: an authoritative forwarded feed prevents unrelated direct purchases from enrolling a Contact.
	_, err := owner.SiteWorkspacesUpdateRevenueSettings(ctx, &siteapi.SiteUpdateRevenueSettingsInput{
		AuthoritativeOrderFeeds: []siteapi.SiteOrderFeedRuleInput{{
			System: "shopify", Store: shopifyFixtureShop, Feed: siteapi.OrderFeedForwarded,
		}},
	}, siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: workspace})
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, post("43", shopifyFixtureShop, "12.00", true))
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	got := revenueOf(t, owner, workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	assert.EqualValues(t, "37.00", got.Current.Total)
}
