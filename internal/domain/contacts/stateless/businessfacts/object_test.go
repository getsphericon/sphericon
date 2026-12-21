package businessfacts_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/businessfacts"
)

func FuzzParseObject(f *testing.F) {
	for _, input := range []string{"", "null", "[]", "{\"amount\":9007199254740993}", "{}{}", " \n {}"} {
		f.Add([]byte(input))
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		_, ok := businessfacts.ParseObject(input)
		trimmed := bytes.TrimSpace(input)
		want := len(input) == 0 || (len(trimmed) > 0 && trimmed[0] == '{' && json.Valid(input))
		require.Equal(t, want, ok)
	})
}

func TestParseObjectPreservesNumberPrecision(t *testing.T) {
	value, ok := businessfacts.ParseObject([]byte(`{"amount":9007199254740993}`))
	require.True(t, ok)
	require.Equal(t, json.Number("9007199254740993"), value["amount"])
}
