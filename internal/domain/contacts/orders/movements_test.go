package orders_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/lastclick"
)

// What an order Event moves (ADR 0064). Souk has no Order and no Reporting currency yet, so its
// first Order Completed sets the currency; each Event of its buyer is handed over as the orders
// consumer hands it over, Prepare then Record, dated at noon UTC some Report days back, and the
// revenue of its last 7 Report days tells what the Events moved on each day.

// soukShop sends Souk's order Events and keeps them, so a test can deliver them again. Its days
// count back from the noon UTC of the day it opened.
type soukShop struct {
	t    *testing.T
	env  *testhelper.TestEnv
	noon time.Time
	sent []orders.OrderEvent
	// ws is the Workspace the shop records in and reads, and buyer its Contact: Souk's, unless
	// newSoukShopIn names others.
	ws, buyer int64
}

func newSoukShop(t *testing.T, opts ...testhelper.Option) *soukShop {
	t.Helper()
	now := time.Now().UTC()
	noon := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC)
	return &soukShop{t: t, env: testhelper.Setup(t, opts...), noon: noon, ws: fixtures.SoukID, buyer: fixtures.ContactSoukBuyerID}
}

// newSoukShopIn is newSoukShop over another Workspace and its buyer: a Souk of its own, whose
// Reporting currency is already chosen.
func newSoukShopIn(t *testing.T, ws, buyer int64) *soukShop {
	t.Helper()
	s := newSoukShop(t)
	s.ws, s.buyer = ws, buyer
	return s
}

// at is noon UTC, n Report days back: well inside a day, and inside the 7-day report.
func (s *soukShop) at(n int) time.Time { return s.noon.AddDate(0, 0, -n) }

// day is the Report day n days back, as the report labels it.
func (s *soukShop) day(n int) string { return s.at(n).Format("2006-01-02") }

// send records an order Event of Souk's buyer dated n Report days back, under an id of its own.
func (s *soukShop) send(n int, action string, props map[string]any) {
	s.t.Helper()
	in := orders.OrderEvent{
		Action: action, Properties: props, ContactID: s.buyer,
		OccurredAt: s.at(n), EventID: fmt.Sprintf("souk-%d", len(s.sent)+1),
	}
	s.sent = append(s.sent, in)
	s.record(in, nil)
}

// redeliver hands every Event sent so far over again, as a retried orders job does.
func (s *soukShop) redeliver() {
	s.t.Helper()
	for _, in := range s.sent {
		s.record(in, nil)
	}
}

// record hands an order Event over as the orders consumer does, with the credit found for it.
func (s *soukShop) record(in orders.OrderEvent, credit *lastclick.Click) {
	s.t.Helper()
	s.recordWith(s.t.Context(), in, credit)
}

// recordWith is record under ctx.
func (s *soukShop) recordWith(ctx context.Context, in orders.OrderEvent, credit *lastclick.Click) {
	s.t.Helper()
	m := testhelper.Module[*orders.Module](s.env)
	scope := scoped.New(s.env.DB, s.ws)
	// test writes: Prepare is the operation under test: every caller asserts the movements the order Events make
	require.NoError(s.t, m.Prepare(ctx, scope, in))
	// test writes: Record is the operation under test: every caller asserts the movements the order Events make
	require.NoError(s.t, m.Record(ctx, scope, in, credit))
}

// week is Souk's revenue over its last 7 Report days.
func (s *soukShop) week() *orders.WorkspaceRevenue {
	s.t.Helper()
	return s.over(7)
}

// over is Souk's revenue over its last n Report days.
func (s *soukShop) over(n int) *orders.WorkspaceRevenue {
	s.t.Helper()
	days := reportday.Trailing(s.noon, time.UTC, n)
	got, err := testhelper.Module[*orders.Revenues](s.env).WorkspaceRevenueOver(s.t.Context(),
		scoped.New(s.env.DB, s.ws), days, days.Steps())
	require.NoError(s.t, err)
	return got
}

// byDay is the week's total and the amount of each Report day that moved.
func (s *soukShop) byDay() (total money.Amount, days map[string]money.Amount) {
	s.t.Helper()
	got := s.week()
	days = map[string]money.Amount{}
	for _, d := range got.Series {
		if !d.Amount.Decimal().IsZero() {
			days[d.From] = d.Amount
		}
	}
	return got.Current.Total, days
}

