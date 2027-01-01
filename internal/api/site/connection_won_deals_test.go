package site_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/connectioncallback"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

const dealPerson = fixtures.ContactDealerDanEmail

// crm is the Workspace Dealer and one of its Connections to an account of a CRM that reports won deals.
type crm struct {
	env        *testhelper.TestEnv
	source     *testhelper.DealCRM
	clock      *testhelper.Clock
	connection int64
	deliveries int
}

func setupCRM(t *testing.T, mode string, connection int64) *crm {
	t.Helper()
	source := &testhelper.DealCRM{}
	execution := testhelper.WithEmbeddedProvider(source.Provider())
	if mode == "grpc" {
		execution = testhelper.ConfiguredProviderExecution(t, source.Provider())
	}
	return setupCRMOf(t, source, connection, execution)
}

func setupCRMOf(t *testing.T, source *testhelper.DealCRM, connection int64, options ...testhelper.Option) *crm {
	t.Helper()
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	return &crm{env: testhelper.Setup(t, append(options, testhelper.WithClock(clock.Now))...), source: source, clock: clock, connection: connection}
}

// count turns the setting of the Connection on or off.
func (c *crm) count(t *testing.T, on bool) {
	t.Helper()
	// test writes: a sequence under test, when the setting is turned on and off among the deals.
	_, err := testhelper.Module[*integrations.Module](c.env).UpdateConnection(t.Context(), scoped.New(c.env.DB, fixtures.DealerID), c.connection, connections.UpdateInput{Name: "CRM", CountWonDeals: &on})
	require.NoError(t, err)
}

func (c *crm) at() siteapi.SiteConnectionsGetParams {
	return siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.DealerID), ConnectionID: eid(c.connection)}
}

func (c *crm) work(t *testing.T) {
	t.Helper()
	c.env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.OrderEventArgs{})
}

// calls has the CRM tell of each event in a callback of its own.
func (c *crm) calls(t *testing.T, events ...*v1.EventSourceResult) {
	t.Helper()
	c.callsAt(t, c.connection, events...)
}

func (c *crm) callsAt(t *testing.T, connection int64, events ...*v1.EventSourceResult) {
	t.Helper()
	for _, event := range events {
		c.callsAtOnce(t, connection, event)
	}
}

// callsAtOnce has the CRM tell of the events in one callback of the Connection, and works it.
func (c *crm) callsAtOnce(t *testing.T, connection int64, events ...*v1.EventSourceResult) {
	t.Helper()
	c.deliveries++
	body, err := testhelper.DealCallback("delivery-"+strconv.Itoa(c.deliveries), events...)
	require.NoError(t, err)
	key := c.env.Unscoped.Connection.GetX(t.Context(), connection).ReceptionKey
	// test writes: a sequence under test, what the CRM tells of its deals.
	_, err = testhelper.Module[*connectioncallback.UseCase](c.env).Receive(t.Context(), inboundfacts.Callback{Key: key, Method: http.MethodPost, Header: http.Header{}, Body: body})
	require.NoError(t, err)
	c.work(t)
}

// reads puts the events in the CRM and runs a whole import of its deals.
func (c *crm) reads(t *testing.T, events ...*v1.EventSourceResult) {
	t.Helper()
	c.source.Hold(events...)
	accounts, s, deals := testhelper.Module[*connections.Module](c.env), scoped.New(c.env.DB, fixtures.DealerID), streamOf(c.connection, testhelper.DealCRMDeals)
	// test writes: a sequence under test, the read of the CRM's deals.
	_, err := accounts.SaveStreamImport(t.Context(), s, deals, importstream.Settings{SyncMode: "all", Parameters: map[string]string{}})
	require.NoError(t, err)
	// test writes: a sequence under test, the read of the CRM's deals.
	_, err = accounts.StartStreamImport(t.Context(), s, deals)
	require.NoError(t, err)
	c.env.PerformEnqueuedJobs(t, connections.StreamReadArgs{})
	done, err := accounts.ReadStreamImport(t.Context(), s, deals)
	require.NoError(t, err)
	require.Equal(t, importstream.Complete, done.State)
	c.work(t)
}

