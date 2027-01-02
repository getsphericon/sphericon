package connections_test

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

const otherStoreShop = "other-fixture.myshopify.com"

// everyAnswer is the authority of a caller who may take whatever a stream brings.
func everyAnswer() connections.ImportAuthority {
	allow := func() error { return nil }
	return connections.ImportAuthority{Contacts: allow, Events: allow}
}

func command(target connections.ImportTarget) connections.StreamImportCommand {
	return connections.StreamImportCommand{Target: target, Authority: everyAnswer()}
}

// reconciledStore is a Workspace with one store whose orders arrive live and are reconciled.
type reconciledStore struct {
	env     *testhelper.TestEnv
	store   *testhelper.ChangingStore
	clock   *testhelper.Clock
	account int64
	initial int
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
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(testhelper.ChangingStoreID): {ClientID: "fixture-app", ClientSecret: testhelper.ShopifyAppSecret}}
	}))
	r := &reconciledStore{env: env, store: store, clock: clock}
	r.initial = r.revenueOrders(t)
	r.account = r.connect(t, testhelper.ShopifyShop)
	// The stores were subscribed ten minutes ago, so what changes from then on is reconciled.
	clock.Advance(10 * time.Minute)
	return r
}

// member is the Workspace as its Owner acts on it.
func (r *reconciledStore) member() *scoped.Scoped {
	return scoped.New(r.env.DB, fixtures.CappedID).As(scoped.Actor{Kind: scoped.ActorUser, ID: strconv.FormatInt(fixtures.CappedOwnerID, 10)}, nil)
}

func (r *reconciledStore) module() *connections.Module {
	return testhelper.Module[*connections.Module](r.env)
}

// connect authorizes the store shop and subscribes to its orders.
func (r *reconciledStore) connect(t *testing.T, shop string) int64 {
	t.Helper()
	ctx, s := t.Context(), r.member()
	// test writes: start the OAuth authorization whose completed Connection owns the import.
	redirect, err := r.module().StartOAuth(ctx, s, connections.OAuthStartInput{
		ProviderID: testhelper.ChangingStoreID, Name: shop, Authorization: providercatalog.Fields{Values: map[string]string{"shop": shop}},
	})
	require.NoError(t, err)
	authorization, err := url.Parse(redirect)
	require.NoError(t, err)
	// test writes: a store authorizes its historical order import.
	account, err := r.module().CompleteOAuth(ctx, s, testhelper.ShopifyCallback(t, shop, authorization.Query().Get("state")))
	require.NoError(t, err)
	id := account.Connection.ID
	// test writes: the live topic whose stream the test reconciles.
	_, err = r.module().SetTopicSubscription(ctx, s, id, connections.TopicSubscriptionChange{
		TopicID: "orders", Active: true, Parameters: map[string]string{}, Origin: origin.HTTPS("app.example.com"),
	})
	require.NoError(t, err)
	// test writes: configure the import the test runs.
	_, err = r.module().SaveStreamImport(ctx, s, command(r.stream(id)), importstream.Settings{SyncMode: "backfill", Parameters: map[string]string{}})
	require.NoError(t, err)
	return id
}

func (r *reconciledStore) stream(account int64) connections.ImportTarget {
	return connections.ImportTarget{ConnectionID: account, StreamID: "orders"}
}

// changed records an order the store changed ago before now, which no webhook reports.
func (r *reconciledStore) changed(id string, ago time.Duration) {
	r.store.Change(testhelper.ShopifyShop, id, r.clock.Now().Add(-ago).Truncate(time.Second))
}

func (r *reconciledStore) revenueOrders(t *testing.T) int {
	t.Helper()
	revenue, err := testhelper.Module[*analyticsreport.UseCase](r.env).Revenue(t.Context(), scoped.New(r.env.DB, fixtures.CappedID), reportday.Last(7))
	require.NoError(t, err)
	return revenue.Current.Orders
}

