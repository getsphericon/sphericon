package site_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const dealPerson = fixtures.ContactCappedDanEmail

// crm is a Workspace connected to one account of a CRM that reports won deals.
type crm struct {
	env        *testhelper.TestEnv
	source     *testhelper.DealCRM
	clock      *testhelper.Clock
	owner      *siteapi.Client
	workspace  siteapi.EntityID
	connection siteapi.EntityID
	address    string
	deliveries int
	// before are the Workspace's revenue and Orders of before the test, by its fixtures.
	before *siteapi.SiteAnalyticsRevenue
}

func setupCRM(t *testing.T, mode string) *crm {
	t.Helper()
	return setupCRMOf(t, mode, fixtures.CappedID, fixtures.CappedOwnerEmail)
}

func setupCRMOf(t *testing.T, mode string, workspaceID int64, owner string) *crm {
	t.Helper()
	source := &testhelper.DealCRM{}
	execution := testhelper.WithEmbeddedProvider(source.Provider())
	if mode == "grpc" {
		execution = testhelper.ConfiguredProviderExecution(t, source.Provider())
	}
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, execution, testhelper.WithClock(clock.Now))
	c := &crm{
		env: env, source: source, clock: clock, owner: env.SiteActor(t, owner),
		workspace: testhelper.EID[siteapi.EntityID](workspaceID),
	}
	c.connection, c.address = c.connect(t, "CRM")
	c.before = c.revenue(t)
	return c
}

// connect connects the CRM's account once more and gives the address of its callbacks.
func (c *crm) connect(t *testing.T, name string) (id siteapi.EntityID, path string) {
	t.Helper()
	// test writes: authorize the account whose deals the test reports.
	account, err := c.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: testhelper.DealCRMID, Name: siteapi.Name(name), Authorization: siteapi.ConnectionSettings{"team": "example-team", "apiKey": "fixture-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: c.workspace})
	require.NoError(t, err)
	reception, err := c.owner.SiteConnectionsGetReception(t.Context(), siteapi.SiteConnectionsGetReceptionParams{WorkspaceID: c.workspace, ConnectionID: account.ID})
	require.NoError(t, err)
	address, err := url.Parse(reception.Address.Value)
	require.NoError(t, err)
	return account.ID, address.Path
}

func (c *crm) count(t *testing.T, connection siteapi.EntityID, on bool) {
	t.Helper()
	// test writes: the setting under test.
	_, err := c.owner.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{Name: "CRM", CountWonDeals: siteapi.NewOptBool(on)},
		siteapi.SiteConnectionsUpdateParams{WorkspaceID: c.workspace, ConnectionID: connection})
	require.NoError(t, err)
}

func (c *crm) details(t *testing.T) *siteapi.ConnectionDetails {
	t.Helper()
	got, err := c.owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: c.workspace, ConnectionID: c.connection})
	require.NoError(t, err)
	return got
}

func (c *crm) work(t *testing.T) {
	t.Helper()
	c.env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{})
}

// calls sends each event to the address in a callback of its own and works it.
func (c *crm) calls(t *testing.T, address string, events ...*v1.EventSourceResult) {
	t.Helper()
	for _, event := range events {
		c.callsAtOnce(t, address, event)
	}
}

// callsAtOnce sends the events to the address in one callback and works it.
func (c *crm) callsAtOnce(t *testing.T, address string, events ...*v1.EventSourceResult) {
	t.Helper()
	c.deliveries++
	body, err := testhelper.DealCallback("delivery-"+strconv.Itoa(c.deliveries), events...)
	require.NoError(t, err)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, address, bytes.NewReader(body))
	// test writes: the CRM tells of its deal.
	require.Equal(t, http.StatusOK, c.env.Serve(request).Code)
	c.work(t)
}

// reads puts the events in the CRM and runs a whole import of its deals.
func (c *crm) reads(t *testing.T, events ...*v1.EventSourceResult) {
	t.Helper()
	c.source.Hold(events...)
	at := streamImportAt{WorkspaceID: c.workspace, ConnectionID: c.connection, StreamID: testhelper.DealCRMDeals}
	saveStreamImport(t, c.owner, at, &siteapi.SetStreamImportInput{SyncMode: "all", Parameters: siteapi.ImportStreamParameters{}})
	done := runStreamImport(t, c.env, c.owner, at)
	require.Equal(t, siteapi.StreamImportStateComplete, done.State)
	c.work(t)
}

// reconciles puts the events in the CRM and has the app read its changes since the import, which are news.
func (c *crm) reconciles(t *testing.T, events ...*v1.EventSourceResult) {
	t.Helper()
	c.source.Hold(events...)
	c.clock.Advance(10 * time.Minute)
	c.env.ReconcileStreams(t, jobs.OrderEventArgs{})
}

