package site_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"
	"testing"
	"time"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/connectioncallback"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

// standingOrder is the paid order 50 of a fixture store as its Admin API answers it at a second of the test.
type standingOrder struct {
	total string
	// changed and cancelled are the seconds the order was last changed and was cancelled at, no cancellation when 0.
	changed, cancelled int
	refunds            []string // amounts; the refund's id is its place
	unnamed            bool     // the name of its line has gone empty
	email              string   // the fixture customer when empty
	paidAt             time.Time
}

// reportingStore is Storefront's store, which reports its order whole each time the order changes.
type reportingStore struct {
	*liveStore

	told int
}

func newReportingStore(t *testing.T) *reportingStore {
	t.Helper()
	return &reportingStore{liveStore: newLiveStore(t, "embedded", listeningStore)}
}

// at is a second of the test, which starts a minute ago: inside the live window.
func (s *reportingStore) at(second int) time.Time {
	return s.soldAt.UTC().Add(-time.Minute + time.Duration(second)*time.Second)
}

func (s *reportingStore) node(t *testing.T, o standingOrder) string {
	t.Helper()
	written := func(second int) string { return s.at(second).Format(time.RFC3339) }
	dollars := func(amount string) map[string]any {
		return map[string]any{"shopMoney": map[string]any{"amount": amount, "currencyCode": "USD"}}
	}
	paidAt := o.paidAt
	if paidAt.IsZero() {
		paidAt = s.at(0)
	}
	refunds := lo.Map(o.refunds, func(total string, i int) map[string]any {
		return map[string]any{
			"id": fmt.Sprintf("gid://shopify/Refund/%d", i+1), "createdAt": written(o.changed),
			"transactions":    map[string]any{"nodes": []any{map[string]any{"kind": "REFUND", "status": "SUCCESS", "amountSet": dollars(total)}}},
			"refundLineItems": map[string]any{"nodes": []any{}},
		}
	})
	node := map[string]any{
		"id": "gid://shopify/Order/50", "processedAt": paidAt.Format(time.RFC3339), "updatedAt": written(o.changed),
		"displayFinancialStatus": "PAID", "email": cmp.Or(o.email, fixtures.ContactStorefrontDanEmail),
		"totalReceivedSet": dollars(o.total),
		"lineItems": map[string]any{"nodes": []any{map[string]any{
			"id": "gid://shopify/LineItem/1", "title": lo.Ternary(o.unnamed, "", "Stapler"), "sku": "STP-1", "currentQuantity": 1,
			"originalUnitPriceSet": dollars("5.00"),
		}}},
		"refunds": refunds,
	}
	if o.cancelled != 0 {
		node["cancelledAt"] = written(o.cancelled)
	}
	return testhelper.Document(t, node)
}

// webhook makes order the one that stands in the store and is the signed webhook that names it, a new one each time.
func (s *reportingStore) webhook(t *testing.T, order standingOrder) *http.Request {
	t.Helper()
	s.orders.mu.Lock()
	s.orders.nodes = map[string]string{"gid://shopify/Order/50": s.node(t, order)}
	s.orders.mu.Unlock()
	s.told++
	return integrationstest.ShopifyPaidOrder(t.Context(), s.path(t), shopifyFixtureSecret, s.shop, "50", s.at(s.told).Format(time.RFC3339))
}

// orderStep is something that becomes of the store's order 50.
type orderStep func(t *testing.T, s *reportingStore)

// reported is the store's report of the order as it stands.
func reported(order standingOrder) orderStep {
	return func(t *testing.T, s *reportingStore) {
		t.Helper()
		request := s.webhook(t, order)
		body, err := io.ReadAll(request.Body)
		require.NoError(t, err)
		// test writes: a sequence under test, what the store tells of its order.
		_, err = testhelper.Module[*connectioncallback.UseCase](s.env).Receive(t.Context(), inboundfacts.Callback{
			Key: path.Base(s.path(t)), URL: s.callback, Method: request.Method, Header: request.Header, Body: body,
		})
		require.NoError(t, err)
		s.work(t)
	}
}

