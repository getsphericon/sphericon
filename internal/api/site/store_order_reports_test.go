package site_test

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// standingOrder is a paid order of a fixture store as its Admin API answers it now.
type standingOrder struct {
	id, processedAt, updatedAt, cancelledAt, total, lineName string
	email, currency                                          string   // the fixture customer and USD when empty
	refunds                                                  []string // amounts; the refund's id is its place
}

func (o standingOrder) node() string {
	currency := cmp.Or(o.currency, "USD")
	cancelled := ""
	if o.cancelledAt != "" {
		cancelled = fmt.Sprintf(`"cancelledAt":%q,`, o.cancelledAt)
	}
	refunds := lo.Map(o.refunds, func(total string, i int) string {
		return fmt.Sprintf(`{"id":"gid://shopify/Refund/%s%d","createdAt":%q,"transactions":{"nodes":[`+
			`{"kind":"REFUND","status":"SUCCESS","amountSet":{"shopMoney":{"amount":%q,"currencyCode":%q}}}]},`+
			`"refundLineItems":{"nodes":[]}}`, o.id, i+1, o.updatedAt, total, currency)
	})
	return fmt.Sprintf(`{"id":"gid://shopify/Order/%s","processedAt":%q,"updatedAt":%q,%s"displayFinancialStatus":"PAID","email":%q,`+
		`"totalReceivedSet":{"shopMoney":{"amount":%q,"currencyCode":%q}},"lineItems":{"nodes":[{"id":"gid://shopify/LineItem/1",`+
		`"title":%q,"sku":"STP-1","currentQuantity":1,"originalUnitPriceSet":{"shopMoney":{"amount":"5.00","currencyCode":%q}}}]},"refunds":[%s]}`,
		o.id, o.processedAt, o.updatedAt, cancelled, cmp.Or(o.email, fixtures.ContactCappedDanEmail), o.total, currency,
		o.lineName, currency, strings.Join(refunds, ","))
}

// standingStore answers for the orders a test says stand in the store now.
type standingStore struct {
	mu       sync.Mutex
	orders   map[string]standingOrder
	webhooks shopifyWebhooks
	sent     int
}

func (s *standingStore) reply(t *testing.T, req *http.Request) (*http.Response, error) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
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
	var err error
	switch {
	case strings.Contains(operation.Query, "query Order("):
		id, _ := operation.Variables["id"].(string)
		_, err = fmt.Fprintf(response, `{"data":{"order":%s}}`, s.orders[strings.TrimPrefix(id, "gid://shopify/Order/")].node())
	case strings.Contains(operation.Query, "currentAppInstallation"):
		return storeAccessScopeResponse(response)
	case strings.Contains(operation.Query, "query Orders"):
		nodes := lo.MapToSlice(s.orders, func(_ string, o standingOrder) string { return o.node() })
		_, err = fmt.Fprintf(response, `{"data":{"orders":{"nodes":[%s],"pageInfo":{"hasNextPage":false}}}}`, strings.Join(nodes, ","))
	default:
		_, err = s.webhooks.reply(response, operation.Query, operation.Variables)
	}
	return response.Result(), err
}

// subscribedStore is a fixture Shopify store whose order webhooks reach the Capped Workspace.
type subscribedStore struct {
	*standingStore
	env       *testhelper.TestEnv
	owner     *siteapi.Client
	workspace siteapi.EntityID
	clock     *testhelper.Clock
	callback  string
	history   siteapi.SiteConnectionsListBusinessEventDeliveriesParams
	// startedAt is a moment inside the live window the times of a test count from.
	startedAt time.Time
}

