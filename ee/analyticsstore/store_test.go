package analyticsstore_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/analyticsstore"
	"github.com/getsphericon/sphericon/ee/domain/insights/analyticsclient"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/order"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/fixtures/conditioncorpus"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

const token = "store-token"

func configFor(t *testing.T, key string) analyticsstore.Config {
	t.Helper()
	return configOn(testhelper.RealDBURL(t), t.TempDir(), key)
}

// configOn is the config of a store reading the database at url into dir.
func configOn(url, dir, key string) analyticsstore.Config {
	return analyticsstore.Config{
		DatabaseURL:  url,
		Dir:          dir,
		Token:        token,
		LicenseKey:   key,
		VerifyingKey: licensekey.VerifyingKey(true),
		MemoryLimit:  "512MB",
		Threads:      2,
		Sweep:        time.Hour,
	}
}

func licenseKey(t *testing.T, features ...licensekey.Feature) string {
	t.Helper()
	key, err := licensekey.Issue(licensekey.DevPrivateKey(), nil, features...)
	require.NoError(t, err)
	return key
}

// startStore runs a licensed store over a copy of the fixtures and serves its API.
func startStore(t *testing.T) *httptest.Server {
	t.Helper()
	srv, _ := startCountingStore(t)
	return srv
}

// startCountingStore is startStore that also counts the tests POSTed to it.
func startCountingStore(t *testing.T) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	return launch(t, configFor(t, licenseKey(t, licensekey.FeatureAnalyticsStore)))
}

// launch runs the store of cfg and serves its API, counting the tests POSTed to it.
func launch(t *testing.T, cfg analyticsstore.Config) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	store, err := analyticsstore.New(cfg)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- store.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	asked := new(atomic.Int64)
	handler := store.Handler()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			asked.Add(1)
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, asked
}

func clientOf(srv *httptest.Server, lag time.Duration) *analyticsclient.Client {
	return analyticsclient.New(analyticsclient.Config{URL: srv.URL, Token: token, Lag: lag, Timeout: 10 * time.Second}, time.Now, srv.Client())
}

// awaitLoaded waits until the store reports every Workspace loaded.
func awaitLoaded(t *testing.T, srv *httptest.Server, workspaces ...int64) {
	t.Helper()
	for _, ws := range workspaces {
		require.Eventually(t, func() bool {
			req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, fmt.Sprintf("%s/v1/workspaces/%d", srv.URL, ws), nil)
			req.Header.Set("Authorization", "Bearer "+token)
			resp, err := srv.Client().Do(req)
			if err != nil {
				return false
			}
			defer func() { _ = resp.Body.Close() }()
			var state struct{ State string }
			_ = json.NewDecoder(resp.Body).Decode(&state)
			return state.State == "loaded"
		}, time.Minute, 50*time.Millisecond, "Workspace %d loads", ws)
	}
}

// awaitLoadedPast waits until the Workspace is loaded as of a horizon past the transaction xid: a load
// that stopped at the horizon of an older transaction still open (another test's) is behind the rows
// written before xid.
func awaitLoadedPast(t *testing.T, srv *httptest.Server, ws int64, xid uint64) {
	t.Helper()
	require.Eventually(t, func() bool {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, fmt.Sprintf("%s/v1/workspaces/%d", srv.URL, ws), nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := srv.Client().Do(req)
		if err != nil {
			return false
		}
		defer func() { _ = resp.Body.Close() }()
		var state struct {
			State   string
			Horizon uint64
		}
		_ = json.NewDecoder(resp.Body).Decode(&state)
		return state.State == "loaded" && state.Horizon > xid
	}, time.Minute, 50*time.Millisecond, "Workspace %d loads past the transaction %d", ws, xid)
}

// call is one ask of the port: the tests, and whether the store answered them.
type call struct {
	tests    []condition.SetTest
	answered bool
}

// recording is a source that remembers each ask and whether the store answered it.
type recording struct {
	inner condition.EventSets
	calls []call
}

