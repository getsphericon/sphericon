package orders_test

import (
	"math"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
)

// Revenue per recipient (ADR 0191): a set's attributed revenue over its tracked messages, in the
// Reporting currency.

var sentAt = time.Date(2026, 3, 10, 9, 30, 0, 0, time.UTC)

const broadcastID = 7

// credited is the Figures of one Broadcast credited c, in the currency, with the window's days.
func credited(currency *string, c orders.Credited, days int) orders.Figures {
	return orders.Figures{Currency: currency, AttributionWindowDays: days, ByID: map[int64]orders.Credited{broadcastID: c}}
}

// A worked example: 20.00 USD less a 5.00 refund over four tracked messages is 375 cents each, and
// the last of them, sent on 10 March, can take a credit for the 5 days of the window.
func TestRevenuePerRecipientWorkedExample(t *testing.T) {
	revenue := credited(new("USD"), orders.Credited{Orders: 1, Amount: 1500}, 5)

	got := revenue.PerRecipient(broadcastID, orders.Tracked{Messages: 4, LastSentAt: &sentAt})

	assert.Equal(t, "USD", lo.FromPtr(got.Currency))
	assert.EqualValues(t, 1500, got.Amount)
	assert.Equal(t, 4, got.TrackedMessages)
	require.NotNil(t, got.Value)
	assert.InDelta(t, 375.0, *got.Value, 1e-9)
	require.NotNil(t, got.CreditClosesAt)
	assert.Equal(t, time.Date(2026, 3, 15, 9, 30, 0, 0, time.UTC), *got.CreditClosesAt)
}

// The value is unrounded: 10.00 over three messages is 333.33… cents, never 333.
func TestRevenuePerRecipientIsUnrounded(t *testing.T) {
	revenue := credited(new("USD"), orders.Credited{Orders: 1, Amount: 1000}, 5)

	got := revenue.PerRecipient(broadcastID, orders.Tracked{Messages: 3, LastSentAt: &sentAt})

	require.NotNil(t, got.Value)
	assert.InDelta(t, 1000.0/3.0, *got.Value, 1e-9)
}

// Tracked messages that earned nothing make a value of zero, not a missing one.
func TestRevenuePerRecipientOfTrackedMessagesThatEarnedNothingIsZero(t *testing.T) {
	revenue := credited(new("USD"), orders.Credited{}, 5)

	got := revenue.PerRecipient(broadcastID, orders.Tracked{Messages: 2, LastSentAt: &sentAt})

	require.NotNil(t, got.Value)
	assert.Zero(t, *got.Value)
}

// Without a Reporting currency there is no value, and the tracked messages and the date the credit
// closes are still given.
func TestRevenuePerRecipientHasNoValueWithoutAReportingCurrency(t *testing.T) {
	revenue := credited(nil, orders.Credited{}, 5)

	got := revenue.PerRecipient(broadcastID, orders.Tracked{Messages: 2, LastSentAt: &sentAt})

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
		amount := rapid.Int64Range(0, 1e12).Draw(t, "amount")
		days := rapid.IntRange(1, 90).Draw(t, "days")
		tracked := rapid.IntRange(0, 1e7).Draw(t, "tracked")
		last := sentAt.Add(time.Duration(rapid.Int64Range(0, 1e6).Draw(t, "seconds")) * time.Second)
		revenue := credited(currency, orders.Credited{Amount: amount}, days)
		set := orders.Tracked{Messages: tracked, LastSentAt: lo.Ternary(tracked > 0, &last, nil)}

		got := revenue.PerRecipient(broadcastID, set)

		defined := currency != nil && tracked > 0
		assert.Equal(t, defined, got.Value != nil)
		want := lo.Ternary(defined, float64(amount), 0)
		assert.InDelta(t, want, lo.FromPtr(got.Value)*float64(tracked), 1e-6*math.Max(1, want))
		assert.Equal(t, tracked > 0, got.CreditClosesAt != nil)
		assert.True(t, lo.FromPtr(got.CreditClosesAt).Equal(lo.Ternary(tracked > 0, last.AddDate(0, 0, days), time.Time{})))
		assert.Equal(t, amount, got.Amount)
		assert.Equal(t, tracked, got.TrackedMessages)
	})
}