// recordedByAPI is a fact of the store's order that the external API takes in.
func recordedByAPI(action, total, currency string, second int) orderStep {
	return func(t *testing.T, s *reportingStore) {
		t.Helper()
		s.recordByAPI(t, action, total, currency, s.at(second), false)
	}
}

func (s *reportingStore) recordByAPI(t *testing.T, action, total, currency string, at time.Time, backfill bool) {
	t.Helper()
	properties := map[string]any{"order_system": "shopify", "order_store": s.shop, "order_id": "gid://shopify/Order/50", "currency": currency}
	if total != "" {
		properties["total"] = json.Number(total)
	}
	// test writes: a sequence under test, another reporter states a fact of the store's order.
	err := testhelper.Module[*eventrecording.Module](s.env).Record(t.Context(), s.scope(), []eventrecording.Input{{
		SubjectID: "api-buyer", Action: action, OccurredAt: at, Backfill: backfill, Properties: properties,
	}})
	require.NoError(t, err)
	s.env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
}

// reconciled is the reconciliation of an hour later, which finds the order as it stands.
func reconciled(order standingOrder) orderStep {
	return func(t *testing.T, s *reportingStore) {
		t.Helper()
		s.changed = []string{s.node(t, order)}
		s.clock.Advance(time.Hour + time.Minute)
		s.env.ReconcileStreams(t, jobs.OrderEventArgs{}, jobs.EvaluateTriggerArgs{})
	}
}

// orderFactOf names an order Event by its action, the number of its order and the amount it states.
func orderFactOf(action string, properties map[string]any) string {
	id, _ := properties["order_id"].(string)
	fact := action + " " + strings.TrimPrefix(id, "gid://shopify/Order/")
	total, stated := properties["total"]
	if !stated {
		return fact
	}
	// An amount reads the same however it is written: "30.00" and 30.
	amount, err := strconv.ParseFloat(fmt.Sprint(total), 64)
	if err != nil {
		return fmt.Sprint(fact, " ", total)
	}
	return fact + " " + strconv.FormatFloat(amount, 'f', -1, 64)
}

// storedOrderFacts are the order Events the Workspace holds, loaded history included.
func storedOrderFacts(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	rows := env.StoredEvents(t, "Order Completed", "Order Updated", "Order Refunded", "Order Cancelled")
	return lo.FilterMap(rows, func(e *ent.Event, _ int) (string, bool) {
		return orderFactOf(e.Action, e.Properties), e.WorkspaceID == workspaceID
	})
}

// liveOrderFacts are the order Events of the Workspace published as happening now, which Automations and Rules react to.
func liveOrderFacts(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	return lo.FilterMap(env.QueuedEnvelopes(t, events.NameCollected), func(envelope events.Envelope, _ int) (string, bool) {
		decoded, err := env.Bus.Registry().Decode(envelope)
		require.NoError(t, err)
		collected, ok := decoded.(*events.CollectedEvent)
		require.True(t, ok)
		return orderFactOf(collected.Action, collected.Properties),
			!events.IsHistory(envelope) && collected.WorkspaceID == workspaceID && strings.HasPrefix(collected.Action, "Order ")
	})
}

