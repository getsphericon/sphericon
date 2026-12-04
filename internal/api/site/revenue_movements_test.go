package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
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
	// A Backfill takes any age, so a test does not depend on the time of day it runs at.
	_, err := s.api.EventsBatchSubmit(s.t.Context(), &externalapi.RecordEventsBatchInput{Backfill: externalapi.NewOptBool(true), Events: []externalapi.EventInput{in}})
	require.NoError(s.t, err)
}

func orderProps(id, total string, extra ...string) map[string]string {
	props := map[string]string{"order_id": `"` + id + `"`, "total": total, "currency": `"USD"`}
	for i := 0; i+1 < len(extra); i += 2 {
		props[extra[i]] = extra[i+1]
	}
	return props
}

// byDay reads the revenue of the last 7 days as {date: amount} for the days that moved.
func byDay(t *testing.T, env *testhelper.TestEnv) (total int64, days map[string]int64) {
	t.Helper()
	return byDayOf(t, env.SiteActor(t, fixtures.MemberMaryEmail), fixtures.AcmeID)
}

// byDayOf is byDay of the Workspace with the public id ws, read by c.
func byDayOf(t *testing.T, c *siteapi.Client, ws siteapi.EntityId) (total int64, days map[string]int64) {
	t.Helper()
	got := revenueOf(t, c, ws, siteapi.NewOptSiteAnalyticsRevenueRange(siteapi.SiteAnalyticsRevenueRange7d))
	days = map[string]int64{}
	for _, p := range got.Series {
		if p.Amount != 0 {
			days[p.Date] = p.Amount
		}
	}
	return got.Current.Total, days
}

func reportDay(n int) string { return noonDaysAgo(n).Format("2006-01-02") }

func setup(t *testing.T) (*testhelper.TestEnv, shop) {
	t.Helper()
	env := testhelper.Setup(t)
	chooseCurrency(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "USD")
	return env, newShop(t, env)
}

func TestARefundSubtractsItsTotalOnItsOwnDayAndTwoRefundsAreTwoEvents(t *testing.T) {
	env, s := setup(t)

	s.at(noonDaysAgo(3), "Order Completed", orderProps("A-1", "100.00"))
	s.at(noonDaysAgo(2), "Order Refunded", orderProps("A-1", "10.00"))
	s.at(noonDaysAgo(1), "Order Refunded", orderProps("A-1", "10.00"))
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	env.RetryJobs(t, jobs.OrderEventArgs{}) // redelivery counts nothing twice, with or without a refund_id
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	total, days := byDay(t, env)
	assert.EqualValues(t, 8000, total)
	assert.Equal(t, map[string]int64{reportDay(3): 10000, reportDay(2): -1000, reportDay(1): -1000}, days)
}

func TestARefundIdThatIsNotTextOrANumberIsRefusedAtIngest(t *testing.T) {
	_, s := setup(t)

	err := s.api.EventsCreate(t.Context(), &externalapi.RecordEventsInput{Events: []externalapi.EventInput{
		orderInput("alice", "Order Refunded", orderProps("A-1", "1.00", "refund_id", `{"a":1}`)),
	}})

	refused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Or(""), "refund_id")
}

func TestRevenueIsBucketedByTheReportDayOfTheWorkspaceTimeZone(t *testing.T) {
	env, s := setup(t)
	setTimezone(t, env.SiteActor(t, fixtures.OwnerJohnEmail), fixtures.AcmeID, "Asia/Tokyo")
	// 16:00 UTC is 01:00 of the next day in Tokyo.
	lateUTC := noonDaysAgo(3).Add(4 * time.Hour)
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)
	require.NotEqual(t, lateUTC.Format("2006-01-02"), lateUTC.In(tokyo).Format("2006-01-02"))

	s.at(lateUTC, "Order Completed", orderProps("A-1", "100.00"))
	s.at(lateUTC.Add(-8*time.Hour), "Order Refunded", orderProps("A-1", "10.00")) // 08:00 UTC, 17:00 Tokyo the same day
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	_, days := byDay(t, env)
	assert.Equal(t, map[string]int64{
		lateUTC.In(tokyo).Format("2006-01-02"):                     10000,
		lateUTC.Add(-8 * time.Hour).In(tokyo).Format("2006-01-02"): -1000,
	}, days)
}
