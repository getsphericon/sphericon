package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

func setFieldInput(field string, kind siteapi.SetFieldValueKind, literal, propertyKey string) siteapi.SiteRuleActionInput {
	a := siteapi.SiteRuleActionInput{
		Type: siteapi.RuleActionTypeSetField, Field: siteapi.NewOptString(field), ValueKind: siteapi.NewOptSetFieldValueKind(kind),
		PropertyKey: siteapi.NewOptString(propertyKey),
	}
	if literal != "" {
		a.Literal = jx.Raw(literal)
	}
	return a
}

func storedSetField(field string, value ruleaction.Value) ruleaction.Action {
	return ruleaction.Action{Type: ruleaction.SetField, Field: field, Value: value}
}

// A Set field is one flat Action of the frontend's editor: its field, the kind of its value and the
// inputs of that kind. It reads back as it was saved.
func TestSiteRuleSetFieldReadsBackAsItWasSaved(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.RuleBookID)}
	form := fakeNewRuleForm(gofakeit.New(1))
	form.Actions = []siteapi.SiteRuleActionInput{
		setFieldInput("courses_completed", siteapi.SetFieldValueKindLiteral, `3`, ""),
		setFieldInput("plan", siteapi.SetFieldValueKindProperty, "", "plan"),
		setFieldInput("is_trial", siteapi.SetFieldValueKindClear, "", ""),
	}

	created, err := rose.SiteRulesCreate(t.Context(), form, params)

	require.NoError(t, err)
	types := ruleActionTypes(created.Actions)
	require.Equal(t, []siteapi.RuleActionType{siteapi.RuleActionTypeSetField, siteapi.RuleActionTypeSetField, siteapi.RuleActionTypeSetField}, types)
	literal, copied, cleared := created.Actions[0], created.Actions[1], created.Actions[2]
	assert.Equal(t, "courses_completed", literal.Field)
	assert.Equal(t, siteapi.SetFieldValueKindLiteral, literal.ValueKind)
	literalValue := testhelper.JSONValue[int64](t, literal.Literal)
	assert.Equal(t, int64(3), literalValue)
	assert.Equal(t, "plan", copied.Field)
	assert.Equal(t, siteapi.SetFieldValueKindProperty, copied.ValueKind)
	assert.Equal(t, "plan", copied.PropertyKey)
	assert.Equal(t, "is_trial", cleared.Field)
	assert.Equal(t, siteapi.SetFieldValueKindClear, cleared.ValueKind)
	stored := definedRuleOf(t, env, testhelper.Key(created.ID))
	assert.Equal(t, []ruleaction.Action{
		storedSetField("courses_completed", ruleaction.Value{Kind: ruleaction.Literal, Literal: float64(3)}),
		storedSetField("plan", ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceTrigger, Key: "plan"}),
		storedSetField("is_trial", ruleaction.Value{Kind: ruleaction.Clear}),
	}, stored.Versions[0].Actions)
}

func TestSiteRuleRefusesASetFieldThatDoesNotFit(t *testing.T) {
	for name, tc := range map[string]struct {
		action siteapi.SiteRuleActionInput
		field  string
	}{
		"a field not in the catalogue": {setFieldInput("no_such_field", siteapi.SetFieldValueKindClear, "", ""), "actions[0].field"},
		"a core attribute":             {setFieldInput("email", siteapi.SetFieldValueKindLiteral, `"a@example.com"`, ""), "actions[0].field"},
		"a number given as text":       {setFieldInput("courses_completed", siteapi.SetFieldValueKindLiteral, `"42"`, ""), "actions[0].field"},
		"no literal":                   {setFieldInput("plan", siteapi.SetFieldValueKindLiteral, "", ""), "actions[0].field"},
		"a property without a key":     {setFieldInput("plan", siteapi.SetFieldValueKindProperty, "", ""), "actions[0].value.key"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
			params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.RuleBookID)}
			form := fakeNewRuleForm(gofakeit.New(1))
			form.Actions = []siteapi.SiteRuleActionInput{tc.action}

			_, err := rose.SiteRulesCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.field}, lo.Keys(refused.Fields))
		})
	}
}
