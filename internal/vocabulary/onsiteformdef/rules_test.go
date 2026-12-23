package onsiteformdef_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

func TestStoredRulesAreReadWithTheirEnumMembers(t *testing.T) {
	var got onsiteformdef.Rules
	stored := `{"device":"mobile","visitor":"returning","priority":"low","closeFrequency":"afterDays",` +
		`"urlInclude":{"operator":"startsWith","value":"/pricing"}}`

	require.NoError(t, json.Unmarshal([]byte(stored), &got))

	assert.Equal(t, onsiteformdef.DeviceMobile, got.Device)
	assert.Equal(t, onsiteformdef.VisitReturning, got.Visitor)
	assert.Equal(t, onsiteformdef.PriorityLow, got.Priority)
	assert.Equal(t, onsiteformdef.CloseAfterDays, got.CloseFrequency)
	assert.Equal(t, onsiteformdef.MatchStartsWith, got.URLInclude.Operator)
}

func TestRulesThatLeaveAnEnumOutAreReadEmpty(t *testing.T) {
	var got onsiteformdef.Rules

	require.NoError(t, json.Unmarshal([]byte(`{"delaySeconds":3}`), &got))

	assert.Empty(t, got.Device)
	assert.Empty(t, got.Priority)
}

// A stored value outside an enum is refused when the document is read, so no later mapping meets it.
func TestStoredRulesWithAValueOutsideAnEnumAreRefused(t *testing.T) {
	for name, stored := range map[string]string{
		"device":         `{"device":"tablet"}`,
		"visitor":        `{"visitor":"lapsed"}`,
		"priority":       `{"priority":"urgent"}`,
		"closeFrequency": `{"closeFrequency":"hourly"}`,
		"urlMatch":       `{"urlInclude":{"operator":"regex","value":"x"}}`,
	} {
		var got onsiteformdef.Rules

		assert.ErrorContains(t, json.Unmarshal([]byte(stored), &got), "is no onsiteformdef.", name)
	}
}