// usd is an order Event's properties in USD.
func usd(orderID string, total float64) map[string]any {
	return map[string]any{"order_id": orderID, "total": total, "currency": "USD"}
}

// refundOf is an Order Refunded's properties in USD, with its refund_id.
func refundOf(orderID string, total float64, refundID string) map[string]any {
	return map[string]any{"order_id": orderID, "total": total, "currency": "USD", "refund_id": refundID}
}

func TestARefundSubtractsItsTotalOnItsOwnDayAndADeliveryAgainMovesNothing(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionCompleted, usd("A-1", 100))
	s.send(2, orders.ActionRefunded, usd("A-1", 10))
	s.send(1, orders.ActionRefunded, usd("A-1", 10))
	s.redeliver()

	total, days := s.byDay()
	assert.Equal(t, testhelper.USD("80.00"), total)
	assert.Equal(t, map[string]money.Amount{s.day(3): testhelper.USD("100.00"), s.day(2): testhelper.USD("-10.00"), s.day(1): testhelper.USD("-10.00")}, days)
}

func TestARefundIdRefundsOnceAndEachRefundWithoutOneCounts(t *testing.T) {
	s := newSoukShop(t)
	s.send(2, orders.ActionCompleted, usd("A-1", 100))

	s.send(1, orders.ActionRefunded, refundOf("A-1", 10, "R-1"))
	s.send(1, orders.ActionRefunded, refundOf("A-1", 10, "R-1"))
	s.send(1, orders.ActionRefunded, refundOf("A-1", 10, "R-2"))
	s.send(1, orders.ActionRefunded, usd("A-1", 5))
	s.send(1, orders.ActionRefunded, usd("A-1", 5))

	total, _ := s.byDay()
	assert.Equal(t, testhelper.USD("70.00"), total, "100.00 less R-1's 10.00, R-2's 10.00 and two refunds of 5.00")
}

func TestTheSameRefundIdOnAnotherOrderIsAnotherRefund(t *testing.T) {
	s := newSoukShop(t)
	s.send(2, orders.ActionCompleted, usd("A-1", 100))
	s.send(2, orders.ActionCompleted, usd("A-2", 100))

	s.send(1, orders.ActionRefunded, refundOf("A-1", 10, "R-1"))
	s.send(1, orders.ActionRefunded, refundOf("A-2", 10, "R-1"))

	total, _ := s.byDay()
	assert.Equal(t, testhelper.USD("180.00"), total)
}

func TestARefundLargerThanWhatIsLeftIsAppliedOnlyUpToIt(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionCompleted, usd("A-1", 30))
	s.send(2, orders.ActionRefunded, usd("A-1", 25))
	s.send(1, orders.ActionRefunded, usd("A-1", 25))
	s.send(1, orders.ActionRefunded, usd("A-1", 25))

	total, days := s.byDay()
	assert.Equal(t, testhelper.USD("0.00"), total, "net revenue of an Order is never below zero")
	assert.Equal(t, map[string]money.Amount{s.day(3): testhelper.USD("30.00"), s.day(2): testhelper.USD("-25.00"), s.day(1): testhelper.USD("-5.00")}, days)

	s.send(1, orders.ActionUpdated, usd("A-1", 100))
	total, _ = s.byDay()
	assert.Equal(t, testhelper.USD("25.00"), total, "the corrected purchase still accounts for all three refunds of 25")
}

func TestAnUpdateChangesThePurchaseAmountAndKeepsEarlierRefunds(t *testing.T) {
	s := newSoukShop(t)

	s.send(4, orders.ActionCompleted, usd("A-1", 100))
	s.send(3, orders.ActionRefunded, usd("A-1", 20))
	s.send(2, orders.ActionUpdated, usd("A-1", 130)) // the purchase rises by 30
	s.send(1, orders.ActionUpdated, usd("A-1", 90))  // the purchase falls by 40

	total, days := s.byDay()
	assert.Equal(t, testhelper.USD("70.00"), total)
	assert.Equal(t, map[string]money.Amount{s.day(4): testhelper.USD("100.00"), s.day(3): testhelper.USD("-20.00"), s.day(2): testhelper.USD("30.00"), s.day(1): testhelper.USD("-40.00")}, days)
}

