package site_test

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

const (
	changingStoreID = "fixture-changes"
	otherStoreShop  = "other-fixture.myshopify.com"
)

// storeRead is one page of a store's orders the app asked for.
type storeRead struct {
	shop string
	// changes says a reconciliation read it, from and until bounding its window; otherwise an import
	// of history did.
	changes     bool
	from, until time.Time
	checkpoint  string
}

// changingStore is a commerce adapter whose stores' orders a test changes. It lists them by the time
// of their change, one a page, and pages by the last one given, so orders of one instant are told
// apart by their ids.
type changingStore struct {
	remoteStore

	mu     sync.Mutex
	orders map[string]map[string]time.Time
	reads  []storeRead
	// onRead, when set, runs before a page is read; its error is the read's, a ThrottledError the
	// answer of a service that asks for its wait.
	onRead func(storeRead) error
	// down answers every account check as an outage.
	down   atomic.Bool
	checks atomic.Int32
}

func (s *changingStore) Provider() providerexec.Provider {
	provider := s.remoteStore.Provider()
	provider.Connection, provider.ImportStreams = s, s
	return provider
}

func (s *changingStore) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	s.checks.Add(1)
	if s.down.Load() {
		return &v1.CheckConnectionResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}}, nil
	}
	return s.shopify.Connection.CheckConnection(ctx, req)
}

func (s *changingStore) change(shop, id string, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.orders[shop] == nil {
		s.orders[shop] = map[string]time.Time{}
	}
	s.orders[shop][id] = at.UTC()
}

// taken is the reads since the last call.
func (s *changingStore) taken() []storeRead {
	s.mu.Lock()
	defer s.mu.Unlock()
	reads := s.reads
	s.reads = nil
	return reads
}

func (s *changingStore) ReadImportPage(_ context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	read := storeRead{shop: req.GetAccountId(), checkpoint: string(req.GetCheckpoint())}
	bound := req.GetWindow().GetOccurredBefore()
	if from := req.GetWindow().GetUpdatedFrom(); from != "" {
		read.changes, bound = true, req.GetWindow().GetUpdatedUntil()
		at, err := time.Parse(time.RFC3339Nano, from)
		if err != nil {
			return nil, err
		}
		read.from = at
	}
	until, err := time.Parse(time.RFC3339Nano, bound)
	if err != nil {
		return nil, err
	}
	read.until = until
	s.mu.Lock()
	s.reads = append(s.reads, read)
	hook := s.onRead
	s.mu.Unlock()
	if hook != nil {
		err := hook(read)
		if throttled, ok := errors.AsType[*providerexecutor.ThrottledError](err); ok {
			return &v1.ReadImportPageResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(throttled.Wait)}}, nil
		}
		if err != nil {
			return nil, err
		}
	}
	return s.page(read), nil
}

// position is the checkpoint of a page that ended with the order id. The caller holds s.mu.
func (s *changingStore) position(shop, id string) string {
	return s.orders[shop][id].Format("2006-01-02T15:04:05.000000000") + "|" + id
}

func (s *changingStore) page(read storeRead) *v1.ReadImportPageResponse {
	s.mu.Lock()
	defer s.mu.Unlock()
	position := func(id string) string { return s.position(read.shop, id) }
	var ids []string
	for id, at := range s.orders[read.shop] {
		if !at.Before(read.from) && at.Before(read.until) && position(id) > read.checkpoint {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b string) int { return cmp.Compare(position(a), position(b)) })
	if len(ids) == 0 {
		return &v1.ReadImportPageResponse{Complete: true}
	}
	id := ids[0]
	page := &v1.ReadImportPageResponse{Complete: len(ids) == 1}
	if !page.GetComplete() {
		page.Checkpoint = []byte(position(id))
	}
	page.Operations = []*v1.ImportOperation{{Effect: &v1.ImportOperation_Event{Event: &v1.EventSourceResult{
		Operation: &v1.EventSourceResult_Order{Order: &v1.Order{
			ExternalId: id, Email: fixtures.ContactCappedDanEmail,
			OccurredAt: s.orders[read.shop][id].Format(time.RFC3339), UpdatedAt: s.orders[read.shop][id].Format(time.RFC3339),
			Currency: "USD", Total: "9.00",
		}},
	}}}}
	return page
}