func (r *recording) Sets(ctx context.Context, ws int64, tests []condition.SetTest) (condition.SetAnswer, error) {
	a, err := r.inner.Sets(ctx, ws, tests)
	r.calls = append(r.calls, call{tests: tests, answered: a.Sets != nil})
	return a, err
}

// only is the one ask a Condition makes.
func (r *recording) only(t *testing.T) call {
	t.Helper()
	require.NotEmpty(t, r.calls, "the Condition asked the port")
	return r.calls[0]
}

// answeredBy is how many of the calls the store answered.
func answeredBy(calls []call) int {
	return len(lo.Filter(calls, func(c call, _ int) bool { return c.answered }))
}

// The corpus gives the Postgres Contacts through the port, every Event test from the store.
func TestTheCorpusGivesTheSameContactsThroughTheStore(t *testing.T) {
	env := testhelper.Setup(t)
	bus := testhelper.Module[*events.Bus](env)
	srv := startStore(t)
	cases := conditioncorpus.Cases()
	awaitLoaded(t, srv, lo.Uniq(lo.Map(cases, func(c conditioncorpus.Case, _ int) int64 { return c.Workspace }))...)
	var asked []call
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			s := env.DB.Scoped(c.Workspace)
			src := &recording{inner: clientOf(srv, time.Hour)}
			var matched, leftOut []int64
			err := bus.WithinSnapshotTx(t.Context(), s, func(ts *ent.Scoped) error {
				m, err := condition.NewReadingSets(time.Now, src).WithSetsOf(t.Context(), ts, c.Condition)
				require.NoError(t, err)
				matched, leftOut = conditioncorpus.Verdicts(t, m, ts, c)
				return nil
			})
			require.NoError(t, err)
			got := src.only(t)
			asked = append(asked, got)

			conditioncorpus.AssertVerdicts(t, c, matched, leftOut)
			assert.True(t, got.answered, "the store answers every Event test and every Order test")
		})
	}
	assert.GreaterOrEqual(t, answeredBy(asked), 50, "the corpus's Event tests were read from the store")
}

func TestAStoreWithoutTheLicenseRefusesToServe(t *testing.T) {
	_, err := analyticsstore.New(configFor(t, licenseKey(t, licensekey.FeatureAudit)))
	require.ErrorContains(t, err, "analytics_store")

	_, err = analyticsstore.New(configFor(t, ""))
	require.ErrorContains(t, err, "analytics_store")
}

