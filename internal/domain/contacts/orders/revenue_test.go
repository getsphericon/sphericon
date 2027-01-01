package orders_test

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/lastclick"
)

// What the revenue of a Workspace reads (ADR 0064), over Souk's order Events (movements_test.go).

// chooseCurrency makes code Souk's Reporting currency through its revenue settings, on the revision
// it reads, as an Owner choosing it does.
func (s *soukShop) chooseCurrency(code string) {
	s.t.Helper()
	m := testhelper.Module[*workspaces.Module](s.env)
	scope := s.env.Bus.Act(scoped.New(s.env.DB, fixtures.SoukID), events.Actor{Kind: events.ActorSystem})
	read, err := m.Get(s.t.Context(), scope)
	require.NoError(s.t, err)
	// test writes: the Reporting currency choice is the setting under test of the callers: the revenue follows it, the currency changing between two Events
	_, err = m.SetRevenueSettings(s.t.Context(), scope, workspaces.SetRevenueSettingsInput{Revision: new(read.Revision), ReportingCurrency: new(code)})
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

// sendCredited records an Order Completed of Souk's buyer dated n Report days back, credited to a
// click on its Broadcast's message made on channel the day before.
func (s *soukShop) sendCredited(n int, props map[string]any, channel channels.Channel) {
	s.t.Helper()
	s.sendCreditedWith(s.t.Context(), n, props, channel)
}

// sendCreditedWith is sendCredited under ctx.
func (s *soukShop) sendCreditedWith(ctx context.Context, n int, props map[string]any, channel channels.Channel) {
	s.t.Helper()
	in := orders.OrderEvent{
		Action: orders.ActionCompleted, Properties: props, ContactID: fixtures.ContactSoukBuyerID,
		OccurredAt: s.at(n), EventID: fmt.Sprintf("souk-%d", len(s.sent)+1),
	}
	s.sent = append(s.sent, in)
	s.recordWith(ctx, in, &lastclick.Click{
		Source:    lastclick.BroadcastSource{BroadcastID: fixtures.BroadcastSoukID},
		MessageID: fixtures.OutboundSoukClickID, Channel: channel, At: s.at(n + 1),
	})
}

// The credited revenue of each period is split by the Channel of the click each Order is credited
// to (ADR 0211), every Channel named in the order email, Telegram, SMS, WhatsApp and at zero when nothing is
// credited through it; a refund moves its Channel's part on its day, and an Order credited to no
// click is in the total only.
func TestTheCreditedRevenueOfEachPeriodIsSplitByTheChannelOfTheClick(t *testing.T) {
	s := newSoukShop(t)
	s.sendCredited(10, usd("P-1", 20), channels.Email)
	s.sendCredited(9, usd("P-2", 40), channels.Telegram)
	s.sendCredited(3, usd("A-1", 100), channels.Email)
	s.sendCredited(2, usd("A-2", 30), channels.SMS)
	s.send(1, orders.ActionRefunded, usd("A-2", 10))
	s.send(1, orders.ActionCompleted, usd("U-1", 5))

	got := s.week()

	assert.Equal(t, testhelper.USD("125.00"), got.Current.Total)
	assert.Equal(t, testhelper.USD("120.00"), got.Current.Credited)
	assert.Equal(t, 2, got.Current.CreditedOrders)
	assert.Equal(t, []orders.ChannelCredit{
		{Channel: channels.Email, Credited: testhelper.USD("100.00"), CreditedOrders: 1},
		{Channel: channels.Telegram, Credited: testhelper.USD("0")},
		{Channel: channels.SMS, Credited: testhelper.USD("20.00"), CreditedOrders: 1},
		{Channel: channels.WhatsApp, Credited: testhelper.USD("0")},
	}, got.Current.CreditedByChannel)
	daysAgo := func(n int) orders.RevenuePoint {
		day := got.Series[len(got.Series)-1-n]
		day.From, day.To = "", ""
		return day
	}
	twoDaysAgo, yesterday := daysAgo(2), daysAgo(1)
	assert.Equal(t, orders.RevenuePoint{Amount: testhelper.USD("30.00"), Orders: 1, Credited: testhelper.USD("30.00"), CreditedOrders: 1}, twoDaysAgo)
	assert.Equal(t, orders.RevenuePoint{Amount: testhelper.USD("-5.00"), Orders: 1, Credited: testhelper.USD("-10.00")}, yesterday, "the refund is credited, the Order is not")
	assert.Equal(t, testhelper.USD("60.00"), got.Previous.Credited)
	assert.Equal(t, 2, got.Previous.CreditedOrders)
	assert.Equal(t, []orders.ChannelCredit{
		{Channel: channels.Email, Credited: testhelper.USD("20.00"), CreditedOrders: 1},
		{Channel: channels.Telegram, Credited: testhelper.USD("40.00"), CreditedOrders: 1},
		{Channel: channels.SMS, Credited: testhelper.USD("0")},
		{Channel: channels.WhatsApp, Credited: testhelper.USD("0")},
	}, got.Previous.CreditedByChannel)
}

// Until the Reporting currency is set every figure is zero, each Channel's part included.
func TestBeforeTheReportingCurrencyEveryChannelIsCreditedNothing(t *testing.T) {
	s := newSoukShop(t)

	got := s.week()

	assert.Nil(t, got.Currency)
	assert.Equal(t, []orders.ChannelCredit{
		{Channel: channels.Email}, {Channel: channels.Telegram}, {Channel: channels.SMS}, {Channel: channels.WhatsApp},
	}, got.Current.CreditedByChannel)
}

func TestAnOrderInAnotherCurrencyIsListedAndCountedInNoSum(t *testing.T) {
	s := newSoukShop(t)

	s.send(2, orders.ActionCompleted, usd("A-1", 10))
	s.send(1, orders.ActionCompleted, priced("A-2", 500, "JPY"))

	got := s.week()
	assert.Equal(t, testhelper.USD("10.00"), got.Current.Total)
	assert.Equal(t, 1, got.Current.Orders)
	assert.Equal(t, []orders.CurrencyOrders{{Currency: "JPY", Orders: 1}}, got.Current.OtherCurrencyOrders)
}

func TestARepeatOfTheSameOrderIdUnderAnotherEventMovesNothing(t *testing.T) {
	s := newSoukShop(t)

	s.send(2, orders.ActionCompleted, usd("A-1", 10))
	s.send(1, orders.ActionCompleted, usd("A-1", 99))

	got := s.week()
	assert.Equal(t, testhelper.USD("10.00"), got.Current.Total)
	assert.Equal(t, 1, got.Current.Orders)
}

// SoukEur has chosen EUR before its first Order.
func TestAChosenCurrencyIsKeptWhateverTheFirstOrderIsIn(t *testing.T) {
	s := newSoukShopIn(t, fixtures.SoukEurID, fixtures.ContactSoukEurBuyerID)

	s.send(1, orders.ActionCompleted, usd("A-1", 10.5))

	got := s.week()
	assert.Equal(t, new("EUR"), got.Currency)
	assert.Equal(t, testhelper.Money("0", "EUR"), got.Current.Total)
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
	assert.Equal(t, testhelper.USD("0"), thirty.Current.Total)
	assert.Equal(t, testhelper.USD("30.00"), thirty.Previous.Total)
	assert.Equal(t, 1, thirty.Previous.Orders)
	assert.Equal(t, testhelper.USD("0"), seven.Current.Total)
	assert.Equal(t, testhelper.USD("0"), seven.Previous.Total)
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
	assert.Equal(t, testhelper.Money("90.00", "EUR"), got.Current.Total)
}

// A refund of 5 that names no currency arrives before its Order of 20 yen: held, it is read in the
// whole yen of its Order once the Order comes, not in hundredths.
func TestARefundHeldForAnOrderInYenIsReadInWholeYen(t *testing.T) {
	s := newSoukShop(t)

	s.send(1, orders.ActionRefunded, unpriced("A-1", 5))
	s.send(2, orders.ActionCompleted, priced("A-1", 20, "JPY"))

	got := s.week()
	assert.Equal(t, new("JPY"), got.Currency)
	assert.Equal(t, "15", got.Current.Total.String())
}

// A Broadcast's revenue and its per-recipient amount are one aggregate over the Movements, after
// one read of the Workspace: SoukUsd has chosen its Reporting currency.
func TestCreditedToBroadcastsReadsTheWorkspaceAndTheMovementsOnce(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.SoukUsdID)
	var mu sync.Mutex
	reads := map[string]int{}
	env.DB.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			mu.Lock()
			reads[fmt.Sprintf("%T", q)]++
			mu.Unlock()
			return next.Query(ctx, q)
		})
	}))

	_, err := testhelper.Module[*orders.Revenues](env).CreditedToBroadcasts(t.Context(), s, fixtures.BroadcastSentID)
	require.NoError(t, err)

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, map[string]int{"*ent.WorkspaceQuery": 1, "*ent.OrderMovementQuery": 1}, reads)
}

