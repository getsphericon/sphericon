package money_test

import (
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/kernel/money"
)

func amount(value, code string) money.Amount {
	return money.New(decimal.RequireFromString(value), code)
}

func TestTheCodesAreTheCurrenciesInUse(t *testing.T) {
	codes := money.Codes()

	assert.IsIncreasing(t, codes)
	assert.Subset(t, codes, []string{"EUR", "JPY", "USD", "XCG"})
	assert.NotContains(t, codes, "HRK", "ISO 4217 withdrew the kuna")
	for _, code := range codes {
		assert.True(t, money.Known(code), code)
	}
}

func TestAnAmountIsWrittenWithThePlacesItsCurrencyHas(t *testing.T) {
	for name, tc := range map[string]struct {
		amount   any
		currency string
		want     string
	}{
		"two places":        {json.Number("19.99"), "USD", "19.99"},
		"fewer places":      {json.Number("20.5"), "USD", "20.50"},
		"whole number":      {json.Number("7"), "EUR", "7.00"},
		"no places at all":  {json.Number("1500"), "JPY", "1500"},
		"three places":      {json.Number("1.234"), "KWD", "1.234"},
		"decoded as float":  {19.99, "USD", "19.99"},
		"exponent notation": {json.Number("1e2"), "USD", "100.00"},
		"trailing zeros":    {json.Number("10.5000"), "USD", "10.50"},
		"zero":              {json.Number("0"), "USD", "0.00"},
		"zero, enlarged":    {json.Number("0e9999"), "JPY", "0"},
		"the largest":       {json.Number("9999999999999.99"), "USD", "9999999999999.99"},
	} {
		got, err := money.Parse(tc.amount, tc.currency)
		require.NoError(t, err, name)
		assert.Equal(t, tc.want, got.String(), name)
	}
}

// ISO 4217 gives these other places than CLDR, which says how a currency is usually shown (ADR 0405).
func TestTheDecimalPlacesAreThoseOfISO4217(t *testing.T) {
	for code, want := range map[string]string{
		"HUF": "1.00", "RSD": "1.00", "IDR": "1.00", "COP": "1.00", "ISK": "1", "MRU": "1.00", "VES": "1.00", "ZWG": "1.00",
	} {
		assert.Equal(t, want, amount("1", code).String(), code)
	}
}

func TestACurrencyIsKnownByItsCodeInCapitals(t *testing.T) {
	for code, want := range map[string]bool{"USD": true, "MRU": true, "usd": false, "QQQ": false, "HRK": false, "": false} {
		assert.Equal(t, want, money.Known(code), code)
	}
}

func TestAnAmountIsRefusedWithAReasonNeverRounded(t *testing.T) {
	for name, tc := range map[string]struct {
		amount   any
		currency string
		reason   string
	}{
		"too many places":         {json.Number("19.999"), "USD", "more than 2 decimal places"},
		"places for a whole-unit": {json.Number("10.5"), "JPY", "more than 0 decimal places"},
		"places beyond reach":     {json.Number("1e-9999"), "USD", "more than 2 decimal places"},
		"unknown currency":        {json.Number("1"), "QQQ", "unknown currency"},
		"lowercase code":          {json.Number("1"), "usd", "unknown currency"},
		"not a number":            {"12", "USD", "must be a number"},
		"a boolean":               {true, "USD", "must be a number"},
		"negative":                {json.Number("-1"), "USD", "must not be negative"},
		"too large":               {json.Number("10000000000000"), "USD", "too large"},
		"large beyond reach":      {json.Number("1e9999"), "USD", "too large"},
	} {
		_, err := money.Parse(tc.amount, tc.currency)
		require.ErrorContains(t, err, tc.reason, name)
	}
}

func TestEveryAmountWithinTheCurrencysPlacesSurvivesTheRoundTrip(t *testing.T) {
	places := map[string]int32{"USD": 2, "EUR": 2, "JPY": 0, "KWD": 3, "HUF": 2}
	rapid.Check(t, func(t *rapid.T) {
		code := rapid.SampledFrom([]string{"USD", "EUR", "JPY", "KWD", "HUF"}).Draw(t, "currency")
		text := decimal.New(rapid.Int64Range(0, 999_999_999_999_999).Draw(t, "digits"), -places[code]).StringFixed(places[code])

		sent, err := money.Parse(json.Number(text), code)
		require.NoError(t, err)
		again, err := money.Parse(json.Number(sent.String()), code)

		require.NoError(t, err)
		assert.Equal(t, text, sent.String())
		assert.Equal(t, sent, again)
	})
}

func TestAmountsOfOneValueAreEqualHoweverTheyWereWritten(t *testing.T) {
	assert.Equal(t, amount("1", "USD"), amount("1.000", "USD"))
	assert.Equal(t, amount("0", "USD"), amount("0.00", "USD"))
	assert.Equal(t, amount("0", "USD"), amount("5", "USD").Plus(amount("-5.00", "USD")))
}

func TestAmountsAddInOneCurrencyOnly(t *testing.T) {
	assert.Equal(t, amount("0.30", "USD"), amount("0.1", "USD").Plus(amount("0.2", "USD")))
	assert.Equal(t, amount("-1", "USD"), money.Amount{}.Plus(amount("-1", "USD")))
	assert.Equal(t, amount("-1", "USD"), amount("-1", "USD").Plus(money.Amount{}))
	assert.Panics(t, func() { amount("1", "USD").Plus(amount("1", "EUR")) })
}

func TestNoMoneyInNoCurrencyIsZero(t *testing.T) {
	assert.Equal(t, "0", money.Amount{}.String())
}

// A currency may lose places after an amount was stored: it is shown whole, never rounded.
func TestAStoredAmountWithMorePlacesThanItsCurrencyKeepsThem(t *testing.T) {
	assert.Equal(t, "10.5", amount("10.5", "JPY").String())
}