// lastSkipped is the record the latest run of the deals skipped last.
func (c *crm) lastSkipped(t *testing.T) siteapi.SyncRunSkippedRecord {
	t.Helper()
	runs := syncRuns(t, c.owner, streamImportAt{WorkspaceID: c.workspace, ConnectionID: c.connection, StreamID: testhelper.DealCRMDeals})
	require.NotEmpty(t, runs)
	return runs[0].LastSkipped.Value
}

func (c *crm) outcomes(t *testing.T) []siteapi.BusinessEventDeliveryOutcome {
	t.Helper()
	page, err := c.owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: c.workspace, ConnectionID: c.connection})
	require.NoError(t, err)
	return deliveryOutcomes(page)
}

func (c *crm) revenue(t *testing.T) *siteapi.SiteAnalyticsRevenue {
	t.Helper()
	return revenueOf(t, c.owner, c.workspace, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
}

// dealOrder is an Order of a deal, by its Events: how many cancel and correct it.
type dealOrder struct {
	deal, total, currency string
	cancelled, corrected  int
}

func usd(deal, total string) dealOrder { return dealOrder{deal: deal, total: total, currency: "USD"} }

func cancelledOnce(order dealOrder) dealOrder {
	order.cancelled = 1
	return order
}

// orders are the Orders the CRM's deals made, one for each Order Completed.
func (c *crm) orders(t *testing.T) []dealOrder {
	t.Helper()
	property := func(event siteapi.SiteEventResource, name string) string {
		return strings.Trim(string(event.Properties.Value[name]), `"`)
	}
	about := func(action string) map[string]int {
		return lo.CountValuesBy(c.events(t, action), func(event siteapi.SiteEventResource) string { return property(event, "order_id") })
	}
	cancelled, corrected := about(orders.ActionCancelled), about(orders.ActionUpdated)
	return lo.Map(c.events(t, orders.ActionCompleted), func(event siteapi.SiteEventResource, _ int) dealOrder {
		id := property(event, "order_id")
		deal, _, _ := strings.Cut(id, ":")
		return dealOrder{deal: deal, total: property(event, "total"), currency: property(event, "currency"), cancelled: cancelled[id], corrected: corrected[id]}
	})
}

// assertOrders holds the deals to the Orders they made, and the Workspace's revenue to what these add to it.
func (c *crm) assertOrders(t *testing.T, revenue float64, want ...dealOrder) {
	t.Helper()
	made := c.orders(t)
	assert.ElementsMatch(t, want, made)
	now := c.revenue(t).Current
	added := amountOf(t, now.Total) - amountOf(t, c.before.Current.Total)
	assert.InDelta(t, revenue, added, 0.001, "revenue")
}

func amountOf(t *testing.T, amount siteapi.MoneyAmount) float64 {
	t.Helper()
	value, err := strconv.ParseFloat(string(amount), 64)
	require.NoError(t, err)
	return value
}

// events are the order Events of the CRM's deals.
func (c *crm) events(t *testing.T, action string) []siteapi.SiteEventResource {
	t.Helper()
	page, err := c.owner.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceID: c.workspace, Action: siteapi.NewOptString(action)})
	require.NoError(t, err)
	return lo.Filter(page.Items, func(event siteapi.SiteEventResource, _ int) bool {
		return string(event.Properties.Value["order_system"]) == `"`+testhelper.DealCRMID+`"`
	})
}

// endings are when the Orders of the CRM's deals were cancelled.
func (c *crm) endings(t *testing.T) []time.Time {
	t.Helper()
	return lo.Map(c.events(t, orders.ActionCancelled), func(event siteapi.SiteEventResource, _ int) time.Time { return time.Time(event.OccurredAt).UTC() })
}

// eachWay runs test with the events told by callbacks and by a read of the Import stream.
func eachWay(t *testing.T, test func(t *testing.T, c *crm, tell func(t *testing.T, events ...*v1.EventSourceResult))) {
	t.Helper()
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run("callback/"+mode, func(t *testing.T) {
			c := setupCRM(t, mode)
			test(t, c, func(t *testing.T, events ...*v1.EventSourceResult) { t.Helper(); c.calls(t, c.address, events...) })
		})
		t.Run("import/"+mode, func(t *testing.T) {
			c := setupCRM(t, mode)
			test(t, c, c.reads)
		})
	}
}