// The refusal of a repeated order fact advises no Order Updated for its time: an Update dated before
// the Order Completed leaves the purchase on the completion's day.
func TestAnUpdateDoesNotMoveTheTimeOfTheCompletion(t *testing.T) {
	s := newSoukShop(t)

	s.send(2, orders.ActionCompleted, usd("A-1", 100))
	s.send(3, orders.ActionUpdated, usd("A-1", 100))

	_, days := s.byDay()
	assert.Equal(t, map[string]money.Amount{s.day(2): testhelper.USD("100.00")}, days)
}

func TestACancellationTakesBackWhatIsLeftOnItsDayAndLaterEventsAddNothingBelowZero(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionCompleted, usd("A-1", 100))
	s.send(2, orders.ActionRefunded, usd("A-1", 40))
	s.send(1, orders.ActionCancelled, map[string]any{"order_id": "A-1", "cancel_reason": "changed mind"})
	s.send(1, orders.ActionRefunded, usd("A-1", 10))
	s.send(1, orders.ActionUpdated, usd("A-1", 150))

	total, days := s.byDay()
	assert.Equal(t, testhelper.USD("0.00"), total)
	assert.Equal(t, map[string]money.Amount{s.day(3): testhelper.USD("100.00"), s.day(2): testhelper.USD("-40.00"), s.day(1): testhelper.USD("-60.00")}, days)
}

func TestAnOrderEventBeforeItsCompletionIsHeldAndAppliedInTimeOrderOnArrival(t *testing.T) {
	s := newSoukShop(t)

	// Sent out of order: the update and the refund first, each delivered twice, the completion last.
	s.send(1, orders.ActionUpdated, usd("A-1", 80))
	s.send(2, orders.ActionRefunded, usd("A-1", 30))
	s.redeliver()
	s.send(3, orders.ActionCompleted, usd("A-1", 100))

	total, days := s.byDay()
	// The updated purchase of 80 still includes the earlier refund of 30.
	assert.Equal(t, testhelper.USD("50.00"), total)
	assert.Equal(t, map[string]money.Amount{s.day(3): testhelper.USD("100.00"), s.day(2): testhelper.USD("-30.00"), s.day(1): testhelper.USD("-20.00")}, days)
}

func TestAnOrderEventForAnOrderThatNeverCompletesCountsNothing(t *testing.T) {
	s := newSoukShop(t)
	s.send(2, orders.ActionCompleted, usd("A-1", 100))

	s.send(1, orders.ActionRefunded, usd("GHOST", 30))
	s.send(1, orders.ActionCancelled, map[string]any{"order_id": "GHOST"})

	got := s.week()
	total, days := s.byDay()
	assert.Equal(t, testhelper.USD("100.00"), total)
	assert.Equal(t, map[string]money.Amount{s.day(2): testhelper.USD("100.00")}, days)
	assert.Equal(t, 1, got.Current.Orders, "GHOST is no Order")
}

// An Event that names no currency is in its Order's, held or not.
func TestAnEventWithoutACurrencyIsInItsOrdersHeldOrNot(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionRefunded, map[string]any{"order_id": "A-1", "total": 10.0})
	s.send(2, orders.ActionCompleted, usd("A-1", 100))
	s.send(1, orders.ActionRefunded, map[string]any{"order_id": "A-1", "total": 20.0})

	total, days := s.byDay()
	assert.Equal(t, testhelper.USD("70.00"), total)
	assert.Equal(t, map[string]money.Amount{s.day(3): testhelper.USD("-10.00"), s.day(2): testhelper.USD("100.00"), s.day(1): testhelper.USD("-20.00")}, days)
}

// Souk's first Order is in JPY, which has no decimal places: an Event without a currency whose total
// has places it cannot carry is not read, held or not, and moves nothing.
func TestAnEventWithoutACurrencyThatItsOrdersCannotCarryMovesNothing(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionRefunded, map[string]any{"order_id": "A-1", "total": 1.5})
	s.send(2, orders.ActionCompleted, map[string]any{"order_id": "A-1", "total": 500.0, "currency": "JPY"})
	s.send(1, orders.ActionRefunded, map[string]any{"order_id": "A-1", "total": 2.5})

	total, days := s.byDay()
	assert.Equal(t, testhelper.Money("500", "JPY"), total)
	assert.Equal(t, map[string]money.Amount{s.day(2): testhelper.Money("500", "JPY")}, days)
}