// A store's order is reported whole each time it changes, by a webhook or a reconciliation: the completion, each correction
// of the purchase, each refund and the cancellation count once each.
func TestStoreOrderReportsRecordEachFactOnce(t *testing.T) {
	partly := standingOrder{total: "30.00", changed: 1, refunds: []string{"10.00"}}
	paid := standingOrder{total: "40.00", changed: 1}
	raised := standingOrder{total: "60.00", changed: 3}
	lowered := standingOrder{total: "25.00", changed: 4}
	unnamed := standingOrder{total: "25.00", changed: 5, unnamed: true}
	sameSecond := standingOrder{total: "26.00", changed: 5}
	cancelled := standingOrder{total: "40.00", changed: 2, cancelled: 2}
	refunded := standingOrder{total: "40.00", changed: 2, refunds: []string{"5.00"}}
	apiCompleted := recordedByAPI("Order Completed", "100", "USD", 0)
	disagreeing := standingOrder{total: "80.00", changed: 1}
	disagreeingAgain := standingOrder{total: "80.00", changed: 2}
	for name, tc := range map[string]struct {
		steps []orderStep
		total siteapi.MoneyAmount
		facts []string
	}{
		"a refund told of beside the purchase": {
			[]orderStep{reported(partly)}, "20.00", []string{"Order Completed 50 30", "Order Refunded 50 10"},
		},
		"the same report again": {
			[]orderStep{reported(partly), reported(partly)}, "20.00", []string{"Order Completed 50 30", "Order Refunded 50 10"},
		},
		"the rest refunded": {
			[]orderStep{reported(partly), reported(standingOrder{total: "30.00", changed: 2, refunds: []string{"10.00", "20.00"}})},
			"0.00", []string{"Order Completed 50 30", "Order Refunded 50 10", "Order Refunded 50 20"},
		},
		"an edit that raises the total": {
			[]orderStep{reported(paid), reported(raised)}, "60.00", []string{"Order Completed 50 40", "Order Updated 50 60"},
		},
		"an edit that lowers the total": {
			[]orderStep{reported(paid), reported(raised), reported(lowered)}, "25.00", []string{"Order Completed 50 40", "Order Updated 50 60", "Order Updated 50 25"},
		},
		"a name gone empty, which is no change": {
			[]orderStep{reported(standingOrder{total: "25.00", changed: 1}), reported(unnamed)}, "25.00", []string{"Order Completed 50 25"},
		},
		"a report older than the purchase known, whose refund counts": {
			[]orderStep{reported(paid), reported(lowered), reported(standingOrder{total: "99.00", changed: 3, refunds: []string{"5.00"}})},
			"20.00", []string{"Order Completed 50 40", "Order Updated 50 25", "Order Refunded 50 5"},
		},
		"two reports of one second that differ, the first read again": {
			[]orderStep{reported(standingOrder{total: "25.00", changed: 1}), reported(unnamed), reported(sameSecond), reported(unnamed)},
			"26.00", []string{"Order Completed 50 25", "Order Updated 50 26"},
		},
		"a cancellation without a refund": {
			[]orderStep{reported(paid), reported(cancelled)}, "0.00", []string{"Order Completed 50 40", "Order Cancelled 50"},
		},
		"a later report without the cancellation, which does not return the order": {
			[]orderStep{reported(paid), reported(cancelled), reported(standingOrder{total: "40.00", changed: 6})},
			"0.00", []string{"Order Completed 50 40", "Order Cancelled 50"},
		},
		"a reconciliation of what the webhooks told": {
			[]orderStep{reported(refunded), reconciled(refunded)}, "35.00", []string{"Order Completed 50 40", "Order Refunded 50 5"},
		},
		"a refund that no webhook told of": {
			[]orderStep{reported(refunded), reconciled(standingOrder{total: "40.00", changed: 7, refunds: []string{"5.00", "6.00"}})},
			"29.00", []string{"Order Completed 50 40", "Order Refunded 50 5", "Order Refunded 50 6"},
		},
		// An order is cancelled once, whether the API or the store says so first.
		"a cancellation the API told of first": {
			[]orderStep{reported(paid), recordedByAPI("Order Cancelled", "", "USD", 2), reported(standingOrder{total: "40.00", changed: 3, cancelled: 3})},
			"0.00", []string{"Order Completed 50 40", "Order Cancelled 50"},
		},
		"a cancellation the store told of first": {
			[]orderStep{reported(cancelled), recordedByAPI("Order Cancelled", "", "USD", 4)},
			"0.00", []string{"Order Completed 50 40", "Order Cancelled 50"},
		},
		// A store's first report that disagrees with the completion the API reported is a Conflict, and its next newer
		// report states its purchase.
		"a first report that disagrees with the API": {
			[]orderStep{apiCompleted, reported(disagreeing)}, "100.00", []string{"Order Completed 50 100"},
		},
		"the next report that disagrees with the API": {
			[]orderStep{apiCompleted, reported(disagreeing), reported(disagreeingAgain)}, "80.00", []string{"Order Completed 50 100", "Order Updated 50 80"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := newReportingStore(t)
			for _, step := range tc.steps {
				step(t, s)
			}
			owner := s.env.SiteActor(t, s.owner)

			revenue, err := owner.SiteAnalyticsRevenue(t.Context(), s.weekParams())

			require.NoError(t, err)
			assert.Equal(t, tc.total, revenue.Current.Total)
			assert.Equal(t, int32(1), revenue.Current.Orders)
			stored := storedOrderFacts(t, s.env, s.workspace)
			assert.ElementsMatch(t, tc.facts, stored)
		})
	}
}

