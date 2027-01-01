package site_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	entsql "entgo.io/ent/dialect/sql"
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
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/connectioncallback"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
	"github.com/getsphericon/sphericon/internal/vocabulary/topicstate"
)

type failStoreOrderEffects struct{ events.JobQueue }

func (q failStoreOrderEffects) InsertManyTx(ctx context.Context, tx *sql.Tx, params []river.InsertManyParams) ([]*rivertype.JobInsertResult, error) {
	_, err := q.JobQueue.InsertManyTx(ctx, tx, params)
	if err != nil {
		return nil, err
	}
	return nil, errors.New("fixture failure after inserting the order's effects")
}

// storeRow is a store of the fixtures.
type storeRow struct {
	workspace, account int64
	owner, shop        string
	// callback is where the store of an active subscription posts to.
	callback string
}

// callbackOf is where the fixtures have the store of the account post to.
func callbackOf(account int64) string {
	return paths.ConnectionHookEndpoint.Link("omik_test_connection" + testhelper.ID(account)).On(origin.HTTPS("app.example.com"))
}

func storefront(account int64, shop, callback string) storeRow {
	return storeRow{fixtures.StorefrontID, account, fixtures.StorefrontOwnerEmail, shop + ".myshopify.com", callback}
}

var (
	unsubscribedStore = storefront(fixtures.ConnectionStorefrontNewID, "storefront-new", "")
	halfStore         = storefront(fixtures.ConnectionStorefrontHalfID, "storefront-half", callbackOf(fixtures.ConnectionStorefrontHalfID))
	listeningStore    = storefront(fixtures.ConnectionStorefrontID, "storefront", callbackOf(fixtures.ConnectionStorefrontID))
	pausedStore       = storefront(fixtures.ConnectionStorefrontPausedID, "storefront-paused", callbackOf(fixtures.ConnectionStorefrontPausedID))
	forwardedStore    = storeRow{fixtures.ForwarderID, fixtures.ConnectionForwarderID, fixtures.ForwarderOwnerEmail, "forwarder.myshopify.com", callbackOf(fixtures.ConnectionForwarderID)}
	settledStore      = storeRow{fixtures.SettledID, fixtures.ConnectionSettledID, fixtures.SettledOwnerEmail, "settled.myshopify.com", callbackOf(fixtures.ConnectionSettledID)}
)

// liveStore is a connected store whose paid orders come by its webhooks.
type liveStore struct {
	storeRow

	env      *testhelper.TestEnv
	clock    *testhelper.Clock
	webhooks *testhelper.ShopifyWebhooks
	orders   *shopifyOrders
	// soldAt is when the orders of the store were paid.
	soldAt time.Time
	// changed are the orders the store lists as changed.
	changed []string
	// loseAnswer loses the answer to the next subscription the store creates.
	loseAnswer bool
}

// newLiveStore runs the app and the service of the store.
func newLiveStore(t *testing.T, mode string, row storeRow) *liveStore {
	t.Helper()
	s := &liveStore{
		webhooks: &testhelper.ShopifyWebhooks{}, orders: &shopifyOrders{}, storeRow: row,
		// Sold and listed at whole seconds, as the store writes its times.
		clock: testhelper.NewClock(time.Now().Truncate(time.Second)),
	}
	s.soldAt = s.clock.Now()
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
		return s.reply(t, req)
	})})))
	var executor providerexec.Executor = registry
	if mode == "grpc" {
		executor = integrationstest.Remote(t, registry)
	}
	s.env = testhelper.Setup(t, testhelper.WithProviderExecutor(executor), testhelper.WithClock(s.clock.Now),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.AppURL = origin.HTTPS("app.example.com")
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
		}))
	for _, topic := range lo.Ternary(row.callback == "", nil, []string{"ORDERS_PAID", "ORDERS_UPDATED"}) {
		handled, err := s.webhooks.Reply(httptest.NewRecorder(), "webhookSubscriptionCreate",
			map[string]any{"topic": topic, "subscription": map[string]any{"uri": row.callback}})
		require.NoError(t, err)
		require.True(t, handled)
	}
	return s
}

func (s *liveStore) reply(t *testing.T, req *http.Request) (*http.Response, error) {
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
	assert.Equal(t, "fixture-access", req.Header.Get("X-Shopify-Access-Token"))
	switch {
	case strings.Contains(operation.Query, "query Order("):
		id, _ := operation.Variables["id"].(string)
		err := s.orders.reply(response, id)
		return response.Result(), err
	case strings.Contains(operation.Query, "currentAppInstallation"):
		return storeAccessScopeResponse(response)
	case strings.Contains(operation.Query, "query Orders"):
		// The reconciliation reads every subscribed store of the Instance.
		assert.Contains(t, operation.Variables["filter"], "updated_at:>='")
		assert.Contains(t, operation.Variables["filter"], "updated_at:<'")
		listed := []json.RawMessage{}
		if req.URL.Host == s.shop {
			listed = lo.Map(s.changed, func(order string, _ int) json.RawMessage { return json.RawMessage(order) })
		}
		_, err := response.WriteString(testhelper.Document(t, map[string]any{"data": map[string]any{
			"orders": map[string]any{"nodes": listed, "pageInfo": map[string]any{"hasNextPage": false}},
		}}))
		return response.Result(), err
	}
	handled, err := s.webhooks.Reply(response, operation.Query, operation.Variables)
	assert.True(t, handled, "unexpected call %s", operation.Query)
	if s.loseAnswer && strings.Contains(operation.Query, "webhookSubscriptionCreate") {
		s.loseAnswer = false
		return nil, errors.New("provider response lost after creating the subscription")
	}
	return response.Result(), err
}

