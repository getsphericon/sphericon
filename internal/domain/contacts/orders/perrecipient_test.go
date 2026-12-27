package orders_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Revenue per recipient (ADR 0191): a set's attributed revenue over its tracked messages, in the
// Reporting currency.

var sentAt = time.Date(2026, 3, 10, 9, 30, 0, 0, time.UTC)

// counted is the revenue a Revenue per recipient counts, amount in the currency.
func counted(currency *string, amount string) orders.Counted {
	return orders.Counted{Currency: currency, Amount: money.New(decimal.RequireFromString(amount), lo.FromPtr(currency))}
}

// A worked example: 20.00 USD less a 5.00 refund over four tracked messages is 3.75 each, and
// the last of them, sent on 10 March, can take a credit for the 5 days of the window.
func TestRevenuePerRecipientWorkedExample(t *testing.T) {
	revenue := counted(new("USD"), "15.00")

	got := revenue.PerRecipient(orders.Tracked{Messages: 4, LastSentAt: &sentAt}, 5)

	assert.Equal(t, "USD", lo.FromPtr(got.Currency))
	assert.Equal(t, testhelper.USD("15.00"), got.Amount)
	assert.Equal(t, 4, got.TrackedMessages)
	require.NotNil(t, got.Value)
	assert.InDelta(t, 3.75, *got.Value, 1e-9)
	require.NotNil(t, got.CreditClosesAt)
	assert.Equal(t, time.Date(2026, 3, 15, 9, 30, 0, 0, time.UTC), *got.CreditClosesAt)
}

// The value is unrounded: 10.00 over three messages is 3.3333…, never 3.33.
func TestRevenuePerRecipientIsUnrounded(t *testing.T) {
	revenue := counted(new("USD"), "10.00")

	got := revenue.PerRecipient(orders.Tracked{Messages: 3, LastSentAt: &sentAt}, 5)

	require.NotNil(t, got.Value)
	assert.InDelta(t, 10.0/3.0, *got.Value, 1e-9)
}

// Tracked messages that earned nothing make a value of zero, not a missing one.
func TestRevenuePerRecipientOfTrackedMessagesThatEarnedNothingIsZero(t *testing.T) {
	revenue := counted(new("USD"), "0")

	got := revenue.PerRecipient(orders.Tracked{Messages: 2, LastSentAt: &sentAt}, 5)

	require.NotNil(t, got.Value)
	assert.Zero(t, *got.Value)
}

// Without a Reporting currency there is no value, and the tracked messages and the date the credit
// closes are still given.
func TestRevenuePerRecipientHasNoValueWithoutAReportingCurrency(t *testing.T) {
	revenue := counted(nil, "0")

	got := revenue.PerRecipient(orders.Tracked{Messages: 2, LastSentAt: &sentAt}, 5)

	assert.Nil(t, got.Currency)
	assert.Nil(t, got.Value)
	assert.Equal(t, 2, got.TrackedMessages)
	assert.NotNil(t, got.CreditClosesAt)
}

// For every revenue and set: the value is the amount over the tracked messages, null exactly when
// there is no currency or no tracked message, and the credit closes the window's days after the last
// tracked message, null when none is tracked.
func TestRevenuePerRecipientIsTheAmountOverTheTrackedMessages(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		currency := rapid.Ptr(rapid.SampledFrom([]string{"USD", "EUR", "JPY"}), true).Draw(t, "currency")
		amount := decimal.New(rapid.Int64Range(0, 1e12).Draw(t, "hundredths"), -2)
		days := rapid.IntRange(1, 90).Draw(t, "days")
		tracked := rapid.IntRange(0, 1e7).Draw(t, "tracked")
		last := sentAt.Add(time.Duration(rapid.Int64Range(0, 1e6).Draw(t, "seconds")) * time.Second)
		revenue := counted(currency, amount.String())
		set := orders.Tracked{Messages: tracked, LastSentAt: lo.Ternary(tracked > 0, &last, nil)}

		got := revenue.PerRecipient(set, days)

		defined := currency != nil && tracked > 0
		assert.Equal(t, defined, got.Value != nil)
		want := lo.Ternary(defined, amount.InexactFloat64(), 0)
		assert.InDelta(t, want, lo.FromPtr(got.Value)*float64(tracked), 1e-6*math.Max(1, want))
		assert.Equal(t, tracked > 0, got.CreditClosesAt != nil)
		assert.True(t, lo.FromPtr(got.CreditClosesAt).Equal(lo.Ternary(tracked > 0, last.AddDate(0, 0, days), time.Time{})))
		assert.Equal(t, amount.String(), got.Amount.Decimal().String())
		assert.Equal(t, tracked, got.TrackedMessages)
	})
}