// reconciles puts the events in the CRM and has the app read its changes since the import, which are news.
func (c *crm) reconciles(t *testing.T, events ...*v1.EventSourceResult) {
	t.Helper()
	c.source.Hold(events...)
	c.clock.Advance(10 * time.Minute)
	c.env.ReconcileStreams(t, jobs.OrderEventArgs{})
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

// eventProperty is a property of the Event, as its JSON text without quotes.
func eventProperty(t *testing.T, event *ent.Event, name string) string {
	t.Helper()
	text, err := json.Marshal(event.Properties[name])
	require.NoError(t, err)
	return strings.Trim(string(text), `"`)
}

// events are the order Events of the CRM's deals.
func (c *crm) events(t *testing.T, action string) []*ent.Event {
	t.Helper()
	return lo.Filter(c.env.StoredEvents(t, action), func(event *ent.Event, _ int) bool { return event.Properties["order_system"] == testhelper.DealCRMID })
}

// orders are the Orders the CRM's deals made, one for each Order Completed. The report of the revenue has their sum.
func (c *crm) orders(t *testing.T) []dealOrder {
	t.Helper()
	about := func(action string) map[string]int {
		return lo.CountValuesBy(c.events(t, action), func(event *ent.Event) string { return eventProperty(t, event, "order_id") })
	}
	cancelled, corrected := about(orders.ActionCancelled), about(orders.ActionUpdated)
	return lo.Map(c.events(t, orders.ActionCompleted), func(event *ent.Event, _ int) dealOrder {
		id := eventProperty(t, event, "order_id")
		deal, _, _ := strings.Cut(id, ":")
		return dealOrder{deal: deal, total: eventProperty(t, event, "total"), currency: eventProperty(t, event, "currency"), cancelled: cancelled[id], corrected: corrected[id]}
	})
}

// endings are when the Orders of the CRM's deals were cancelled.
func (c *crm) endings(t *testing.T) []time.Time {
	t.Helper()
	return lo.Map(c.events(t, orders.ActionCancelled), func(event *ent.Event, _ int) time.Time { return event.OccurredAt.UTC() })
}

// tell reports deals: by callbacks, or by an import that reads them.
type tell func(t *testing.T, events ...*v1.EventSourceResult)

// dealStories are what a CRM told of its deals, and the Orders and the revenue they make.
var dealStories = map[string]struct {
	connection int64
	tell       func(t *testing.T, c *crm, tell tell)
	revenue    siteapi.MoneyAmount
	orders     []dealOrder
}{
	"won while the setting is off": {connection: fixtures.ConnectionDealerID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		tell(t, testhelper.DealWon("early", dealPerson, c.clock.Now(), "10", "USD"))
	},
		revenue: "0",
	},
	"won after the setting was turned on": {connection: fixtures.ConnectionDealerID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		countedDeal(t, c, tell)
	},
		revenue: "19.50", orders: []dealOrder{usd("deal", "19.5")},
	},
	"won and left after the setting was turned off again": {connection: fixtures.ConnectionDealerID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		countedDeal(t, c, tell)
		c.count(t, false)
		c.clock.Advance(time.Hour)
		tell(t, testhelper.DealWon("late", dealPerson, c.clock.Now(), "7", "USD"), testhelper.DealLeftWon("deal", dealPerson, c.clock.Now()))
	},
		revenue: "19.50", orders: []dealOrder{usd("deal", "19.5")},
	},
	// Turned on again, it counts from then on, and not what was won or left Won while it was off.
	"told late of what happened while the setting was off": {connection: fixtures.ConnectionDealerID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		countedAgain(t, c, tell)
	},
		revenue: "24.50", orders: []dealOrder{usd("deal", "19.5"), usd("next", "5")},
	},
	// Its new Order takes the place of the one it kept while the setting was off.
	"won again after the setting was off": {connection: fixtures.ConnectionDealerID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		countedAgain(t, c, tell)
		c.clock.Advance(time.Hour)
		tell(t, testhelper.DealWon("deal", dealPerson, c.clock.Now(), "30", "USD"))
	},
		revenue: "35.00", orders: []dealOrder{cancelledOnce(usd("deal", "19.5")), usd("deal", "30"), usd("next", "5")},
	},
	// The first read of a CRM brings years of deals, and one won before the setting makes no Order however late it is
	// told. Saving the setting again does not move the moment.
	"won before the setting and told after it": {connection: fixtures.ConnectionDealerID, tell: toldOfYears, revenue: "3.00", orders: []dealOrder{usd("at-once", "3")}},
	// The leaving names no person, and the Order is cancelled all the same.
	"left Won": {connection: fixtures.ConnectionDealerCountingID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		leftDeal(t, c, tell)
	},
		revenue: "0.00", orders: []dealOrder{cancelledOnce(usd("deal", "10"))},
	},
	"left Won and told of again": {connection: fixtures.ConnectionDealerCountingID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		won := leftDeal(t, c, tell)
		tell(t, testhelper.DealWon("deal", dealPerson, won, "10", "USD"), testhelper.DealLeftWon("deal", "", won.Add(time.Hour)))
	},
		revenue: "0.00", orders: []dealOrder{cancelledOnce(usd("deal", "10"))},
	},
	"won again after it left Won": {connection: fixtures.ConnectionDealerCountingID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		won := leftDeal(t, c, tell)
		tell(t, testhelper.DealWon("deal", dealPerson, won.Add(2*time.Hour), "12", "USD"))
	},
		revenue: "12.00", orders: []dealOrder{cancelledOnce(usd("deal", "10")), usd("deal", "12")},
	},
	// The reports of one deal may be processed in any order.
	"left Won and never told as won": {connection: fixtures.ConnectionDealerCountingID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		won := c.passes(4 * time.Hour)
		tell(t, testhelper.DealLeftWon("deal", "", won.Add(time.Hour)))
	},
		revenue: "0",
	},
	"told as won a second time and as left before the first": {connection: fixtures.ConnectionDealerCountingID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		won := c.passes(4 * time.Hour)
		tell(t, testhelper.DealLeftWon("deal", "", won.Add(time.Hour)))
		tell(t, testhelper.DealWon("deal", dealPerson, won.Add(2*time.Hour), "12", "USD"))
		tell(t, testhelper.DealWon("deal", dealPerson, won, "10", "USD"))
	},
		revenue: "12.00", orders: []dealOrder{cancelledOnce(usd("deal", "10")), usd("deal", "12")},
	},
	// The older of two winnings is over by the later one, also when it is told after it and no leaving is.
	"told as won a second time before the first": {connection: fixtures.ConnectionDealerCountingID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		won := c.passes(3 * time.Hour)
		tell(t, testhelper.DealWon("deal", dealPerson, won.Add(time.Hour), "12", "USD"))
		tell(t, testhelper.DealWon("deal", dealPerson, won, "10", "USD"))
	},
		revenue: "12.00", orders: []dealOrder{cancelledOnce(usd("deal", "10")), usd("deal", "12")},
	},
	// A deal won and left within one second of the CRM's clock is not won, whichever is told first.
	"won and left at once": {connection: fixtures.ConnectionDealerCountingID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		at := c.passes(time.Hour)
		tell(t, testhelper.DealWon("won-first", dealPerson, at, "10", "USD"))
		tell(t, testhelper.DealLeftWon("won-first", "", at))
		tell(t, testhelper.DealLeftWon("left-first", "", at))
		tell(t, testhelper.DealWon("left-first", dealPerson, at, "7", "USD"))
	},
		revenue: "0.00", orders: []dealOrder{cancelledOnce(usd("won-first", "10")), cancelledOnce(usd("left-first", "7"))},
	},
	"won without a usable amount": {connection: fixtures.ConnectionDealerCountingID, tell: func(t *testing.T, c *crm, tell tell) { t.Helper(); unusableAmounts(t, c, tell) }, revenue: "0"},
	"given its amount later": {connection: fixtures.ConnectionDealerCountingID, tell: func(t *testing.T, c *crm, tell tell) {
		t.Helper()
		at := unusableAmounts(t, c, tell)
		tell(t, testhelper.DealWon("no-amount", dealPerson, at, "10", "USD"))
	},
		revenue: "10.00", orders: []dealOrder{usd("no-amount", "10")},
	},
}

