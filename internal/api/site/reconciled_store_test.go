package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// reconciledStore is a Workspace with one store whose orders arrive live and are reconciled.
type reconciledStore struct {
	env       *testhelper.TestEnv
	store     *testhelper.ChangingStore
	clock     *testhelper.Clock
	owner     *siteapi.Client
	workspace siteapi.EntityID
	account   siteapi.EntityID
	initial   int64
}

func setupReconciledStore(t *testing.T, mode string) *reconciledStore {
	t.Helper()
	store := testhelper.NewChangingStore(t)
	var execution testhelper.Option
	if mode == "grpc" {
		execution = testhelper.ConfiguredProviderExecution(t, store.Provider())
	} else {
		execution = testhelper.WithEmbeddedProvider(store.Provider())
	}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, execution, testhelper.WithClock(clock.Now), testhelper.WithConfig(func(cfg *config.Config) {
		cfg.AppURL = origin.HTTPS("app.example.com")
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(testhelper.ChangingStoreID): {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
	}))
	r := &reconciledStore{
		env: env, store: store, clock: clock, owner: env.SiteActor(t, fixtures.CappedOwnerEmail),
		workspace: testhelper.EID[siteapi.EntityID](fixtures.CappedID),
	}
	r.initial = r.revenueOrders(t)
	r.account = r.connect(t, shopifyFixtureShop)
	// The stores were subscribed ten minutes ago, so what changes from then on is reconciled.
	clock.Advance(10 * time.Minute)
	return r
}

// connect authorizes the store shop and subscribes to its orders.
func (r *reconciledStore) connect(t *testing.T, shop string) siteapi.EntityID {
	t.Helper()
	account := connectShopifyImport(t, r.owner, r.workspace, testhelper.ChangingStoreID, shop, siteapi.OptEntityID{})
	// test writes: the live topic whose stream the test reconciles.
	_, err := r.owner.SiteConnectionsPutTopicSubscription(t.Context(), &siteapi.SiteTopicSubscriptionChange{
		Active: true, Parameters: siteapi.ConnectionSettings{},
	}, siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: r.workspace, ConnectionID: account.ID, TopicID: "orders"})
	require.NoError(t, err)
	saveStreamImport(t, r.owner, r.stream(account.ID), &siteapi.SetStreamImportInput{SyncMode: "backfill", Parameters: siteapi.ImportStreamParameters{}})
	return account.ID
}

func (r *reconciledStore) stream(account siteapi.EntityID) streamImportAt {
	return streamImportAt{WorkspaceID: r.workspace, ConnectionID: account, StreamID: "orders"}
}

// changed records an order the store changed ago before now, which no webhook reports.
func (r *reconciledStore) changed(id string, ago time.Duration) {
	r.store.Change(shopifyFixtureShop, id, r.clock.Now().Add(-ago).Truncate(time.Second))
}

func (r *reconciledStore) revenueOrders(t *testing.T) int64 {
	t.Helper()
	return int64(revenueOf(t, r.owner, r.workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)).Current.Orders)
}

// orders is how many orders the app recorded since the store was connected.
func (r *reconciledStore) orders(t *testing.T) int64 {
	t.Helper()
	return r.revenueOrders(t) - r.initial
}

// tick is the periodic sweep and the work it queues for at once; what it spreads further waits.
func (r *reconciledStore) tick(t *testing.T) {
	t.Helper()
	r.env.EnqueueJob(t, jobs.SweepStreamReconciliationsArgs{})
	r.env.PerformEnqueuedJobs(t, jobs.SweepStreamReconciliationsArgs{}, jobs.QueueStreamReconciliationArgs{},
		connections.StreamReadArgs{}, jobs.OrderEventArgs{})
}

// spread works what a tick spread over the time until the next one.
func (r *reconciledStore) spread(t *testing.T) {
	t.Helper()
	r.env.RunScheduledJobs(t, jobs.QueueStreamReconciliationArgs{})
	r.env.PerformEnqueuedJobs(t, jobs.QueueStreamReconciliationArgs{}, connections.StreamReadArgs{}, jobs.OrderEventArgs{})
}

func (r *reconciledStore) assertOrders(t *testing.T, want int64, msg ...any) {
	t.Helper()
	got := r.orders(t)
	assert.Equal(t, want, got, msg...)
}

func inBothStoreModes(t *testing.T, test func(t *testing.T, r *reconciledStore)) {
	t.Helper()
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) { test(t, setupReconciledStore(t, mode)) })
	}
}