func TestWonDealsAreOrdersOnlyWhenAConnectionSaysSo(t *testing.T) {
	eachWay(t, func(t *testing.T, c *crm, tell func(*testing.T, ...*v1.EventSourceResult)) {
		t.Helper()
		now := c.clock.Now()
		off := c.details(t)
		assert.True(t, off.WonDealsCountedSince.Null, "off by default")
		tell(t, testhelper.DealWon("early", dealPerson, now, "10", "USD"))
		c.assertOrders(t, 0)

		c.clock.Advance(time.Hour)
		c.count(t, c.connection, true)
		on := c.details(t)
		assert.Equal(t, c.clock.Now().UTC(), time.Time(on.WonDealsCountedSince.Value).UTC())
		c.clock.Advance(time.Hour)
		tell(t, testhelper.DealWon("deal", dealPerson, c.clock.Now(), "19.50", "USD"))
		c.assertOrders(t, 19.5, usd("deal", "19.5"))

		c.count(t, c.connection, false)
		c.clock.Advance(time.Hour)
		tell(t, testhelper.DealWon("late", dealPerson, c.clock.Now(), "7", "USD"), testhelper.DealLeftWon("deal", dealPerson, c.clock.Now()))
		c.assertOrders(t, 19.5, usd("deal", "19.5"))

		// Turned on again, it counts from then on, and not what was won or left Won while it was off.
		c.clock.Advance(time.Hour)
		c.count(t, c.connection, true)
		tell(t, testhelper.DealLeftWon("deal", dealPerson, c.clock.Now().Add(-time.Minute)))
		c.assertOrders(t, 19.5, usd("deal", "19.5"))
		tell(t, testhelper.DealWon("late", dealPerson, c.clock.Now().Add(-time.Hour), "8", "USD"), testhelper.DealWon("next", dealPerson, c.clock.Now(), "5", "USD"))
		c.assertOrders(t, 24.5, usd("deal", "19.5"), usd("next", "5"))

		// The deal is won again: its new Order takes the place of the one it kept while the setting was off.
		c.clock.Advance(time.Hour)
		tell(t, testhelper.DealWon("deal", dealPerson, c.clock.Now(), "30", "USD"))
		c.assertOrders(t, 35, cancelledOnce(usd("deal", "19.5")), usd("deal", "30"), usd("next", "5"))
	})
}

// The first read of a CRM brings years of deals, and one won before the setting makes no Order however
// late it is told. Saving the setting again does not move the moment.
func TestADealWonBeforeTheSettingMakesNoOrder(t *testing.T) {
	eachWay(t, func(t *testing.T, c *crm, tell func(*testing.T, ...*v1.EventSourceResult)) {
		t.Helper()
		on := c.clock.Now()
		c.count(t, c.connection, true)
		c.clock.Advance(2 * time.Hour)
		c.count(t, c.connection, true)
		tell(t,
			testhelper.DealWon("years", dealPerson, on.AddDate(-3, 0, 0), "100", "USD"),
			testhelper.DealLeftWon("years", dealPerson, on.AddDate(-2, 0, 0)),
			// A CRM may tell a leaving of a deal that was never won.
			testhelper.DealLeftWon("never", dealPerson, on.Add(time.Hour)),
			testhelper.DealWon("just-before", dealPerson, on.Add(-time.Second), "50", "USD"),
			testhelper.DealWon("unpriced", dealPerson, on.Add(-time.Second), "", "USD"),
			testhelper.DealWon("at-once", dealPerson, on, "3", "USD"),
		)
		c.assertOrders(t, 3, usd("at-once", "3"))
		told := c.details(t)
		assert.Zero(t, told.WonDeals.Value.WithoutOrder)
	})
}

func TestAWinningMakesOneOrderHoweverItIsTold(t *testing.T) {
	c := setupCRM(t, "embedded")
	c.count(t, c.connection, true)
	second, secondAddress := c.connect(t, "The same account")
	c.count(t, second, true)
	c.clock.Advance(time.Hour)
	won := testhelper.DealWon("deal", dealPerson, c.clock.Now(), "19.50", "USD")

	c.calls(t, c.address, won, won)
	c.assertOrders(t, 19.5, usd("deal", "19.5"))
	c.calls(t, secondAddress, won)
	c.assertOrders(t, 19.5, usd("deal", "19.5"))

	// The amount was corrected in the CRM a minute later: the Order follows it.
	wonAt := c.clock.Now()
	c.clock.Advance(time.Minute)
	won = testhelper.DealWon("deal", dealPerson, wonAt, "21", "USD")
	corrected := dealOrder{deal: "deal", total: "19.5", currency: "USD", corrected: 1}
	c.calls(t, c.address, won)
	c.assertOrders(t, 21, corrected)
	c.reads(t, won)
	c.assertOrders(t, 21, corrected)
	c.clock.Advance(10 * time.Minute)
	c.env.ReconcileStreams(t, jobs.OrderEventArgs{})
	c.assertOrders(t, 21, corrected)
}