// orders is how many orders the app recorded since the store was connected.
func (r *reconciledStore) orders(t *testing.T) int {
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

// reconcile is the interval of the store's orders passing and all the reconciliations then due.
func (r *reconciledStore) reconcile(t *testing.T) {
	t.Helper()
	r.clock.Advance(5 * time.Minute)
	r.tick(t)
	r.spread(t)
}

func (r *reconciledStore) assertOrders(t *testing.T, want int, msg ...any) {
	t.Helper()
	got := r.orders(t)
	assert.Equal(t, want, got, msg...)
}

// start is a Member starting the import of the store's history.
func (r *reconciledStore) start(ctx context.Context) error {
	// test writes: the run is the operation under test.
	_, err := r.module().StartStreamImport(ctx, r.member(), command(r.stream(r.account)))
	return err
}

func (r *reconciledStore) assertImported(t *testing.T) {
	t.Helper()
	run, err := r.module().ReadStreamImport(t.Context(), r.member(), command(r.stream(r.account)))
	require.NoError(t, err)
	assert.Equal(t, importstream.Complete, run.State)
}

func inBothStoreModes(t *testing.T, test func(t *testing.T, r *reconciledStore)) {
	t.Helper()
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) { test(t, setupReconciledStore(t, mode)) })
	}
}

func TestAReconciliationReadsItsWindowToTheEnd(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		for _, id := range []string{"a", "b", "c", "d", "e"} {
			r.changed(id, 5*time.Minute)
		}
		r.tick(t)
		r.assertOrders(t, 5)
	})
}

func TestAReconciliationContinuesPastItsTimeLimit(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		for _, id := range []string{"a", "b", "c"} {
			r.changed(id, 5*time.Minute)
		}
		r.store.OnRead = func(testhelper.StoreRead) error {
			r.clock.Advance(time.Hour)
			return nil
		}
		r.tick(t)
		r.assertOrders(t, 3, "every try goes on from the committed position")
	})
}

func TestAnInterruptedReconciliationContinuesFromItsPosition(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		// The orders of one instant lie on both sides of every page boundary.
		for _, id := range []string{"a", "b", "c"} {
			r.changed(id, 5*time.Minute)
		}
		down := true
		r.store.OnRead = func(read testhelper.StoreRead) error {
			if down && read.Checkpoint != "" {
				return errors.New("store outage")
			}
			return nil
		}
		r.tick(t)
		r.assertOrders(t, 1)

		down = false
		r.tick(t)
		r.assertOrders(t, 1, "a window that failed waits before it is read again")

		r.reconcile(t)
		r.assertOrders(t, 3, "the window moves only when it is read whole")
	})
}

func TestAChangeAtTheEdgeOfAWindowIsNotMissed(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		r.tick(t)
		reads := r.store.Taken()
		require.NotEmpty(t, reads)
		until := reads[0].Until
		// The store lists these only after the window was read: one changed just inside its edge, the
		// other on the edge itself.
		r.store.Change(testhelper.ShopifyShop, "inside", until.Add(-time.Second))
		r.store.Change(testhelper.ShopifyShop, "on", until)
		r.reconcile(t)
		r.assertOrders(t, 2)

		r.changed("later", 2*time.Minute+time.Second)
		r.reconcile(t)
		r.assertOrders(t, 3, "a change no webhook reported arrives by the next reconciliation")
	})
}

