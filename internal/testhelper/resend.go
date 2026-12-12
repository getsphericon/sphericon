package testhelper

import (
	"encoding/json"
	"slices"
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
