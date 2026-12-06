package analyticsreport_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
)

// newReport is the use case over the Instance's modules on the clock now, with Events kept
// forever.
func newReport(env *testhelper.TestEnv, now func() time.Time) *analyticsreport.UseCase {
	return analyticsreport.New(analyticsreport.Modules{
		Clicks: linkclick.New(), Rates: testhelper.Module[*reputation.Module](env), Split: testhelper.Module[*mailboxproviders.Split](env),
		Broadcasts: testhelper.Module[*broadcasts.Module](env), Automations: testhelper.Module[*automations.Module](env),
	}, now, 0)
}

// reportDays are the n Report days that end on last ("2006-01-02"), oldest first, counted in
// calendar days.
func reportDays(t *testing.T, last string, n int) []string {
	t.Helper()
	end, err := time.Parse(time.DateOnly, last)
	require.NoError(t, err)
	days := make([]string, 0, n)
	for i := n - 1; i >= 0; i-- {
		days = append(days, end.AddDate(0, 0, -i).Format(time.DateOnly))
	}
	return days
}

// Read on 14 March over 7 days (Gotham, USD): the current period has the USD Order completed on 12
// March (50.00), its 10.00 refund of 13 March and an Order in EUR the same day, counted in no sum; the
// previous one the Order of 5 March (25.00), whose refund of 15 March is after both. Every one of
// them is credited to Gotham results, through a click on email.
func TestRevenueIsReadForThePeriodJustBeforeTheWindowToo(t *testing.T) {
	env := testhelper.Setup(t)
	m := newReport(env, func() time.Time { return time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC) })

	report, err := m.Revenue(t.Context(), env.DB.Scoped(fixtures.GothamID), analyticsreport.Window7Days)
	require.NoError(t, err)

	assert.Equal(t, orders.RevenuePeriod{
		From: "2026-03-08", To: "2026-03-14",
		Total: 4000, Credited: 4000, Orders: 1, CreditedOrders: 1,
		CreditedByChannel: []orders.ChannelCredit{
			{Channel: channels.Email, Credited: 4000, CreditedOrders: 1}, {Channel: channels.Telegram}, {Channel: channels.SMS},
		},
		OtherCurrencyOrders: []orders.CurrencyOrders{{Currency: "EUR", Orders: 1}},
	}, report.Current)
	assert.Equal(t, orders.RevenuePeriod{
		From: "2026-03-01", To: "2026-03-07",
		Total: 2500, Credited: 2500, Orders: 1, CreditedOrders: 1,
		CreditedByChannel: []orders.ChannelCredit{
			{Channel: channels.Email, Credited: 2500, CreditedOrders: 1}, {Channel: channels.Telegram}, {Channel: channels.SMS},
		},
		OtherCurrencyOrders: []orders.CurrencyOrders{},
	}, report.Previous)
	dates := lo.Map(report.Series, func(day orders.RevenueDay, _ int) string { return day.Date })
	wantDays := reportDays(t, "2026-03-14", 7)
	assert.Equal(t, wantDays, dates, "the series is the current period's")
}
