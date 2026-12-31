// Package fieldvalue compares and normalizes a Contact's stored Custom field values.
package fieldvalue

import (
	"bytes"
	"encoding/json"
	"reflect"

	"github.com/shopspring/decimal"
)

// Same reports whether the two Custom field values are one value as stored (Stored).
func Same(a, b any) bool {
	a, b = Stored(a), Stored(b)
	x, xNumber := a.(json.Number)
	y, yNumber := b.(json.Number)
	if xNumber && yNumber {
		left, err := decimal.NewFromString(string(x))
		if err != nil {
			return x == y
		}
		right, err := decimal.NewFromString(string(y))
		return err == nil && left.Equal(right)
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