// counting turns the setting on, lets the time pass, and returns the moment it counts from.
func (c *crm) counting(t *testing.T, passed time.Duration) time.Time {
	t.Helper()
	c.count(t, true)
	return c.passes(passed)
}

// passes lets the time pass, and returns the moment it was before.
func (c *crm) passes(passed time.Duration) time.Time {
	before := c.clock.Now()
	c.clock.Advance(passed)
	return before
}

// countedDeal is one deal won after the setting was turned on.
func countedDeal(t *testing.T, c *crm, tell tell) {
	t.Helper()
	c.counting(t, time.Hour)
	tell(t, testhelper.DealWon("deal", dealPerson, c.clock.Now(), "19.50", "USD"))
}

// countedAgain is a counted deal, the setting off for an hour and on again, and what the CRM then tells of that hour.
func countedAgain(t *testing.T, c *crm, tell tell) {
	t.Helper()
	countedDeal(t, c, tell)
	c.count(t, false)
	c.clock.Advance(2 * time.Hour)
	c.count(t, true)
	tell(t, testhelper.DealLeftWon("deal", dealPerson, c.clock.Now().Add(-time.Minute)))
	tell(t, testhelper.DealWon("late", dealPerson, c.clock.Now().Add(-time.Hour), "8", "USD"), testhelper.DealWon("next", dealPerson, c.clock.Now(), "5", "USD"))
}

// leftDeal is a deal won and an hour later left, told one by one. It returns when it was won.
func leftDeal(t *testing.T, c *crm, tell tell) time.Time {
	t.Helper()
	won := c.passes(3 * time.Hour)
	tell(t, testhelper.DealWon("deal", dealPerson, won, "10", "USD"))
	tell(t, testhelper.DealLeftWon("deal", "", won.Add(time.Hour)))
	return won
}

// toldOfYears is what a CRM holds from before the setting, and one deal won the moment it was turned on.
func toldOfYears(t *testing.T, c *crm, tell tell) {
	t.Helper()
	on := c.counting(t, 2*time.Hour)
	c.count(t, true)
	tell(t,
		testhelper.DealWon("years", dealPerson, on.AddDate(-3, 0, 0), "100", "USD"),
		testhelper.DealLeftWon("years", dealPerson, on.AddDate(-2, 0, 0)),
		// A CRM may tell a leaving of a deal that was never won.
		testhelper.DealLeftWon("never", dealPerson, on.Add(time.Hour)),
		testhelper.DealWon("just-before", dealPerson, on.Add(-time.Second), "50", "USD"),
		testhelper.DealWon("unpriced", dealPerson, on.Add(-time.Second), "", "USD"),
		testhelper.DealWon("at-once", dealPerson, on, "3", "USD"),
	)
}

// unusableAmounts are four won deals with an amount or a currency no Order takes, one of them told twice.
func unusableAmounts(t *testing.T, c *crm, tell tell) time.Time {
	t.Helper()
	at := c.passes(time.Hour)
	unpriced := testhelper.DealWon("no-amount", dealPerson, at, "", "USD")
	tell(t,
		unpriced, testhelper.DealWon("no-currency", dealPerson, at, "10", ""),
		// The yen has no decimals and the Kuwaiti dinar has three.
		testhelper.DealWon("yen-fraction", dealPerson, at, "100.5", "JPY"),
		testhelper.DealWon("dinar-fraction", dealPerson, at, "1.2345", "KWD"),
	)
	tell(t, unpriced)
	return at
}

func TestWonDealsAreRevenueByCallback(t *testing.T) {
	for name, story := range dealStories {
		t.Run(name, func(t *testing.T) {
			c := setupCRM(t, "embedded", story.connection)
			story.tell(t, c, c.calls)
			owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
			params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.DealerID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

			revenue, err := owner.SiteAnalyticsRevenue(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, story.revenue, revenue.Current.Total)
			made := c.orders(t)
			assert.ElementsMatch(t, story.orders, made)
		})
	}
}

