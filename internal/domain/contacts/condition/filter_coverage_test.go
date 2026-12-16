package condition_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

func TestARequiredTextPredicateDecidesTheResultOfAnOtherwiseUnknownGroup(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		const requiredKey = "required"
		operator := rapid.SampledFrom([]conditiontree.TextOperator{
			conditiontree.TextContains, conditiontree.TextBeginsWith, conditiontree.TextEq, conditiontree.TextNeq,
		}).Draw(rt, "operator")
		matchesNonempty := operator != conditiontree.TextEq
		not := rapid.Bool().Draw(rt, "negation")
		combinators := map[bool]conditiontree.Combinator{false: conditiontree.And, true: conditiontree.Or}
		combinator := combinators[matchesNonempty]
		filter := conditiontree.EventFilter{Group: groupOf(combinator, not,
			prop("other", text("eq", "a possible value")),
			prop(requiredKey, text(string(operator), "")),
		)}

		covers := condition.FilterCoversNonemptyTextProperties(filter, requiredKey)

		assert.Equal(rt, matchesNonempty != not, covers)
	})
}
