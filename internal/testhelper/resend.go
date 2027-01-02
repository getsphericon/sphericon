package testhelper

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
)

// Resend is what a client that read v sends back: v's JSON decoded as the request type In. A
// response and a request have models of their own, the response's open and the request's closed
// (ADR 0148), so a test that edits what it read and writes it back goes through the wire format, as
// the client does.
func Resend[In any, PIn interface {
	*In
	UnmarshalJSON(data []byte) error
}](tb testing.TB, v json.Marshaler) In {
	tb.Helper()
	raw, err := v.MarshalJSON()
	require.NoError(tb, err)
	var in In
	require.NoError(tb, PIn(&in).UnmarshalJSON(raw))
	return in
}

// JSONOf is v as a client reads it on the wire: a request's model and a response's are types of
// their own, so a test that compares what it sent with what it read compares their JSON.
func JSONOf(tb testing.TB, v json.Marshaler) string {
	tb.Helper()
	raw, err := v.MarshalJSON()
	require.NoError(tb, err)
	return string(raw)
}

// JSONString is s as a JSON string: the value of a property a typed client takes as raw JSON.
func JSONString(s string) string { return string(lo.Must(json.Marshal(s))) }

// JSONValuesOf is every value the JSON document raw holds under key, at any depth: those of a list in its
// order, and those of an object by its keys.
func JSONValuesOf(tb testing.TB, raw, key string) []any {
	tb.Helper()
	var document any
	require.NoError(tb, json.Unmarshal([]byte(raw), &document), raw)
	return valuesUnder(document, key)
}

func valuesUnder(node any, key string) []any {
	var found []any
	switch node := node.(type) {
	case []any:
		for _, item := range node {
			found = append(found, valuesUnder(item, key)...)
		}
	case map[string]any:
		for _, name := range slices.Sorted(maps.Keys(node)) {
			if name == key {
				found = append(found, node[name])
			}
			found = append(found, valuesUnder(node[name], key)...)
		}
	}
	return found
}

// JSONValue is the value of a property a typed client leaves as raw JSON, read as a V, so that a test compares
// it with assert.Equal. A property the object does not have, a null and a value of another type fail the test.
func JSONValue[V any](tb testing.TB, raw []byte) V {
	tb.Helper()
	var value *V
	require.NoError(tb, json.Unmarshal(raw, &value), string(raw))
	require.NotNil(tb, value, "the property is null")
	return *value
}

// EditJSON is the JSON object document after edit changed it, its numbers as they were written.
func EditJSON(tb testing.TB, document string, edit func(object map[string]any)) string {
	tb.Helper()
	decoder := json.NewDecoder(strings.NewReader(document))
	decoder.UseNumber()
	var object map[string]any
	require.NoError(tb, decoder.Decode(&object), document)
	edit(object)
	return Document(tb, object)
}

// JSONFieldsOf is the top-level fields of the JSON object raw holds.
func JSONFieldsOf(tb testing.TB, raw string) map[string]json.RawMessage {
	tb.Helper()
	var fields map[string]json.RawMessage
	require.NoError(tb, json.Unmarshal([]byte(raw), &fields), raw)
	return fields
}

// JSONFields is the top-level fields of the JSON object v writes.
func JSONFields(tb testing.TB, v json.Marshaler) map[string]json.RawMessage {
	tb.Helper()
	return JSONFieldsOf(tb, JSONOf(tb, v))
}

// JSONKeys are the keys of the JSON object v writes, sorted.
func JSONKeys(tb testing.TB, v json.Marshaler) []string {
	tb.Helper()
	keys := lo.Keys(JSONFields(tb, v))
	slices.Sort(keys)
	return keys
}
