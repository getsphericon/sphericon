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
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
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

// takingsStore is the first store of Takings Stores with its past orders to import. Its orders come in two pages, and the
// second is out of reach the first time it is asked for. The second store has one page.
type takingsStore struct {
	*liveStore

	upstream *orderImportFixture
}

func newTakingsStore(t *testing.T, mode string) *takingsStore {
	t.Helper()
	upstream := &orderImportFixture{onResume: func() {}}
	s := &takingsStore{upstream: upstream, liveStore: &liveStore{
		storeRow: storeRow{
			fixtures.TakingsStoresID, fixtures.ConnectionTakingsStoreID, fixtures.TakingsOwnerWandaEmail, "takings.myshopify.com",
			callbackOf(fixtures.ConnectionTakingsStoreID),
		},
		webhooks: &upstream.webhooks, orders: &upstream.orders, clock: testhelper.NewClock(time.Now().Truncate(time.Second)),
	}}
	s.soldAt = s.clock.Now()
	upstream.importedAt = s.clock.Now().Add(-24 * time.Hour)
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(shopify.New(&http.Client{Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
		// The store's script gives a second page to one shop alone.
		scripted := req.Clone(req.Context())
		if req.URL.Host == s.shop {
			scripted.URL.Host = shopifyFixtureShop
		}
		return upstream.reply(t, scripted)
	})})))
	s.env = testhelper.Setup(t, testhelper.WithProviderExecutor(accountCapabilityExecutor(t, registry, mode == "grpc")), testhelper.WithClock(s.clock.Now),
		testhelper.WithConfig(func(cfg *config.Config) {
			cfg.AppURL = origin.HTTPS("app.example.com")
			cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(shopify.ID): {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
		}))
	return s
}

// imports runs the import of the account's stream until no page of it waits to run at once.
func (s *takingsStore) imports(t *testing.T, account int64, stream string) {
	t.Helper()
	// test writes: a sequence under test, the import the caller asks about.
	_, err := testhelper.Module[*connections.Module](s.env).StartStreamImport(t.Context(), s.scope(), streamOf(account, stream))
	require.NoError(t, err)
	s.env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
}

// interrupted is the import of the store's orders whose second page is out of reach.
func (s *takingsStore) interrupted(t *testing.T) {
	t.Helper()
	s.imports(t, s.account, "orders")
}

// retried reads the page that waits to be tried again.
func (s *takingsStore) retried(t *testing.T) {
	t.Helper()
	s.env.RunScheduledJobs(t, connections.StreamReadArgs{})
	s.env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
}

// authorizedAgain is the store whose Owner authorizes its Connection anew.
func (s *takingsStore) authorizedAgain(t *testing.T) {
	t.Helper()
	module := testhelper.Module[*connections.Module](s.env)
	wanda := s.env.Bus.Act(s.scope(), events.Actor{Kind: events.ActorUser, ID: testhelper.ID(int64(fixtures.TakingsOwnerWandaID))})
	// test writes: a sequence under test, the authorization that falls between two pages of the import.
	address, err := module.StartOAuth(t.Context(), wanda, connections.OAuthStartInput{
		ProviderID: shopify.ID, Name: "Takings store", Authorization: map[string]string{"shop": s.shop}, ConnectionID: s.account,
	})
	require.NoError(t, err)
	redirect, err := url.Parse(address)
	require.NoError(t, err)
	// test writes: as above.
	_, err = module.CompleteOAuth(t.Context(), wanda, testhelper.ShopifyCallback(t, s.shop, redirect.Query().Get("state")))
	require.NoError(t, err)
}

func (s *takingsStore) importParams(stream string) siteapi.SiteStreamImportsGetParams {
	return siteapi.SiteStreamImportsGetParams{WorkspaceID: eid(s.workspace), ConnectionID: eid(s.account), StreamID: stream}
}