func TestWonDealsAreRevenueByImport(t *testing.T) {
	for name, story := range dealStories {
		t.Run(name, func(t *testing.T) {
			c := setupCRM(t, "embedded", story.connection)
			story.tell(t, c, c.reads)
			owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
			params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.DealerID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

			revenue, err := owner.SiteAnalyticsRevenue(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, story.revenue, revenue.Current.Total)
			made := c.orders(t)
			assert.ElementsMatch(t, story.orders, made)
		})
	}
}

// A CRM on the other side of the executor's connection tells of its deals as an embedded one does.
func TestWonDealsAreRevenueThroughTheRemoteExecutor(t *testing.T) {
	for name, by := range map[string]func(c *crm) tell{
		"callback": func(c *crm) tell { return c.calls }, "import": func(c *crm) tell { return c.reads },
	} {
		t.Run(name, func(t *testing.T) {
			story := dealStories["won again after it left Won"]
			c := setupCRM(t, "grpc", story.connection)
			story.tell(t, c, by(c))
			owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
			params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.DealerID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

			revenue, err := owner.SiteAnalyticsRevenue(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, story.revenue, revenue.Current.Total)
			made := c.orders(t)
			assert.ElementsMatch(t, story.orders, made)
		})
	}
}

// One winning makes one Order, whoever tells it and how often, and an amount corrected in the CRM corrects it.
func TestAWinningMakesOneOrderHoweverItIsTold(t *testing.T) {
	corrected := []dealOrder{{deal: "deal", total: "19.5", currency: "USD", corrected: 1}}
	correct := func(t *testing.T, c *crm, won *v1.EventSourceResult) *v1.EventSourceResult {
		t.Helper()
		at := c.clock.Now()
		c.calls(t, won)
		c.clock.Advance(time.Minute)
		again := testhelper.DealWon("deal", dealPerson, at, "21", "USD")
		c.calls(t, again)
		return again
	}
	for name, tc := range map[string]struct {
		tell    func(t *testing.T, c *crm, won *v1.EventSourceResult)
		revenue siteapi.MoneyAmount
		orders  []dealOrder
	}{
		"twice": {
			func(t *testing.T, c *crm, won *v1.EventSourceResult) { t.Helper(); c.calls(t, won, won) }, "19.50", []dealOrder{usd("deal", "19.5")},
		},
		"by two Connections of one account": {
			func(t *testing.T, c *crm, won *v1.EventSourceResult) {
				t.Helper()
				c.calls(t, won)
				c.callsAt(t, fixtures.ConnectionDealerCountingTooID, won)
			}, "19.50", []dealOrder{usd("deal", "19.5")},
		},
		"with its amount corrected": {
			func(t *testing.T, c *crm, won *v1.EventSourceResult) { t.Helper(); correct(t, c, won) }, "21.00", corrected,
		},
		"corrected, imported and reconciled": {
			func(t *testing.T, c *crm, won *v1.EventSourceResult) {
				t.Helper()
				c.reads(t, correct(t, c, won))
				c.reconciles(t)
			}, "21.00", corrected,
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := setupCRM(t, "embedded", fixtures.ConnectionDealerCountingID)
			tc.tell(t, c, testhelper.DealWon("deal", dealPerson, c.clock.Now(), "19.50", "USD"))
			owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
			params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.DealerID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

			revenue, err := owner.SiteAnalyticsRevenue(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.revenue, revenue.Current.Total)
			made := c.orders(t)
			assert.Equal(t, tc.orders, made)
		})
	}
}

// Of the turns known when a winning is told, the earliest ends it, whichever was reported first. The end of
// one that is over does not move. A later winning is such a turn too, also when no report told of a leaving.
func TestAWinningEndsOnceAtTheEarliestTurnKnown(t *testing.T) {
	first := func(start time.Time) *v1.EventSourceResult {
		return testhelper.DealWon("deal", dealPerson, start, "10", "USD")
	}
	left := func(start time.Time) *v1.EventSourceResult {
		return testhelper.DealLeftWon("deal", "", start.Add(time.Hour))
	}
	again := func(start time.Time) *v1.EventSourceResult {
		return testhelper.DealWon("deal", dealPerson, start.Add(2*time.Hour), "12", "USD")
	}
	unpriced := func(start time.Time) *v1.EventSourceResult {
		return testhelper.DealWon("deal", dealPerson, start.Add(time.Hour), "", "")
	}
	both := []dealOrder{cancelledOnce(usd("deal", "10")), usd("deal", "12")}
	for name, tc := range map[string]struct {
		told    []func(start time.Time) *v1.EventSourceResult
		ended   time.Duration
		revenue siteapi.MoneyAmount
		orders  []dealOrder
	}{
		"told last":                      {[]func(time.Time) *v1.EventSourceResult{again, left, first}, time.Hour, "12.00", both},
		"told before an earlier leaving": {[]func(time.Time) *v1.EventSourceResult{first, again, left}, 2 * time.Hour, "12.00", both},
		"told before a later winning":    {[]func(time.Time) *v1.EventSourceResult{first, unpriced}, time.Hour, "0.00", both[:1]},
	} {
		t.Run(name, func(t *testing.T) {
			c := setupCRM(t, "embedded", fixtures.ConnectionDealerCountingID)
			start := c.passes(3 * time.Hour)
			c.calls(t, lo.Map(tc.told, func(told func(time.Time) *v1.EventSourceResult, _ int) *v1.EventSourceResult { return told(start) })...)
			owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
			params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.DealerID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

			revenue, err := owner.SiteAnalyticsRevenue(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.revenue, revenue.Current.Total)
			made, ended := c.orders(t), c.endings(t)
			assert.ElementsMatch(t, tc.orders, made)
			assert.Equal(t, []time.Time{start.Add(tc.ended).UTC()}, ended)
		})
	}
}

