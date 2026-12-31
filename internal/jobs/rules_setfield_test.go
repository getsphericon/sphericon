package jobs_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// setField is a Set field Action of a Rule on the Custom field key.
func setField(key string, value ruleaction.Value) ruleaction.Action {
	return ruleaction.Action{Type: ruleaction.SetField, Field: key, Value: value}
}

func literal(v any) ruleaction.Value { return ruleaction.Value{Kind: ruleaction.Literal, Literal: v} }

func fromEvent(key string) ruleaction.Value {
	return ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceTrigger, Key: key}
}

// setFieldRule publishes a Rule on "plan_chosen" whose Actions are the given ones.
func setFieldRule(t *testing.T, env *testhelper.TestEnv, actions ...ruleaction.Action) *ent.Rule {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*rules.Module](env)
	// test writes: the Rule under test is made and published through the module that owns it
	r, err := m.Create(ctx, s, rules.CreateInput{Name: "Set the plan", TriggerEvents: testhelper.RuleMatchers("plan_chosen"), Actions: actions})
	require.NoError(t, err)
	// test writes: the Publish under test of a Rule with a Set field
	_, err = m.Publish(ctx, s, r.ID, env.RuleRevision(ctx, t, r.ID))
	require.NoError(t, err)
	return r
}

// fireOn hands an Event of "plan_chosen" to the Rule module and runs the Actions of the Firing it
// wrote; a redelivered Event (the same sourceID) writes none and returns the Firing it wrote before.
func fireOn(t *testing.T, env *testhelper.TestEnv, contactID int64, sourceID string, properties map[string]any) *ent.RuleFiring {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*rules.Module](env)
	// test writes: evaluating the Event and running the Actions, as the two jobs do, is the step under test
	fired, err := m.Evaluate(ctx, s, rules.Event{ContactID: contactID, Action: "plan_chosen", SourceID: sourceID, RecordedAt: time.Now().Add(time.Minute), Properties: properties})
	require.NoError(t, err)
	if len(fired) == 0 {
		return env.Unscoped.RuleFiring.Query().Where(rulefiring.ContactID(contactID), rulefiring.SourceID(sourceID)).OnlyX(ctx)
	}
	// test writes: running the Firing's Actions, as the Actions job does, is the step under test
	require.NoError(t, rules.NewRunner(m, ruleEnroller(env), ruleOptOuter(env)).Run(ctx, s, fired[0]))
	return env.Unscoped.RuleFiring.GetX(ctx, fired[0])
}

func fieldOf(t *testing.T, env *testhelper.TestEnv, key string) any {
	t.Helper()
	c, err := testhelper.Module[*contacts.Module](env).Get(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.ContactBobID)
	require.NoError(t, err)
	return c.CustomFields[key]
}

func TestARulesSetFieldWithALiteralSetsTheFieldOnceAndAClearRemovesIt(t *testing.T) {
	env := testhelper.Setup(t)
	setFieldRule(t, env,
		setField(fixtures.CustomFieldAcmePlanKey, literal("pro")),
		setField(fixtures.CustomFieldAcmePlanKey, ruleaction.Value{Kind: ruleaction.Clear}))

	f := fireOn(t, env, fixtures.ContactBobID, "evt-1", nil)

	assert.Equal(t, []ruleaction.Result{
		{Type: ruleaction.SetField, Status: ruleaction.Succeeded}, {Type: ruleaction.SetField, Status: ruleaction.Succeeded},
	}, f.Results)
	assert.NotNil(t, f.CompletedAt, "the Firing is done")
	plan := fieldOf(t, env, fixtures.CustomFieldAcmePlanKey)
	changes := env.FieldChanges(t)
	assert.Nil(t, plan, "the clear removed the value the literal set")
	assert.Equal(t, []map[string]any{{"key": "plan", "value": "pro"}, {"key": "plan", "value": nil}}, changes)
}