// The first report of an order paid long ago is history, its refund and cancellation included when the service dates them
// with the last change. What is reported after that is news.
func TestTheFirstReportOfAnOldStoreOrderIsHistory(t *testing.T) {
	old := func(s *reportingStore, changed int, refunds ...string) standingOrder {
		return standingOrder{total: "30.00", changed: changed, cancelled: 1, refunds: refunds, paidAt: s.at(0).AddDate(0, -3, 0)}
	}
	for name, tc := range map[string]struct {
		before func(t *testing.T, s *reportingStore)
		report func(s *reportingStore) standingOrder
		stored []string
		live   []string
	}{
		"the first": {
			func(*testing.T, *reportingStore) {},
			func(s *reportingStore) standingOrder { return old(s, 1, "10.00") },
			[]string{"Order Completed 50 30", "Order Refunded 50 10", "Order Cancelled 50"}, []string{},
		},
		"the next, with another refund": {
			func(t *testing.T, s *reportingStore) { t.Helper(); reported(old(s, 1, "10.00"))(t, s) },
			func(s *reportingStore) standingOrder { return old(s, 2, "10.00", "5.00") },
			[]string{"Order Completed 50 30", "Order Refunded 50 10", "Order Cancelled 50", "Order Refunded 50 5"}, []string{"Order Refunded 50 5"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := newReportingStore(t)
			tc.before(t, s)
			request := s.webhook(t, tc.report(s))

			response := s.env.Serve(request)

			require.Equal(t, http.StatusOK, response.Code)
			s.work(t)
			stored := storedOrderFacts(t, s.env, s.workspace)
			live := liveOrderFacts(t, s.env, s.workspace)
			assert.ElementsMatch(t, tc.stored, stored)
			assert.ElementsMatch(t, tc.live, live)
		})
	}
}

// What the history of the store says of its newest report, and what the report added. A store clock ahead of the app's does
// not cost the order. A report in another currency than its Order adds nothing, the first one included.
func TestTheOutcomeOfAStoreOrderReport(t *testing.T) {
	refunded := standingOrder{total: "30.00", changed: 1, refunds: []string{"10.00"}}
	ahead := standingOrder{total: "30.00", changed: 3600, refunds: []string{"10.00"}}
	for name, tc := range map[string]struct {
		steps   []orderStep
		outcome siteapi.BusinessEventDeliveryOutcome
		stored  []string
		live    []string
	}{
		"dated ahead, read as now": {
			[]orderStep{reported(ahead)}, siteapi.BusinessEventDeliveryOutcomeApplied,
			[]string{"Order Completed 50 30", "Order Refunded 50 10"}, []string{"Order Completed 50 30", "Order Refunded 50 10"},
		},
		"another total than the API's": {
			[]orderStep{recordedByAPI("Order Completed", "100", "USD", 0), reported(standingOrder{total: "80.00", changed: 1})},
			siteapi.BusinessEventDeliveryOutcomeConflict, []string{"Order Completed 50 100"}, []string{"Order Completed 50 100"},
		},
		"another currency than the API's": {
			[]orderStep{recordedByAPI("Order Completed", "30", "EUR", 0), reported(refunded)},
			siteapi.BusinessEventDeliveryOutcomeConflict, []string{"Order Completed 50 30"}, []string{"Order Completed 50 30"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := newReportingStore(t)
			for _, step := range tc.steps {
				step(t, s)
			}
			owner := s.env.SiteActor(t, s.owner)
			params := siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account)}

			history, err := owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, []siteapi.BusinessEventDeliveryOutcome{tc.outcome}, deliveryOutcomes(history))
			stored := storedOrderFacts(t, s.env, s.workspace)
			assert.ElementsMatch(t, tc.stored, stored)
			live := liveOrderFacts(t, s.env, s.workspace)
			assert.ElementsMatch(t, tc.live, live)
		})
	}
}