func TestADealThatLeavesWonCancelsItsOrder(t *testing.T) {
	eachWay(t, func(t *testing.T, c *crm, tell func(*testing.T, ...*v1.EventSourceResult)) {
		t.Helper()
		c.count(t, c.connection, true)
		won := c.clock.Now()
		c.clock.Advance(3 * time.Hour)
		tell(t, testhelper.DealWon("deal", dealPerson, won, "10", "USD"))
		c.assertOrders(t, 10, usd("deal", "10"))
		// It names no person, and the Order is cancelled all the same.
		tell(t, testhelper.DealLeftWon("deal", "", won.Add(time.Hour)))
		c.assertOrders(t, 0, cancelledOnce(usd("deal", "10")))
		// Read again: nothing more.
		tell(t, testhelper.DealWon("deal", dealPerson, won, "10", "USD"), testhelper.DealLeftWon("deal", "", won.Add(time.Hour)))
		c.assertOrders(t, 0, cancelledOnce(usd("deal", "10")))

		// Won again, it makes a new Order.
		tell(t, testhelper.DealWon("deal", dealPerson, won.Add(2*time.Hour), "12", "USD"))
		c.assertOrders(t, 12, cancelledOnce(usd("deal", "10")), usd("deal", "12"))
	})
}

// The reports of one deal may be processed in any order.
func TestALeavingProcessedBeforeItsWinningCancelsTheOrder(t *testing.T) {
	eachWay(t, func(t *testing.T, c *crm, tell func(*testing.T, ...*v1.EventSourceResult)) {
		t.Helper()
		c.count(t, c.connection, true)
		won := c.clock.Now()
		c.clock.Advance(4 * time.Hour)
		tell(t, testhelper.DealLeftWon("deal", "", won.Add(time.Hour)))
		c.assertOrders(t, 0)
		tell(t, testhelper.DealWon("deal", dealPerson, won.Add(2*time.Hour), "12", "USD"))
		c.assertOrders(t, 12, usd("deal", "12"))
		tell(t, testhelper.DealWon("deal", dealPerson, won, "10", "USD"))
		c.assertOrders(t, 12, cancelledOnce(usd("deal", "10")), usd("deal", "12"))
		ended := c.endings(t)
		assert.Equal(t, []time.Time{won.Add(time.Hour).UTC()}, ended, "as of when it left Won")
	})
}

// Of the turns known when a winning is told, the earliest ends it, whichever was reported first. The end of
// one that is over does not move.
func TestAWinningEndsOnceAtTheEarliestTurnKnown(t *testing.T) {
	type turn func(start time.Time) *v1.EventSourceResult
	first := func(start time.Time) *v1.EventSourceResult {
		return testhelper.DealWon("deal", dealPerson, start, "10", "USD")
	}
	left := func(start time.Time) *v1.EventSourceResult {
		return testhelper.DealLeftWon("deal", "", start.Add(time.Hour))
	}
	again := func(start time.Time) *v1.EventSourceResult {
		return testhelper.DealWon("deal", dealPerson, start.Add(2*time.Hour), "12", "USD")
	}
	for name, tc := range map[string]struct {
		told  []turn
		ended time.Duration
	}{
		"told last":                      {told: []turn{again, left, first}, ended: time.Hour},
		"told before an earlier leaving": {told: []turn{first, again, left}, ended: 2 * time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			c := setupCRM(t, "embedded")
			c.count(t, c.connection, true)
			start := c.clock.Now()
			c.clock.Advance(3 * time.Hour)
			c.calls(t, c.address, lo.Map(tc.told, func(told turn, _ int) *v1.EventSourceResult { return told(start) })...)
			c.assertOrders(t, 12, cancelledOnce(usd("deal", "10")), usd("deal", "12"))
			ended := c.endings(t)
			assert.Equal(t, []time.Time{start.Add(tc.ended).UTC()}, ended)
		})
	}
}

// A later winning says that the deal had left Won before it, also when no report told of that.
func TestALaterWinningEndsTheOneBefore(t *testing.T) {
	c := setupCRM(t, "embedded")
	c.count(t, c.connection, true)
	won := c.clock.Now()
	c.clock.Advance(3 * time.Hour)
	c.calls(t, c.address, testhelper.DealWon("deal", dealPerson, won, "10", "USD"), testhelper.DealWon("deal", dealPerson, won.Add(time.Hour), "", ""))
	c.assertOrders(t, 0, cancelledOnce(usd("deal", "10")))
}

// The older of two winnings is over by the later one, also when it is told after it and no leaving is.
func TestAnOlderWinningToldLaterIsCancelled(t *testing.T) {
	eachWay(t, func(t *testing.T, c *crm, tell func(*testing.T, ...*v1.EventSourceResult)) {
		t.Helper()
		c.count(t, c.connection, true)
		won := c.clock.Now()
		c.clock.Advance(3 * time.Hour)
		tell(t, testhelper.DealWon("deal", dealPerson, won.Add(time.Hour), "12", "USD"))
		tell(t, testhelper.DealWon("deal", dealPerson, won, "10", "USD"))
		c.assertOrders(t, 12, cancelledOnce(usd("deal", "10")), usd("deal", "12"))
	})
}