func TestDueReconciliationsAreSpreadAndASlowStoreDelaysNoOther(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		r.connect(t, otherStoreShop)
		r.clock.Advance(10 * time.Minute)
		for _, id := range []string{"a", "b", "c"} {
			r.changed(id, 5*time.Minute)
		}
		r.store.Change(otherStoreShop, "other", r.clock.Now().Add(-5*time.Minute))
		r.tick(t)
		shops := func(reads []testhelper.StoreRead) []string {
			return lo.Uniq(lo.Map(reads, func(read testhelper.StoreRead, _ int) string { return read.Shop }))
		}
		first := shops(r.store.Taken())
		assert.Equal(t, []string{testhelper.ShopifyShop}, first, "the other store's turn comes later")
		r.spread(t)
		later := shops(r.store.Taken())
		assert.Equal(t, []string{otherStoreShop}, later)
		r.assertOrders(t, 4)

		// A store whose every page takes long yields between pages, so the other is read meanwhile.
		for _, id := range []string{"d", "e", "f"} {
			r.changed(id, 2*time.Minute+time.Second)
		}
		r.store.OnRead = func(read testhelper.StoreRead) error {
			if read.Shop == testhelper.ShopifyShop {
				r.clock.Advance(time.Hour)
			}
			return nil
		}
		r.clock.Advance(5 * time.Minute)
		r.env.EnqueueJob(t, jobs.SweepStreamReconciliationsArgs{})
		r.env.PerformEnqueuedJobs(t, jobs.SweepStreamReconciliationsArgs{})
		r.env.PerformEnqueuedJobs(t, jobs.QueueStreamReconciliationArgs{})
		r.env.RunScheduledJobs(t, jobs.QueueStreamReconciliationArgs{})
		r.env.PerformEnqueuedJobs(t, jobs.QueueStreamReconciliationArgs{})
		r.env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
		read := lo.Map(r.store.Taken(), func(read testhelper.StoreRead, _ int) string { return read.Shop })
		// The slow store's first page, the other store's, then the rest of the slow one.
		assert.Equal(t, []string{testhelper.ShopifyShop, otherStoreShop}, read[:min(2, len(read))])
		assert.Equal(t, []string{testhelper.ShopifyShop}, lo.Uniq(read[min(2, len(read)):]))
	})
}

// historyAndChanges leaves two orders to the Member's import of history and two to the
// reconciliation.
func (r *reconciledStore) historyAndChanges() {
	r.changed("old-a", 24*time.Hour)
	r.changed("old-b", 24*time.Hour)
	r.changed("new-a", 5*time.Minute)
	r.changed("new-b", 5*time.Minute)
}

// due queues the stream's job, as the sweep does for a due stream. River gives a stream one job at
// a time, so while one is being worked this queues none.
func (r *reconciledStore) due(t *testing.T) {
	t.Helper()
	// test writes: the job of the stream the test reads.
	r.env.EnqueueJob(t, connections.StreamReadArgs{WorkspaceID: fixtures.CappedID, ConnectionID: r.account, StreamID: "orders"})
}

// work runs every read of a stream the queue allows.
func (r *reconciledStore) work(t *testing.T) {
	t.Helper()
	r.env.PerformEnqueuedJobs(t, connections.StreamReadArgs{}, jobs.OrderEventArgs{})
}

// meanwhile is what comes to read the stream while a page of it is being read.
func (r *reconciledStore) meanwhile(t *testing.T) {
	t.Helper()
	r.due(t)
	r.work(t)
}

func readChanges(reads []testhelper.StoreRead) []bool {
	return lo.Map(reads, func(read testhelper.StoreRead, _ int) bool { return read.Changes })
}

func TestAReconciliationWaitsForAMembersImport(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		ctx := context.WithoutCancel(t.Context())
		r.historyAndChanges()
		err := r.start(ctx)
		require.NoError(t, err)
		var during []testhelper.StoreRead
		r.store.OnRead = func(read testhelper.StoreRead) error {
			if read.Changes || read.Checkpoint == "" {
				return nil
			}
			r.store.OnRead = nil
			before := len(r.store.Reads())
			r.meanwhile(t)
			during = r.store.Reads()[before:]
			return nil
		}
		r.work(t)
		assert.Empty(t, during, "nothing else reads the stream while a page of the import is read")
		reads := readChanges(r.store.Taken())
		assert.Equal(t, []bool{false, false}, reads, "the reconciliation waits for the import")
		r.reconcile(t)
		reads = readChanges(r.store.Taken())
		assert.Equal(t, []bool{true, true}, reads)
		r.assertImported(t)
		r.assertOrders(t, 4)
	})
}