// A credited Order commits while the report reads, right after it summed the days: the report reads
// from one snapshot, so the Order is in neither its total nor its credited part, which still agree.
// It runs on a committed env, where the Order's transaction really commits beside the report's.
func TestAReportsTotalAndCreditedRevenueAgreeWhenACreditedOrderCommitsDuringTheRead(t *testing.T) {
	s := newSoukShop(t, testhelper.Committed())
	s.sendCredited(2, usd("A-1", 100), channels.Email)
	var movementReads atomic.Int32
	s.env.DB.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			v, err := next.Query(ctx, q)
			// The report reads the first Order, then the days of the window, then their credited part.
			if _, movements := q.(*ent.OrderMovementQuery); movements && movementReads.Add(1) == 2 {
				s.sendCreditedWith(ctx, 1, usd("A-2", 50), channels.Email)
			}
			return v, err
		})
	}))

	got := s.week()

	assert.Equal(t, testhelper.USD("100.00"), got.Current.Total)
	assert.Equal(t, testhelper.USD("100.00"), got.Current.Credited)
	assert.Equal(t, 1, got.Current.Orders)
	assert.Equal(t, 1, got.Current.CreditedOrders)
	assert.Equal(t, testhelper.USD("150.00"), s.week().Current.Credited, "the Order committed during the read")
}
