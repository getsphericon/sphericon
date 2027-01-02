package external_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/rule"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// applyTagAction is an apply_tag Action of a Rule as a request writes it.
func applyTagAction(tag string) externalapi.RuleActionInput {
	return externalapi.RuleActionInput{OneOf: externalapi.NewApplyTagActionInputRuleActionInputSum(
		externalapi.ApplyTagActionInput{Type: externalapi.ApplyTagActionInputTypeApplyTag, Tag: tag})}
}

// applyTagOf is the Tag of a Rule's apply_tag Action as the API reads it.
func applyTagOf(t *testing.T, a *externalapi.RuleAction) string {
	t.Helper()
	tag, ok := a.OneOf.GetApplyTagAction()
	require.True(t, ok, "an apply_tag Action, by its type")
	return tag.Tag
}

// setFieldAction is a set_field Action of a Rule as a request writes it.
func setFieldAction(field string, value externalapi.SetFieldValueInput) externalapi.RuleActionInput {
	return externalapi.RuleActionInput{OneOf: externalapi.NewSetFieldActionInputRuleActionInputSum(
		externalapi.SetFieldActionInput{Type: externalapi.SetFieldActionInputTypeSetField, Field: field, Value: value})}
}

func setFieldLiteral(raw string) externalapi.SetFieldValueInput {
	return externalapi.SetFieldValueInput{OneOf: externalapi.NewSetFieldLiteralInputSetFieldValueInputSum(
		externalapi.SetFieldLiteralInput{Kind: externalapi.SetFieldLiteralInputKindLiteral, Value: jx.Raw(raw)})}
}

func setFieldFromEvent(key string) externalapi.SetFieldValueInput {
	return externalapi.SetFieldValueInput{OneOf: externalapi.NewSetFieldPropertyInputSetFieldValueInputSum(externalapi.SetFieldPropertyInput{
		Kind: externalapi.SetFieldPropertyInputKindProperty, Key: key,
		Subject: externalapi.RulePropertySourceInput{OneOf: externalapi.NewTriggerSourceInputRulePropertySourceInputSum(
			externalapi.TriggerSourceInput{Kind: externalapi.TriggerSourceInputKindTrigger})}})}
}

func setFieldClear() externalapi.SetFieldValueInput {
	return externalapi.SetFieldValueInput{OneOf: externalapi.NewSetFieldClearInputSetFieldValueInputSum(
		externalapi.SetFieldClearInput{Kind: externalapi.SetFieldClearInputKindClear})}
}

func createSetFieldRule(t *testing.T, client *externalapi.Client, actions ...externalapi.RuleActionInput) (*externalapi.RuleResource, error) {
	t.Helper()
	// test writes: the Create under test of a Rule whose Actions set Custom fields
	res, err := client.RulesCreate(t.Context(), &externalapi.CreateRuleInput{Name: "Set fields", TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "plan_chosen"), Actions: actions}, externalapi.RulesCreateParams{})
	if err != nil {
		return nil, err
	}
	return &res.Response, nil
}

// A Set field round trips through /api: its literal, its clear and its copy of a property of the
// Event the Rule fired on read back as they were saved.
func TestExternalRulesRoundTripASetField(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)

	created, err := createSetFieldRule(t, author,
		setFieldAction("plan", setFieldLiteral(`"pro"`)),
		setFieldAction("courses_completed", setFieldFromEvent("courses")),
		setFieldAction("is_trial", setFieldClear()))

	require.NoError(t, err)
	draft, ok := created.Draft.Get()
	require.True(t, ok)
	type setField struct {
		field string
		value externalapi.SetFieldValueSum
	}
	read := lo.Map(draft.Actions, func(a externalapi.RuleAction, _ int) setField {
		set, isSet := a.OneOf.GetSetFieldAction()
		require.True(t, isSet, "a set_field Action, by its type")
		return setField{set.Field, set.Value.OneOf}
	})
	trigger := externalapi.RulePropertySource{OneOf: externalapi.NewTriggerSourceRulePropertySourceSum(externalapi.TriggerSource{Kind: externalapi.TriggerSourceKindTrigger})}
	assert.Equal(t, []setField{
		{"plan", externalapi.NewSetFieldLiteralSetFieldValueSum(externalapi.SetFieldLiteral{Kind: externalapi.SetFieldLiteralKindLiteral, Value: jx.Raw(testhelper.JSONString("pro"))})},
		{"courses_completed", externalapi.NewSetFieldPropertySetFieldValueSum(externalapi.SetFieldProperty{Kind: externalapi.SetFieldPropertyKindProperty, Subject: trigger, Key: "courses"})},
		{"is_trial", externalapi.NewSetFieldClearSetFieldValueSum(externalapi.SetFieldClear{Kind: externalapi.SetFieldClearKindClear})},
	}, read)
}

// A Set field naming a Custom field the catalogue lacks, a core attribute, or a literal the field's
// type does not read is refused on save, as is a field the contract does not hold at any depth.
func TestExternalRulesRefuseASetFieldThatDoesNotFit(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	extra := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		action := body["actions"].([]any)[0].(map[string]any)
		action["value"].(map[string]any)["extra"] = true
	})))

	for name, tc := range map[string]struct {
		client *externalapi.Client
		action externalapi.RuleActionInput
		fields []string
	}{
		"a field not in the catalogue": {author, setFieldAction("no_such_field", setFieldLiteral(`"x"`)), []string{"/actions/0/field"}},
		"a core attribute":             {author, setFieldAction("email", setFieldLiteral(`"a@example.com"`)), []string{"/actions/0/field"}},
		"a number given as text":       {author, setFieldAction("courses_completed", setFieldLiteral(`"42"`)), []string{"/actions/0/field"}},
		"null":                         {author, setFieldAction("plan", setFieldLiteral(`null`)), []string{"/actions/0/field"}},
		"a field the contract lacks":   {extra, setFieldAction("plan", setFieldLiteral(`"pro"`)), []string{"/actions/0/value/extra"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := createSetFieldRule(t, tc.client, tc.action)

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, tc.fields, slices.Collect(maps.Keys(testhelper.FieldDetails(refused.Errors))))
			stored := env.Unscoped.Rule.Query().Where(rule.WorkspaceID(fixtures.AcmeID), rule.Name("Set fields")).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

// A Rule copies a property of the Event it fired on only: an `awaited` or an `http` subject, which
// the places of an Automation have, is refused by the contract.
func TestExternalRulesRefuseASetFieldThatReadsAnAutomationsSubject(t *testing.T) {
	for _, kind := range []string{"awaited", "http"} {
		t.Run(kind, func(t *testing.T) {
			env := testhelper.Setup(t)
			edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				subject := body["actions"].([]any)[0].(map[string]any)["value"].(map[string]any)["subject"].(map[string]any)
				subject["kind"], subject["name"] = kind, "paid"
			})))

			_, err := createSetFieldRule(t, edited, setFieldAction("plan", setFieldFromEvent("plan")))

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		})
	}
}