func (s *liveStore) scope() *ent.Scoped { return s.env.DB.Scoped(s.workspace) }

// byOwner is the Workspace as its owner acts in it.
func (s *liveStore) byOwner() *ent.Scoped {
	owner := s.workspace // the owner of a Workspace of these tests has its key
	return s.env.Bus.Act(s.scope(), events.Actor{Kind: events.ActorUser, ID: testhelper.ID(owner)})
}

func (s *liveStore) deliveries() *businesseventdeliveries.Module {
	return testhelper.Module[*businesseventdeliveries.Module](s.env)
}

// release ends the store's subscription.
func (s *liveStore) release(t *testing.T) {
	t.Helper()
	// test writes: a sequence under test, the subscription that ends after its store was heard.
	_, err := testhelper.Module[*connections.Module](s.env).SetTopicSubscription(t.Context(), s.scope(), s.account,
		connections.TopicSubscriptionChange{TopicID: "orders", Active: false, Parameters: map[string]string{}, Origin: origin.HTTPS("app.example.com")})
	require.NoError(t, err)
}

// path is where the store posts to.
func (s *liveStore) path(t *testing.T) string {
	t.Helper()
	address, err := url.Parse(s.callback)
	require.NoError(t, err)
	return address.Path
}

// listed is a paid order as the store lists it among the changed ones.
func (s *liveStore) listed(t *testing.T, id, total, email string) string {
	t.Helper()
	at := s.soldAt.UTC().Format(time.RFC3339)
	return shopifyOrderNode(t, id, at, at, email, total)
}

// sells has the store sell the order in the currency and tell of it, which leaves a delivery to process. Another
// total is another change of the order, and another delivery.
func (s *liveStore) sells(t *testing.T, id, total, currency, email string) {
	t.Helper()
	amount, err := time.ParseDuration(strings.TrimSuffix(total, ".00") + "s")
	require.NoError(t, err)
	at, updatedAt := s.soldAt.UTC().Format(time.RFC3339), s.soldAt.UTC().Add(amount).Format(time.RFC3339)
	s.orders.mu.Lock()
	s.orders.nodes = lo.Assign(s.orders.nodes, map[string]string{
		"gid://shopify/Order/" + id: strings.ReplaceAll(shopifyOrderNode(t, id, at, updatedAt, email, total), "USD", currency),
	})
	s.orders.mu.Unlock()
	request := integrationstest.ShopifyPaidOrder(t.Context(), s.path(t), shopifyFixtureSecret, s.shop, id, updatedAt)
	body, err := io.ReadAll(request.Body)
	require.NoError(t, err)
	// test writes: a sequence under test, what the store tells of its orders.
	_, err = testhelper.Module[*connectioncallback.UseCase](s.env).Receive(t.Context(), inboundfacts.Callback{
		Key: path.Base(s.path(t)), URL: s.callback, Method: request.Method, Header: request.Header, Body: body,
	})
	require.NoError(t, err)
}

func (s *liveStore) work(t *testing.T) {
	t.Helper()
	s.env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
}

// applied is a purchase the store told of and the app recorded.
func (s *liveStore) applied(t *testing.T, id string) {
	t.Helper()
	s.sells(t, id, "19.00", "USD", fixtures.ContactStorefrontDanEmail)
	s.work(t)
}

// conflicting is a report of an applied order in another currency: an order keeps the currency it was paid in,
// so a Member settles it. An order is read when its delivery is processed, so the first is processed before.
func (s *liveStore) conflicting(t *testing.T, id string) {
	t.Helper()
	s.applied(t, id)
	s.sells(t, id, "50.00", "EUR", fixtures.ContactStorefrontDanEmail)
	s.work(t)
}

// failed is a purchase whose processing failed every time. It returns the delivery's key.
func (s *liveStore) failed(t *testing.T, id string) int64 {
	t.Helper()
	s.sells(t, id, "10.00", "USD", fixtures.ContactStorefrontDanEmail)
	exhaustDeliveryProcessing(t, s.env)
	return s.kept(t)[0].ID
}

