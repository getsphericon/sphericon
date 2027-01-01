package site_test

import (
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The path of order Events from the shop to the revenue report: what each Event moves is the
// Orders module's, tested in internal/domain/contacts/orders.

// noonDaysAgo is noon UTC, n Report days back: well inside a day, and inside the live window.
func noonDaysAgo(n int) time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC).AddDate(0, 0, -n)
}

// at backfills an order Event of Alice dated at, with the properties as raw JSON.
func (s shop) at(at time.Time, action string, props map[string]string) {
	s.t.Helper()
	in := orderInput("alice", action, props)
	in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
	s.backfill(in)
}

func (s shop) backfill(in externalapi.EventInput) {
	s.t.Helper()
	// A Backfill takes any age, so a test does not depend on the time of day it runs at.
	if !in.ClientEventID.IsSet() {
		in.ClientEventID = externalapi.NewOptNilClientEventID(externalapi.ClientEventID(rand.Text()))
	}
	// test writes: callers assert what the backfilled Order Event does to the revenue, the Orders' lines or the Segments over them: its movement, update or refund
	got, err := s.api.EventsCreate(s.t.Context(), &externalapi.RecordEventsInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{in}}, externalapi.EventsCreateParams{})
	require.NoError(s.t, err)
	// Not the whole result: it warns of an Event of someone the shop does not know.
	statuses := lo.Map(got.Results, func(r externalapi.EventResult, _ int) externalapi.EventResultStatus { return r.Status })
	require.Equal(s.t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted}, statuses)
}

func orderProps(id, total string, extra ...string) map[string]string {
	props := map[string]string{"order_id": `"` + id + `"`, "total": total, "currency": `"USD"`}
	for i := 0; i+1 < len(extra); i += 2 {
		props[extra[i]] = extra[i+1]
	}
	return props
}

// moneyBetween is how much more after is than before, in a currency of two decimal places.
func moneyBetween(before, after siteapi.MoneyAmount) string {
	return decimal.RequireFromString(string(after)).Sub(decimal.RequireFromString(string(before))).StringFixed(2)
}

// byDay reads the revenue of the last 7 days as {date: amount} for the days that moved.
func byDay(t *testing.T, env *testhelper.TestEnv) (total siteapi.MoneyAmount, days map[string]siteapi.MoneyAmount) {
	t.Helper()
	return byDayOf(t, env.SiteActor(t, fixtures.MemberMaryEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
}

// shopfrontByDay is byDay of Shopfront.
func shopfrontByDay(t *testing.T, env *testhelper.TestEnv) (total siteapi.MoneyAmount, days map[string]siteapi.MoneyAmount) {
	t.Helper()
	return byDayOf(t, env.SiteActor(t, fixtures.ShopfrontMemberSamEmail), testhelper.EID[siteapi.EntityID](fixtures.ShopfrontID))
}

// byDayOf is byDay of the Workspace with the public id ws, read by c.
func byDayOf(t *testing.T, c *siteapi.Client, ws siteapi.EntityID) (total siteapi.MoneyAmount, days map[string]siteapi.MoneyAmount) {
	t.Helper()
	got := revenueOf(t, c, ws, siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d))
	days = map[string]siteapi.MoneyAmount{}
	for _, p := range got.Series {
		if p.Amount != "0.00" {
			days[p.From] = p.Amount
		}
	}
	return got.Current.Total, days
}

func reportDay(n int) string { return noonDaysAgo(n).Format("2006-01-02") }

func setup(t *testing.T) (*testhelper.TestEnv, shop) {
	t.Helper()
	env := testhelper.Setup(t)
	return env, newShop(t, env)
}

// setupShopfront is setup for Shopfront, the Workspace the revenue tests read: it reports in USD.
func setupShopfront(t *testing.T) (*testhelper.TestEnv, shop) {
	t.Helper()
	env := testhelper.Setup(t)
	return env, newShopfront(t, env)
}

func TestARefundSubtractsItsTotalOnItsOwnDayAndTwoRefundsAreTwoEvents(t *testing.T) {
	env, s := setupShopfront(t)

	s.at(noonDaysAgo(3), "Order Completed", orderProps("A-1", "100.00"))
	s.at(noonDaysAgo(2), "Order Refunded", orderProps("A-1", "10.00"))
	s.at(noonDaysAgo(1), "Order Refunded", orderProps("A-1", "10.00"))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	env.RetryJobs(t, jobs.OrderEventArgs{}) // redelivery counts nothing twice, with or without a refund_id
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	total, days := shopfrontByDay(t, env)
	assert.EqualValues(t, "80.00", total)
	assert.Equal(t, map[string]siteapi.MoneyAmount{reportDay(3): "100.00", reportDay(2): "-10.00", reportDay(1): "-10.00"}, days)
}

func TestARefundIdThatIsNotTextOrANumberIsRefusedAtIngest(t *testing.T) {
	_, s := setupShopfront(t)

	// test writes: the event recorded over the external API is the refusal under test
	err := testhelper.RecordEvents(t.Context(), s.api, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
		orderInput("alice", "Order Refunded", orderProps("A-1", "1.00", "refund_id", `{"a":1}`)),
	}})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "refund_id")
}

