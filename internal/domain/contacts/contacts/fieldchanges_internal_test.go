package contacts

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
)

// A write enrich lets through publishes exactly the Custom field changes it found: enriches and
// publishFieldChanges read one change set (changedFields), so a value one counts as unchanged the
// other never records, and the other way round.
func TestEnrichesAgreesWithTheCustomFieldChangesItPublishes(t *testing.T) {
	stored := map[string]any{"plan": "pro", "seats": float64(4), "vip": true, "note": nil}
	for name, tc := range map[string]struct {
		typed   map[string]any
		changed []string
	}{
		"nothing given":                   {typed: nil, changed: nil},
		"the same values":                 {typed: map[string]any{"plan": "pro", "vip": true}, changed: nil},
		"a number read back as stored":    {typed: map[string]any{"seats": 4}, changed: nil},
		"a json number read back":         {typed: map[string]any{"seats": json.Number("4")}, changed: nil},
		"a null where none is stored":     {typed: map[string]any{"note": nil, "other": nil}, changed: nil},
		"another value":                   {typed: map[string]any{"plan": "free"}, changed: []string{"plan"}},
		"a value where none is stored":    {typed: map[string]any{"note": "x"}, changed: []string{"note"}},
		"a new key beside an unchanged":   {typed: map[string]any{"plan": "pro", "zeta": 1, "alpha": 2}, changed: []string{"alpha", "zeta"}},
		"a number that is another number": {typed: map[string]any{"seats": 5}, changed: []string{"seats"}},
	} {
		t.Run(name, func(t *testing.T) {
			existing := &ent.Contact{CustomFields: stored}
			after := lo.Assign(stored, tc.typed)

			assert.Equal(t, tc.changed, append([]string(nil), changedFields(stored, after)...), "the change set")
			assert.Equal(t, tc.changed != nil, enriches(existing, UpsertInput{}, Core{}, tc.typed),
				"the write goes through exactly when the change set is not empty")
		})
	}
}
