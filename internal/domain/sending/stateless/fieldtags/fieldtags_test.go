package fieldtags_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/fieldtags"
)

// keysOf is the key of each value the tags hold, its parts joined by dots.
func keysOf(tags map[string]any) map[string]any {
	keys := map[string]any{}
	for part, value := range tags {
		group, nested := value.(map[string]any)
		if !nested {
			keys[part] = value
			continue
		}
		for rest, inner := range keysOf(group) {
			keys[part+"."+rest] = inner
		}
	}
	return keys
}

// Whatever the keys, each field is under the parts of its key with its value, but for the ones
// another key begins, and the fields are left as they were.
func TestEveryFieldIsUnderItsKeyUnlessAnotherKeyBeginsIt(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		numbers := rapid.MapOf(rapid.StringMatching(`[ab.-]{1,6}`), rapid.Int()).Draw(t, "fields")
		fields := lo.MapValues(numbers, func(n int, _ string) any { return n })
		given := maps.Clone(fields)
		want := lo.PickBy(fields, func(key string, _ any) bool {
			return lo.NoneBy(lo.Keys(fields), func(other string) bool { return strings.HasPrefix(key, other+".") })
		})

		tags := fieldtags.Of(fields)

		got := keysOf(tags)
		assert.Equal(t, want, got)
		assert.Equal(t, given, fields)
	})
}

// An object a field holds is its value: no other field is put into it.
func TestAFieldIsNotPutIntoTheObjectOfAnother(t *testing.T) {
	plan := map[string]any{"tier": "gold"}
	fields := map[string]any{"crm.plan": plan, "crm.plan.name": "Pro plan", "crm.plan.tier.level": 2.0, "crm.stage": "lead"}

	tags := fieldtags.Of(fields)

	assert.Equal(t, map[string]any{"crm": map[string]any{"plan": map[string]any{"tier": "gold"}, "stage": "lead"}}, tags)
	assert.Equal(t, map[string]any{"tier": "gold"}, plan)
}

// A tag holds at most 8 KiB, so a longer key has none.
func TestAKeyLongerThanATagHasNone(t *testing.T) {
	longest := strings.Repeat("a", 8<<10)
	fields := map[string]any{longest: "kept", longest + "b": "too long", strings.Repeat("c.", 8<<10) + "d": "too deep"}

	tags := fieldtags.Of(fields)

	assert.Equal(t, map[string]any{longest: "kept"}, tags)
}