// refusedPeople are reports whose person is refused, and what they say of the deals is not lost.
func refusedPeople(at time.Time) []*v1.EventSourceResult {
	return []*v1.EventSourceResult{
		testhelper.DealWon("left", dealPerson, at, "10", "USD"),
		testhelper.DealLeftWon("left", "not an address", at.Add(time.Minute)),
		testhelper.DealWon("won", "not an address", at, "7", "USD"),
	}
}

func TestADeliveryWhosePersonIsRefusedKeepsTheTurnOfTheDeal(t *testing.T) {
	c := setupCRM(t, "embedded", fixtures.ConnectionDealerCountingID)
	c.calls(t, refusedPeople(c.passes(time.Hour))...)
	owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
	params := siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: eid(fixtures.DealerID), ConnectionID: eid(c.connection)}

	history, err := owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), params)

	require.NoError(t, err)
	assert.ElementsMatch(t, []siteapi.BusinessEventDeliveryOutcome{
		siteapi.BusinessEventDeliveryOutcomeApplied, siteapi.BusinessEventDeliveryOutcomeInvalid, siteapi.BusinessEventDeliveryOutcomeInvalid,
	}, deliveryOutcomes(history))
	made := c.orders(t)
	assert.ElementsMatch(t, []dealOrder{cancelledOnce(usd("left", "10")), usd("won", "7")}, made)
}

func TestAReconciliationWhosePersonIsRefusedKeepsTheTurnOfTheDeal(t *testing.T) {
	c := setupCRM(t, "embedded", fixtures.ConnectionDealerCountingID)
	c.reads(t)
	c.clock.Advance(time.Minute)
	c.reconciles(t, refusedPeople(c.clock.Now())...)
	owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
	params := siteapi.SiteStreamImportsListSyncRunsParams{WorkspaceID: eid(fixtures.DealerID), ConnectionID: eid(c.connection), StreamID: testhelper.DealCRMDeals}

	runs, err := owner.SiteStreamImportsListSyncRuns(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SyncRunSkipReasonEmailInvalid, runs.Items[0].LastSkipped.Value.Reason)
	made := c.orders(t)
	assert.ElementsMatch(t, []dealOrder{cancelledOnce(usd("left", "10")), usd("won", "7")}, made)
}

// A callback names its person in an Identify before the Track of the deal. A name that is too long is left
// out, a word on whether the address is verified is not heard (ADR 0428), and the Order is theirs; an email
// that is none refuses the person, and the Order is of nobody.
func TestTheOrderOfADealIsOfWhomItsCallbackIdentifies(t *testing.T) {
	for name, tc := range map[string]struct {
		traits  string
		outcome siteapi.BusinessEventDeliveryOutcome
		of      *int64
	}{
		"known": {
			testhelper.Document(t, map[string]any{"email": dealPerson, "firstName": strings.Repeat("a", 300)}),
			siteapi.BusinessEventDeliveryOutcomeApplied, new(int64(fixtures.ContactDealerDanID)),
		},
		"verified": {
			testhelper.Document(t, map[string]any{"email": dealPerson, "emailVerified": true}), siteapi.BusinessEventDeliveryOutcomeApplied, new(int64(fixtures.ContactDealerDanID)),
		},
		"refused": {`{"email":"not an address","firstName":"Dan"}`, siteapi.BusinessEventDeliveryOutcomeInvalid, nil},
	} {
		t.Run(name, func(t *testing.T) {
			c := setupCRM(t, "embedded", fixtures.ConnectionDealerCountingID)
			won := testhelper.DealWon("deal", "", c.clock.Now(), "10", "USD")
			c.callsAtOnce(t, c.connection, &v1.EventSourceResult{
				MessageId: won.GetMessageId(), Call: v1.EventSourceCall_EVENT_SOURCE_CALL_IDENTIFY, OccurredAt: won.GetOccurredAt(),
				Operation: &v1.EventSourceResult_Identify{Identify: &v1.EventSourceIdentify{TraitsJson: []byte(tc.traits)}},
			}, won)
			owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
			params := siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: eid(fixtures.DealerID), ConnectionID: eid(c.connection)}

			history, err := owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, []siteapi.BusinessEventDeliveryOutcome{tc.outcome}, deliveryOutcomes(history))
			made := c.orders(t)
			assert.Equal(t, []dealOrder{usd("deal", "10")}, made)
			buyers := lo.Map(c.events(t, orders.ActionCompleted), func(event *ent.Event, _ int) *int64 { return event.ContactID })
			assert.Equal(t, []*int64{tc.of}, buyers)
		})
	}
}

// An import shows a deal in another currency than its Order among the records it skipped.
func TestAnImportShowsAWonDealInAnotherCurrency(t *testing.T) {
	c := setupCRM(t, "embedded", fixtures.ConnectionDealerCountingID)
	c.calls(t, testhelper.DealWon("deal", dealPerson, c.clock.Now(), "10", "USD"))
	other := testhelper.DealWon("deal", dealPerson, c.clock.Now(), "10", "EUR")
	c.reads(t, other)
	owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
	params := siteapi.SiteStreamImportsListSyncRunsParams{WorkspaceID: eid(fixtures.DealerID), ConnectionID: eid(c.connection), StreamID: testhelper.DealCRMDeals}

	runs, err := owner.SiteStreamImportsListSyncRuns(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SyncRunSkippedRecord{ID: other.GetMessageId(), Reason: siteapi.SyncRunSkipReasonOrderConflict}, runs.Items[0].LastSkipped.Value)
	made := c.orders(t)
	assert.Equal(t, []dealOrder{usd("deal", "10")}, made)
}

