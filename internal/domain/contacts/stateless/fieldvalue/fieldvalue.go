// Package fieldvalue compares and normalizes a Contact's stored Custom field values.
package fieldvalue

import (
	"bytes"
	"encoding/json"
	"maps"
	"reflect"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"
)

// Same reports whether the two Custom field values are one value as stored (Stored).
func Same(a, b any) bool {
	return same(Stored(a), Stored(b))
}

func same(a, b any) bool {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		return ok && maps.EqualFunc(x, y, same)
	case []any:
		y, ok := b.([]any)
		return ok && slices.EqualFunc(x, y, same)
	}
	x, xNumber := a.(json.Number)
	y, yNumber := b.(json.Number)
	if xNumber && yNumber {
		left, ok := numeric(x)
		if !ok {
			return x == y
		}
		right, ok := numeric(y)
		return ok && left.Equal(right)
	}
	return reflect.DeepEqual(a, b)
}

// Stored is a Custom field value as it reads back from the stored JSON, so a value given as
// 4, 4.0 or json.Number("4") is one value: nil for a value that is absent or null.
func Stored(v any) any {
	switch v.(type) {
	case nil, string, bool, json.Number:
		// Already the form the stored JSON reads back as.
		return v
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&out); err != nil {
		return v
	}
	return out
}

// numeric uses PostgreSQL's exponent range. decimal.NewFromString caps
// exponents at 10000, rejecting valid JSONB numbers such as 1e-16383.
func numeric(value json.Number) (decimal.Decimal, bool) {
	var n pgtype.Numeric
	if err := n.ScanScientific(string(value)); err != nil || n.Int == nil || n.Exp < -16383 {
		return decimal.Zero, false
	}
	d := decimal.NewFromBigInt(n.Int, n.Exp)
	return d, d.NumDigits()+int(d.Exponent()) <= 131072
}

// FitsJSONB checks PostgreSQL numeric limits on both sides of the decimal point.
// Each number inside a JSON object or list must fit independently.
func FitsJSONB(v any) bool {
	switch x := v.(type) {
	case json.Number:
		_, ok := numeric(x)
		return ok
	case map[string]any:
		for _, item := range x {
			if !FitsJSONB(item) {
				return false
			}
		}
	case []any:
		for _, item := range x {
			if !FitsJSONB(item) {
				return false
			}
		}
	}
	return true
}