func TestARequestWithoutTheTokenIsRefused(t *testing.T) {
	srv := startStore(t)

	resp, err := srv.Client().Post(srv.URL+"/v1/workspaces/1/sets", "application/json", nil)
	require.NoError(t, err)
	_ = resp.Body.Close()

	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAWorkspaceNotLoadedFallsBackToPostgres(t *testing.T) {
	srv := startStore(t)
	test := condition.SetTest{Event: &condition.EventSetTest{Action: "page_view", Times: 1}}

	got, err := clientOf(srv, time.Hour).Sets(t.Context(), 987654321, []condition.SetTest{test})

	require.NoError(t, err)
	assert.Nil(t, got.Sets, "a Workspace the store has not loaded is answered by Postgres")
}

func TestAnAnswerBehindTheLagFallsBackToPostgres(t *testing.T) {
	srv := startStore(t)
	awaitLoaded(t, srv, workspaceOfTheCorpus(t))
	test := condition.SetTest{Event: &condition.EventSetTest{Action: "page_view", Times: 1}}
	ws := workspaceOfTheCorpus(t)

	fresh, err := clientOf(srv, time.Hour).Sets(t.Context(), ws, []condition.SetTest{test})
	require.NoError(t, err)
	behind, err := clientOf(srv, time.Nanosecond).Sets(t.Context(), ws, []condition.SetTest{test})
	require.NoError(t, err)

	assert.NotNil(t, fresh.Sets)
	assert.Nil(t, behind.Sets)
}

func workspaceOfTheCorpus(t *testing.T) int64 {
	t.Helper()
	return conditioncorpus.Cases()[0].Workspace
}

func TestAStoppedStoreFallsBackToPostgres(t *testing.T) {
	srv := startStore(t)
	c := clientOf(srv, time.Hour)
	srv.Close()

	got, err := c.Sets(t.Context(), workspaceOfTheCorpus(t), []condition.SetTest{{Event: &condition.EventSetTest{Action: "page_view", Times: 1}}})

	require.NoError(t, err)
	assert.Nil(t, got.Sets)
}

// previewClicked is how many Dunder Contacts clicked an email at least once, as the site API counts
// a Segment preview.
func previewClicked(t *testing.T, env *testhelper.TestEnv) int32 {
	t.Helper()
	c := env.SiteActor(t, fixtures.DunderOwnerDwightEmail)
	cond := testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[`+
		`{"kind":"event","selection":{"kind":"system","action":"message.clicked","channels":["email"]},"operator":"atLeast","times":1}]}`)
	// test writes: the Segment preview is the operation under test
	out, err := c.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{Condition: siteapi.NewOptSegmentConditionInput(cond)},
		siteapi.SiteSegmentsPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DunderID)})
	require.NoError(t, err)
	return out.Count
}

// A Segment preview through the site API reads its Event count from the store, and gives the same
// count as without it.
func TestASegmentPreviewReadsItsEventCountFromTheStore(t *testing.T) {
	srv, asked := startCountingStore(t)
	awaitLoaded(t, srv, fixtures.DunderID)
	without := previewClicked(t, testhelper.Setup(t))
	require.Zero(t, asked.Load(), "no store is configured, so none is asked")

	with := previewClicked(t, testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) {
		c.AnalyticsStoreURL, c.AnalyticsStoreToken = srv.URL, token
		c.AnalyticsStoreLag, c.AnalyticsStoreTimeout = time.Hour, 30*time.Second
	})))

	assert.Equal(t, without, with)
	assert.NotZero(t, without, "the preview counts Contacts")
	assert.Positive(t, asked.Load(), "the Event count was read from the store")
}

// The store exports how far behind it is, what its passes load and cost, and what it holds open,
// with no Workspace in a label (ADR 0018).
func TestTheStoreExportsItsLoadAndItsLag(t *testing.T) {
	metricstest.StartMetrics(t)
	testhelper.Setup(t)
	srv := startStore(t)
	cases := conditioncorpus.Cases()
	awaitLoaded(t, srv, lo.Uniq(lo.Map(cases, func(c conditioncorpus.Case, _ int) int64 { return c.Workspace }))...)

	scrape := metricstest.ScrapeMetrics(t)
	value := scrape.Reader(t)

	assert.Positive(t, value("analytics_store_rows_loaded_total", nil), "the Events of the fixtures were loaded")
	assert.Positive(t, value("analytics_store_pass_duration_seconds", nil), "a pass was timed")
	assert.Positive(t, value("analytics_store_workspaces_loaded", nil))
	assert.Positive(t, value("analytics_store_files_open", nil))
	assert.Less(t, value("analytics_store_watermark_age_seconds", nil), time.Hour.Seconds())
	assert.Positive(t, value("analytics_store_memory_bytes", nil))
	assert.InDelta(t, 0, value("analytics_store_rebuilds_total", nil), 0)
	assert.InDelta(t, 0, value("analytics_store_rewrites_total", nil), 0)
	workspaceLabels := scrape.LabelValues(t, "workspace")
	assert.Empty(t, workspaceLabels)
}

// startSweeping runs a licensed store over a database of its own that passes over every Workspace
// every 200 ms, and the env committing to that database, so a test sees what it commits soon.
func startSweeping(t *testing.T) (*testhelper.TestEnv, *httptest.Server) {
	t.Helper()
	url := testhelper.RealDBURL(t)
	env := testhelper.Setup(t, testhelper.CommittedOn(url))
	cfg := configOn(url, t.TempDir(), licenseKey(t, licensekey.FeatureAnalyticsStore))
	cfg.Sweep = 200 * time.Millisecond
	srv, _ := launch(t, cfg)
	return env, srv
}

// revenueAtLeast is an Order revenue test of at least amount in USD, over all time.
func revenueAtLeast(amount int64) condition.SetTest {
	return condition.SetTest{Order: &condition.OrderSetTest{
		Measure: conditiontree.MeasureRevenue, Operator: conditiontree.AtLeast, Amount: amount, Currency: "USD",
	}}
}

// withSku is an Order count of at least one Order with a line of the sku.
func withSku(sku string) condition.SetTest {
	filter := conditiontree.LineFilter{Group: conditiontree.Group{Kind: conditiontree.KindGroup, Combinator: conditiontree.And, Entries: []json.RawMessage{
		json.RawMessage(`{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":` + fmt.Sprintf("%q", sku) + `}}`),
	}}}
	return condition.SetTest{Order: &condition.OrderSetTest{
		Measure: conditiontree.MeasureCount, Operator: conditiontree.AtLeast, Times: 1, Line: &filter,
	}}
}