func TestARulesSetFieldRecordsNothingForAValueTheFieldHolds(t *testing.T) {
	env := testhelper.Setup(t)
	setFieldRule(t, env, setField(fixtures.CustomFieldAcmePlanKey, literal("pro")))

	fireOn(t, env, fixtures.ContactBobID, "evt-1", nil)
	f := fireOn(t, env, fixtures.ContactBobID, "evt-2", nil)

	assert.Equal(t, ruleaction.Succeeded, f.Results[0].Status)
	changes := env.FieldChanges(t)
	assert.Equal(t, []map[string]any{{"key": "plan", "value": "pro"}}, changes, "the same value again records none")
}

func TestARulesSetFieldCopiesAPropertyOfTheEventItFiredOn(t *testing.T) {
	env := testhelper.Setup(t)
	setFieldRule(t, env,
		setField(fixtures.CustomFieldAcmePlanKey, fromEvent("plan")),
		setField("courses_completed", fromEvent("courses")))

	f := fireOn(t, env, fixtures.ContactBobID, "evt-1", map[string]any{"plan": "pro", "courses": 3})

	assert.Equal(t, ruleaction.Succeeded, f.Results[0].Status)
	assert.Equal(t, ruleaction.Succeeded, f.Results[1].Status)
	plan, courses := fieldOf(t, env, fixtures.CustomFieldAcmePlanKey), fieldOf(t, env, "courses_completed")
	assert.Equal(t, "pro", plan)
	assert.Equal(t, json.Number("3"), courses)
}

func TestASetFieldWithoutDataIsSkippedAndTheFiringIsDone(t *testing.T) {
	env := testhelper.Setup(t)
	setFieldRule(t, env,
		setField(fixtures.CustomFieldAcmePlanKey, fromEvent("plan")),
		setField("courses_completed", fromEvent("courses")),
		setField(fixtures.CustomFieldAcmePlanKey, literal("pro")))

	f := fireOn(t, env, fixtures.ContactBobID, "evt-1", map[string]any{"courses": "42"})

	assert.Equal(t, []ruleaction.Result{
		{Type: ruleaction.SetField, Status: ruleaction.Skipped, Detail: string(automationstep.SkipNoProperty)},
		{Type: ruleaction.SetField, Status: ruleaction.Skipped, Detail: string(automationstep.SkipTypeMismatch)},
		{Type: ruleaction.SetField, Status: ruleaction.Succeeded},
	}, f.Results, `"42" is no number, and the Action after a skip still runs`)
	assert.NotNil(t, f.CompletedAt)
	courses := fieldOf(t, env, "courses_completed")
	assert.Nil(t, courses)
}

func TestWhatARulesSetFieldRecordsFiresNoRule(t *testing.T) {
	env := testhelper.Setup(t)
	r := setFieldRule(t, env, setField(fixtures.CustomFieldAcmePlanKey, literal("pro")))

	fireOn(t, env, fixtures.ContactBobID, "evt-1", nil)

	changed := env.QueuedMessages(t, "contact.field_changed")
	causes := lo.Map(changed, func(m testhelper.QueuedMessage, _ int) string { return m.Envelope.CausedBy })
	assert.Equal(t, []string{fmt.Sprintf("rule:%d", r.ID)}, causes, "the Rules consumer skips what carries a Rule as its cause")
}

func TestARedeliveredEventChangesNothingMore(t *testing.T) {
	env := testhelper.Setup(t)
	setFieldRule(t, env, setField(fixtures.CustomFieldAcmePlanKey, fromEvent("plan")))
	first := fireOn(t, env, fixtures.ContactBobID, "evt-1", map[string]any{"plan": "pro"})

	// test writes: the same Event is delivered again after the field was changed by hand
	require.NoError(t, testhelper.Module[*contacts.Module](env).WriteField(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.ContactBobID, contacts.FieldWrite{Set: ruleaction.SetFieldMember{Field: fixtures.CustomFieldAcmePlanKey, Value: literal("free")}}))
	again := fireOn(t, env, fixtures.ContactBobID, "evt-1", map[string]any{"plan": "pro"})

	assert.Equal(t, first.ID, again.ID, "an Event fires a Rule once")
	plan := fieldOf(t, env, fixtures.CustomFieldAcmePlanKey)
	assert.Equal(t, "free", plan, "the redelivery wrote nothing")
}