// kept are the store's deliveries, newest first.
func (s *liveStore) kept(t *testing.T) []*ent.BusinessEventDelivery {
	t.Helper()
	rows, err := s.scope().BusinessEventDelivery().Query().Where(businesseventdelivery.ConnectionID(s.account)).
		Order(businesseventdelivery.ByID(entsql.OrderDesc())).All(t.Context())
	require.NoError(t, err)
	return rows
}

// states are the processing states of the store's deliveries, newest first.
func (s *liveStore) states(t *testing.T) []businesseventprocessing.State {
	t.Helper()
	return lo.Map(s.kept(t), func(row *ent.BusinessEventDelivery, _ int) businesseventprocessing.State { return row.ProcessingState })
}

func (s *liveStore) weekParams() siteapi.SiteAnalyticsRevenueParams {
	return siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(s.workspace), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}
}

func (s *liveStore) enrollmentParams() siteapi.SiteEnrollmentsListParams {
	return siteapi.SiteEnrollmentsListParams{WorkspaceID: eid(s.workspace), AutomationID: eid(fixtures.AutomationStorefrontPurchasesID)}
}

func enrolledContacts(page *siteapi.SiteEnrollmentsListOK) []siteapi.EntityID {
	return lo.Map(page.Items, func(item siteapi.EnrollmentResource, _ int) siteapi.EntityID { return item.ContactID })
}

func TestSiteConnectionsPutTopicSubscriptionOfAStore(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			s := newLiveStore(t, mode, unsubscribedStore)
			owner := s.env.SiteActor(t, s.owner)
			params := siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account), TopicID: "orders"}
			form := &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}}

			subscription, err := owner.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.TopicSubscriptionStateActive, subscription.State)
			assert.NotEmpty(t, s.webhooks.URI)
			stored := storedTopic(t, s.env, s.account, "orders")
			assert.Equal(t, topicstate.Active, stored.SubscriptionState)
			assert.True(t, stored.Active)
			assert.True(t, stored.DesiredActive)
		})
	}
}

// The store creates the subscription, but the answer is lost before the Connection can confirm it.
func TestSiteConnectionsPutTopicSubscriptionWhoseAnswerIsLost(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			s := newLiveStore(t, mode, unsubscribedStore)
			s.loseAnswer = true
			owner := s.env.SiteActor(t, s.owner)
			params := siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account), TopicID: "orders"}
			form := &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}}

			subscription, err := owner.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.TopicSubscriptionStateFailed, subscription.State)
			assert.True(t, subscription.DesiredActive)
			assert.False(t, subscription.Active)
			stored := storedTopic(t, s.env, s.account, "orders")
			assert.Equal(t, topicstate.Failed, stored.SubscriptionState)
			assert.False(t, stored.Active)
			assert.True(t, stored.DesiredActive)
		})
	}
}

func TestSiteConnectionsPutTopicSubscriptionCompletesALostOne(t *testing.T) {
	s := newLiveStore(t, "embedded", halfStore)
	owner := s.env.SiteActor(t, s.owner)
	params := siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account), TopicID: "orders"}
	form := &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}}

	subscription, err := owner.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, subscription.State)
	stored := storedTopic(t, s.env, s.account, "orders")
	assert.Equal(t, topicstate.Active, stored.SubscriptionState)
	assert.True(t, stored.Active)
	assert.True(t, stored.DesiredActive)
}

// Releasing removes the store's subscription.
func TestSiteConnectionsPutTopicSubscriptionReleasesTheStore(t *testing.T) {
	s := newLiveStore(t, "embedded", listeningStore)
	owner := s.env.SiteActor(t, s.owner)
	params := siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account), TopicID: "orders"}
	form := &siteapi.SiteTopicSubscriptionChange{Parameters: siteapi.ConnectionSettings{}}

	subscription, err := owner.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateInactive, subscription.State)
	assert.Empty(t, s.webhooks.URI)
	kept := s.env.Unscoped.ConnectionTopicSubscription.Query().Where(connectiontopicsubscription.ConnectionID(s.account)).AllX(t.Context())
	assert.Empty(t, kept)
}

func TestSiteConnectionsPutTopicSubscriptionRefusesAnotherWorkspacesStore(t *testing.T) {
	s := newLiveStore(t, "embedded", unsubscribedStore)
	jane := s.env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(s.account), TopicID: "orders"}
	form := &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}}

	_, err := jane.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	assert.Empty(t, s.webhooks.URI)
}

// A subscription blocks the deletion of its Connection until it is released, also one that was not confirmed.
func TestSiteConnectionsDependenciesNameTheSubscription(t *testing.T) {
	for name, tc := range map[string]struct {
		store   storeRow
		held    bool
		blocked siteapi.NilConnectionDeleteBlocker
	}{
		"not confirmed": {halfStore, true, siteapi.NewNilConnectionDeleteBlocker(siteapi.ConnectionDeleteBlockerTopicSubscriptions)},
		"none":          {unsubscribedStore, false, siteapi.NilConnectionDeleteBlocker{Null: true}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newLiveStore(t, "embedded", tc.store)
			owner := s.env.SiteActor(t, s.owner)
			params := siteapi.SiteConnectionsDependenciesParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account)}

			dependencies, err := owner.SiteConnectionsDependencies(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.held, dependencies.TopicSubscriptions)
			assert.Equal(t, tc.blocked, dependencies.DeleteBlockedBy)
			assert.Empty(t, dependencies.Senders)
		})
	}
}