// A deal won and left within one second of the CRM's clock is not won, whichever is told first.
func TestADealWonAndLeftAtOnceIsNotWon(t *testing.T) {
	eachWay(t, func(t *testing.T, c *crm, tell func(*testing.T, ...*v1.EventSourceResult)) {
		t.Helper()
		c.count(t, c.connection, true)
		at := c.clock.Now()
		c.clock.Advance(time.Hour)
		tell(t, testhelper.DealWon("won-first", dealPerson, at, "10", "USD"))
		tell(t, testhelper.DealLeftWon("won-first", "", at))
		tell(t, testhelper.DealLeftWon("left-first", "", at))
		tell(t, testhelper.DealWon("left-first", dealPerson, at, "7", "USD"))
		c.assertOrders(t, 0, cancelledOnce(usd("won-first", "10")), cancelledOnce(usd("left-first", "7")))
	})
}

// The person of a report is refused, and what it says of the deal is not lost.
func TestARefusedPersonKeepsTheTurnOfTheDeal(t *testing.T) {
	told := func(at time.Time) []*v1.EventSourceResult {
		return []*v1.EventSourceResult{
			testhelper.DealWon("left", dealPerson, at, "10", "USD"),
			testhelper.DealLeftWon("left", "not an address", at.Add(time.Minute)),
			testhelper.DealWon("won", "not an address", at, "7", "USD"),
		}
	}
	want := []dealOrder{cancelledOnce(usd("left", "10")), usd("won", "7")}
	t.Run("callback", func(t *testing.T) {
		c := setupCRM(t, "embedded")
		c.count(t, c.connection, true)
		at := c.clock.Now()
		c.clock.Advance(time.Hour)
		c.calls(t, c.address, told(at)...)
		c.assertOrders(t, 7, want...)
		outcomes := c.outcomes(t)
		assert.Equal(t, map[siteapi.BusinessEventDeliveryOutcome]int{
			siteapi.BusinessEventDeliveryOutcomeApplied: 1, siteapi.BusinessEventDeliveryOutcomeInvalid: 2,
		}, lo.CountValues(outcomes))
	})
	t.Run("import", func(t *testing.T) {
		c := setupCRM(t, "embedded")
		c.count(t, c.connection, true)
		c.reads(t)
		c.clock.Advance(time.Minute)
		c.reconciles(t, told(c.clock.Now())...)
		c.assertOrders(t, 7, want...)
		skipped := c.lastSkipped(t)
		assert.Equal(t, siteapi.SyncRunSkipReasonEmailInvalid, skipped.Reason)
	})
}

// A callback names its person in an Identify before the Track of the deal. A name that is too long is left
// out, a word on whether the address is verified is not heard (ADR 0428), and the Order is theirs; an email
// that is none refuses the person, and the Order is of nobody.
func TestTheOrderOfADealIsOfWhomItsCallbackIdentifies(t *testing.T) {
	c := setupCRM(t, "embedded")
	c.count(t, c.connection, true)
	at := c.clock.Now()
	dan := siteapi.NewNilEntityID(testhelper.EID[siteapi.EntityID](fixtures.ContactCappedDanID))
	for _, tc := range []struct {
		name, traits string
		outcome      siteapi.BusinessEventDeliveryOutcome
		of           siteapi.NilEntityID
	}{
		{"known", `{"email":"` + dealPerson + `","firstName":"` + strings.Repeat("a", 300) + `"}`, siteapi.BusinessEventDeliveryOutcomeApplied, dan},
		{"verified", `{"email":"` + dealPerson + `","emailVerified":true}`, siteapi.BusinessEventDeliveryOutcomeApplied, dan},
		{"refused", `{"email":"not an address","firstName":"Dan"}`, siteapi.BusinessEventDeliveryOutcomeInvalid, siteapi.NilEntityID{Null: true}},
	} {
		won := testhelper.DealWon(tc.name, "", at, "10", "USD")
		c.callsAtOnce(t, c.address, &v1.EventSourceResult{
			MessageId: won.GetMessageId(), Call: v1.EventSourceCall_EVENT_SOURCE_CALL_IDENTIFY, OccurredAt: won.GetOccurredAt(),
			Operation: &v1.EventSourceResult_Identify{Identify: &v1.EventSourceIdentify{TraitsJson: []byte(tc.traits)}},
		}, won)
		outcomes := c.outcomes(t)
		assert.Contains(t, outcomes, tc.outcome, tc.name)
		made, _ := lo.Find(c.events(t, orders.ActionCompleted), func(event siteapi.SiteEventResource) bool {
			return strings.HasPrefix(string(event.Properties.Value["order_id"]), `"`+tc.name+":")
		})
		assert.Equal(t, tc.of, made.ContactID, tc.name)
	}
	c.assertOrders(t, 30, usd("known", "10"), usd("verified", "10"), usd("refused", "10"))
}

