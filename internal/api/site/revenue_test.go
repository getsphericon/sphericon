package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/order"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// shop is the Workspace's shop: it sends order Events through the external API.
type shop struct {
	t   *testing.T
	api *externalapi.Client
}

func newShop(t *testing.T, env *testhelper.TestEnv) shop {
	t.Helper()
	return shop{t: t, api: env.ExternalScoped(t, apitokens.ScopeEventsWrite, apitokens.ScopeContactsErase)}
}

func orderInput(subject, action string, props map[string]string) externalapi.EventInput {
	raw := make(externalapi.JsonObject, len(props))
	for k, v := range props {
		raw[k] = jx.Raw(v)
	}
	return externalapi.EventInput{
		SubjectId:  subject,
		Email:      externalapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
		Action:     action,
		Properties: externalapi.NewOptNilJsonObject(raw),
	}
}

// completed sends an Order Completed of the known Contact Alice.
func (s shop) completed(id, total, currency string) {
	s.t.Helper()
	s.send(orderInput("alice", "Order Completed", map[string]string{"order_id": `"` + id + `"`, "total": total, "currency": `"` + currency + `"`}))
}

func (s shop) send(in externalapi.EventInput) {
	s.t.Helper()
	err := s.api.EventsCreate(s.t.Context(), &externalapi.RecordEventsInput{Events: []externalapi.EventInput{in}})
	require.NoError(s.t, err)
}

func revenue(t *testing.T, c *siteapi.Client, rng siteapi.OptSiteAnalyticsRevenueRange) *siteapi.SiteAnalyticsRevenue {
	t.Helper()
	return revenueOf(t, c, fixtures.AcmePublicID, rng)
}

// revenueOf is the revenue overview of the Workspace with the public id ws.
func revenueOf(t *testing.T, c *siteapi.Client, ws siteapi.WorkspaceId, rng siteapi.OptSiteAnalyticsRevenueRange) *siteapi.SiteAnalyticsRevenue {
	t.Helper()
	got, err := c.SiteAnalyticsRevenue(t.Context(), siteapi.SiteAnalyticsRevenueParams{WorkspaceId: ws, Range: rng})
	require.NoError(t, err)
	return got
}

func chooseCurrency(t *testing.T, c *siteapi.Client, code string) {
	t.Helper()
	read, err := c.SiteWorkspacesGetRevenueSettings(t.Context(), siteapi.SiteWorkspacesGetRevenueSettingsParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)
	_, err = c.SiteWorkspacesUpdateRevenueSettings(t.Context(),
		&siteapi.SiteUpdateRevenueSettingsInput{Revision: read.Revision, ReportingCurrency: siteapi.NewOptCurrencyCode(siteapi.CurrencyCode(code))},
		siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)
}

// revenueDates are the Report days of a revenue series, in its order.
func revenueDates(series []siteapi.SiteRevenuePoint) []string {
	return lo.Map(series, func(p siteapi.SiteRevenuePoint, _ int) string { return p.Date })
}

func TestACompletedOrderIsRevenueInTheMinorUnitOfTheReportingCurrency(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	chooseCurrency(t, owner, "USD")

	newShop(t, env).completed("A-1", "19.99", "USD")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenue(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.OptSiteAnalyticsRevenueRange{})
	assert.Equal(t, siteapi.CurrencyCode("USD"), got.ReportingCurrency.Value)
	assert.EqualValues(t, 1999, got.Current.Total)
	assert.EqualValues(t, 1, got.Current.Orders)
	dates := revenueDates(got.Series)
	today := acmeToday(t, env, clock.Now())
	assert.Equal(t, testhelper.TrailingDays(today, 30), dates, "the range is 30 Report days until another is asked for")
	last := got.Series[len(got.Series)-1]
	assert.EqualValues(t, 1999, last.Amount)
	assert.EqualValues(t, 1, last.Orders)
}

func TestYenAreWholeUnitsAndTheRangeCanBeSevenDays(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	chooseCurrency(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "JPY")

	newShop(t, env).completed("A-1", "1500", "JPY")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenue(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.NewOptSiteAnalyticsRevenueRange(siteapi.SiteAnalyticsRevenueRange7d))
	assert.EqualValues(t, 1500, got.Current.Total)
	dates := revenueDates(got.Series)
	today := acmeToday(t, env, clock.Now())
	assert.Equal(t, testhelper.TrailingDays(today, 7), dates)
}

func TestARepeatOfTheSameOrderIdChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	chooseCurrency(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "USD")
	s := newShop(t, env)

	s.completed("A-1", "10.00", "USD")
	s.completed("A-1", "99.00", "USD")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	env.RetryJobs(t, jobs.OrderEventArgs{}) // river retries a job: every orders job again
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenue(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.OptSiteAnalyticsRevenueRange{})
	assert.EqualValues(t, 1000, got.Current.Total)
	assert.EqualValues(t, 1, got.Current.Orders)
}

func TestRevenueIsUnsetUntilTheFirstOrderThenCountsInItsCurrency(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	before := revenue(t, member, siteapi.OptSiteAnalyticsRevenueRange{})
	s := newShop(t, env)

	s.completed("A-1", "10.00", "EUR")
	s.completed("A-2", "500", "JPY")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	after := revenue(t, member, siteapi.OptSiteAnalyticsRevenueRange{})
	assert.True(t, before.ReportingCurrency.Null)
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{}, before.Current.OtherCurrencyOrders, "a list, empty, not null")
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{}, before.Previous.OtherCurrencyOrders, "a list, empty, not null")
	assert.Equal(t, siteapi.CurrencyCode("EUR"), after.ReportingCurrency.Value, "the currency of the first Order")
	assert.EqualValues(t, 1000, after.Current.Total)
	assert.EqualValues(t, 1, after.Current.Orders)
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{{Currency: "JPY", Orders: 1}}, after.Current.OtherCurrencyOrders)
}

func TestAnOrderInAnotherCurrencyIsStoredAndCountedInNoSum(t *testing.T) {
	env := testhelper.Setup(t)
	chooseCurrency(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "USD")
	s := newShop(t, env)

	s.completed("A-1", "10.00", "USD")
	s.completed("A-2", "500", "JPY")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenue(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.OptSiteAnalyticsRevenueRange{})
	assert.EqualValues(t, 1000, got.Current.Total)
	assert.EqualValues(t, 1, got.Current.Orders)
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{{Currency: "JPY", Orders: 1}}, got.Current.OtherCurrencyOrders)
	kept := env.DB.Scoped(fixtures.AcmeID).Order().Query().Where(order.OrderID("A-2")).OnlyX(t.Context())
	assert.Equal(t, "JPY", kept.Currency)
}

func TestAChosenCurrencyIsKeptWhateverTheFirstOrderIsIn(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	chooseCurrency(t, owner, "EUR")

	newShop(t, env).completed("A-1", "10.50", "USD")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenue(t, owner, siteapi.OptSiteAnalyticsRevenueRange{})
	assert.Equal(t, siteapi.CurrencyCode("EUR"), got.ReportingCurrency.Value)
	assert.EqualValues(t, 0, got.Current.Total)
	assert.Equal(t, []siteapi.SiteOrdersInCurrency{{Currency: "USD", Orders: 1}}, got.Current.OtherCurrencyOrders)
}

func TestACurrencyChosenBeforeAnyOrderLeavesFirstOrderAtNull(t *testing.T) {
	env := testhelper.Setup(t)
	art := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	_, err := art.SiteWorkspacesUpdateRevenueSettings(t.Context(),
		&siteapi.SiteUpdateRevenueSettingsInput{Revision: siteapi.Revision(env.WorkspaceRevision(t.Context(), t, string(fixtures.VandelayPublicID))), ReportingCurrency: siteapi.NewOptCurrencyCode("EUR")},
		siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceId: fixtures.VandelayPublicID})
	require.NoError(t, err)

	got, err := art.SiteAnalyticsRevenue(t.Context(), siteapi.SiteAnalyticsRevenueParams{WorkspaceId: fixtures.VandelayPublicID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.CurrencyCode("EUR"), got.ReportingCurrency.Value)
	assert.True(t, got.FirstOrderAt.Null, "a chosen currency is not an Order")
}

func TestFirstOrderAtIsTheFirstOrderEverEvenOutsideTheRange(t *testing.T) {
	env := testhelper.Setup(t)
	chooseCurrency(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "USD")

	newShop(t, env).completed("A-1", "10.00", "EUR")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenue(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.NewOptSiteAnalyticsRevenueRange(siteapi.SiteAnalyticsRevenueRange90d))
	first := time.Time(got.FirstOrderAt.Value)
	rangeStart := time.Now().AddDate(0, 0, -90)
	assert.True(t, first.Before(rangeStart), "the fixture Order of 200 days ago, in any currency, got %s", first)
	assert.EqualValues(t, 0, got.Current.Total)
}