func TestSiteConnectionsDeleteRefusesAStoreWithAnUnconfirmedSubscription(t *testing.T) {
	s := newLiveStore(t, "embedded", halfStore)
	owner := s.env.SiteActor(t, s.owner)
	params := siteapi.SiteConnectionsDeleteParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account)}

	err := owner.SiteConnectionsDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	kept := s.env.Unscoped.Connection.GetX(t.Context(), s.account)
	assert.Empty(t, kept.DiscardedAt)
}

// The store's webhook is taken when it is signed and names the store, and kept once however often it comes.
func TestAStoresWebhook(t *testing.T) {
	pending := []businesseventprocessing.State{businesseventprocessing.Pending}
	for name, tc := range map[string]struct {
		told      int
		shop      string
		authentic bool
		status    int
		kept      []businesseventprocessing.State
	}{
		"signed":            {0, listeningStore.shop, true, http.StatusOK, pending},
		"a redelivery":      {1, listeningStore.shop, true, http.StatusOK, pending},
		"signed by another": {0, listeningStore.shop, false, http.StatusForbidden, []businesseventprocessing.State{}},
		"of another store":  {0, "other.myshopify.com", true, http.StatusForbidden, []businesseventprocessing.State{}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newLiveStore(t, "embedded", listeningStore)
			for range tc.told {
				s.sells(t, "42", "19.00", "USD", fixtures.ContactStorefrontDanEmail)
			}

			status := s.orders.post(t, s.env, s.path(t), "42", tc.shop, "19.00", s.soldAt.UTC().Format(time.RFC3339), fixtures.ContactStorefrontDanEmail, tc.authentic)

			assert.Equal(t, tc.status, status)
			kept := s.states(t)
			assert.Equal(t, tc.kept, kept)
		})
	}
}

// Releasing the subscription closes its callback.
func TestAStoresWebhookIsRefusedAfterTheRelease(t *testing.T) {
	s := newLiveStore(t, "embedded", listeningStore)
	s.release(t)

	status := s.orders.post(t, s.env, s.path(t), "42", s.shop, "19.00", s.soldAt.UTC().Format(time.RFC3339), fixtures.ContactStorefrontDanEmail, true)

	assert.Equal(t, http.StatusNotFound, status)
}

// conflictedPurchase is a purchase told twice and then once more in another currency.
func conflictedPurchase(t *testing.T, s *liveStore) {
	t.Helper()
	s.sells(t, "42", "19.00", "USD", fixtures.ContactStorefrontDanEmail)
	s.conflicting(t, "42")
}

func TestAStoresPurchaseIsOneOrder(t *testing.T) {
	for name, tc := range map[string]struct {
		mode    string
		store   storeRow
		prepare func(t *testing.T, s *liveStore)
		total   siteapi.MoneyAmount
		orders  int32
	}{
		"told twice and in conflict": {"embedded", listeningStore, conflictedPurchase, "19.00", 1},
		"from the remote executor":   {"grpc", listeningStore, conflictedPurchase, "19.00", 1},
		// An interruption after the effect jobs were inserted rolls the fact and the jobs back.
		"not of a delivery that failed": {"embedded", listeningStore, func(t *testing.T, s *liveStore) { t.Helper(); s.failed(t, "45"); s.work(t) }, "0", 0},
		"of a delivery retried": {"embedded", listeningStore, func(t *testing.T, s *liveStore) {
			t.Helper()
			failed := s.failed(t, "45")
			// test writes: a sequence under test, the retry of a purchase whose processing failed.
			_, err := s.deliveries().RetryDelivery(t.Context(), s.byOwner(), failed)
			require.NoError(t, err)
			s.work(t)
			s.env.RetryJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
			s.work(t)
		}, "10.00", 1},
		"not of a delivery discarded": {"embedded", listeningStore, func(t *testing.T, s *liveStore) {
			t.Helper()
			failed := s.failed(t, "46")
			// test writes: a sequence under test, a purchase whose processing failed is dropped.
			err := s.deliveries().DiscardEvent(t.Context(), s.byOwner(), failed)
			require.NoError(t, err)
			s.work(t)
		}, "0", 0},
		// An authoritative forwarded feed leaves the store's direct purchases out.
		"not beside an authoritative forwarded feed":  {"embedded", forwardedStore, func(t *testing.T, s *liveStore) { t.Helper(); s.applied(t, "43") }, "0", 0},
		"of a purchase reconciled before its webhook": {"embedded", listeningStore, reconciledPurchase, "27.00", 2},
		"reconciled by the remote executor":           {"grpc", listeningStore, reconciledPurchase, "27.00", 2},
	} {
		t.Run(name, func(t *testing.T) {
			s := newLiveStore(t, tc.mode, tc.store)
			tc.prepare(t, s)
			owner := s.env.SiteActor(t, s.owner)

			revenue, err := owner.SiteAnalyticsRevenue(t.Context(), s.weekParams())

			require.NoError(t, err)
			assert.Equal(t, tc.total, revenue.Current.Total)
			assert.Equal(t, tc.orders, revenue.Current.Orders)
		})
	}
}

