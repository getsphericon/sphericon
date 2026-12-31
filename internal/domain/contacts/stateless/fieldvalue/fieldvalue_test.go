package fieldvalue_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/fieldvalue"
)

func TestExactNumbersKeepTheirValueAcrossSpellings(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.Int64().Draw(t, "whole")
		whole := json.Number(fmt.Sprintf("%d.0", n))
		assert.True(t, fieldvalue.Same(n, whole))
		assert.False(t, fieldvalue.Same(whole, string(whole)))
		fraction := rapid.IntRange(0, 999999998).Draw(t, "fraction")
		x := json.Number(fmt.Sprintf("%d.%09d", n, fraction))
		y := json.Number(fmt.Sprintf("%d.%09d", n, fraction+1))
		assert.True(t, fieldvalue.Same(x, x+"0"))
		assert.False(t, fieldvalue.Same(x, y))
		assert.Equal(t, x, fieldvalue.Stored(x))
	})
}

func TestSameComparesNumbersInsideObjectsAndLists(t *testing.T) {
	wrapped := func(n json.Number) any { return []any{map[string]any{"amount": n}} }
	assert.True(t, fieldvalue.Same(wrapped("4"), wrapped("4.0")))
	assert.False(t, fieldvalue.Same(wrapped("9007199254740992"), wrapped("9007199254740993")))
}

func TestJSONBNumericBounds(t *testing.T) {
	assert.True(t, fieldvalue.FitsJSONB(json.Number("1e-16383")))
	assert.False(t, fieldvalue.FitsJSONB(json.Number("1e-16384")))
	assert.True(t, fieldvalue.FitsJSONB(json.Number("1e131071")))
	assert.False(t, fieldvalue.FitsJSONB(json.Number("1e131072")))
}

func TestEveryNestedNumberMustFitJSONB(t *testing.T) {
	wrapped := func(n json.Number) any {
		return map[string]any{"items": []any{"first", json.Number("0"), n}}
	}
	assert.True(t, fieldvalue.FitsJSONB(wrapped("1e-16383")))
	assert.False(t, fieldvalue.FitsJSONB(wrapped("1e-16384")))
	assert.False(t, fieldvalue.FitsJSONB(wrapped("1e99999999999")))
	assert.True(t, fieldvalue.Same(wrapped("1e-16383"), wrapped("0.1e-16382")))
	assert.False(t, fieldvalue.Same(json.Number("0"), json.Number("1e-16384")))
	assert.False(t, fieldvalue.Same(json.Number("1e-16384"), json.Number("0")))
	assert.False(t, fieldvalue.Same(map[string]any{}, []any{}))
	assert.False(t, fieldvalue.Same([]any{}, map[string]any{}))
}
