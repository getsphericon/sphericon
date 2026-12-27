package testhelper

import (
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/internal/kernel/money"
)

// USD is the amount in dollars, as a test writes it: USD("12.50").
func USD(amount string) money.Amount {
	return Money(amount, "USD")
}

// Money is the amount in a currency other than the dollar: Money("500", "JPY").
func Money(amount, currency string) money.Amount {
	return money.New(decimal.RequireFromString(amount), currency)
}