// reconciledPurchase is a recorded purchase, and a recent one that the reconciliation finds before its webhook.
func reconciledPurchase(t *testing.T, s *liveStore) {
	t.Helper()
	s.applied(t, "42")
	first := s.listed(t, "42", "19.00", fixtures.ContactStorefrontDanEmail)
	s.clock.Advance(time.Hour + time.Minute)
	s.soldAt = s.clock.Now()
	s.changed = []string{first, s.listed(t, "44", "8.00", fixtures.ContactStorefrontDanEmail)}
	s.clock.Advance(5 * time.Minute)
	s.env.ReconcileStreams(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	s.sells(t, "44", "8.00", "USD", fixtures.ContactStorefrontDanEmail)
	s.work(t)
}

func TestAStoresPurchaseEnrollsItsBuyerOnce(t *testing.T) {
	dan := eid(fixtures.ContactStorefrontDanID)
	for name, tc := range map[string]struct {
		prepare  func(t *testing.T, s *liveStore)
		enrolled []siteapi.EntityID
	}{
		"told twice and in conflict":                 {conflictedPurchase, []siteapi.EntityID{dan}},
		"each purchase, reconciled and by a webhook": {reconciledPurchase, []siteapi.EntityID{dan, dan}},
	} {
		t.Run(name, func(t *testing.T) {
			s := newLiveStore(t, "embedded", listeningStore)
			tc.prepare(t, s)
			owner := s.env.SiteActor(t, s.owner)

			enrollments, err := owner.SiteEnrollmentsList(t.Context(), s.enrollmentParams())

			require.NoError(t, err)
			assert.Equal(t, tc.enrolled, enrolledContacts(enrollments))
		})
	}
}

// The history names no person and no secret.
func TestSiteConnectionsListBusinessEventDeliveriesOfAStore(t *testing.T) {
	s := newLiveStore(t, "embedded", listeningStore)
	s.conflicting(t, "42")
	capture := &bodyCapture{}
	owner := s.env.SiteActorVia(t, s.owner, capture.options()...)
	params := siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account)}

	history, err := owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeConflict, siteapi.BusinessEventDeliveryOutcomeApplied}, deliveryOutcomes(history))
	assert.Equal(t, "notification_reference", history.Items[0].Kind)
	assert.False(t, history.Items[0].AcknowledgedAt.IsSet())
	assert.Equal(t, int32(2), history.TotalItems, "the total is counted for this Connection")
	assert.NotContains(t, capture.bodies[0], fixtures.ContactStorefrontDanEmail)
	assert.NotContains(t, capture.bodies[0], shopifyFixtureSecret)
}

func TestSiteConnectionsListBusinessEventDeliveriesRefusesAnotherWorkspacesStore(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(fixtures.ConnectionAcmeShopifyID)}

	_, err := jane.SiteConnectionsListBusinessEventDeliveries(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// settlement is an operation of a Member that settles a delivery.
type settlement func(ctx context.Context, c *siteapi.Client, workspace, delivery siteapi.EntityID) error

func acknowledgeDelivery(ctx context.Context, c *siteapi.Client, workspace, delivery siteapi.EntityID) error {
	// test writes: the settlement every caller checks is the operation under test.
	return c.SiteConnectionsAcknowledgeBusinessEventDelivery(ctx, siteapi.SiteConnectionsAcknowledgeBusinessEventDeliveryParams{WorkspaceID: workspace, BusinessEventDeliveryID: delivery})
}

func discardDelivery(ctx context.Context, c *siteapi.Client, workspace, delivery siteapi.EntityID) error {
	// test writes: the settlement every caller checks is the operation under test.
	return c.SiteConnectionsDiscardBusinessEventDelivery(ctx, siteapi.SiteConnectionsDiscardBusinessEventDeliveryParams{WorkspaceID: workspace, BusinessEventDeliveryID: delivery})
}

func TestSettlingADeliveryIsForWhoManagesTheIntegrationsOfItsWorkspace(t *testing.T) {
	for name, settle := range map[string]settlement{"acknowledge": acknowledgeDelivery, "discard": discardDelivery} {
		for who, tc := range map[string]struct {
			actor     string
			workspace int64
			status    int
		}{
			"another Workspace":               {fixtures.OwnerJaneEmail, fixtures.GlobexID, http.StatusNotFound},
			"a Member without the Permission": {fixtures.MemberMaryEmail, fixtures.AcmeID, http.StatusForbidden},
		} {
			t.Run(name+" by "+who, func(t *testing.T) {
				env := testhelper.Setup(t)
				actor := env.SiteActor(t, tc.actor)

				err := settle(t.Context(), actor, eid(tc.workspace), eid(fixtures.BusinessEventDeliveryAcmeFailedID))

				testhelper.SiteRefusal(t, err, tc.status)
			})
		}
	}
}

func TestSiteConnectionsAcknowledgeBusinessEventDelivery(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SettledOwnerEmail)
	params := siteapi.SiteConnectionsAcknowledgeBusinessEventDeliveryParams{WorkspaceID: eid(fixtures.SettledID), BusinessEventDeliveryID: eid(fixtures.BusinessEventDeliverySettledConflictID)}

	err := owner.SiteConnectionsAcknowledgeBusinessEventDelivery(t.Context(), params)

	require.NoError(t, err)
	row := env.Unscoped.BusinessEventDelivery.GetX(t.Context(), fixtures.BusinessEventDeliverySettledConflictID)
	assert.NotEmpty(t, row.ConflictAcknowledgedAt)
	assert.NotEmpty(t, row.SettledAt)
	assert.Equal(t, new(int64(fixtures.SettledOwnerID)), row.ConflictAcknowledgedBy)
	audited := auditedDeliveries(t, env)
	assert.Equal(t, []auditaction.Action{auditaction.ConnectionBusinessEventDeliveryAcknowledge}, audited)
}