// An import that a page interrupts waits with what it has read, and goes on from that page. The store's script asserts that
// the page is the saved one and that the import still ends where it did when it began.
func TestAnInterruptedOrderImportGoesOnFromItsPage(t *testing.T) {
	for name, tc := range map[string]struct {
		mode      string
		then      func(t *testing.T, s *takingsStore)
		state     siteapi.StreamImportState
		processed int64
	}{
		"while the page is out of reach": {"embedded", func(*testing.T, *takingsStore) {}, siteapi.StreamImportStateRunning, 1},
		"out of reach of the remote executor": {
			"grpc", func(*testing.T, *takingsStore) {}, siteapi.StreamImportStateRunning, 1,
		},
		"while another stream is imported": {
			"embedded", func(t *testing.T, s *takingsStore) { t.Helper(); s.imports(t, s.account, "customers") }, siteapi.StreamImportStateRunning, 1,
		},
		"once the page is there":        {"embedded", func(t *testing.T, s *takingsStore) { t.Helper(); s.retried(t) }, siteapi.StreamImportStateComplete, 2},
		"there for the remote executor": {"grpc", func(t *testing.T, s *takingsStore) { t.Helper(); s.retried(t) }, siteapi.StreamImportStateComplete, 2},
		"after the store is authorized again": {
			"embedded", func(t *testing.T, s *takingsStore) { t.Helper(); s.authorizedAgain(t); s.retried(t) }, siteapi.StreamImportStateComplete, 2,
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := newTakingsStore(t, tc.mode)
			s.interrupted(t)
			tc.then(t, s)
			wanda := s.env.SiteActor(t, s.owner)

			run, err := wanda.SiteStreamImportsGet(t.Context(), s.importParams("orders"))

			require.NoError(t, err)
			assert.Equal(t, tc.state, run.State)
			assert.Equal(t, siteapi.StreamImportProgress{Processed: tc.processed}, run.Progress)
		})
	}
}

// Another stream of the store is imported to its end while the page of the orders waits, and stays so once they are read.
func TestAnotherStreamIsImportedBesideAWaitingOne(t *testing.T) {
	s := newTakingsStore(t, "embedded")
	s.interrupted(t)
	s.imports(t, s.account, "customers")
	s.retried(t)
	wanda := s.env.SiteActor(t, s.owner)

	run, err := wanda.SiteStreamImportsGet(t.Context(), s.importParams("customers"))

	require.NoError(t, err)
	assert.Equal(t, siteapi.StreamImportStateComplete, run.State)
}

// Two past orders of the store and one of the second store, which has the same number, and a purchase the store tells of
// twice, the first time while the last page of its import is read. Each counts once, and only the purchase is news.
func TestImportedAndLiveOrdersCountOnceEach(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			s := newTakingsStore(t, mode)
			s.interrupted(t)
			s.clock.Advance(time.Minute)
			s.soldAt = s.clock.Now()
			s.upstream.onResume = func() { s.sells(t, "44", "8.00", "USD", fixtures.ContactTakingsStoresDanEmail) }
			s.retried(t)
			s.imports(t, fixtures.ConnectionTakingsSecondStoreID, "orders")
			s.sells(t, "44", "8.00", "USD", fixtures.ContactTakingsStoresDanEmail)
			s.work(t)
			wanda := s.env.SiteActor(t, s.owner)

			revenue, err := wanda.SiteAnalyticsRevenue(t.Context(), s.weekParams())

			require.NoError(t, err)
			assert.Equal(t, siteapi.MoneyAmount("46.00"), revenue.Current.Total)
			assert.Equal(t, int32(3), revenue.Current.Orders)
			orders := s.scope().Order().Query().AllX(t.Context())
			bought := lo.Map(orders, func(o *ent.Order, _ int) string { return fmt.Sprint(o.OrderID, " of ", lo.FromPtr(o.ContactID)) })
			dan := fmt.Sprint(" of ", fixtures.ContactTakingsStoresDanID)
			first, news := "gid://shopify/Order/42", "gid://shopify/Order/44"
			assert.ElementsMatch(t, []string{first + dan, first + dan, news + dan}, bought)
			completions := s.env.StoredEvents(t, "Order Completed")
			told := lo.FilterMap(completions, func(e *ent.Event, _ int) (string, bool) {
				return fmt.Sprint(e.Properties["order_store"], " ", e.Properties["order_id"]), e.WorkspaceID == s.workspace
			})
			assert.ElementsMatch(t, []string{"takings.myshopify.com " + first, "takings-second.myshopify.com " + first, "takings.myshopify.com " + news}, told)
			live := liveOrderFacts(t, s.env, s.workspace)
			assert.Equal(t, []string{"Order Completed 44 8"}, live)
		})
	}
}

func TestAnOrderImportOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteStreamImportsGetParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(fixtures.ConnectionTakingsStoreID), StreamID: "orders"}

	_, err := jane.SiteStreamImportsGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestAnImportIsRefusedASyncModeItsStreamDoesNotOffer(t *testing.T) {
	s := newTakingsStore(t, "embedded")
	before := s.scope().ConnectionImportStream().Query().
		Where(connectionimportstream.ConnectionID(s.account), connectionimportstream.StreamID("orders")).OnlyX(t.Context())
	wanda := s.env.SiteActor(t, s.owner)
	params := siteapi.SiteStreamImportsUpdateParams(s.importParams("orders"))
	form := &siteapi.SetStreamImportInput{SyncMode: "unknown", Parameters: siteapi.ImportStreamParameters{}}

	_, err := wanda.SiteStreamImportsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	after := s.env.Unscoped.ConnectionImportStream.GetX(t.Context(), before.ID)
	assert.Equal(t, before.Settings, after.Settings)
	assert.Equal(t, before.Revision, after.Revision)
}

// Authorizing a store and registering its live orders is no activity, and an import that never started is no use of it.
func TestTheDataSourceOfTheStoresSaysWhatItIsUsedFor(t *testing.T) {
	for name, tc := range map[string]struct {
		before func(t *testing.T, s *takingsStore)
		uses   []siteapi.ServiceUse
		// active is when the stores were last heard, "" when never.
		active func(s *takingsStore) string
	}{
		"before an import": {
			func(*testing.T, *takingsStore) {}, []siteapi.ServiceUse{siteapi.ServiceUseEvents}, func(*takingsStore) string { return "" },
		},
		"while one waits": {
			func(t *testing.T, s *takingsStore) { t.Helper(); s.interrupted(t) }, []siteapi.ServiceUse{siteapi.ServiceUseImports, siteapi.ServiceUseEvents},
			func(s *takingsStore) string { return s.clock.Now().UTC().Format(time.RFC3339) },
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := newTakingsStore(t, "embedded")
			tc.before(t, s)
			wanda := s.env.SiteActor(t, s.owner)

			sources, err := wanda.SiteDataSourcesList(t.Context(), siteapi.SiteDataSourcesListParams{WorkspaceID: eid(s.workspace)})

			require.NoError(t, err)
			require.Equal(t, []string{shopify.ID}, lo.Map(sources, dataSourceProviderID))
			source := shopifySource(sources)
			stores := lo.Map(source.ConnectionActivity, func(store siteapi.SiteConnectionActivity, _ int) siteapi.EntityID { return store.ConnectionID })
			assert.Equal(t, tc.uses, source.Uses)
			active := lo.Ternary(source.LastActivityAt.Null, "", time.Time(source.LastActivityAt.Value).UTC().Format(time.RFC3339))
			assert.Equal(t, tc.active(s), active)
			assert.Equal(t, int32(2), source.ConnectionCount)
			assert.Equal(t, int32(2), source.EnabledCount)
			assert.Equal(t, int32(0), source.AttentionCount)
			assert.ElementsMatch(t, []siteapi.EntityID{eid(fixtures.ConnectionTakingsStoreID), eid(fixtures.ConnectionTakingsSecondStoreID)}, stores)
		})
	}
}
