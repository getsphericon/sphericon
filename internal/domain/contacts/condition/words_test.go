package condition_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestARefusedConditionHasNoEnglishReasonInSpanish(t *testing.T) {
	filter := filterOf(prop("newValue", leaf{"kind": "list", "filter": groupOf("and", false)}))

	_, err := condition.CompileSelectedEventFilter(systemevent.ContactFieldChanged, nil, filter)

	var refusal *condition.RefusalError
	require.ErrorAs(t, err, &refusal)
	wrongTest := i18n.TIn(i18n.Spanish, i18n.ReasonsPropertyWrongTest, map[string]any{"Key": "newValue"})
	assert.Contains(t, refusal.MessageIn(i18n.Spanish), wrongTest)
	assert.Contains(t, refusal.MessageIn(i18n.English), `property "newValue" does not accept this test`)
}