// drawTracked draws the tracked messages of a set: none, or some with when the last was sent.
func drawTracked(t *rapid.T, label string) orders.Tracked {
	n := rapid.IntRange(0, 1e6).Draw(t, label+" messages")
	if n == 0 {
		return orders.Tracked{}
	}
	last := sentAt.Add(time.Duration(rapid.Int64Range(-1e6, 1e6).Draw(t, label+" seconds")) * time.Second)
	return orders.Tracked{Messages: n, LastSentAt: &last}
}

// sameTracked asserts two sets of tracked messages are equal, their send times as instants.
func sameTracked(t *rapid.T, want, got orders.Tracked) {
	assert.Equal(t, want.Messages, got.Messages)
	assert.Equal(t, want.LastSentAt == nil, got.LastSentAt == nil)
	assert.True(t, lo.FromPtr(want.LastSentAt).Equal(lo.FromPtr(got.LastSentAt)))
}

// Two sets together are their counts added, sent last when the later of the two was, in any order
// and any grouping, and no set at all changes nothing.
func TestTrackedMessagesTogetherAddTheirCountsAndKeepTheLaterSend(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		a, b, c := drawTracked(t, "a"), drawTracked(t, "b"), drawTracked(t, "c")

		got := a.Plus(b)

		assert.Equal(t, a.Messages+b.Messages, got.Messages)
		assert.Equal(t, a.LastSentAt != nil || b.LastSentAt != nil, got.LastSentAt != nil)
		later := lo.MaxBy([]time.Time{lo.FromPtr(a.LastSentAt), lo.FromPtr(b.LastSentAt)}, func(x, y time.Time) bool { return x.After(y) })
		assert.True(t, lo.FromPtr(got.LastSentAt).Equal(later))
		sameTracked(t, got, b.Plus(a))
		sameTracked(t, a.Plus(b).Plus(c), a.Plus(b.Plus(c)))
		sameTracked(t, a, a.Plus(orders.Tracked{}))
		sameTracked(t, a, orders.Tracked{}.Plus(a))
	})
}

// addByKey adds drawn tracked messages under each of keys in turn, and counts beside them what each
// key was given: its messages and its latest send, the zero time for none.
func addByKey(t *rapid.T, keys []int) (by orders.TrackedBy[int], messages map[int]int, last map[int]time.Time) {
	by, messages, last = orders.TrackedBy[int]{}, map[int]int{}, map[int]time.Time{}
	for i, k := range keys {
		added := drawTracked(t, fmt.Sprint("added ", i))
		by.Add(k, added)
		messages[k] += added.Messages
		if added.LastSentAt != nil && added.LastSentAt.After(last[k]) {
			last[k] = *added.LastSentAt
		}
	}
	return by, messages, last
}

// For any tracked messages added by key: the keys asked for together are their counts added and the
// latest send among them, every key together is all of them, and a key never added is none.
func TestTrackedMessagesByKeyAreTheMessagesAddedUnderTheKeysAskedFor(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		keys := rapid.SliceOfN(rapid.IntRange(0, 5), 0, 30).Draw(t, "keys")
		by, messages, last := addByKey(t, keys)
		asked := rapid.SliceOfNDistinct(rapid.IntRange(0, 5), 0, 6, rapid.ID[int]).Draw(t, "asked")

		got := by.Of(asked...)

		assert.Equal(t, lo.SumBy(asked, func(k int) int { return messages[k] }), got.Messages)
		latest := lo.MaxBy(lo.Map(asked, func(k int, _ int) time.Time { return last[k] }), func(x, y time.Time) bool { return x.After(y) })
		assert.True(t, lo.FromPtr(got.LastSentAt).Equal(latest))
		sameTracked(t, by.Of(lo.Uniq(keys)...), by.All())
		sameTracked(t, orders.Tracked{}, by.Of(6))
	})
}
