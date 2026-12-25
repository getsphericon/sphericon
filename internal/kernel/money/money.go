// Package money converts the decimal amounts of an order Event into integers in a currency's
// minor unit (ADR 0064). The exponent of a currency (two places for USD, none for JPY) comes
// from golang.org/x/text/currency, never from a table of our own, and an amount with more
// places than the currency has is refused, not rounded.
package money

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
	"golang.org/x/text/currency"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// MaxMinor is the largest amount accepted, in minor units. It keeps every amount below what a
// float64 holds exactly, so an amount decoded as a float64 still reads back as it was sent.
const MaxMinor = 999_999_999_999_999

// Exponent is the number of decimal places of the currency with the given ISO 4217 code in
// capitals. An unknown code is an error worded for the caller.
func Exponent(code string) (int, error) {
	unit, err := currency.ParseISO(code)
	if err != nil || code != unit.String() {
		return 0, fmt.Errorf("unknown currency code %q", code)
	}
	scale, _ := currency.Standard.Rounding(unit)
	return scale, nil
}

// Minor converts a JSON number (a json.Number, or a float64 that was decoded from one) to the
// minor unit of the currency. The refusals are worded for the sender of the Event.
func Minor(amount any, code string) (int64, error) {
	exp, err := Exponent(code)
	if err != nil {
		return 0, err
	}
	value, err := decimalOf(amount)
	if err != nil {
		return 0, err
	}
	scaled := new(big.Rat).Mul(value, new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(exp)), nil)))
	if !scaled.IsInt() {
		return 0, i18n.Error(i18n.ErrorsMoneyDecimalPlaces, map[string]any{"Places": exp, "Currency": code})
	}
	if scaled.Num().Cmp(big.NewInt(MaxMinor)) > 0 {
		return 0, i18n.Error(i18n.ErrorsMoneyTooLarge, nil)
	}
	return scaled.Num().Int64(), nil
}

// Canonical is the nonnegative decimal as a coefficient and exponent. It compares equivalent
// JSON number spellings before a currency is known, without expanding a large exponent.
func Canonical(amount any) (string, error) {
	text, err := TextOf(amount)
	if err != nil {
		return "", err
	}
	d, err := decimal.NewFromString(text)
	if err != nil {
		return "", i18n.Error(i18n.ErrorsMoneyNotANumber, nil)
	}
	switch d.Sign() {
	case -1:
		return "", i18n.Error(i18n.ErrorsMoneyNegative, nil)
	case 0:
		return "0", nil
	}
	digits := d.Coefficient().String()
	coefficient := strings.TrimRight(digits, "0")
	exponent := int64(d.Exponent()) + int64(len(digits)-len(coefficient))
	return coefficient + "e" + strconv.FormatInt(exponent, 10), nil
}

func decimalOf(amount any) (*big.Rat, error) {
	text, err := TextOf(amount)
	if err != nil {
		return nil, err
	}
	value, ok := new(big.Rat).SetString(text)
	if !ok {
		return nil, i18n.Error(i18n.ErrorsMoneyNotANumber, nil)
	}
	if value.Sign() < 0 {
		return nil, i18n.Error(i18n.ErrorsMoneyNegative, nil)
	}
	return value, nil
}

// TextOf returns the JSON decimal spelling of a number without changing its precision.
func TextOf(amount any) (string, error) {
	switch v := amount.(type) {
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