func TestSiteConnectionsDiscardBusinessEventDelivery(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SettledOwnerEmail)
	params := siteapi.SiteConnectionsDiscardBusinessEventDeliveryParams{WorkspaceID: eid(fixtures.SettledID), BusinessEventDeliveryID: eid(fixtures.BusinessEventDeliverySettledFailedID)}

	err := owner.SiteConnectionsDiscardBusinessEventDelivery(t.Context(), params)

	require.NoError(t, err)
	row := env.Unscoped.BusinessEventDelivery.GetX(t.Context(), fixtures.BusinessEventDeliverySettledFailedID)
	assert.Equal(t, businesseventprocessing.Discarded, row.ProcessingState)
	assert.NotEmpty(t, row.SettledAt)
	audited := auditedDeliveries(t, env)
	assert.Equal(t, []auditaction.Action{auditaction.ConnectionBusinessEventDeliveryDiscard}, audited)
}

// A settled delivery is settled once: a second request changes nothing of it, neither when nor by whom.
func TestSettlingADeliveryAgainChangesNothing(t *testing.T) {
	for name, tc := range map[string]struct {
		settle   settlement
		delivery int64
	}{
		"acknowledge": {acknowledgeDelivery, fixtures.BusinessEventDeliverySettledOldAcknowledgedID},
		"discard":     {discardDelivery, fixtures.BusinessEventDeliverySettledOldDiscardedID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := env.Unscoped.BusinessEventDelivery.GetX(t.Context(), tc.delivery)
			owner := env.SiteActor(t, fixtures.SettledOwnerEmail)

			err := tc.settle(t.Context(), owner, eid(fixtures.SettledID), eid(tc.delivery))

			require.NoError(t, err)
			after := env.Unscoped.BusinessEventDelivery.GetX(t.Context(), tc.delivery)
			assert.Equal(t, before.String(), after.String())
			audited := auditedDeliveries(t, env)
			assert.Empty(t, audited)
		})
	}
}

// auditedDeliveries are what the Audit log says of the settlements of the settled store's deliveries.
func auditedDeliveries(t *testing.T, env *testhelper.TestEnv) []auditaction.Action {
	t.Helper()
	entries := env.AuditEntries(t, fixtures.SettledID, auditaction.ConnectionBusinessEventDeliveryAcknowledge,
		auditaction.ConnectionBusinessEventDeliveryRetry, auditaction.ConnectionBusinessEventDeliveryDiscard)
	return lo.Map(entries, func(entry *events.AuditEntry, _ int) auditaction.Action { return entry.Action })
}

func TestSiteConnectionsRetryBusinessEventDelivery(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SettledOwnerEmail)
	params := siteapi.SiteConnectionsRetryBusinessEventDeliveryParams{WorkspaceID: eid(fixtures.SettledID), BusinessEventDeliveryID: eid(fixtures.BusinessEventDeliverySettledFailedID)}

	err := owner.SiteConnectionsRetryBusinessEventDelivery(t.Context(), params)

	require.NoError(t, err)
	row := env.Unscoped.BusinessEventDelivery.GetX(t.Context(), fixtures.BusinessEventDeliverySettledFailedID)
	assert.Equal(t, businesseventprocessing.Pending, row.ProcessingState)
	assert.Equal(t, []businesseventprocessing.Operation{{Kind: businesseventprocessing.Order, Outcome: businesseventprocessing.OperationPending}}, row.Operations)
	audited := auditedDeliveries(t, env)
	assert.Equal(t, []auditaction.Action{auditaction.ConnectionBusinessEventDeliveryRetry}, audited)
}

