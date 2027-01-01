package rules_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// A Set field is saved only when its Custom field is in the Workspace's catalogue (a core attribute
// is not one, and none is created), its literal is a value the field's type reads, and a property
// is read from the Event the Rule fired on (ADR 0125).
func TestASetFieldIsSavedOnlyWhenItsFieldAndItsValueFit(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*rules.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)
	create := func(a ruleaction.Action) error {
		// test writes: the Create under test: a Set field is checked against the catalogue and the field's type
		_, err := m.Create(t.Context(), s, rules.CreateInput{Name: "Setter", TriggerEvents: testhelper.RuleMatchers("x"), Actions: []ruleaction.Action{a}})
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

	require.ErrorIs(t, create(set("no_such_field", literal("x"))), rules.ErrInvalid, "not in the catalogue")
	require.ErrorIs(t, create(set("email", literal("a@example.com"))), rules.ErrInvalid, "a core attribute")
	require.ErrorIs(t, create(set("courses_completed", literal("42"))), rules.ErrInvalid, `"42" is no number`)
	require.ErrorIs(t, create(set("plan", literal(nil))), rules.ErrInvalid, "null is read by no type")
	require.ErrorIs(t, create(set("plan", literal(map[string]any{"a": 1.0}))), rules.ErrInvalid, "an object")
	require.ErrorIs(t, create(set("trial_ends_at", literal("soon"))), rules.ErrInvalid, "no date")
	require.ErrorIs(t, create(set("plan", property(conditiontree.SourceAwaited, "plan"))), rules.ErrInvalid, "a Rule has no awaited Event")
	require.ErrorIs(t, create(set("plan", property(conditiontree.SourceHttp, "plan"))), rules.ErrInvalid, "a Rule has no HTTP step")
	require.ErrorIs(t, create(set("plan", property(conditiontree.SourceTrigger, " "))), rules.ErrInvalid, "no key")
	require.ErrorIs(t, create(set("plan", ruleaction.Value{})), rules.ErrInvalid, "no value")
}

// A Rule's Set field and an Automation's Set field step skip a refused field write for the same
// reasons, whatever wraps the contacts module's sentinel; any other error is a failure.
func TestAFieldWriteRefusalIsSkippedForTheReasonOfItsKind(t *testing.T) {
	for err, want := range map[error]automationstep.SkipReason{
		contacts.ErrNoSuchProperty:      automationstep.SkipNoProperty,
		contacts.ErrCustomFieldType:     automationstep.SkipTypeMismatch,
		contacts.ErrCustomFieldNotFound: automationstep.SkipNoField,
	} {
		reason, skipped := rules.FieldWriteSkip(fmt.Errorf("write: %w", err))
		assert.True(t, skipped)
		assert.Equal(t, want, reason)
	}
	_, skipped := rules.FieldWriteSkip(errors.New("the Contact is gone"))
	assert.False(t, skipped, "any other error is a failure, not a skip")
}