func subscribeStore(t *testing.T) *subscribedStore {
	t.Helper()
	store := &standingStore{orders: map[string]standingOrder{}}
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
		return store.reply(t, req)
	})})))
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry), testhelper.WithClock(clock.Now),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.AppURL = origin.HTTPS("app.example.com")
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{"shopify": {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
		}))
	owner := env.SiteActor(t, fixtures.CappedOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.CappedID)
	row := authorizeOrderSubscription(t, owner, workspace)
	// test writes: the subscription is how the store's webhooks reach the app.
	_, err := owner.SiteConnectionsPutTopicSubscription(t.Context(), &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}},
		siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: workspace, ConnectionID: row.ID, TopicID: "orders"})
	require.NoError(t, err)
	callback, err := url.Parse(store.webhooks.uri)
	require.NoError(t, err)
	return &subscribedStore{
		standingStore: store, env: env, owner: owner, workspace: workspace, clock: clock, callback: callback.Path,
		history:   siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: workspace, ConnectionID: row.ID},
		startedAt: clock.Now().UTC().Add(-time.Minute).Truncate(time.Second),
	}
}

// at is the time seconds after the test started, as the store writes it.
func (s *subscribedStore) at(seconds int) string {
	return s.startedAt.Add(time.Duration(seconds) * time.Second).Format(time.RFC3339)
}

// report makes order the one that stands in the store and delivers its webhook.
func (s *subscribedStore) report(t *testing.T, order standingOrder) {
	t.Helper()
	s.mu.Lock()
	order.processedAt = cmp.Or(order.processedAt, s.at(0))
	s.orders[order.id] = order
	s.sent++
	sent := s.sent
	s.mu.Unlock()
	// test writes: a signed webhook names the order, which the app then reads as it stands.
	req := integrationstest.ShopifyPaidOrder(t.Context(), s.callback, shopifyFixtureSecret, shopifyFixtureShop, order.id, s.at(sent))
	require.Equal(t, http.StatusOK, s.env.Serve(req).Code)
	s.env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
}

// recordOrderEvent records an order Event of the store's order as the external API does.
func (s *subscribedStore) recordOrderEvent(t *testing.T, orderID, action, total, currency string, at time.Time, backfill bool) {
	t.Helper()
	properties := map[string]any{
		"order_system": "shopify", "order_store": shopifyFixtureShop, "order_id": "gid://shopify/Order/" + orderID, "currency": currency,
	}
	if total != "" {
		properties["total"] = json.Number(total)
	}
	recording := testhelper.Module[*eventrecording.Module](s.env)
	// test writes: another reporter states a fact of the store's order.
	err := recording.Record(t.Context(), s.env.DB.Scoped(fixtures.CappedID), []eventrecording.Input{{
		SubjectID: "api-buyer-" + orderID, Action: action, OccurredAt: at, Backfill: backfill, Properties: properties,
	}})
	require.NoError(t, err)
	s.env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
}

// outcome is that of the newest delivery.
func (s *subscribedStore) outcome(t *testing.T) siteapi.BusinessEventDeliveryOutcome {
	t.Helper()
	history, err := s.owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), s.history)
	require.NoError(t, err)
	return history.Items[0].Outcome
}