// An import shows a deal in another currency than its Order among the records it skipped.
func TestAnImportShowsAWonDealInAnotherCurrency(t *testing.T) {
	c := setupCRM(t, "embedded")
	c.count(t, c.connection, true)
	at := c.clock.Now()
	c.calls(t, c.address, testhelper.DealWon("deal", dealPerson, at, "10", "USD"))
	other := testhelper.DealWon("deal", dealPerson, at, "10", "EUR")
	c.reads(t, other)
	c.assertOrders(t, 10, usd("deal", "10"))
	skipped := c.lastSkipped(t)
	assert.Equal(t, siteapi.SyncRunSkippedRecord{ID: other.GetMessageId(), Reason: siteapi.SyncRunSkipReasonOrderConflict}, skipped)
}

func TestAConnectionSaysWhetherDealsArrive(t *testing.T) {
	setup := func(t *testing.T, source *testhelper.DealCRM, options ...testhelper.Option) *crm {
		t.Helper()
		env := testhelper.Setup(t, append(options, testhelper.WithEmbeddedProvider(source.Provider()))...)
		c := &crm{env: env, source: source, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: acme()}
		// test writes: authorize the account whose deals the test reports.
		account, err := c.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
			ProviderID: testhelper.DealCRMID, Name: "CRM", Authorization: siteapi.ConnectionSettings{"team": "example-team", "apiKey": "fixture-key"},
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: c.workspace})
		require.NoError(t, err)
		c.connection = account.ID
		c.count(t, c.connection, true)
		return c
	}
	arriving := func(t *testing.T, c *crm) bool {
		t.Helper()
		return c.details(t).WonDeals.Value.Arriving
	}
	t.Run("by a stream", func(t *testing.T) {
		c := setup(t, &testhelper.DealCRM{ReadOnly: true})
		before := arriving(t, c)
		assert.False(t, before, "its stream was never read")
		c.reads(t)
		after := arriving(t, c)
		assert.True(t, after)
	})
	t.Run("by a subscription", func(t *testing.T) {
		c := setup(t, &testhelper.DealCRM{Subscribed: true})
		topic := func(active bool) bool {
			t.Helper()
			// test writes: the subscription that tells of deals.
			_, err := c.owner.SiteConnectionsPutTopicSubscription(t.Context(), &siteapi.SiteTopicSubscriptionChange{Active: active, Parameters: siteapi.ConnectionSettings{}},
				siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: c.workspace, ConnectionID: c.connection, TopicID: testhelper.DealCRMDeals})
			require.NoError(t, err)
			return arriving(t, c)
		}
		before := arriving(t, c)
		assert.False(t, before)
		on := topic(true)
		assert.True(t, on)
		off := topic(false)
		assert.False(t, off)
	})
	t.Run("by an address given by hand", func(t *testing.T) {
		told := arriving(t, setup(t, &testhelper.DealCRM{}))
		assert.True(t, told)
	})
	t.Run("by an address whose callbacks are checked by a token", func(t *testing.T) {
		c := setup(t, &testhelper.DealCRM{Token: true})
		save := func(settings siteapi.ConnectionSettings) bool {
			t.Helper()
			// test writes: the settings of the event reception.
			_, err := c.owner.SiteConnectionsPutReception(t.Context(), &siteapi.SiteReceptionInput{Settings: settings, ConsentQuestions: siteapi.ConnectionSettings{}},
				siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: c.workspace, ConnectionID: c.connection})
			require.NoError(t, err)
			return arriving(t, c)
		}
		without := save(siteapi.ConnectionSettings{})
		assert.False(t, without, "the token is not saved")
		with := save(siteapi.ConnectionSettings{"token": "the-token-of-the-crm"})
		assert.True(t, with)
	})
	t.Run("unknown while the executor offers nothing", func(t *testing.T) {
		database := testhelper.RealDBURL(t)
		c := setup(t, &testhelper.DealCRM{ReadOnly: true}, testhelper.CommittedOn(database))
		c.env = testhelper.Setup(t, testhelper.CommittedOn(database))
		c.owner = c.env.SiteActor(t, fixtures.OwnerJohnEmail)
		told := arriving(t, c)
		assert.True(t, told)
	})
}