// Only a failed delivery is retried: one that waits has its retry, and a settled one is never recorded anew.
func TestSiteConnectionsRetryBusinessEventDeliveryRefusesOneThatIsNotFailed(t *testing.T) {
	for name, delivery := range map[string]int64{
		"waiting for its retry": fixtures.BusinessEventDeliverySettledWaitingID,
		"already recorded":      fixtures.BusinessEventDeliverySettledAppliedID,
		"dropped by a Member":   fixtures.BusinessEventDeliverySettledOldDiscardedID,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := env.Unscoped.BusinessEventDelivery.GetX(t.Context(), delivery)
			owner := env.SiteActor(t, fixtures.SettledOwnerEmail)
			params := siteapi.SiteConnectionsRetryBusinessEventDeliveryParams{WorkspaceID: eid(fixtures.SettledID), BusinessEventDeliveryID: eid(delivery)}

			err := owner.SiteConnectionsRetryBusinessEventDelivery(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			after := env.Unscoped.BusinessEventDelivery.GetX(t.Context(), delivery)
			assert.Equal(t, before.String(), after.String())
			assert.Equal(t, before.Operations, after.Operations)
		})
	}
}

// after runs the daily sweep once the time has passed.
func (s *liveStore) after(t *testing.T, passed time.Duration) {
	t.Helper()
	s.clock.Advance(passed)
	s.env.EnqueueJob(t, jobs.PruneBusinessEventDeliveriesArgs{})
	s.env.PerformEnqueuedJobs(t, jobs.PruneBusinessEventDeliveriesArgs{})
}

// A store with a Conflict nobody acknowledged and a failed delivery needs attention, before and after the sweep
// ends what is settled, and its last activity stays that of its last delivery.
func TestSiteDataSourcesListSaysThatAStoreNeedsAttention(t *testing.T) {
	for name, sweeps := range map[string]int{"with every delivery": 0, "after the sweep": 1} {
		t.Run(name, func(t *testing.T) {
			s := newLiveStore(t, "embedded", settledStore)
			for range sweeps {
				s.after(t, 0)
			}
			last := s.env.Unscoped.BusinessEventDelivery.GetX(t.Context(), fixtures.BusinessEventDeliverySettledWaitingID).CreatedAt
			owner := s.env.SiteActor(t, s.owner)
			params := siteapi.SiteDataSourcesListParams{WorkspaceID: eid(s.workspace)}

			sources, err := owner.SiteDataSourcesList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, int32(1), shopifySource(sources).AttentionCount)
			assert.WithinDuration(t, last, time.Time(shopifySource(sources).LastActivityAt.Value), time.Millisecond)
		})
	}
}

// shopifySource is the row of the Shopify stores.
func shopifySource(sources []siteapi.SiteDataSourceSummary) siteapi.SiteDataSourceSummary {
	row, _ := lo.Find(sources, func(row siteapi.SiteDataSourceSummary) bool { return row.ProviderID == "shopify" })
	return row
}

// Settled deliveries go 30 days after they settled, however late they were written again. A failed one, one that
// waits and a Conflict nobody acknowledged stay for as long as it takes (ADR 0324).
func TestSettledDeliveriesEndAfterThirtyDays(t *testing.T) {
	kept := []siteapi.EntityID{
		eid(fixtures.BusinessEventDeliverySettledWaitingID), eid(fixtures.BusinessEventDeliverySettledFailedID), eid(fixtures.BusinessEventDeliverySettledConflictID),
	}
	settled := []siteapi.EntityID{
		eid(fixtures.BusinessEventDeliverySettledOldDiscardedID), eid(fixtures.BusinessEventDeliverySettledOldAcknowledgedID),
		eid(fixtures.BusinessEventDeliverySettledOldAppliedID),
	}
	recent := eid(fixtures.BusinessEventDeliverySettledAppliedID)
	for name, tc := range map[string]struct {
		sweeps int
		passed time.Duration
		want   []siteapi.EntityID
	}{
		"before the sweep":            {0, 0, slices.Concat(kept, settled, []siteapi.EntityID{recent})},
		"after it":                    {1, 0, slices.Concat(kept, []siteapi.EntityID{recent})},
		"after the sweep in two days": {1, 48 * time.Hour, kept},
	} {
		t.Run(name, func(t *testing.T) {
			s := newLiveStore(t, "embedded", settledStore)
			for range tc.sweeps {
				s.after(t, tc.passed)
			}
			owner := s.env.SiteActor(t, s.owner)
			params := siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account)}

			history, err := owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, lo.Map(history.Items, func(item siteapi.BusinessEventDelivery, _ int) siteapi.EntityID { return item.ID }))
		})
	}
}