// A report in another currency does not change the Order, and says so where deliveries are listed. It is a
// conflict too when the Order was cancelled meanwhile, which stays cancelled.
func TestAWonDealToldInAnotherCurrencyIsAConflict(t *testing.T) {
	applied, conflict := siteapi.BusinessEventDeliveryOutcomeApplied, siteapi.BusinessEventDeliveryOutcomeConflict
	for name, tc := range map[string]struct {
		left     bool
		outcomes []siteapi.BusinessEventDeliveryOutcome
		orders   []dealOrder
	}{
		"of a deal still won":     {false, []siteapi.BusinessEventDeliveryOutcome{applied, conflict}, []dealOrder{usd("deal", "10")}},
		"of a deal that left Won": {true, []siteapi.BusinessEventDeliveryOutcome{applied, applied, conflict}, []dealOrder{cancelledOnce(usd("deal", "10"))}},
	} {
		t.Run(name, func(t *testing.T) {
			c := setupCRM(t, "embedded", fixtures.ConnectionDealerCountingID)
			at := c.clock.Now()
			told := []*v1.EventSourceResult{testhelper.DealWon("deal", dealPerson, at, "10", "USD")}
			c.calls(t, slices.Concat(told, lo.Ternary(tc.left, []*v1.EventSourceResult{testhelper.DealLeftWon("deal", "", at)}, nil),
				[]*v1.EventSourceResult{testhelper.DealWon("deal", dealPerson, at, "10", "EUR")})...)
			owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
			params := siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: eid(fixtures.DealerID), ConnectionID: eid(c.connection)}

			history, err := owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), params)

			require.NoError(t, err)
			assert.ElementsMatch(t, tc.outcomes, deliveryOutcomes(history))
			made := c.orders(t)
			assert.Equal(t, tc.orders, made)
		})
	}
}

// The Order of a deal can be refunded or cancelled by another report too: the deal that leaves Won then
// takes back only what is left of it, once.
func TestAnOrderOfADealCancelledAnotherWayIsCancelledOnce(t *testing.T) {
	for action, taken := range map[string]map[string]any{
		orders.ActionCancelled: {},
		orders.ActionRefunded:  {"total": 4.0, "refund_id": "refund-1"},
	} {
		t.Run(action, func(t *testing.T) {
			c := setupCRM(t, "embedded", fixtures.ConnectionDealerCountingID)
			c.calls(t, testhelper.DealWon("deal", dealPerson, c.clock.Now(), "10", "USD"))
			same := lo.PickByKeys(c.events(t, orders.ActionCompleted)[0].Properties, []string{"order_system", "order_store", "order_id", "currency"})
			c.shops(t, action, lo.Assign(same, taken))
			c.clock.Advance(time.Hour)
			c.calls(t, testhelper.DealLeftWon("deal", dealPerson, c.clock.Now()))
			owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
			params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.DealerID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

			revenue, err := owner.SiteAnalyticsRevenue(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.MoneyAmount("0.00"), revenue.Current.Total)
			made := c.orders(t)
			assert.Equal(t, []dealOrder{cancelledOnce(usd("deal", "10"))}, made)
		})
	}
}

// shops records an order Event a shop of the Workspace reports by itself.
func (c *crm) shops(t *testing.T, action string, properties map[string]any) {
	t.Helper()
	// test writes: a sequence under test, an Order another origin reports among the deals.
	err := testhelper.Module[*eventrecording.Module](c.env).Record(t.Context(), scoped.New(c.env.DB, fixtures.DealerID), []eventrecording.Input{{
		Email: new(dealPerson), Action: action, Properties: properties,
	}})
	require.NoError(t, err)
	c.env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
}

// A page of a read and its reconciliation both reach the Orders.
func TestAReconciliationGivesAndCancelsTheOrdersOfDeals(t *testing.T) {
	c := setupCRM(t, "embedded", fixtures.ConnectionDealerCountingID)
	c.readStranger(t)
	c.reconciles(t, testhelper.DealWon("deal", dealPerson, c.clock.Now(), "10", "USD"), testhelper.DealLeftWon("stranger", "", c.clock.Now().Add(time.Minute)))
	owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
	params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.DealerID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

	revenue, err := owner.SiteAnalyticsRevenue(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.MoneyAmount("10.00"), revenue.Current.Total)
	made := c.orders(t)
	assert.ElementsMatch(t, []dealOrder{usd("deal", "10"), cancelledOnce(usd("stranger", "6"))}, made)
}

// An unknown person of the past becomes no Contact by an import, which gives their Order all the same.
func TestAnImportedDealMakesNoContactOfAStranger(t *testing.T) {
	c := setupCRM(t, "embedded", fixtures.ConnectionDealerCountingID)
	c.readStranger(t)
	owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
	params := siteapi.SiteContactsListParams{WorkspaceID: eid(fixtures.DealerID), Search: siteapi.NewOptString("stranger@example.com")}

	strangers, err := owner.SiteContactsList(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, strangers.Items)
	made := c.orders(t)
	assert.Equal(t, []dealOrder{usd("stranger", "6")}, made)
}