func (s *subscribedStore) revenue(t *testing.T) (total int64, orders int32) {
	t.Helper()
	got := revenueOf(t, s.owner, s.workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	return got.Current.Total, got.Current.Orders
}

// orderFactOf names an order Event by its action, the number of its order and the amount it states.
func orderFactOf(action string, properties map[string]any) string {
	id, _ := properties["order_id"].(string)
	fact := action + " " + strings.TrimPrefix(id, "gid://shopify/Order/")
	if total, ok := properties["total"]; ok {
		// An amount reads the same however it is written: "30.00" and 30.
		amount, err := strconv.ParseFloat(fmt.Sprint(total), 64)
		if err == nil {
			fact += " " + strconv.FormatFloat(amount, 'f', -1, 64)
		}
	}
	return fact
}

// stored is the order Events the Workspace holds, loaded history included.
func (s *subscribedStore) stored(t *testing.T) []string {
	t.Helper()
	rows := s.env.StoredEvents(t, "Order Completed", "Order Updated", "Order Refunded", "Order Cancelled")
	return lo.FilterMap(rows, func(e *ent.Event, _ int) (string, bool) {
		return orderFactOf(e.Action, e.Properties), e.WorkspaceID == fixtures.CappedID && e.Properties["order_system"] == "shopify"
	})
}

// live is the order Events published as happening now, which Automations and Rules react to.
func (s *subscribedStore) live(t *testing.T) []string {
	t.Helper()
	return lo.FilterMap(s.env.QueuedEnvelopes(t, events.NameCollected), func(envelope events.Envelope, _ int) (string, bool) {
		decoded, err := s.env.Bus.Registry().Decode(envelope)
		require.NoError(t, err)
		collected, ok := decoded.(*events.CollectedEvent)
		require.True(t, ok)
		return orderFactOf(collected.Action, collected.Properties),
			!events.IsHistory(envelope) && collected.Properties["order_system"] == "shopify"
	})
}

// A store's order is reported whole each time it changes, by a webhook or a reconciliation: the
// completion, each correction of the purchase, each refund and the cancellation count once each.
func TestStoreOrderReportsRecordEachFactOnce(t *testing.T) {
	store := subscribeStore(t)
	var facts []string
	assertStands := func(total int64, orders int32, added ...string) {
		t.Helper()
		facts = append(facts, added...)
		gotTotal, gotOrders := store.revenue(t)
		assert.Equal(t, total, gotTotal, "revenue")
		assert.Equal(t, orders, gotOrders, "orders")
		stored := store.stored(t)
		assert.ElementsMatch(t, facts, stored)
	}

	// A refund is reported before the completion is known: both are taken from the one report.
	partly := standingOrder{id: "50", updatedAt: store.at(1), total: "30.00", lineName: "Stapler", refunds: []string{"10.00"}}
	store.report(t, partly)
	assertStands(2000, 1, "Order Completed 50 30", "Order Refunded 50 10")
	store.report(t, partly)
	assertStands(2000, 1)
	full := partly
	full.updatedAt, full.refunds = store.at(2), []string{"10.00", "20.00"}
	store.report(t, full)
	assertStands(0, 1, "Order Refunded 50 20")

	// An edit raises the total, another lowers it; a name that has gone empty is no change.
	edited := standingOrder{id: "51", updatedAt: store.at(1), total: "40.00", lineName: "Stapler"}
	store.report(t, edited)
	raised := edited
	raised.updatedAt, raised.total = store.at(3), "60.00"
	store.report(t, raised)
	assertStands(6000, 2, "Order Completed 51 40", "Order Updated 51 60")
	lowered := raised
	lowered.updatedAt, lowered.total = store.at(4), "25.00"
	store.report(t, lowered)
	assertStands(2500, 2, "Order Updated 51 25")
	unnamed := lowered
	unnamed.updatedAt, unnamed.lineName = store.at(5), ""
	store.report(t, unnamed)
	assertStands(2500, 2)
	// A report older than the purchase known changes nothing of it, and its refund still counts.
	older := raised
	older.total, older.refunds = "99.00", []string{"5.00"}
	store.report(t, older)
	assertStands(2000, 2, "Order Refunded 51 5")
	// Two reports of one second may differ; one read again changes nothing.
	same := lowered
	same.updatedAt, same.total = store.at(5), "26.00"
	store.report(t, same)
	assertStands(2100, 2, "Order Updated 51 26")
	store.report(t, unnamed)
	assertStands(2100, 2)

	// A cancellation without a refund takes the order back, and a later report without it does not return it.
	cancelled := standingOrder{id: "52", updatedAt: store.at(1), total: "15.00", lineName: "Stapler"}
	store.report(t, cancelled)
	cancelled.updatedAt, cancelled.cancelledAt = store.at(2), store.at(2)
	store.report(t, cancelled)
	assertStands(2100, 3, "Order Completed 52 15", "Order Cancelled 52")
	cancelled.updatedAt, cancelled.cancelledAt = store.at(6), ""
	store.report(t, cancelled)
	assertStands(2100, 3)

	// The reconciliation reads the same orders as the webhooks reported them, one with a refund no webhook
	// told of.
	missed := same
	missed.updatedAt, missed.refunds = store.at(7), []string{"5.00", "6.00"}
	store.mu.Lock()
	store.orders["50"], store.orders["51"] = full, missed
	store.mu.Unlock()
	store.clock.Advance(time.Hour + time.Minute)
	reconcileStreams(t, store.env, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	assertStands(1500, 3, "Order Refunded 51 6")
}

// The first report of an order paid long ago is history, its refund and cancellation included when the
// service dates them with the last change. What is reported after that is news.
func TestFirstReportOfAnOldStoreOrderIsHistory(t *testing.T) {
	store := subscribeStore(t)
	longAgo := store.startedAt.AddDate(0, -3, 0).Format(time.RFC3339)
	old := standingOrder{
		id: "53", processedAt: longAgo, updatedAt: store.at(1), cancelledAt: store.at(1), total: "30.00", lineName: "Stapler",
		refunds: []string{"10.00"},
	}
	store.report(t, old)
	stored := store.stored(t)
	assert.ElementsMatch(t, []string{"Order Completed 53 30", "Order Refunded 53 10", "Order Cancelled 53"}, stored)
	live := store.live(t)
	assert.Empty(t, live)

	old.updatedAt, old.refunds = store.at(2), []string{"10.00", "5.00"}
	store.report(t, old)
	live = store.live(t)
	assert.ElementsMatch(t, []string{"Order Refunded 53 5"}, live)
}

// A store clock ahead of the app's does not cost the order.
func TestStoreOrderReportDatedAheadIsReadAsNow(t *testing.T) {
	store := subscribeStore(t)
	ahead := standingOrder{id: "54", updatedAt: store.at(3600), total: "30.00", lineName: "Stapler", refunds: []string{"10.00"}}
	store.report(t, ahead)
	outcome := store.outcome(t)
	assert.Equal(t, siteapi.BusinessEventDeliveryOutcomeApplied, outcome)
	live := store.live(t)
	assert.ElementsMatch(t, []string{"Order Completed 54 30", "Order Refunded 54 10"}, live)
}

// An order the API reported is the Workspace's whoever its customer is: a store's report of it adds its
// refund, also once the customer is unknown, and creates no Contact.
func TestStoreOrderReportAddsToAnOrderOfAnUnknownCustomer(t *testing.T) {
	store := subscribeStore(t)
	longAgo := store.startedAt.AddDate(0, -3, 0)
	store.recordOrderEvent(t, "55", "Order Completed", "30", "USD", longAgo, true)
	// An erased customer is as unknown as this one: the report's address names no Contact.
	store.report(t, standingOrder{
		id: "55", processedAt: longAgo.Format(time.RFC3339), updatedAt: store.at(1), total: "30.00", lineName: "Stapler",
		refunds: []string{"10.00"}, email: "erased-buyer@example.com",
	})
	stored := store.stored(t)
	assert.ElementsMatch(t, []string{"Order Completed 55 30", "Order Refunded 55 10"}, stored)
	found, err := store.owner.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{
		WorkspaceID: store.workspace, Search: siteapi.NewOptString("erased-buyer@example.com"),
	})
	require.NoError(t, err)
	assert.Empty(t, found.Items)
}

// A store's first report that disagrees with the completion the API reported is a Conflict, and its next
// newer report states its purchase.
func TestStoreOrderReportAfterAConflictStatesItsPurchase(t *testing.T) {
	store := subscribeStore(t)
	paidAt := store.startedAt
	store.recordOrderEvent(t, "56", "Order Completed", "100", "USD", paidAt, false)
	report := standingOrder{id: "56", updatedAt: store.at(1), total: "80.00", lineName: "Stapler"}
	store.report(t, report)
	outcome := store.outcome(t)
	assert.Equal(t, siteapi.BusinessEventDeliveryOutcomeConflict, outcome)
	total, _ := store.revenue(t)
	assert.EqualValues(t, 10000, total)

	report.updatedAt = store.at(2)
	store.report(t, report)
	total, _ = store.revenue(t)
	assert.EqualValues(t, 8000, total)
	stored := store.stored(t)
	assert.ElementsMatch(t, []string{"Order Completed 56 100", "Order Updated 56 80"}, stored)
}

// A report in another currency than its Order is a Conflict that adds nothing, the first one included.
func TestStoreOrderReportInAnotherCurrencyAddsNothing(t *testing.T) {
	store := subscribeStore(t)
	store.recordOrderEvent(t, "57", "Order Completed", "30", "EUR", store.startedAt, false)
	store.report(t, standingOrder{id: "57", updatedAt: store.at(1), total: "30.00", lineName: "Stapler", refunds: []string{"10.00"}})
	outcome := store.outcome(t)
	assert.Equal(t, siteapi.BusinessEventDeliveryOutcomeConflict, outcome)
	stored := store.stored(t)
	assert.ElementsMatch(t, []string{"Order Completed 57 30"}, stored)
}

// An order is cancelled once, whether the API or the store says so first.
func TestOneCancellationFromTheAPIAndAStore(t *testing.T) {
	store := subscribeStore(t)
	apiFirst := standingOrder{id: "58", updatedAt: store.at(1), total: "30.00", lineName: "Stapler"}
	store.report(t, apiFirst)
	store.recordOrderEvent(t, "58", "Order Cancelled", "", "USD", store.startedAt.Add(2*time.Second), false)
	apiFirst.updatedAt, apiFirst.cancelledAt = store.at(3), store.at(3)
	store.report(t, apiFirst)

	storeFirst := standingOrder{id: "59", updatedAt: store.at(1), total: "30.00", lineName: "Stapler", cancelledAt: store.at(1)}
	store.report(t, storeFirst)
	store.recordOrderEvent(t, "59", "Order Cancelled", "", "USD", store.startedAt.Add(4*time.Second), false)

	stored := store.stored(t)
	assert.ElementsMatch(t, []string{"Order Completed 58 30", "Order Cancelled 58", "Order Completed 59 30", "Order Cancelled 59"}, stored)
}

// supportOrders is the managed support desk without the record of its orders stream it cannot report.
type supportOrders struct {
	*integrationstest.ManagedSupportDesk
}

func (d supportOrders) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	page, err := d.ManagedSupportDesk.ReadImportPage(ctx, req)
	if page != nil {
		page.Operations = lo.Filter(page.GetOperations(), func(o *v1.ImportOperation, _ int) bool { return o.GetEvent() != nil })
	}
	return page, err
}

