// Package money holds exact amounts of money in the main unit of their currency: 12.5 is 12.50 USD
// (ADR 0405). An amount needs no table to be read; how many decimal places its currency has is
// asked only of an amount that comes in, which is refused, not rounded, when it has more, and of one
// written out. The places are those of ISO 4217, from github.com/bojanz/currency, which only this
// package imports.
package money

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/bojanz/currency"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// maxDigits is the most digits an accepted amount has when written with all the places of its
// currency. It keeps every amount within what a float64 holds exactly, so an amount decoded as a
// float64 still reads back as it was sent.
const maxDigits = 15

// Known reports whether ISO 4217 has a currency with the code, in capitals.
func Known(code string) bool {
	_, ok := currency.GetDigits(code)
	return ok
}

// Codes are the codes Known knows, in alphabetical order.
func Codes() []string {
	return slices.Sorted(slices.Values(currency.GetCurrencyCodes()))
}

// maxLength is the most characters an accepted number is written with. Reading a number takes the
// square of its length, so a longer one is refused before it is read.
const maxLength = 64

// Amount is an exact, signed sum of money and the currency it is in. The zero Amount is no money in
// no currency, what a Workspace with no Reporting currency has earned. Two equal amounts are
// deeply equal.
type Amount struct {
	value    decimal.Decimal
	currency string
}

// New is the value, in the main unit, in the currency with the code.
func New(value decimal.Decimal, code string) Amount {
	if value.IsZero() {
		return Amount{currency: code}
	}
	// One value has many coefficients and exponents (1, 1.0); its text has one, which is never refused.
	return Amount{value: decimal.RequireFromString(value.String()), currency: code}
}

// Parse reads the amount of a JSON number (a json.Number, or a float64 that was decoded from one) in
// the currency. The refusals are worded for the one who sent it.
func Parse(number any, code string) (Amount, error) {
	digits, ok := currency.GetDigits(code)
	if !ok {
		return Amount{}, fmt.Errorf("unknown currency code %q", code)
	}
	places := int64(digits)
	d, err := nonnegative(number)
	if err != nil {
		return Amount{}, err
	}
	// The exponent is the sender's, so it is compared before anything expands it.
	coefficient, exponent := shortest(d)
	if exponent < -places {
		return Amount{}, i18n.Error(i18n.ErrorsMoneyDecimalPlaces, map[string]any{"Places": places, "Currency": code})
	}
	if int64(len(coefficient))+exponent+places > maxDigits {
		return Amount{}, i18n.Error(i18n.ErrorsMoneyTooLarge, nil)
	}
	return New(d, code), nil
}

// Currency is the code of the currency, empty for the zero Amount.
func (a Amount) Currency() string { return a.currency }

// Decimal is the value in the main unit.
func (a Amount) Decimal() decimal.Decimal { return a.value }

// Plus is a and b together. The zero Amount adds nothing to an amount of any currency; two amounts in
// different currencies have no sum, and asking for one is a mistake of the caller.
func (a Amount) Plus(b Amount) Amount {
	switch {
	case a.currency == "":
		return b
	case b.currency == "":
		return a
	case a.currency != b.currency:
		panic(fmt.Sprintf("money: adding %s to %s", b.currency, a.currency))
	}
	return New(a.value.Add(b.value), a.currency)
}

// Per is what each of n has of the amount, rounded to the places of its currency.
func (a Amount) Per(n int) Amount {
	places, _ := currency.GetDigits(a.currency)
	return New(a.value.DivRound(decimal.NewFromInt(int64(n)), int32(places)), a.currency)
}

// Split is the nonnegative amount in n parts as even as the currency lets them be: no two differ by
// more than its smallest unit, the larger ones come first, and together they are the amount.
func (a Amount) Split(n int) []Amount {
	places, _ := currency.GetDigits(a.currency)
	// A value stored with more places than its currency has now is split at the places it has.
	exponent := min(-int32(places), a.value.Exponent())
	whole, rest := a.value.QuoRem(decimal.NewFromInt(int64(n)), -exponent)
	unit := decimal.New(1, exponent)
	parts := make([]Amount, n)
	for i := range parts {
		part := whole
		if rest.IsPositive() {
			part, rest = part.Add(unit), rest.Sub(unit)
		}
		parts[i] = New(part, a.currency)
	}
	return parts
}

// String is the amount as the API writes it: a decimal in the main unit with all the places its
// currency has, "1234.00" for USD and "1234" for JPY. A value with more places, stored while the
// currency had them, keeps them.
func (a Amount) String() string {
	places, ok := currency.GetDigits(a.currency)
	if !ok {
		return a.value.String()
	}
	return a.value.StringFixed(max(int32(places), -a.value.Exponent()))
}

// Canonical is the nonnegative decimal as a coefficient and exponent. It compares equivalent
// JSON number spellings before a currency is known, without expanding a large exponent.
func Canonical(number any) (string, error) {
	d, err := nonnegative(number)
	if err != nil {
		return "", err
	}
	if d.IsZero() {
		return "0", nil
	}
	coefficient, exponent := shortest(d)
	return coefficient + "e" + strconv.FormatInt(exponent, 10), nil
}

// shortest is the nonnegative d as the digits of a coefficient with no trailing zero, and its
// exponent: nothing and zero for zero.
func shortest(d decimal.Decimal) (coefficient string, exponent int64) {
	if d.IsZero() {
		return "", 0
	}
	digits := d.Coefficient().String()
	coefficient = strings.TrimRight(digits, "0")
	return coefficient, int64(d.Exponent()) + int64(len(digits)-len(coefficient))
}

func nonnegative(number any) (decimal.Decimal, error) {
	if n, ok := number.(json.Number); ok && len(n) > maxLength {
		return decimal.Decimal{}, i18n.Error(i18n.ErrorsMoneyTooLarge, nil)
	}
	text, err := TextOf(number)
	if err != nil {
		return decimal.Decimal{}, err
	}
	d, err := decimal.NewFromString(text)
	if err != nil {
		return decimal.Decimal{}, i18n.Error(i18n.ErrorsMoneyNotANumber, nil)
	}
	if d.IsNegative() {
		return decimal.Decimal{}, i18n.Error(i18n.ErrorsMoneyNegative, nil)
	}
	return d, nil
}

// TextOf returns the JSON decimal spelling of a number without changing its precision.
func TextOf(number any) (string, error) {
	switch v := number.(type) {
	case json.Number:
		return v.String(), nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "", i18n.Error(i18n.ErrorsMoneyNotANumber, nil)
		}
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	default:
		return "", i18n.Error(i18n.ErrorsMoneyNotANumber, nil)
	}
}