// awaitSet waits until the store answers the test for the Workspace with want.
func awaitSet(t *testing.T, c *analyticsclient.Client, ws int64, test condition.SetTest, want []int64) {
	t.Helper()
	require.Eventually(t, func() bool {
		got, err := c.Sets(t.Context(), ws, []condition.SetTest{test})
		return err == nil && len(got.Sets) == 1 && slices.Equal(want, got.Sets[0])
	}, 2*time.Minute, 100*time.Millisecond, "the store answers %v", want)
}

// A refund recorded as an Order movement changes the revenue answer once the store has loaded it.
func TestARefundMovementChangesTheRevenueOnceLoaded(t *testing.T) {
	env, srv := startSweeping(t)
	const ws = fixtures.SegLinesSkuID
	awaitLoaded(t, srv, ws)
	c := clientOf(srv, time.Hour)
	// Alice's two live Orders are 4999 and 10000.
	awaitSet(t, c, ws, revenueAtLeast(14999), []int64{fixtures.ContactSegLinesSkuAliceID})
	s := env.DB.Scoped(ws)
	id, err := s.Order().Query().Where(order.OrderID("LN-1")).OnlyID(t.Context())
	require.NoError(t, err)

	// test writes: the refund is the Order movement the store has to load
	_, err = s.OrderMovement().Create().SetOrderID(id).SetKind(orderfactkind.Refunded).SetCurrency("USD").SetAmount(-10000).
		SetOccurredAt(time.Now()).Save(t.Context())
	require.NoError(t, err)

	awaitSet(t, c, ws, revenueAtLeast(14999), nil)
	awaitSet(t, c, ws, revenueAtLeast(4999), []int64{fixtures.ContactSegLinesSkuAliceID})
}

// An Order whose lines change is answered by its new lines only.
func TestAnOrderWhoseLinesChangeIsAnsweredByItsNewLinesOnly(t *testing.T) {
	env, srv := startSweeping(t)
	const ws = fixtures.SegLinesSkuID
	awaitLoaded(t, srv, ws)
	c := clientOf(srv, time.Hour)
	awaitSet(t, c, ws, withSku("Y"), []int64{fixtures.ContactSegLinesSkuAliceID})
	s := env.DB.Scoped(ws)
	id, err := s.Order().Query().Where(order.OrderID("LN-1")).OnlyID(t.Context())
	require.NoError(t, err)

	// test writes: the changed lines are the Order the store has to reload
	require.NoError(t, s.Order().UpdateOneID(id).SetLines([]map[string]any{{"sku": "W"}}).Exec(t.Context()))

	awaitSet(t, c, ws, withSku("Y"), nil)
	awaitSet(t, c, ws, withSku("W"), []int64{fixtures.ContactSegLinesSkuAliceID})
}
