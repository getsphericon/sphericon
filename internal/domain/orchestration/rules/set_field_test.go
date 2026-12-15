package rules_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// A Set field is saved only when its Custom field is in the Workspace's catalogue (a core attribute
// is not one, and none is created), its literal is a value the field's type reads, and a property
// is read from the Event the Rule fired on (ADR 0125).
func TestASetFieldIsSavedOnlyWhenItsFieldAndItsValueFit(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*rules.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	create := func(a ruleaction.Action) error {
		// test writes: the Create under test: a Set field is checked against the catalogue and the field's type
		_, err := m.Create(t.Context(), s, rules.CreateInput{Name: "Setter", TriggerEvents: []string{"x"}, Actions: []ruleaction.Action{a}})
		return err
	}
	set := func(key string, v ruleaction.Value) ruleaction.Action {
		return ruleaction.Action{Type: ruleaction.SetField, Field: key, Value: v}
	}
	literal := func(v any) ruleaction.Value { return ruleaction.Value{Kind: ruleaction.Literal, Literal: v} }
	property := func(source conditiontree.Source, key string) ruleaction.Value {
		return ruleaction.Value{Kind: ruleaction.Property, Source: source, Key: key}
	}

	require.NoError(t, create(set("plan", literal("pro"))))
	require.NoError(t, create(set("courses_completed", literal(3.0))))
	require.NoError(t, create(set("is_trial", literal(false))))
	require.NoError(t, create(set("trial_ends_at", literal("2027-01-31"))))
	require.NoError(t, create(set("plan", ruleaction.Value{Kind: ruleaction.Clear})))
	require.NoError(t, create(set("plan", property(conditiontree.SourceTrigger, "plan"))))

	assert.ErrorIs(t, create(set("no_such_field", literal("x"))), rules.ErrInvalid, "not in the catalogue")
	assert.ErrorIs(t, create(set("email", literal("a@example.com"))), rules.ErrInvalid, "a core attribute")
	assert.ErrorIs(t, create(set("courses_completed", literal("42"))), rules.ErrInvalid, `"42" is no number`)
	assert.ErrorIs(t, create(set("plan", literal(nil))), rules.ErrInvalid, "null is read by no type")
	assert.ErrorIs(t, create(set("plan", literal(map[string]any{"a": 1.0}))), rules.ErrInvalid, "an object")
	assert.ErrorIs(t, create(set("trial_ends_at", literal("soon"))), rules.ErrInvalid, "no date")
	assert.ErrorIs(t, create(set("plan", property(conditiontree.SourceAwaited, "plan"))), rules.ErrInvalid, "a Rule has no awaited Event")
	assert.ErrorIs(t, create(set("plan", property(conditiontree.SourceHttp, "plan"))), rules.ErrInvalid, "a Rule has no HTTP step")
	assert.ErrorIs(t, create(set("plan", property(conditiontree.SourceTrigger, " "))), rules.ErrInvalid, "no key")
	assert.ErrorIs(t, create(set("plan", ruleaction.Value{})), rules.ErrInvalid, "no value")
}