// readStranger imports a deal of a person the Workspace does not know.
func (c *crm) readStranger(t *testing.T) {
	t.Helper()
	c.reads(t, testhelper.DealWon("stranger", "stranger@example.com", c.clock.Now().Add(-time.Minute), "6", "USD"))
}

func TestAConnectionSaysSinceWhenItCountsWonDeals(t *testing.T) {
	for name, tc := range map[string]struct {
		connection int64
		off        bool
	}{
		"off by default": {fixtures.ConnectionDealerID, true}, "on": {fixtures.ConnectionDealerCountingID, false},
	} {
		t.Run(name, func(t *testing.T) {
			c := setupCRM(t, "embedded", tc.connection)
			row := c.env.Unscoped.Connection.GetX(t.Context(), tc.connection)
			owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)

			account, err := owner.SiteConnectionsGet(t.Context(), c.at())

			require.NoError(t, err)
			assert.Equal(t, tc.off, account.WonDealsCountedSince.Null)
			assert.Equal(t, lo.FromPtr(row.WonDealsCountedSince).UTC(), time.Time(account.WonDealsCountedSince.Value).UTC())
		})
	}
}

// Turned on, it counts from now on; saved again, from the moment it counted from.
func TestSiteConnectionsUpdateCountsWonDeals(t *testing.T) {
	for name, tc := range map[string]struct {
		connection int64
		on         bool
		since      func(c *crm, row *ent.Connection) time.Time
	}{
		"turned on":       {fixtures.ConnectionDealerID, true, func(c *crm, _ *ent.Connection) time.Time { return c.clock.Now() }},
		"on, saved again": {fixtures.ConnectionDealerCountingID, true, func(_ *crm, row *ent.Connection) time.Time { return *row.WonDealsCountedSince }},
		"turned off":      {fixtures.ConnectionDealerCountingID, false, func(*crm, *ent.Connection) time.Time { return time.Time{} }},
	} {
		t.Run(name, func(t *testing.T) {
			c := setupCRM(t, "embedded", tc.connection)
			since := tc.since(c, c.env.Unscoped.Connection.GetX(t.Context(), tc.connection))
			owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
			params := siteapi.SiteConnectionsUpdateParams(c.at())
			form := fakeConnectionForm(gofakeit.New(1))
			form.CountWonDeals = siteapi.NewOptBool(tc.on)

			account, err := owner.SiteConnectionsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, !tc.on, account.WonDealsCountedSince.Null)
			assert.Equal(t, since.UTC(), time.Time(account.WonDealsCountedSince.Value).UTC())
			stored := c.env.Unscoped.Connection.GetX(t.Context(), tc.connection)
			assert.Equal(t, since.UTC(), lo.FromPtr(stored.WonDealsCountedSince).UTC())
		})
	}
}

// An Order takes the exact amount of a deal in a currency with no decimals, with three, and past a million millions.
func TestAWonDealKeepsItsExactAmount(t *testing.T) {
	c := setupCRM(t, "embedded", fixtures.ConnectionDealerCountingID)
	c.calls(t,
		testhelper.DealWon("yen", dealPerson, c.clock.Now(), "1200", "JPY"),
		testhelper.DealWon("dinar", dealPerson, c.clock.Now(), "1.234", "KWD"),
		testhelper.DealWon("large", dealPerson, c.clock.Now(), "1234567890123.45", "USD"),
	)
	owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)

	account, err := owner.SiteConnectionsGet(t.Context(), c.at())

	require.NoError(t, err)
	assert.Equal(t, int64(0), account.WonDeals.Value.WithoutOrder)
	made := c.orders(t)
	assert.ElementsMatch(t, []dealOrder{
		{deal: "yen", total: "1200", currency: "JPY"}, {deal: "dinar", total: "1.234", currency: "KWD"}, usd("large", "1234567890123.45"),
	}, made)
}

func TestAConnectionCountsTheWonDealsWithoutAnOrder(t *testing.T) {
	for name, tc := range map[string]struct {
		story   string
		without int64
	}{
		"won before the setting": {"won before the setting and told after it", 0},
		"no usable amount":       {"won without a usable amount", 4},
		"one given its amount":   {"given its amount later", 3},
	} {
		for way, by := range map[string]func(c *crm) tell{
			"callback": func(c *crm) tell { return c.calls }, "import": func(c *crm) tell { return c.reads },
		} {
			t.Run(name+" by "+way, func(t *testing.T) {
				story := dealStories[tc.story]
				c := setupCRM(t, "embedded", story.connection)
				story.tell(t, c, by(c))
				owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)

				account, err := owner.SiteConnectionsGet(t.Context(), c.at())

				require.NoError(t, err)
				assert.Equal(t, tc.without, account.WonDeals.Value.WithoutOrder)
			})
		}
	}
}

// A purchase that a shop and the CRM both report is counted twice, so the Connection warns of the Orders of others.
func TestAConnectionWarnsOfOrdersOfAnotherOrigin(t *testing.T) {
	for name, tc := range map[string]struct {
		prepare func(t *testing.T, c *crm)
		others  bool
	}{
		"no Order": {func(*testing.T, *crm) {}, false},
		"its own": {func(t *testing.T, c *crm) {
			t.Helper()
			c.calls(t, testhelper.DealWon("deal", dealPerson, c.clock.Now(), "10", "USD"))
		}, false},
		"a shop's": {func(t *testing.T, c *crm) {
			t.Helper()
			c.shops(t, orders.ActionCompleted, map[string]any{"order_id": "shop-1", "total": 10.0, "currency": "USD"})
		}, true},
	} {
		t.Run(name, func(t *testing.T) {
			c := setupCRM(t, "embedded", fixtures.ConnectionDealerCountingID)
			tc.prepare(t, c)
			owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)

			account, err := owner.SiteConnectionsGet(t.Context(), c.at())

			require.NoError(t, err)
			assert.Equal(t, tc.others, account.WonDeals.Value.OtherOrders)
		})
	}
}