// An import can report an order before the Workspace knows its customer. Once it does, the order's
// completion, refund and cancellation are recorded from the next import, as history, once.
func TestImportedStoreOrderWaitsForItsCustomer(t *testing.T) {
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(supportOrders{ManagedSupportDesk: &integrationstest.ManagedSupportDesk{}}))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the Connection whose import is under test.
	row, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "Support orders", ProviderID: integrationstest.SupportDeskProviderID,
		Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	run := streamImportAt{WorkspaceID: acme(), ConnectionID: row.ID, StreamID: "orders"}
	saveStreamImport(t, owner, run, &siteapi.SetStreamImportInput{SyncMode: "backfill", Parameters: siteapi.ImportStreamParameters{}})
	imported := func() []string {
		t.Helper()
		finished := runStreamImport(t, env, owner, run)
		require.Equal(t, siteapi.StreamImportStateComplete, finished.State)
		env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
		rows := env.StoredEvents(t, "Order Completed", "Order Refunded", "Order Cancelled")
		return lo.FilterMap(rows, func(e *ent.Event, _ int) (string, bool) {
			return e.Action, e.Properties["order_id"] == "desk-order-1"
		})
	}
	all := []string{"Order Completed", "Order Refunded", "Order Cancelled"}

	got := imported()
	assert.Empty(t, got, "a past order creates no Contact")
	// test writes: the customer becomes known between two imports.
	_, err = owner.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{Email: siteapi.NewOptString("customer@example.com")},
		siteapi.SiteContactsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	got = imported()
	assert.ElementsMatch(t, all, got)
	got = imported()
	assert.ElementsMatch(t, all, got, "the same report again changes nothing")
}