func TestAWonDealWithoutAUsableAmountIsCounted(t *testing.T) {
	eachWay(t, func(t *testing.T, c *crm, tell func(*testing.T, ...*v1.EventSourceResult)) {
		t.Helper()
		c.count(t, c.connection, true)
		at := c.clock.Now()
		c.clock.Advance(time.Hour)
		unpriced := testhelper.DealWon("no-amount", dealPerson, at, "", "USD")
		tell(t,
			unpriced, testhelper.DealWon("no-currency", dealPerson, at, "10", ""),
			// The yen has no decimals and the Kuwaiti dinar has three.
			testhelper.DealWon("yen-fraction", dealPerson, at, "100.5", "JPY"),
			testhelper.DealWon("dinar-fraction", dealPerson, at, "1.2345", "KWD"),
		)
		tell(t, unpriced)
		c.assertOrders(t, 0)
		told := c.details(t)
		assert.EqualValues(t, 4, told.WonDeals.Value.WithoutOrder)

		// Somebody gives the deal its amount.
		tell(t, testhelper.DealWon("no-amount", dealPerson, at, "10", "USD"))
		c.assertOrders(t, 10, usd("no-amount", "10"))
		told = c.details(t)
		assert.EqualValues(t, 3, told.WonDeals.Value.WithoutOrder)
	})
}

func TestAWonDealKeepsItsExactAmount(t *testing.T) {
	c := setupCRM(t, "embedded")
	c.count(t, c.connection, true)
	c.calls(t, c.address,
		testhelper.DealWon("yen", dealPerson, c.clock.Now(), "1200", "JPY"),
		testhelper.DealWon("dinar", dealPerson, c.clock.Now(), "1.234", "KWD"),
		testhelper.DealWon("large", dealPerson, c.clock.Now(), "1234567890123.45", "USD"),
	)
	made := c.orders(t)
	assert.ElementsMatch(t, []dealOrder{
		{deal: "yen", total: "1200", currency: "JPY"}, {deal: "dinar", total: "1.234", currency: "KWD"}, usd("large", "1234567890123.45"),
	}, made)
	told := c.details(t)
	assert.Zero(t, told.WonDeals.Value.WithoutOrder)
}

// A report in another currency does not change the Order, and says so where deliveries are listed.
func TestAWonDealToldInAnotherCurrencyIsAConflict(t *testing.T) {
	c := setupCRM(t, "embedded")
	c.count(t, c.connection, true)
	at := c.clock.Now()
	c.calls(t, c.address, testhelper.DealWon("deal", dealPerson, at, "10", "USD"), testhelper.DealWon("deal", dealPerson, at, "10", "EUR"))
	c.assertOrders(t, 10, usd("deal", "10"))
	outcomes := c.outcomes(t)
	assert.ElementsMatch(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeApplied, siteapi.BusinessEventDeliveryOutcomeConflict}, outcomes)

	// It is one too when the Order was cancelled meanwhile, which stays cancelled.
	c.calls(t, c.address, testhelper.DealLeftWon("deal", "", at), testhelper.DealWon("deal", dealPerson, at, "10", "EUR"))
	c.assertOrders(t, 0, cancelledOnce(usd("deal", "10")))
	outcomes = c.outcomes(t)
	assert.Equal(t, 2, lo.Count(outcomes, siteapi.BusinessEventDeliveryOutcomeConflict))
}

// The Order of a deal can be refunded or cancelled through the API too: the deal that leaves Won then
// takes back only what is left of it, once.
func TestAnOrderOfADealCancelledAnotherWayIsCancelledOnce(t *testing.T) {
	for action, taken := range map[string]map[string]string{
		orders.ActionCancelled: {},
		orders.ActionRefunded:  {"total": "4", "refund_id": `"refund-1"`},
	} {
		t.Run(action, func(t *testing.T) {
			c := setupCRMOf(t, "embedded", fixtures.SoukID, fixtures.RevenueOwnerRitaEmail)
			c.count(t, c.connection, true)
			c.calls(t, c.address, testhelper.DealWon("deal", dealPerson, c.clock.Now(), "10", "USD"))
			completed := c.events(t, orders.ActionCompleted)
			require.NotEmpty(t, completed)
			same := lo.MapValues(lo.PickByKeys(completed[0].Properties.Value, []string{"order_system", "order_store", "order_id", "currency"}),
				func(value jx.Raw, _ string) string { return string(value) })
			// test writes: the same Order is taken back through the API.
			c.env.ShopEmailOrder(t, fixtures.SoukID, dealPerson, action, lo.Assign(same, taken))
			c.clock.Advance(time.Hour)
			c.calls(t, c.address, testhelper.DealLeftWon("deal", dealPerson, c.clock.Now()))
			c.assertOrders(t, 0, cancelledOnce(usd("deal", "10")))
		})
	}
}

