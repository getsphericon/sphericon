package forgotten_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/forgotten"
)

func TestATextRepeatsAValueInAnyCaseAndEscaping(t *testing.T) {
	values := forgotten.Of("r&d+news@example.com", "", "+14155550100")
	for _, text := range []string{
		"r&d+news@example.com", "R&D+News@Example.com", "https://example.com/?e=r%26d%2Bnews%40example.com",
		"https://example.com/?e=r%26d+news%40example.com", "https://example.com/?p=%2B14155550100",
	} {
		assert.True(t, values.In(text), text)
	}
	for _, text := range []string{"", "100% other@example.com", "14155550100"} {
		assert.False(t, values.In(text), text)
	}
}

func TestPropertiesLoseOnlyWhatRepeatsAValue(t *testing.T) {
	kept := forgotten.Of("ann@example.com").Without(map[string]any{
		"plan": "gold", "count": 2.0, "destination": "Ann@example.com", "ann@example.com": true,
		"order": map[string]any{"total": 5.0, "email": "ann@example.com"},
		"cc":    []any{"bob@example.com", map[string]any{"to": "ann@example.com"}},
		"tags":  []any{"new"},
	})

	assert.Equal(t, map[string]any{"plan": "gold", "count": 2.0, "order": map[string]any{"total": 5.0}, "tags": []any{"new"}}, kept)
}

// A number is no text: it stays, with its digits, whether properties were decoded with numbers as
// float64 or as json.Number.
func TestANumberRepeatsNoValue(t *testing.T) {
	values := forgotten.Of("14155550100")
	properties := map[string]any{"float": 14155550100.0, "exact": json.Number("14155550100"), "list": []any{json.Number("14155550100")}}

	assert.False(t, values.Within(properties))
	assert.Equal(t, properties, values.Without(properties))
}

func TestPropertiesRepeatAValueAtAnyDepth(t *testing.T) {
	values := forgotten.Of("ann@example.com")
	for _, properties := range []map[string]any{
		{"ann@example.com": true},
		{"order": map[string]any{"email": "ann@example.com"}},
		{"cc": []any{map[string]any{"to": "Ann@example.com"}}},
	} {
		assert.True(t, values.Within(properties), properties)
	}
	assert.False(t, values.Within(map[string]any{"plan": "gold"}))
	assert.False(t, values.Within(nil))
}

func TestNoValueIsRepeatedNowhere(t *testing.T) {
	assert.False(t, forgotten.Of("").In("anything"))
}