func TestAThrottledReconciliationIsNotAskedBeforeTheServiceSaid(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		r.changed("new-a", 5*time.Minute)
		r.store.OnRead = func(testhelper.StoreRead) error { return &providerexecutor.ThrottledError{Wait: time.Hour} }
		r.reconcile(t)
		reads := readChanges(r.store.Taken())
		require.Equal(t, []bool{true}, reads)
		for _, job := range r.env.JobRowsOf(t, connections.StreamReadArgs{}.Kind()) {
			assert.NotNil(t, job.FinalizedAt, "a job that waits would hold up an import")
		}

		r.store.OnRead = nil
		r.clock.Advance(50 * time.Minute)
		r.reconcile(t)
		assert.Empty(t, r.store.Taken(), "the service asked for an hour")
		r.clock.Advance(5 * time.Minute)
		r.reconcile(t)
		assert.NotEmpty(t, r.store.Taken())
		r.assertOrders(t, 1)
	})
}

func TestAMembersImportWaitsForAReconciliationBeingRead(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		ctx := context.WithoutCancel(t.Context())
		r.historyAndChanges()
		r.clock.Advance(time.Minute)
		var during []testhelper.StoreRead
		var started error
		r.store.OnRead = func(testhelper.StoreRead) error {
			r.store.OnRead = nil
			// A Member starts the import while the reconciliation reads a page.
			started = r.start(ctx)
			before := len(r.store.Reads())
			r.meanwhile(t) //nolint:contextcheck // the job helpers of the harness take the test's context
			during = r.store.Reads()[before:]
			return nil
		}
		r.due(t)
		r.work(t)
		require.NoError(t, started)
		assert.Empty(t, during, "nothing else reads the stream while a page of the reconciliation is read")
		reads := readChanges(r.store.Taken())
		assert.Equal(t, []bool{true, false, false}, reads, "the job turns to the import once its page is committed")
		r.reconcile(t)
		r.assertImported(t)
		r.assertOrders(t, 4)
	})
}

func TestAPausedConnectionCatchesUpAfterItResumes(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		ctx := context.WithoutCancel(t.Context())
		for _, id := range []string{"a", "b", "c"} {
			r.changed(id, 5*time.Minute)
		}
		s := r.member()
		r.store.OnRead = func(read testhelper.StoreRead) error {
			if read.Checkpoint == "" {
				return nil
			}
			r.store.OnRead = nil
			// test writes: a Member pauses the Connection while the second page is read.
			_, err := r.module().SetPaused(ctx, s, r.account, true)
			assert.NoError(t, err)
			return nil
		}
		r.tick(t)
		r.assertOrders(t, 1, "the page read while pausing moves nothing")
		r.changed("d", 5*time.Minute)
		r.reconcile(t)
		r.assertOrders(t, 1, "a paused Connection is not reconciled")

		// test writes: resuming lets the reconciliation catch up.
		_, err := r.module().SetPaused(ctx, s, r.account, false)
		require.NoError(t, err)
		r.reconcile(t)
		r.reconcile(t)
		r.assertOrders(t, 4)
	})
}

// judgeSettings is the background job of an Instance that opens stored settings with cipher and
// runs the store.
func (r *reconciledStore) judgeSettings(t *testing.T, cipher *secrets.Cipher) {
	t.Helper()
	catalog := testhelper.Module[*providercatalog.Module](r.env)
	accounts := connections.New(connections.Deps{
		Cipher: cipher, Catalog: catalog, Bus: r.env.Bus, Now: time.Now, Executor: testhelper.RunningOnly(t, r.store.Manifest()),
	})
	// test writes: the job over the stored settings is what stops and resumes the Connection.
	err := integrations.New(r.env.Bus, cipher, accounts, catalog, time.Now, integrations.Config{}).ReviewSettings(t.Context(), r.env.Unscoped)
	require.NoError(t, err)
}

func TestAStoppedConnectionIsNotReconciled(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		keyset, err := secrets.GenerateKeysetBase64()
		require.NoError(t, err)
		lost, err := secrets.NewCipher(keyset)
		require.NoError(t, err)
		r.changed("a", 5*time.Minute)
		// The key the settings open for, or another.
		r.judgeSettings(t, lost)
		r.reconcile(t)
		assert.Empty(t, r.store.Taken())

		r.judgeSettings(t, r.env.Cipher)
		r.reconcile(t)
		r.assertOrders(t, 1)
	})
}
