package condition_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestARefusedConditionHasNoEnglishReasonInRussian(t *testing.T) {
	filter := filterOf(prop("newValue", leaf{"kind": "list", "filter": groupOf("and", false)}))

	_, err := condition.CompileSelectedEventFilter(systemevent.ContactFieldChanged, nil, filter)

	var refusal *validation.FieldsError
	require.ErrorAs(t, err, &refusal)
	assert.Contains(t, refusal.Reasons().In(i18n.Russian), "свойство «newValue» не поддерживает эту проверку")
	assert.Contains(t, refusal.Reasons().In(i18n.English), `property "newValue" does not accept this test`)
}