func TestAnOrderOfAnUnknownContactCountsAndCreatesNoContact(t *testing.T) {
	env := testhelper.Setup(t)
	chooseCurrency(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "USD")

	in := orderInput("guest-checkout-1", "Order Completed", map[string]string{"order_id": `"G-1"`, "total": `7.25`, "currency": `"USD"`})
	in.Email = externalapi.OptNilEmailAddress{}
	newShop(t, env).send(in)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenue(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.OptSiteAnalyticsRevenueRange{})
	assert.EqualValues(t, 725, got.Current.Total)
	created := env.QueuedMatching(t, systemevent.ContactCreated, map[string]any{"email": ""})
	assert.Empty(t, created, "no Contact is created")
	guest := env.DB.Scoped(fixtures.AcmeID).Order().Query().Where(order.OrderID("G-1")).OnlyX(t.Context())
	assert.Nil(t, guest.ContactID)
}

func TestErasingTheContactUnlinksItsOrdersAndTheAmountsStay(t *testing.T) {
	env := testhelper.Setup(t)
	chooseCurrency(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "USD")
	s := newShop(t, env)
	s.completed("A-1", "20.00", "USD")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	linked := env.DB.Scoped(fixtures.AcmeID).Order().Query().Where(order.OrderID("A-1")).OnlyX(t.Context())
	require.NotNil(t, linked.ContactID)

	err := s.api.ContactsEraseBy(t.Context(), externalapi.ContactsEraseByParams{Email: externalapi.NewOptEmailAddress(fixtures.ContactAliceEmail)})
	require.NoError(t, err)

	kept := env.DB.Scoped(fixtures.AcmeID).Order().Query().Where(order.OrderID("A-1")).OnlyX(t.Context())
	got := revenue(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.OptSiteAnalyticsRevenueRange{})
	gone := env.DB.Scoped(fixtures.AcmeID).Contact().Query().Where(contact.Email(fixtures.ContactAliceEmail)).ExistX(t.Context())
	assert.False(t, gone)
	assert.Nil(t, kept.ContactID)
	assert.EqualValues(t, 2000, got.Current.Total)
}

// backfillCompleted sends a backfilled Order Completed of 30.00 USD that happened at old.
func backfillCompleted(t *testing.T, env *testhelper.TestEnv, old externalapi.Timestamp) {
	t.Helper()
	in := orderInput("alice", "Order Completed", map[string]string{"order_id": `"H-1"`, "total": `30.00`, "currency": `"USD"`})
	in.OccurredAt = externalapi.NewOptNilTimestamp(old)

	_, err := newShop(t, env).api.EventsBatchSubmit(t.Context(), &externalapi.RecordEventsBatchInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{in}})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
}

func TestABackfilledHistoryBuildsOrdersOnTheDaysTheyHappened(t *testing.T) {
	env := testhelper.Setup(t)
	chooseCurrency(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "USD")
	old := externalapi.Timestamp(time.Now().AddDate(0, 0, -40))
	backfillCompleted(t, env, old)

	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	thirty := revenue(t, member, siteapi.OptSiteAnalyticsRevenueRange{})
	ninety := revenue(t, member, siteapi.NewOptSiteAnalyticsRevenueRange(siteapi.SiteAnalyticsRevenueRange90d))
	assert.EqualValues(t, 0, thirty.Current.Total)
	assert.EqualValues(t, 3000, ninety.Current.Total)
	day, found := lo.Find(ninety.Series, func(p siteapi.SiteRevenuePoint) bool { return p.Amount != 0 })
	require.True(t, found)
	assert.Equal(t, time.Time(old).UTC().Format("2006-01-02"), day.Date, "UTC Workspace: the Report day is the UTC date")
}

// The previous period of 30 days is the 30 Report days before them: days 30 to 59 ago. That of 7
// days ends 7 days ago, so an Order of 40 days ago is in neither period of 7 days.
func TestAnOrderOfFortyDaysAgoIsInThePreviousPeriodOfThirtyDaysOnly(t *testing.T) {
	env := testhelper.Setup(t)
	chooseCurrency(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "USD")
	backfillCompleted(t, env, externalapi.Timestamp(time.Now().AddDate(0, 0, -40)))

	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	thirty := revenue(t, member, siteapi.OptSiteAnalyticsRevenueRange{})
	seven := revenue(t, member, siteapi.NewOptSiteAnalyticsRevenueRange(siteapi.SiteAnalyticsRevenueRange7d))

	assert.EqualValues(t, 0, thirty.Current.Total)
	assert.EqualValues(t, 3000, thirty.Previous.Total)
	assert.EqualValues(t, 1, thirty.Previous.Orders)
	assert.EqualValues(t, 0, seven.Current.Total)
	assert.EqualValues(t, 0, seven.Previous.Total)
}

func TestAResentBackfillLoadChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	chooseCurrency(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "USD")
	api := newShop(t, env).api
	load := func(clientEventID, orderID string) {
		in := orderInput("alice", "Order Completed", map[string]string{"order_id": `"` + orderID + `"`, "total": `30.00`, "currency": `"USD"`})
		in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Now().AddDate(0, 0, -40)))
		in.ClientEventId = externalapi.NewOptNilString(clientEventID)
		_, err := api.EventsBatchSubmit(t.Context(), &externalapi.RecordEventsBatchInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{in}})
		require.NoError(t, err)
		env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	}

	load("ce-1", "H-1")
	load("ce-1", "H-1") // the same load resent: the clientEventId dedups it
	load("ce-2", "H-1") // a new Event for the same order: the order_id rule makes it a no-op

	got := revenue(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.NewOptSiteAnalyticsRevenueRange(siteapi.SiteAnalyticsRevenueRange90d))
	assert.EqualValues(t, 3000, got.Current.Total)
	assert.EqualValues(t, 1, got.Current.Orders)
}

func TestALiveOrderEventOlderThanTheLiveWindowIsRefusedNamingBackfill(t *testing.T) {
	env := testhelper.Setup(t)
	chooseCurrency(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "USD")
	in := orderInput("alice", "Order Completed", map[string]string{"order_id": `"S-1"`, "total": `30.00`, "currency": `"USD"`})
	in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(time.Now().AddDate(0, 0, -40)))

	res, err := newShop(t, env).api.EventsBatchSubmit(t.Context(), &externalapi.RecordEventsBatchInput{Events: []externalapi.EventInput{in}})
	require.NoError(t, err)
	batch := res
	indexes := lo.Map(batch.Results, func(r externalapi.EventBatchItemResult, _ int) int32 { return r.Index })
	require.Equal(t, []int32{0}, indexes)
	assert.Equal(t, externalapi.EventBatchStatusFailed, batch.Results[0].Status)
	assert.Contains(t, batch.Results[0].Error.Or(""), "backfill")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenue(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.NewOptSiteAnalyticsRevenueRange(siteapi.SiteAnalyticsRevenueRange90d))
	assert.EqualValues(t, 0, got.Current.Total)
}

func TestOnlyAMemberOfTheWorkspaceReadsItsRevenue(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteActor(t, fixtures.OutsiderOscarEmail).SiteAnalyticsRevenue(t.Context(),
		siteapi.SiteAnalyticsRevenueParams{WorkspaceId: fixtures.AcmePublicID})

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestAChangeWithoutACurrencyThatArrivesFirstIsReadInTheCurrencyOfItsOrder(t *testing.T) {
	env := testhelper.Setup(t)
	s := newShop(t, env)
	s.send(orderInput("alice", "Order Refunded", orderProps2("A-1", "5")))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	s.completed("A-1", "20", "JPY")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	got := revenue(t, env.SiteActor(t, fixtures.MemberMaryEmail), siteapi.OptSiteAnalyticsRevenueRange{})
	assert.Equal(t, siteapi.CurrencyCode("JPY"), got.ReportingCurrency.Value)
	assert.EqualValues(t, 20-5, got.Current.Total, "the refund is read in the yen of its Order")
}

func TestAnOrderWithoutACurrencyIsReadInTheCurrencyOfTheOrderItChanges(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	chooseCurrency(t, owner, "EUR")
	s := newShop(t, env)
	s.completed("A-1", "100.00", "EUR")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	chooseCurrency(t, owner, "JPY") // the Workspace changes its mind; the Order stays in euro

	s.send(orderInput("alice", "Order Refunded", orderProps2("A-1", "10")))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	chooseCurrency(t, owner, "EUR")
	got := revenue(t, owner, siteapi.OptSiteAnalyticsRevenueRange{})
	assert.EqualValues(t, 9000, got.Current.Total, "the refund is in the Order's euro, not in the yen of the day")
}

// orderProps2 is the properties of an order Event that names no currency.
func orderProps2(id, total string, extra ...string) map[string]string {
	props := map[string]string{"order_id": `"` + id + `"`, "total": total}
	for i := 0; i+1 < len(extra); i += 2 {
		props[extra[i]] = extra[i+1]
	}
	return props
}