// Delivery is asynchronous: the Contact of an Order may be gone when it is recorded. The Order is
// kept, unlinked, and takes no credit.
func TestAnOrderOfAContactGoneIsKeptWithoutItsCredit(t *testing.T) {
	s := newSoukShop(t)
	in := orders.OrderEvent{
		Action: orders.ActionCompleted, Properties: usd("A-1", 100), ContactID: 999999,
		OccurredAt: s.at(1), EventID: "souk-gone",
	}

	s.record(in, &lastclick.Click{
		Source: lastclick.BroadcastSource{BroadcastID: fixtures.BroadcastSoukID}, MessageID: fixtures.OutboundSoukClickID, At: s.at(2),
	})

	got := s.week()
	assert.Equal(t, testhelper.USD("100.00"), got.Current.Total)
	assert.Equal(t, testhelper.USD("0"), got.Current.Credited)
}

func TestAnEventInAnotherCurrencyThanItsOrderMovesNothing(t *testing.T) {
	s := newSoukShop(t)
	s.send(2, orders.ActionCompleted, usd("A-1", 100))

	s.send(1, orders.ActionRefunded, map[string]any{"order_id": "A-1", "total": 10.0, "currency": "EUR"})

	total, days := s.byDay()
	assert.Equal(t, testhelper.USD("100.00"), total)
	assert.Equal(t, map[string]money.Amount{s.day(2): testhelper.USD("100.00")}, days)
}

// Prepare: the first Order Completed's currency becomes the Reporting currency, once; an Event of
// another kind sets none, though it names one.
func TestTheFirstOrderCompletedSetsTheReportingCurrencyOnce(t *testing.T) {
	s := newSoukShop(t)

	s.send(3, orders.ActionUpdated, map[string]any{"order_id": "A-1", "total": 500.0, "currency": "JPY"})
	s.send(2, orders.ActionCompleted, map[string]any{"order_id": "A-2", "total": 10.0, "currency": "EUR"})
	s.send(1, orders.ActionCompleted, usd("A-3", 20))

	got := s.week()
	require.NotNil(t, got.Currency)
	assert.Equal(t, "EUR", *got.Currency)
	assert.Equal(t, testhelper.Money("10.00", "EUR"), got.Current.Total)
}

// Souk's Attribution window is 7 days (fixtures/workspaces.yml).
func TestTheAttributionWindowStartsItsDaysBeforeTheOrder(t *testing.T) {
	env := testhelper.Setup(t)
	orderedAt := time.Date(2026, 3, 10, 15, 30, 0, 0, time.UTC)

	got, err := testhelper.Module[*orders.Module](env).WindowStart(t.Context(), scoped.New(env.DB, fixtures.SoukID), orderedAt)

	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 3, 3, 15, 30, 0, 0, time.UTC), got)
}

// adjustments sends, for orderID, n (at most 5) Updates and Refunds in turn, one a day from 5 Report
// days back, before or after its completion as the caller places them.
func (s *soukShop) adjustments(orderID string, n int) {
	s.t.Helper()
	for i := range n {
		if i%2 == 0 {
			s.send(5-i, orders.ActionUpdated, usd(orderID, float64(100+10*i)))
		} else {
			s.send(5-i, orders.ActionRefunded, usd(orderID, float64(i)))
		}
	}
}

// Completing an Order drains what was held for it into one restatement. Sent one at a time after a
// completion of 100 six days back, Updates to 100, 120 and 140 and Refunds of 1 and 3, a day apart,
// move 0, -1, +20, -3 and +20 on their days; held until it, they move the same. Draining five costs
// the queries draining two does.
func TestDrainingHeldAdjustmentsRestatesOnceAndMovesWhatOneAtATimeDoes(t *testing.T) {
	s := newSoukShop(t)

	s.adjustments("A-1", 5)
	s.send(6, orders.ActionCompleted, usd("A-1", 100))

	total, days := s.byDay()
	assert.Equal(t, testhelper.USD("136.00"), total)
	assert.Equal(t, map[string]money.Amount{s.day(6): testhelper.USD("100.00"), s.day(4): testhelper.USD("-1.00"), s.day(3): testhelper.USD("20.00"), s.day(2): testhelper.USD("-3.00"), s.day(1): testhelper.USD("20.00")}, days)

	queries := testhelper.CountQueries(s.env)
	drain := func(orderID string, n int) int64 {
		s.adjustments(orderID, n)
		before := queries.Load()
		s.send(6, orders.ActionCompleted, usd(orderID, 100))
		return queries.Load() - before
	}
	assert.Equal(t, drain("A-2", 2), drain("A-3", 5), "draining more held Events restates no more often")
}