// An order the API reported is the Workspace's whoever its customer is: a store's report of it adds its refund, also once
// the customer is unknown, and creates no Contact. An erased customer is as unknown as this one: the report's address names
// no Contact.
func TestAStoreOrderReportAddsToAnOrderOfAnUnknownCustomer(t *testing.T) {
	const erased = "erased-buyer@example.com"
	s := newReportingStore(t)
	longAgo := s.at(0).AddDate(0, -3, 0)
	s.recordByAPI(t, "Order Completed", "30", "USD", longAgo, true)
	request := s.webhook(t, standingOrder{total: "30.00", changed: 1, refunds: []string{"10.00"}, email: erased, paidAt: longAgo})

	response := s.env.Serve(request)

	require.Equal(t, http.StatusOK, response.Code)
	s.work(t)
	stored := storedOrderFacts(t, s.env, s.workspace)
	assert.ElementsMatch(t, []string{"Order Completed 50 30", "Order Refunded 50 10"}, stored)
	created := s.scope().Contact().Query().Where(contact.Email(erased)).ExistX(t.Context())
	assert.False(t, created)
}

// An import can report an order before the Workspace knows its customer. Once it does, the order's completion, refund and
// cancellation are recorded from the next import, as history, once.
func TestAnImportedStoreOrderWaitsForItsCustomer(t *testing.T) {
	orders := streamOf(fixtures.ConnectionTakingsDeskID, "orders")
	imported := func(t *testing.T, env *testhelper.TestEnv) {
		t.Helper()
		// test writes: a sequence under test, the import before the one that is asked for.
		_, err := testhelper.Module[*connections.Module](env).StartStreamImport(t.Context(), scoped.New(env.DB, fixtures.TakingsDeskID), orders)
		require.NoError(t, err)
		env.PerformEnqueuedJobs(t, connections.StreamReadArgs{}, jobs.OrderEventArgs{})
	}
	known := func(t *testing.T, env *testhelper.TestEnv) {
		t.Helper()
		// test writes: a sequence under test, the customer becomes known between two imports.
		_, err := testhelper.Module[*contacts.Module](env).Create(t.Context(), scoped.New(env.DB, fixtures.TakingsDeskID), createdvia.Manual,
			contacts.CreateInput{Email: new("customer@example.com")})
		require.NoError(t, err)
	}
	all := []string{"Order Completed desk-order-1 30", "Order Refunded desk-order-1 10", "Order Cancelled desk-order-1"}
	for name, tc := range map[string]struct {
		before []func(t *testing.T, env *testhelper.TestEnv)
		stored []string
	}{
		"nobody the Workspace knows":           {nil, []string{}},
		"known since the last import":          {[]func(*testing.T, *testhelper.TestEnv){imported, known}, all},
		"the same report again, once recorded": {[]func(*testing.T, *testhelper.TestEnv){imported, known, imported}, all},
	} {
		t.Run(name, func(t *testing.T) {
			registry := integrationexecutor.NewRegistry()
			require.NoError(t, registry.Register((&integrationstest.ManagedSupportDesk{}).Provider()))
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
			for _, step := range tc.before {
				step(t, env)
			}
			wanda := env.SiteActor(t, fixtures.TakingsOwnerWandaEmail)
			params := siteapi.SiteStreamImportsStartParams{WorkspaceID: eid(fixtures.TakingsDeskID), ConnectionID: eid(fixtures.ConnectionTakingsDeskID), StreamID: "orders"}

			started, err := wanda.SiteStreamImportsStart(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.StreamImportStateRunning, started.State)
			env.PerformEnqueuedJobs(t, connections.StreamReadArgs{}, jobs.OrderEventArgs{})
			stored := storedOrderFacts(t, env, fixtures.TakingsDeskID)
			live := liveOrderFacts(t, env, fixtures.TakingsDeskID)
			assert.ElementsMatch(t, tc.stored, stored)
			assert.Empty(t, live)
		})
	}
}