func TestRevenueIsBucketedByTheReportDayOfTheWorkspaceTimeZone(t *testing.T) {
	env := testhelper.Setup(t)
	s := newShopOf(t, env, fixtures.SqShopfrontTokyoID)
	// 16:00 UTC is 01:00 of the next day in Tokyo.
	lateUTC := noonDaysAgo(3).Add(4 * time.Hour)
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)
	require.NotEqual(t, lateUTC.Format("2006-01-02"), lateUTC.In(tokyo).Format("2006-01-02"))

	s.at(lateUTC, "Order Completed", orderProps("A-1", "100.00"))
	s.at(lateUTC.Add(-8*time.Hour), "Order Refunded", orderProps("A-1", "10.00")) // 08:00 UTC, 17:00 Tokyo the same day
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	_, days := byDayOf(t, env.SiteActor(t, fixtures.ShopfrontMemberSamEmail), testhelper.EID[siteapi.EntityID](fixtures.SqShopfrontTokyoID))
	assert.Equal(t, map[string]siteapi.MoneyAmount{
		lateUTC.In(tokyo).Format("2006-01-02"):                     "100.00",
		lateUTC.Add(-8 * time.Hour).In(tokyo).Format("2006-01-02"): "-10.00",
	}, days)
}

func TestPurchaseCorrectionPreservesRefundsAcrossReportDays(t *testing.T) {
	env, s := setupShopfront(t)
	s.at(noonDaysAgo(3), "Order Completed", orderProps("A-1", "100"))
	s.at(noonDaysAgo(2), "Order Refunded", orderProps("A-1", "20"))
	s.at(noonDaysAgo(1), "Order Updated", orderProps("A-1", "130"))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	env.RetryJobs(t, jobs.OrderEventArgs{})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	total, days := shopfrontByDay(t, env)
	assert.EqualValues(t, "110.00", total)
	got := revenue(t, env.SiteActor(t, fixtures.ShopfrontMemberSamEmail), siteapi.OptSiteAnalyticsRange{})
	assert.EqualValues(t, 1, got.Current.Orders)
	assert.Equal(t, map[string]siteapi.MoneyAmount{reportDay(3): "100.00", reportDay(2): "-20.00", reportDay(1): "30.00"}, days)
}

func TestPurchaseCorrectionsKeepTheFullRefundWhenRevenueReachesZero(t *testing.T) {
	env, s := setupShopfront(t)
	s.at(noonDaysAgo(4), "Order Completed", orderProps("A-1", "100"))
	s.at(noonDaysAgo(3), "Order Refunded", orderProps("A-1", "80"))
	s.at(noonDaysAgo(2), "Order Updated", orderProps("A-1", "60"))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, _ := shopfrontByDay(t, env)
	assert.EqualValues(t, "0.00", total)

	s.at(noonDaysAgo(1), "Order Updated", orderProps("A-1", "120"))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, days := shopfrontByDay(t, env)
	assert.EqualValues(t, "40.00", total)
	assert.Equal(t, map[string]siteapi.MoneyAmount{reportDay(4): "100.00", reportDay(3): "-80.00", reportDay(2): "-20.00", reportDay(1): "40.00"}, days)
}

