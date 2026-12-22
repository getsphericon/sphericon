package analyticsstore_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/order"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition/conditioncorpus"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
)

const token = "store-token"

func configFor(t *testing.T, key string) analyticsstore.Config {
	t.Helper()
	cfg := configSweeping(key, testhelper.RealDBURL(t), time.Hour)
	cfg.Dir = t.TempDir()
	return cfg
}

func configSweeping(key, databaseURL string, sweep time.Duration) analyticsstore.Config {
	return analyticsstore.Config{
		DatabaseURL:  databaseURL,
		Token:        token,
		LicenseKey:   key,
		VerifyingKey: licensekey.VerifyingKey(true),
		MemoryLimit:  "512MB",
		Threads:      2,
		Sweep:        sweep,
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
	return startStoreOn(t, testhelper.RealDBURL(t), time.Hour)
}

// startStoreOn is startCountingStore over the database at databaseURL, with a pass over every
// Workspace each sweep.
func startStoreOn(t *testing.T, databaseURL string, sweep time.Duration) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	cfg := configSweeping(licenseKey(t, licensekey.FeatureAnalyticsStore), databaseURL, sweep)
	cfg.Dir = t.TempDir()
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

// plain is a test the store answers: an Order test, or an Event count with no filter, no window and
// no Instance activity. It is written here, from the tickets, not read from the store.
func plain(tests []condition.SetTest) bool {
	for _, t := range tests {
		if t.Order != nil {
			continue
		}
		if t.Event == nil || t.Event.Since != nil || t.Event.Filter != nil || t.Event.InstanceActivity {
			return false
		}
	}
	return true
}

func orNil(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	return ids
}

// The corpus gives the Postgres Contacts through the port, plain Event counts from the store.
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
				m, err := condition.New(time.Now).UseSets(src).WithSetsOf(t.Context(), ts, c.Condition)
				require.NoError(t, err)
				among := c.Among
				if among == nil {
					among, err = ts.Contact().Query().IDs(t.Context())
					require.NoError(t, err)
				}
				matches, err := m.Compile(t.Context(), ts, c.Condition)
				require.NoError(t, err)
				unknown, err := m.LeftOut(t.Context(), ts, c.Condition)
				require.NoError(t, err)
				matched, err = ts.Contact().Query().Where(contact.IDIn(among...), matches).Order(contact.ByID()).IDs(t.Context())
				require.NoError(t, err)
				leftOut, err = ts.Contact().Query().Where(contact.IDIn(among...), unknown).Order(contact.ByID()).IDs(t.Context())
				return err
			})
			require.NoError(t, err)
			got := src.only(t)
			asked = append(asked, got)

			assert.Equal(t, orNil(c.Matched), orNil(matched))
			assert.Equal(t, orNil(c.LeftOut), orNil(leftOut))
			assert.Equal(t, plain(got.tests), got.answered, "the store answers exactly the plain Event counts and every Order test")
		})
	}
	assert.GreaterOrEqual(t, answeredBy(asked), 10, "the corpus's plain Event counts were read from the store")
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
		return err == nil && len(got.Sets) == 1 && assert.ObjectsAreEqual(want, orNil(got.Sets[0]))
	}, 2*time.Minute, 100*time.Millisecond, "the store answers %v", want)
}

// A refund recorded as an Order movement changes the revenue answer once the store has loaded it.
func TestARefundMovementChangesTheRevenueOnceLoaded(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	srv, _ := startStoreOn(t, env.DatabaseURL, 200*time.Millisecond)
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
	env := testhelper.Setup(t, testhelper.Committed())
	srv, _ := startStoreOn(t, env.DatabaseURL, 200*time.Millisecond)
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