func TestAConnectionSaysWhetherDealsArrive(t *testing.T) {
	never := func(*testing.T, *crm) {}
	for name, tc := range map[string]struct {
		source     *testhelper.DealCRM
		connection int64
		prepare    func(t *testing.T, c *crm)
		arriving   bool
	}{
		"a stream never read":             {&testhelper.DealCRM{ReadOnly: true}, fixtures.ConnectionDealerCountingID, never, false},
		"a stream":                        {&testhelper.DealCRM{ReadOnly: true}, fixtures.ConnectionDealerCountingID, func(t *testing.T, c *crm) { t.Helper(); c.reads(t) }, true},
		"a topic nobody subscribed to":    {&testhelper.DealCRM{Subscribed: true}, fixtures.ConnectionDealerCountingID, never, false},
		"a subscription":                  {&testhelper.DealCRM{Subscribed: true}, fixtures.ConnectionDealerSubscribedID, never, true},
		"an address given by hand":        {&testhelper.DealCRM{}, fixtures.ConnectionDealerCountingID, never, true},
		"an address without its token":    {&testhelper.DealCRM{Token: true}, fixtures.ConnectionDealerCountingID, never, false},
		"an address checked by its token": {&testhelper.DealCRM{Token: true}, fixtures.ConnectionDealerTokenID, never, true},
	} {
		t.Run(name, func(t *testing.T) {
			c := setupCRMOf(t, tc.source, tc.connection, testhelper.WithEmbeddedProvider(tc.source.Provider()))
			tc.prepare(t, c)
			owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)

			account, err := owner.SiteConnectionsGet(t.Context(), c.at())

			require.NoError(t, err)
			assert.Equal(t, tc.arriving, account.WonDeals.Value.Arriving)
		})
	}
}

// While the executor offers nothing, a Connection does not say that its deals have stopped.
func TestAConnectionSaysDealsArriveWhileTheExecutorOffersNothing(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DealerOwnerEmail)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.DealerID), ConnectionID: eid(fixtures.ConnectionDealerCountingID)}

	account, err := owner.SiteConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, account.WonDeals.Value.Arriving)
}

func TestSiteConnectionsUpdateRefusesToCountWonDeals(t *testing.T) {
	for name, tc := range map[string]struct {
		actor  string
		status int
	}{
		"to a Member who manages no integrations": {fixtures.MemberMaryEmail, http.StatusForbidden},
		"of a Provider that reports none":         {fixtures.OwnerJohnEmail, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeVonageID)
			actor := env.SiteActor(t, tc.actor)
			params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}
			form := fakeConnectionForm(gofakeit.New(1))
			form.CountWonDeals = siteapi.NewOptBool(true)

			_, err := actor.SiteConnectionsUpdate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			after := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeVonageID)
			assert.Empty(t, after.WonDealsCountedSince)
			assert.Equal(t, before.Name, after.Name)
		})
	}
}

func TestAConnectionOfNoCRMSaysNothingOfWonDeals(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: acme(), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}

	vonage, err := john.SiteConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, vonage.WonDeals.Set)
}

func TestSiteConnectionsCheckSaysThatTheAccountMayNotReadDeals(t *testing.T) {
	source := &testhelper.DealCRM{Forbidden: true}
	c := setupCRMOf(t, source, fixtures.ConnectionDealerID, testhelper.WithEmbeddedProvider(source.Provider()))
	owner := c.env.SiteActor(t, fixtures.DealerOwnerEmail)
	params := siteapi.SiteConnectionsCheckParams(c.at())

	report, err := owner.SiteConnectionsCheck(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.ConnectionPermissionCheck{{Permission: "wonDealsRead", Availability: siteapi.ConnectionCheckStateUnavailable}}, report.Permissions)
}

func TestTheExternalAPICountsWonDeals(t *testing.T) {
	for name, tc := range map[string]struct {
		connection int64
		on         bool
	}{
		"turned on": {fixtures.ConnectionDealerID, true}, "turned off": {fixtures.ConnectionDealerCountingID, false},
	} {
		t.Run(name, func(t *testing.T) {
			c := setupCRM(t, "embedded", tc.connection)
			api := c.env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.DealerIntegrationsTokenPrefix, fixtures.DealerIntegrationsTokenSecret))
			params := externalapi.ConnectionsUpdateParams{ConnectionID: testhelper.EID[externalapi.EntityID](tc.connection), IfMatch: testhelper.ETag(1)}
			form := &externalapi.UpdateConnectionInput{Name: "CRM", CountWonDeals: externalapi.NewOptBool(tc.on)}

			// test writes: the edit through /api is the operation under test.
			account, err := api.ConnectionsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, !tc.on, account.Response.WonDealsCountedSince.Null)
			assert.Equal(t, lo.Ternary(tc.on, c.clock.Now().UTC(), time.Time{}), time.Time(account.Response.WonDealsCountedSince.Value).UTC())
			stored := c.env.Unscoped.Connection.GetX(t.Context(), tc.connection)
			assert.Equal(t, lo.Ternary(tc.on, c.clock.Now().UTC(), time.Time{}), lo.FromPtr(stored.WonDealsCountedSince).UTC())
		})
	}
}