func TestReportingCurrencySelectsTheOrdersDailyMovements(t *testing.T) {
	env := testhelper.Setup(t)
	s := newShopOf(t, env, fixtures.SqShopfrontYenID)
	owner := env.SiteActor(t, fixtures.ShopfrontOwnerSheilaEmail)
	member := env.SiteActor(t, fixtures.ShopfrontMemberSamEmail)
	week := siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)
	yenShop := testhelper.EID[siteapi.EntityID](fixtures.SqShopfrontYenID)
	dollarDay := noonDaysAgo(4)
	yenDay := dollarDay.AddDate(0, 0, 1)
	refundDay := yenDay.AddDate(0, 0, 1)
	updateDay := refundDay.AddDate(0, 0, 1)
	s.at(dollarDay, "Order Completed", orderProps("dollars", "19.99"))
	s.at(yenDay, "Order Completed", orderProps("yen", "1500", "currency", `"JPY"`))
	s.at(updateDay, "Order Updated", map[string]string{"order_id": `"yen"`, "total": "1750"})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	// test writes: the switch to USD is the transition the test asserts: the same Orders, read in the other currency.
	switchCurrency(t, owner, "USD")
	dollars := revenueOf(t, member, yenShop, week)
	assert.EqualValues(t, "19.99", dollars.Current.Total)
	assert.EqualValues(t, 1, dollars.Current.Orders)
	assert.Contains(t, dollars.Series, siteapi.SiteRevenuePoint{From: dollarDay.Format(time.DateOnly), To: dollarDay.Format(time.DateOnly), Amount: "19.99", Orders: 1})

	// The late refund rebuilds the later purchase correction while the Workspace reports in USD.
	s.at(refundDay, "Order Refunded", map[string]string{"order_id": `"yen"`, "total": "125"})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	// test writes: the switch back to JPY, after a refund arrived while the Workspace reported in USD.
	switchCurrency(t, owner, "JPY")
	yen := revenueOf(t, member, yenShop, week)
	assert.EqualValues(t, "1625", yen.Current.Total)
	assert.EqualValues(t, 1, yen.Current.Orders)
	assert.Contains(t, yen.Series, siteapi.SiteRevenuePoint{From: yenDay.Format(time.DateOnly), To: yenDay.Format(time.DateOnly), Amount: "1500", Orders: 1})
	assert.Contains(t, yen.Series, siteapi.SiteRevenuePoint{From: refundDay.Format(time.DateOnly), To: refundDay.Format(time.DateOnly), Amount: "-125"})
	assert.Contains(t, yen.Series, siteapi.SiteRevenuePoint{From: updateDay.Format(time.DateOnly), To: updateDay.Format(time.DateOnly), Amount: "250"})
	assert.Contains(t, yen.Series, siteapi.SiteRevenuePoint{From: dollarDay.Format(time.DateOnly), To: dollarDay.Format(time.DateOnly), Amount: "0"})

	// test writes: the switch to USD again, which must restore the first reading.
	switchCurrency(t, owner, "USD")
	restored := revenueOf(t, member, yenShop, week)
	assert.Equal(t, dollars.Series, restored.Series)
	assert.Equal(t, dollars.Current, restored.Current)
}

func TestALateRefundRestatesThePurchaseCorrectionOnItsOriginalDay(t *testing.T) {
	env, s := setupShopfront(t)
	s.at(noonDaysAgo(3), "Order Completed", orderProps("A-1", "100"))
	s.at(noonDaysAgo(1), "Order Updated", orderProps("A-1", "60"))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, days := shopfrontByDay(t, env)
	require.EqualValues(t, "60.00", total)
	require.Equal(t, map[string]siteapi.MoneyAmount{reportDay(3): "100.00", reportDay(1): "-40.00"}, days)

	refund := orderInput("alice", "Order Refunded", orderProps("A-1", "80"))
	refund.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(noonDaysAgo(2)))
	s.send(refund)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	env.RetryJobs(t, jobs.OrderEventArgs{})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	total, days = shopfrontByDay(t, env)
	assert.EqualValues(t, "0.00", total)
	assert.Equal(t, map[string]siteapi.MoneyAmount{reportDay(3): "100.00", reportDay(2): "-80.00", reportDay(1): "-20.00"}, days)
	for _, kind := range []string{jobs.EvaluateTriggerArgs{}.Kind(), jobs.EvaluateRulesArgs{}.Kind()} {
		var actions []any
		for _, row := range env.EvaluatedEvents(t, kind) {
			actions = append(actions, row.Action)
		}
		assert.Equal(t, []any{"Order Refunded"}, actions, "only the live refund triggers marketing")
	}
}

