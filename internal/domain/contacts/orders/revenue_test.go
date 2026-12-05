package orders_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What the revenue of a Workspace reads (ADR 0064), over Souk's order Events (movements_test.go).

// chooseCurrency makes code Souk's Reporting currency through its revenue settings, on the revision
// it reads, as an Owner choosing it does.
func (s *soukShop) chooseCurrency(code string) {
	s.t.Helper()
	m := testhelper.Module[*workspaces.Module](s.env)
	scoped := s.env.Bus.Act(s.env.DB.Scoped(fixtures.SoukID), events.Actor{Kind: events.ActorSystem})
	read, err := m.Get(s.t.Context(), scoped)
	require.NoError(s.t, err)
	_, err = m.SetRevenueSettings(s.t.Context(), scoped, workspaces.SetRevenueSettingsInput{Revision: new(read.Revision), ReportingCurrency: new(code)})
	require.NoError(s.t, err)
}

// priced is an order Event's properties: its order_id, its total and its currency.
func priced(orderID string, total float64, currency string) map[string]any {
	return map[string]any{"order_id": orderID, "total": total, "currency": currency}
}

// unpriced is an order Event's properties that name no currency.
func unpriced(orderID string, total float64) map[string]any {
	return map[string]any{"order_id": orderID, "total": total}
}

func TestAnOrderInAnotherCurrencyIsListedAndCountedInNoSum(t *testing.T) {
	s := newSoukShop(t)

	s.send(2, orders.ActionCompleted, usd("A-1", 10))
	s.send(1, orders.ActionCompleted, priced("A-2", 500, "JPY"))

	got := s.week()
	assert.EqualValues(t, 1000, got.Current.Total)
	assert.Equal(t, 1, got.Current.Orders)
	assert.Equal(t, []orders.CurrencyOrders{{Currency: "JPY", Orders: 1}}, got.Current.OtherCurrencyOrders)
}

func TestARepeatOfTheSameOrderIdUnderAnotherEventMovesNothing(t *testing.T) {
	s := newSoukShop(t)

	s.send(2, orders.ActionCompleted, usd("A-1", 10))
	s.send(1, orders.ActionCompleted, usd("A-1", 99))

	got := s.week()
	assert.EqualValues(t, 1000, got.Current.Total)
	assert.Equal(t, 1, got.Current.Orders)
}

func TestAChosenCurrencyIsKeptWhateverTheFirstOrderIsIn(t *testing.T) {
	s := newSoukShop(t)
	s.chooseCurrency("EUR")

	s.send(1, orders.ActionCompleted, usd("A-1", 10.5))

	got := s.week()
	assert.Equal(t, new("EUR"), got.Currency)
	assert.Zero(t, got.Current.Total)
	assert.Equal(t, []orders.CurrencyOrders{{Currency: "USD", Orders: 1}}, got.Current.OtherCurrencyOrders)
}

// The first Order sent is in euro; one sent after it, in dollars, happened 40 days back.
func TestTheFirstOrderIsTheEarliestEverInAnyCurrencyEvenOutsideTheWindow(t *testing.T) {
	s := newSoukShop(t)

	s.send(1, orders.ActionCompleted, priced("A-1", 10, "EUR"))
	s.send(40, orders.ActionCompleted, usd("A-2", 30))

	got := s.week()
	require.NotNil(t, got.FirstOrderAt)
	first := got.FirstOrderAt.UTC()
	assert.Equal(t, s.at(40), first)
	assert.Equal(t, new("EUR"), got.Currency)
}

// The previous period of 30 days is the 30 Report days before them: days 30 to 59 back. That of 7
// days ends 7 days back, so an Order of 40 days back is in neither period of 7 days.
func TestAnOrderOfFortyDaysBackIsInThePreviousPeriodOfThirtyDaysOnly(t *testing.T) {
	s := newSoukShop(t)

	s.send(40, orders.ActionCompleted, usd("A-1", 30))

	thirty, seven := s.over(30), s.over(7)
	assert.Zero(t, thirty.Current.Total)
	assert.EqualValues(t, 3000, thirty.Previous.Total)
	assert.Equal(t, 1, thirty.Previous.Orders)
	assert.Zero(t, seven.Current.Total)
	assert.Zero(t, seven.Previous.Total)
}

// The Workspace changes its Reporting currency after its euro Order: a refund that names no
// currency is in the Order's euro, not in the yen of the day.
func TestAnEventWithoutACurrencyIsInItsOrdersNotTheReportingCurrencyOfTheDay(t *testing.T) {
	s := newSoukShop(t)
	s.send(2, orders.ActionCompleted, priced("A-1", 100, "EUR"))
	s.chooseCurrency("JPY")

	s.send(1, orders.ActionRefunded, unpriced("A-1", 10))
	s.chooseCurrency("EUR")

	got := s.week()
	assert.EqualValues(t, 9000, got.Current.Total)
}

// A refund of 5 that names no currency arrives before its Order of 20 yen: held, it is read in the
// whole yen of its Order once the Order comes, not in hundredths.
func TestARefundHeldForAnOrderInYenIsReadInWholeYen(t *testing.T) {
	s := newSoukShop(t)

	s.send(1, orders.ActionRefunded, unpriced("A-1", 5))
	s.send(2, orders.ActionCompleted, priced("A-1", 20, "JPY"))

	got := s.week()
	assert.Equal(t, new("JPY"), got.Currency)
	assert.EqualValues(t, 15, got.Current.Total)
}
