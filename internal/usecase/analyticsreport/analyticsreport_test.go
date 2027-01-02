package analyticsreport_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// newReport is the use case over the Instance's modules on the clock now.
func newReport(env *testhelper.TestEnv, now func() time.Time) *analyticsreport.UseCase {
	return analyticsreport.New(analyticsreport.Modules{
		Clicks: linkclick.New(), Rates: testhelper.Module[*reputation.Module](env), Split: testhelper.Module[*mailboxproviders.Split](env),
		Broadcasts: testhelper.Module[*broadcasts.Module](env), Automations: testhelper.Module[*automations.Module](env),
		Revenues: testhelper.Module[*orders.Revenues](env),
		Results:  testhelper.Module[*workspaceresults.Module](env), Bus: env.Bus,
		Workspaces: testhelper.Module[*workspaces.Module](env),
	}, now)
}

// Read on 14 March over 7 days (Gotham, USD): the current period has the USD Order completed on 12
// March (50.00), its 10.00 refund of 13 March and an Order in EUR the same day, counted in no sum; the
// previous one the Order of 5 March (25.00), whose refund of 15 March is after both. Every one of
// them is credited to Gotham results, through a click on email.
func TestRevenueIsReadForThePeriodJustBeforeTheWindowToo(t *testing.T) {
	env := testhelper.Setup(t)
	m := newReport(env, func() time.Time { return time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC) })

	report, err := m.Revenue(t.Context(), scoped.New(env.DB, fixtures.GothamID), reportday.Last(7))
	require.NoError(t, err)

	assert.Equal(t, orders.RevenuePeriod{
		From: "2026-03-08", To: "2026-03-14",
		Total: testhelper.USD("40.00"), Credited: testhelper.USD("40.00"), Orders: 1, CreditedOrders: 1,
		CreditedByChannel: []orders.ChannelCredit{
			{Channel: channels.Email, Credited: testhelper.USD("40.00"), CreditedOrders: 1}, {Channel: channels.Telegram, Credited: testhelper.USD("0")}, {Channel: channels.SMS, Credited: testhelper.USD("0")}, {Channel: channels.WhatsApp, Credited: testhelper.USD("0")},
		},
		OtherCurrencyOrders: []orders.CurrencyOrders{{Currency: "EUR", Orders: 1}},
	}, report.Current)
	assert.Equal(t, orders.RevenuePeriod{
		From: "2026-03-01", To: "2026-03-07",
		Total: testhelper.USD("25.00"), Credited: testhelper.USD("25.00"), Orders: 1, CreditedOrders: 1,
		CreditedByChannel: []orders.ChannelCredit{
			{Channel: channels.Email, Credited: testhelper.USD("25.00"), CreditedOrders: 1}, {Channel: channels.Telegram, Credited: testhelper.USD("0")}, {Channel: channels.SMS, Credited: testhelper.USD("0")}, {Channel: channels.WhatsApp, Credited: testhelper.USD("0")},
		},
		OtherCurrencyOrders: []orders.CurrencyOrders{},
	}, report.Previous)
	dates := lo.Map(report.Series, func(day orders.RevenuePoint, _ int) string { return day.From })
	wantDays := testhelper.TrailingDays(time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC), 7)
	assert.Equal(t, wantDays, dates, "the series is the current period's")
}