func TestIdentifiedCorrectionsAtTheSameTimeAgreeInEitherDeliveryOrder(t *testing.T) {
	fact := func(id string, daysAgo int, action, total string) externalapi.EventInput {
		in := orderInput("alice", action, orderProps("A-1", total))
		in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(noonDaysAgo(daysAgo)))
		in.ClientEventID = externalapi.NewOptNilClientEventID(externalapi.ClientEventID(id))
		return in
	}
	completed := fact("purchase", 3, "Order Completed", "100")
	low := fact("purchase-low", 1, "Order Updated", "60")
	high := fact("purchase-high", 1, "Order Updated", "130")
	for _, tc := range []struct {
		name          string
		before, after []externalapi.EventInput
	}{
		{name: "completion first", after: []externalapi.EventInput{low, high}},
		{name: "completion last", before: []externalapi.EventInput{high, low}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env, s := setupShopfront(t)
			for _, in := range tc.before {
				s.backfill(in)
				env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
			}
			total, days := shopfrontByDay(t, env)
			require.EqualValues(t, "0.00", total)
			require.Empty(t, days)

			s.backfill(completed)
			env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
			for _, in := range tc.after {
				s.backfill(in)
				env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
			}
			total, days = shopfrontByDay(t, env)
			assert.EqualValues(t, "130.00", total)
			assert.Equal(t, map[string]siteapi.MoneyAmount{reportDay(3): "100.00", reportDay(1): "30.00"}, days)
		})
	}
}

func TestFinancialSourceTimesWithinOneMicrosecondOrderHeldAndLiveCorrections(t *testing.T) {
	env, s := setupShopfront(t)
	bearer := env.ScopedBearerFor(t, fixtures.ShopfrontID, apitokens.ScopeEventsWrite)
	at := noonDaysAgo(1).Add(12*time.Hour - time.Microsecond) // the last microsecond of the Report day
	// The generated Go client formats timestamps to whole seconds. Send the shop's original
	// RFC 3339 timestamps to exercise all the fractional digits accepted by the endpoint.
	update := func(id string, offset time.Duration, total int) {
		body := testhelper.Document(t, map[string]any{"events": []any{map[string]any{
			"clientEventId": id, "subjectId": "alice", "action": "Order Updated", "occurredAt": at.Add(offset).Format(time.RFC3339Nano),
			"properties": map[string]any{"order_id": "A-1", "total": total},
		}}})
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/events", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+bearer)
		req.Header.Set("Content-Type", "application/json")
		res := env.Serve(req)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	}
	update("purchase-low", 800*time.Nanosecond, 60)
	s.at(noonDaysAgo(2), "Order Completed", orderProps("A-1", "100"))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	update("purchase-high", 700*time.Nanosecond, 130)
	total, days := shopfrontByDay(t, env)
	require.EqualValues(t, "60.00", total)
	require.Equal(t, map[string]siteapi.MoneyAmount{reportDay(2): "100.00", reportDay(1): "-40.00"}, days)

	update("latest", 900*time.Nanosecond, 75)
	total, days = shopfrontByDay(t, env)
	assert.EqualValues(t, "75.00", total)
	assert.Equal(t, map[string]siteapi.MoneyAmount{reportDay(2): "100.00", reportDay(1): "-25.00"}, days)
}

func TestAHeldRefundKeepsItsExactAmountUntilTheCurrencyIsKnown(t *testing.T) {
	env, s := setupShopfront(t)
	s.send(orderInput("alice", "Order Refunded", map[string]string{
		"order_id": `"precision"`, "total": "5.0000000000000000001",
	}))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	s.completed("precision", "20", "USD")
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	total, _ := shopfrontByDay(t, env)
	assert.EqualValues(t, "20.00", total, "the fractional cent is unrepresentable in USD")
}
