package site_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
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

// A Set field is one flat Action of the frontend's editor: its field, the kind of its value and the
// inputs of that kind. It reads back as it was saved, and sent back as read it saves the same.
func TestSiteRuleSetFieldRoundTripsAndSentBackAsReadChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	created, err := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("Set fields"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "plan_chosen"),
		Actions: []siteapi.SiteRuleActionInput{
			setFieldInput("courses_completed", siteapi.SetFieldValueKindLiteral, `3`, ""),
			setFieldInput("plan", siteapi.SetFieldValueKindProperty, "", "plan"),
			setFieldInput("is_trial", siteapi.SetFieldValueKindClear, "", ""),
		},
	}, siteapi.SiteRulesCreateParams{WorkspaceID: workspaceID})

	require.NoError(t, err)
	literal, copied, cleared := created.Actions[0], created.Actions[1], created.Actions[2]
	assert.Equal(t, siteapi.RuleActionTypeSetField, literal.Type)
	assert.Equal(t, "courses_completed", literal.Field)
	assert.Equal(t, siteapi.SetFieldValueKindLiteral, literal.ValueKind)
	assert.JSONEq(t, `3`, string(literal.Literal))
	assert.Equal(t, siteapi.SetFieldValueKindProperty, copied.ValueKind)
	assert.Equal(t, "plan", copied.PropertyKey)
	assert.Equal(t, siteapi.SetFieldValueKindClear, cleared.ValueKind)

	edit := testhelper.Resend[siteapi.SiteUpdateRuleInput](t, created)
	updated, err := c.SiteRulesUpdate(ctx, &edit, siteapi.SiteRulesUpdateParams{WorkspaceID: workspaceID, RuleID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, created.Actions, updated.Actions)
}

func TestSiteRuleRefusesASetFieldThatDoesNotFit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	for name, action := range map[string]siteapi.SiteRuleActionInput{
		"a field not in the catalogue": setFieldInput("no_such_field", siteapi.SetFieldValueKindClear, "", ""),
		"a core attribute":             setFieldInput("email", siteapi.SetFieldValueKindLiteral, `"a@example.com"`, ""),
		"a number given as text":       setFieldInput("courses_completed", siteapi.SetFieldValueKindLiteral, `"42"`, ""),
		"no literal":                   setFieldInput("plan", siteapi.SetFieldValueKindLiteral, "", ""),
		"a property without a key":     setFieldInput("plan", siteapi.SetFieldValueKindProperty, "", ""),
	} {
		_, err := c.SiteRulesCreate(t.Context(), &siteapi.SiteCreateRuleInput{
			Name: siteapi.NewOptName("Set fields"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "plan_chosen"), Actions: []siteapi.SiteRuleActionInput{action},
		}, siteapi.SiteRulesCreateParams{WorkspaceID: workspaceID})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest, name)
	}
}
