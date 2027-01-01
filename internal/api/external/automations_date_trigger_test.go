package external_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/getsphericon/sphericon/ent/rule"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A date Trigger as a client writes it (ADR 0126): "3 days before" each birthday, at 10:00.
const birthdayTrigger = `{"kind":"date","field":{"kind":"birthday"},"recurrence":"yearly","offsetDays":-3,"localTime":"10:00"}`

// A date Trigger round-trips through /api by its kind: written on create and read back on the draft.
func TestExternalDateTriggerRoundTrips(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := &externalapi.CreateAutomationInput{Name: "Birthday", Trigger: testhelper.ConditionInput[externalapi.AutomationTriggerInput](t, birthdayTrigger)}

	created, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	stored := testhelper.JSONOf(t, &created.Response.Draft.Value.Trigger)
	assert.JSONEq(t, birthdayTrigger, stored)
	assertStoredAutomation(t, env, &created.Response, "Birthday")
}

// An update replaces the draft's Trigger with one on a datetime Custom field.
func TestExternalDateTriggerReplacesADraftsTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	trialEnds := `{"kind":"date","field":{"kind":"customField","key":"trial_ends_at"},"recurrence":"once","offsetDays":0,"localTime":"09:30"}`
	form := &externalapi.UpdateAutomationInput{Trigger: externalapi.NewOptAutomationTriggerInput(testhelper.ConditionInput[externalapi.AutomationTriggerInput](t, trialEnds))}
	params := externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationWinBackID), IfMatch: testhelper.ETag(1)}

	updated, err := c.AutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	stored := testhelper.JSONOf(t, &updated.Response.Draft.Value.Trigger)
	assert.JSONEq(t, trialEnds, stored)
	assertStoredAutomation(t, env, &updated.Response, fixtures.AutomationWinBackName)
}

// A date Trigger whose field holds no date it can recur on is refused (400): `once` on the
// birthday, which is always past, a Custom field of another type than datetime, and one the
// Workspace does not have.
func TestExternalDateTriggerRefusesAFieldWithNoOccurrence(t *testing.T) {
	for name, tc := range map[string]struct{ trigger, field string }{
		"once on the birthday":    {`{"kind":"date","field":{"kind":"birthday"},"recurrence":"once","offsetDays":0,"localTime":"10:00"}`, "/trigger"},
		"a string Custom field":   {`{"kind":"date","field":{"kind":"customField","key":"plan"},"recurrence":"yearly","offsetDays":0,"localTime":"10:00"}`, "/trigger/field"},
		"an unknown Custom field": {`{"kind":"date","field":{"kind":"customField","key":"renewal_at"},"recurrence":"yearly","offsetDays":0,"localTime":"10:00"}`, "/trigger/field"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)

			_, err := c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{Name: "Dated",
				Trigger: testhelper.ConditionInput[externalapi.AutomationTriggerInput](t, tc.trigger)}, externalapi.AutomationsCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			fields := slices.Collect(maps.Keys(testhelper.FieldDetails(refused.Errors)))
			assert.Equal(t, []string{tc.field}, fields)
			assertNoAutomationNamed(t, env, fixtures.AcmeID, "Dated")
		})
	}
}

// A date Trigger takes no Entry policy, cooldown or Enrollment key: each is refused with a 400
// naming its path (ADR 0148).
func TestExternalDateTriggerRefusesWhatItDoesNotTakeByItsPath(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field string
		value any
	}{
		{"an Entry policy", "entryPolicy", "again"},
		{"a cooldown", "cooldownHours", 2},
		{"an Enrollment key", "enrollmentKey", "order_id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				body["trigger"].(map[string]any)[tc.field] = tc.value
			})))

			_, err := edited.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{Name: "Dated",
				Trigger: testhelper.ConditionInput[externalapi.AutomationTriggerInput](t, birthdayTrigger)}, externalapi.AutomationsCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{testhelper.FieldPointer("trigger." + tc.field)}, slices.Collect(maps.Keys(testhelper.FieldDetails(refused.Errors))))
			assertNoAutomationNamed(t, env, fixtures.AcmeID, "Dated")
		})
	}
}

// A Rule's enroll action naming an Automation whose live version starts on a date is refused, by
// its save as by its Publish (ADR 0126): only the scheduler enrolls into it.
func TestExternalRuleSaveRefusesEnrollingIntoADateTriggeredAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)

	_, err := c.RulesCreate(t.Context(), &externalapi.CreateRuleInput{
		Name: "Enroll on a birthday", TriggerEvents: testhelper.RuleTriggerInputs[externalapi.RuleTriggerEventInput](t, "checkout"),
		Actions: []externalapi.RuleActionInput{{OneOf: externalapi.NewEnrollActionInputRuleActionInputSum(externalapi.EnrollActionInput{
			Type: externalapi.EnrollActionInputTypeEnroll, AutomationID: entityIDString(fixtures.AutomationBirthdayGreetingID),
		})}},
	}, externalapi.RulesCreateParams{})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, fixtures.AutomationBirthdayGreetingName)
	stored := env.Unscoped.Rule.Query().Where(rule.WorkspaceID(fixtures.AcmeID), rule.Name("Enroll on a birthday")).IDsX(t.Context())
	assert.Empty(t, stored)
}

// Publishing a date Trigger on an Automation an active Rule enrolls into is refused, naming the Rule
// (ADR 0126): the refusal holds from both sides. The Jobs greeting inactive has a date Trigger
// drafted, and the Rule "Enroll in an inactive automation" enrolls into it.
func TestExternalPublishingADateTriggerAnActiveRuleEnrollsIntoIsRefusedNamingTheRule(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish)
	params := externalapi.AutomationsPublishParams{AutomationID: entityIDString(fixtures.AutomationJobsGreetingInactiveID), IfMatch: testhelper.ETag(1)}

	_, err := c.AutomationsPublish(t.Context(), params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Contains(t, refused.Detail.Value, fixtures.RuleEnrollInactiveAutomationName)
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationJobsGreetingInactiveID)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
}