// A page of a read and its reconciliation both reach the Orders, and an unknown person of the past
// becomes no Contact by it.
func TestAReconciliationGivesAndCancelsTheOrdersOfDeals(t *testing.T) {
	c := setupCRM(t, "embedded")
	c.count(t, c.connection, true)
	c.clock.Advance(time.Hour)
	c.reads(t, testhelper.DealWon("stranger", "stranger@example.com", c.clock.Now().Add(-time.Minute), "6", "USD"))
	c.assertOrders(t, 6, usd("stranger", "6"))
	strangers, err := c.owner.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{WorkspaceID: c.workspace, Search: siteapi.NewOptString("stranger@example.com")})
	require.NoError(t, err)
	assert.Empty(t, strangers.Items)

	c.source.Hold(testhelper.DealWon("deal", dealPerson, c.clock.Now(), "10", "USD"), testhelper.DealLeftWon("stranger", "", c.clock.Now().Add(time.Minute)))
	c.clock.Advance(10 * time.Minute)
	c.env.ReconcileStreams(t, jobs.OrderEventArgs{})
	c.assertOrders(t, 10, usd("deal", "10"), cancelledOnce(usd("stranger", "6")))
}

func TestAConnectionWarnsOfOrdersOfAnotherOrigin(t *testing.T) {
	c := setupCRMOf(t, "embedded", fixtures.SoukID, fixtures.RevenueOwnerRitaEmail)
	before := c.details(t)
	assert.False(t, before.WonDeals.Value.OtherOrders)
	c.count(t, c.connection, true)
	c.calls(t, c.address, testhelper.DealWon("deal", "buyer@example.com", c.clock.Now(), "10", "USD"))
	made := c.orders(t)
	require.Equal(t, []dealOrder{usd("deal", "10")}, made)
	own := c.details(t)
	assert.False(t, own.WonDeals.Value.OtherOrders, "its own Orders are not another's")
	// test writes: a shop reports an Order of its own.
	c.env.ShopEmailOrder(t, fixtures.SoukID, "buyer@example.com", orders.ActionCompleted, map[string]string{"order_id": `"shop-1"`, "total": "10", "currency": `"USD"`})
	both := c.details(t)
	assert.True(t, both.WonDeals.Value.OtherOrders)
}

func TestCountingWonDealsIsForWhoManagesIntegrationsAndForACRM(t *testing.T) {
	source := &testhelper.DealCRM{Forbidden: true}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(source.Provider()))
	c := &crm{env: env, source: source, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: acme()}
	c.connection, c.address = c.connect(t, "CRM")
	on := &siteapi.SiteUpdateConnectionInput{Name: "CRM", CountWonDeals: siteapi.NewOptBool(true)}

	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	// test writes: a Member who may not manage integrations is refused.
	_, err := member.SiteConnectionsUpdate(t.Context(), on, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: c.connection})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	unchanged := c.details(t)
	assert.True(t, unchanged.WonDealsCountedSince.Null)

	sender := siteapi.SiteConnectionsGetParams{WorkspaceID: acme(), ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID)}
	vonage, err := c.owner.SiteConnectionsGet(t.Context(), sender)
	require.NoError(t, err)
	assert.False(t, vonage.WonDeals.Set)
	// test writes: a Provider that reports no won deals has nothing to count.
	_, err = c.owner.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{Name: vonage.Name, CountWonDeals: siteapi.NewOptBool(true)}, siteapi.SiteConnectionsUpdateParams(sender))
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	report, err := c.owner.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: acme(), ConnectionID: c.connection})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.ConnectionPermissionCheck{{Permission: "wonDealsRead", Availability: siteapi.ConnectionCheckStateUnavailable}}, report.Permissions)
}

func TestTheExternalAPICountsWonDeals(t *testing.T) {
	c := setupCRMOf(t, "embedded", fixtures.AcmeID, fixtures.OwnerJohnEmail)
	reader, writer := c.env.ExternalScoped(t, apitokens.ScopeIntegrationsRead), c.env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	id := testhelper.Key(c.connection)
	at := testhelper.EID[externalapi.EntityID](id)
	update := func(on bool) *externalapi.ConnectionResource {
		t.Helper()
		// test writes: the setting, as an API client changes it.
		_, err := writer.ConnectionsUpdate(t.Context(), &externalapi.UpdateConnectionInput{Name: "CRM", CountWonDeals: externalapi.NewOptBool(on)}, externalapi.ConnectionsUpdateParams{ConnectionID: at, IfMatch: testhelper.ETag(c.env.ConnectionRevision(t.Context(), t, id))})
		require.NoError(t, err)
		got, err := reader.ConnectionsGet(t.Context(), externalapi.ConnectionsGetParams{ConnectionID: at})
		require.NoError(t, err)
		return &got.Response
	}
	on := update(true)
	assert.Equal(t, c.clock.Now().UTC(), time.Time(on.WonDealsCountedSince.Value).UTC())
	c.calls(t, c.address, testhelper.DealWon("deal", dealPerson, c.clock.Now(), "10", "USD"))
	c.assertOrders(t, 10, usd("deal", "10"))
	off := update(false)
	assert.True(t, off.WonDealsCountedSince.Null)
}