func TestSiteConnectionsListBusinessEventDeliveriesShowsWhoAcknowledged(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SettledOwnerEmail)
	params := siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: eid(fixtures.SettledID), ConnectionID: eid(fixtures.ConnectionSettledID)}

	history, err := owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), params)

	require.NoError(t, err)
	acknowledged := lo.FilterSliceToMap(history.Items, func(item siteapi.BusinessEventDelivery) (siteapi.EntityID, siteapi.OptEntityID, bool) {
		return item.ID, item.AcknowledgedBy, item.AcknowledgedAt.IsSet()
	})
	assert.Equal(t, map[siteapi.EntityID]siteapi.OptEntityID{
		eid(fixtures.BusinessEventDeliverySettledOldAcknowledgedID): siteapi.NewOptEntityID(eid(fixtures.SettledOwnerID)),
	}, acknowledged)
}

// newPurchaser is an address no Contact of the Workspace has until the store reports its purchase.
const newPurchaser = "new-purchaser@example.com"

// newPurchase is a purchase of a person the Workspace does not know, told twice.
func newPurchase(t *testing.T) *liveStore {
	t.Helper()
	s := newLiveStore(t, "embedded", listeningStore)
	for range 2 {
		s.sells(t, "48", "19.00", "USD", newPurchaser)
		s.env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{})
	}
	return s
}

// The purchase makes one Contact, whom no marketing email reaches.
func TestLiveOrderCreatesAContactWithoutMarketingEmail(t *testing.T) {
	s := newPurchase(t)
	owner := s.env.SiteActor(t, s.owner)
	params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(s.workspace)}
	form := &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"new-purchaser@example.com"}}]}`)),
		Channel: siteapi.NewOptBroadcastChannel(siteapi.BroadcastChannelEmail),
	}

	preview, err := owner.SiteSegmentsPreview(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), preview.Count)
	assert.True(t, preview.Recipients.Set)
	assert.Equal(t, int32(0), preview.Recipients.Value)
	customerMail := s.env.CustomerMail.Messages()
	assert.Empty(t, customerMail)
}

func TestLiveOrderCreatesAContactWhoReceivesTransactionalEmail(t *testing.T) {
	s := newPurchase(t)
	api := s.env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.StorefrontSendTokenPrefix, fixtures.StorefrontSendTokenSecret))
	form := &externalapi.SendTransactionalEmailInput{
		TemplateID: testhelper.EID[externalapi.EntityID](fixtures.TemplateStorefrontReceiptID), Destination: newPurchaser,
		Variables: externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`)}),
	}

	// test writes: the send is the operation under test.
	_, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	recipients := testhelper.MailRecipients(s.env.CustomerMail.Messages())
	assert.Equal(t, []string{newPurchaser}, recipients)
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

// exerciseStoreOrderRecovery settles a delivery in each way a Member can, and returns the actions the Audit log has
// of it for the test that lists every explicit Audit action.
func exerciseStoreOrderRecovery(t *testing.T) []auditaction.Action {
	t.Helper()
	s := newLiveStore(t, "embedded", settledStore)
	// test writes: a sequence under test, every settlement whose Audit entry the caller lists.
	require.NoError(t, s.deliveries().AcknowledgeConflict(t.Context(), s.byOwner(), fixtures.BusinessEventDeliverySettledConflictID))
	// test writes: as above.
	_, err := s.deliveries().RetryDelivery(t.Context(), s.byOwner(), fixtures.BusinessEventDeliverySettledFailedID)
	require.NoError(t, err)
	failed := s.failed(t, "46")
	// test writes: as above.
	require.NoError(t, s.deliveries().DiscardEvent(t.Context(), s.byOwner(), failed))
	written := auditedDeliveries(t, s.env)
	require.ElementsMatch(t, []auditaction.Action{
		auditaction.ConnectionBusinessEventDeliveryAcknowledge, auditaction.ConnectionBusinessEventDeliveryRetry, auditaction.ConnectionBusinessEventDeliveryDiscard,
	}, written)
	return written
}

func deliveryOutcomes(history *siteapi.SiteConnectionsListBusinessEventDeliveriesOK) []siteapi.BusinessEventDeliveryOutcome {
	return lo.Map(history.Items, func(item siteapi.BusinessEventDelivery, _ int) siteapi.BusinessEventDeliveryOutcome {
		return item.Outcome
	})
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

func shopifyEnrollments(t *testing.T, owner *siteapi.Client, workspace siteapi.EntityID) []siteapi.EntityID {
	t.Helper()
	enrollments, err := owner.SiteEnrollmentsList(t.Context(), siteapi.SiteEnrollmentsListParams{
		WorkspaceID: workspace, AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationCappedShopifyOrdersID),
	})
	require.NoError(t, err)
	return lo.Map(enrollments.Items, func(item siteapi.EnrollmentResource, _ int) siteapi.EntityID { return item.ContactID })
}
