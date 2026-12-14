package ruleaction_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// A stored http Action holds its call's fields beside its type and id, and reads back as it was;
// an Action of another type writes none of them.
func TestAStoredActionRoundTripsWithItsCallFlat(t *testing.T) {
	stored := `[{"type":"http","id":"01JDQ8Z6N8Q3W5X7Y9A1B2C3D4","url":"sealed-u","body":"{}",` +
		`"headers":[{"name":"Authorization","value":"sealed-h"}],"secret":"sealed-s"},` +
		`{"type":"apply_tag","tag":"vip"}]`
	var actions []ruleaction.Action
	require.NoError(t, json.Unmarshal([]byte(stored), &actions))

	assert.Equal(t, []ruleaction.Action{
		{Type: ruleaction.HTTP, ID: "01JDQ8Z6N8Q3W5X7Y9A1B2C3D4",
			URL: "sealed-u", Body: "{}", Headers: []httpspec.Header{{Name: "Authorization", Value: "sealed-h"}}, Secret: "sealed-s"},
		{Type: ruleaction.ApplyTag, Tag: "vip"},
	}, actions)
	written, err := json.Marshal(actions)
	require.NoError(t, err)
	assert.JSONEq(t, stored, string(written))
}

// ClearSecret is an instruction to the save, never stored.
func TestClearSecretIsNotStored(t *testing.T) {
	written, err := json.Marshal(ruleaction.Action{Type: ruleaction.HTTP, ID: "a", URL: "u", Body: "{}", ClearSecret: true})

	require.NoError(t, err)
	assert.JSONEq(t, `{"type":"http","id":"a","url":"u","body":"{}"}`, string(written))
}