// reconciledStore is a Workspace with one store whose orders arrive live and are reconciled.
type reconciledStore struct {
	env       *testhelper.TestEnv
	store     *changingStore
	clock     *testhelper.Clock
	owner     *siteapi.Client
	workspace siteapi.EntityID
	account   siteapi.EntityID
	initial   int64
}

func setupReconciledStore(t *testing.T, mode string) *reconciledStore {
	t.Helper()
	upstream := &orderImportFixture{}
	store := &changingStore{
		id: changingStoreID,
		shopify: shopify.New(&http.Client{
			Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
				return upstream.reply(t, req)
			}),
		}),
		orders: map[string]map[string]time.Time{},
	}
	var execution testhelper.Option
	if mode == "grpc" {
		execution = configuredProviderExecution(t, store.Provider())
	} else {
		execution = testhelper.WithEmbeddedProvider(store.Provider())
	}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, execution, testhelper.WithClock(clock.Now), testhelper.WithConfig(func(cfg *config.Config) {
		cfg.AppURL = origin.HTTPS("app.example.com")
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(changingStoreID): {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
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
	account := connectShopifyImport(t, r.owner, r.workspace, changingStoreID, shop, siteapi.OptEntityID{})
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
	r.store.change(shopifyFixtureShop, id, r.clock.Now().Add(-ago).Truncate(time.Second))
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

// reconcile is the interval of the store's orders passing and all the reconciliations then due.
func (r *reconciledStore) reconcile(t *testing.T) {
	t.Helper()
	r.clock.Advance(5 * time.Minute)
	r.tick(t)
	r.spread(t)
}

func (r *reconciledStore) assertOrders(t *testing.T, want int64, msg ...any) {
	t.Helper()
	got := r.orders(t)
	assert.Equal(t, want, got, msg...)
}

func (r *reconciledStore) assertImported(t *testing.T) {
	t.Helper()
	run := readStreamImport(t, r.owner, r.stream(r.account))
	assert.Equal(t, siteapi.StreamImportStateComplete, run.State)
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
		r.store.onRead = func(storeRead) error {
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
		r.store.onRead = func(read storeRead) error {
			if down && read.checkpoint != "" {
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
		reads := r.store.taken()
		require.NotEmpty(t, reads)
		until := reads[0].until
		// The store lists these only after the window was read: one changed just inside its edge, the
		// other on the edge itself.
		r.store.change(shopifyFixtureShop, "inside", until.Add(-time.Second))
		r.store.change(shopifyFixtureShop, "on", until)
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
		r.store.change(otherStoreShop, "other", r.clock.Now().Add(-5*time.Minute))
		r.tick(t)
		shops := func(reads []storeRead) []string {
			return lo.Uniq(lo.Map(reads, func(read storeRead, _ int) string { return read.shop }))
		}
		assert.Equal(t, []string{shopifyFixtureShop}, shops(r.store.taken()), "the other store's turn comes later")
		r.spread(t)
		assert.Equal(t, []string{otherStoreShop}, shops(r.store.taken()))
		r.assertOrders(t, 4)

		// A store whose every page takes long yields between pages, so the other is read meanwhile.
		for _, id := range []string{"d", "e", "f"} {
			r.changed(id, 2*time.Minute+time.Second)
		}
		r.store.onRead = func(read storeRead) error {
			if read.shop == shopifyFixtureShop {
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
		read := lo.Map(r.store.taken(), func(read storeRead, _ int) string { return read.shop })
		// The slow store's first page, the other store's, then the rest of the slow one.
		assert.Equal(t, []string{shopifyFixtureShop, otherStoreShop}, read[:min(2, len(read))])
		assert.Equal(t, []string{shopifyFixtureShop}, lo.Uniq(read[min(2, len(read)):]))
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
	r.env.EnqueueJob(t, connections.StreamReadArgs{
		WorkspaceID: fixtures.CappedID, ConnectionID: testhelper.Key(r.account), StreamID: "orders",
	})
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

func readChanges(reads []storeRead) []bool {
	return lo.Map(reads, func(read storeRead, _ int) bool { return read.changes })
}

func TestAReconciliationWaitsForAMembersImport(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		ctx := context.WithoutCancel(t.Context())
		r.historyAndChanges()
		// test writes: the run is the operation under test.
		_, err := r.owner.SiteStreamImportsStart(ctx, siteapi.SiteStreamImportsStartParams(r.stream(r.account)))
		require.NoError(t, err)
		var during []storeRead
		r.store.onRead = func(read storeRead) error {
			if read.changes || read.checkpoint == "" {
				return nil
			}
			r.store.onRead = nil
			before := len(r.store.reads)
			r.meanwhile(t)
			during = slices.Clone(r.store.reads[before:])
			return nil
		}
		r.work(t)
		assert.Empty(t, during, "nothing else reads the stream while a page of the import is read")
		reads := readChanges(r.store.taken())
		assert.Equal(t, []bool{false, false}, reads, "the reconciliation waits for the import")
		r.reconcile(t)
		reads = readChanges(r.store.taken())
		assert.Equal(t, []bool{true, true}, reads)
		r.assertImported(t)
		r.assertOrders(t, 4)
	})
}

func TestAThrottledReconciliationIsNotAskedBeforeTheServiceSaid(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		r.changed("new-a", 5*time.Minute)
		r.store.onRead = func(storeRead) error { return &providerexecutor.ThrottledError{Wait: time.Hour} }
		r.reconcile(t)
		reads := readChanges(r.store.taken())
		require.Equal(t, []bool{true}, reads)
		for _, job := range r.env.JobRowsOf(t, connections.StreamReadArgs{}.Kind()) {
			assert.NotNil(t, job.FinalizedAt, "a job that waits would hold up an import")
		}

		r.store.onRead = nil
		r.clock.Advance(50 * time.Minute)
		r.reconcile(t)
		assert.Empty(t, r.store.taken(), "the service asked for an hour")
		r.clock.Advance(5 * time.Minute)
		r.reconcile(t)
		assert.NotEmpty(t, r.store.taken())
		r.assertOrders(t, 1)
	})
}

func TestAMembersImportWaitsForAReconciliationBeingRead(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		ctx := context.WithoutCancel(t.Context())
		r.historyAndChanges()
		r.clock.Advance(time.Minute)
		var during []storeRead
		var started error
		r.store.onRead = func(storeRead) error {
			r.store.onRead = nil
			// test writes: a Member starts the import while the reconciliation reads a page.
			_, started = r.owner.SiteStreamImportsStart(ctx, siteapi.SiteStreamImportsStartParams(r.stream(r.account)))
			before := len(r.store.reads)
			r.meanwhile(t) //nolint:contextcheck // the job helpers of the harness take the test's context
			during = slices.Clone(r.store.reads[before:])
			return nil
		}
		r.due(t)
		r.work(t)
		require.NoError(t, started)
		assert.Empty(t, during, "nothing else reads the stream while a page of the reconciliation is read")
		reads := readChanges(r.store.taken())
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
		connection := siteapi.SiteConnectionsPauseParams{WorkspaceID: r.workspace, ConnectionID: r.account}
		r.store.onRead = func(read storeRead) error {
			if read.checkpoint == "" {
				return nil
			}
			r.store.onRead = nil
			// test writes: a Member pauses the Connection while the second page is read.
			_, err := r.owner.SiteConnectionsPause(ctx, connection)
			assert.NoError(t, err)
			return nil
		}
		r.tick(t)
		r.assertOrders(t, 1, "the page read while pausing moves nothing")
		r.changed("d", 5*time.Minute)
		r.reconcile(t)
		r.assertOrders(t, 1, "a paused Connection is not reconciled")

		// test writes: resuming lets the reconciliation catch up.
		_, err := r.owner.SiteConnectionsResume(ctx, siteapi.SiteConnectionsResumeParams(connection))
		require.NoError(t, err)
		r.reconcile(t)
		r.reconcile(t)
		r.assertOrders(t, 4)
	})
}

func TestAStoppedConnectionIsNotReconciled(t *testing.T) {
	inBothStoreModes(t, func(t *testing.T, r *reconciledStore) {
		t.Helper()
		keyset, err := secrets.GenerateKeysetBase64()
		require.NoError(t, err)
		lost, err := secrets.NewCipher(keyset)
		require.NoError(t, err)
		judge := func(cipher *secrets.Cipher) {
			// test writes: the background job of an Instance, with the key the settings open for or another.
			review(t.Context(), t, r.env, cipher, &listing{manifests: []*v1.ProviderManifest{r.store.Manifest()}})
		}
		r.changed("a", 5*time.Minute)
		judge(lost)
		r.reconcile(t)
		assert.Empty(t, r.store.taken())

		judge(r.env.Cipher)
		r.reconcile(t)
		r.assertOrders(t, 1)
	})
}
