package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const ruleCategory = `{"kind":"property","of":{"kind":"trigger"},"key":"categories","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
	{"kind":"property","test":{"kind":"text","operator":"eq","value":"outdoors"}}
]}}}`

func TestRuleListConditionRoundTripsBetweenSiteAndExternalAPI(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	site := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	bearer := env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	external := env.ExternalWithToken(t, bearer)
	const condition = `{"kind":"group","combinator":"and","entries":[` + ruleCategory + `]}`

	created, err := site.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("Outdoor categories"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "list_checkout"),
		Actions:   []siteapi.SiteRuleActionInput{tagAction(siteapi.RuleActionTypeApplyTag, "outdoors")},
		Condition: siteapi.NewOptRuleConditionInput(testhelper.ConditionInput[siteapi.RuleConditionInput](t, condition)),
	}, siteapi.SiteRulesCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	id := externalapi.EntityID(created.ID)
	read, err := external.RulesGet(ctx, externalapi.RulesGetParams{RuleID: id})
	require.NoError(t, err)
	readDraft, ok := read.Response.Draft.Get()
	require.True(t, ok)
	readCondition := testhelper.JSONOf(t, &readDraft.Condition)
	assert.JSONEq(t, condition, readCondition)

	const edited = `{"kind":"group","combinator":"and","entries":[
		{"kind":"property","of":{"kind":"trigger"},"key":"categories","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"property","test":{"kind":"text","operator":"eq","value":"camping"}}
		]}}}
	]}`
	patch := &externalapi.UpdateRuleInput{
		Condition: externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t, edited)),
	}
	// test writes: the external update changes the same draft that the frontend reads below.
	updated, err := external.RulesUpdate(ctx, patch, externalapi.RulesUpdateParams{
		RuleID: id, IfMatch: testhelper.ETag(int64(read.Response.Revision)),
	})
	require.NoError(t, err)

	const invalid = `{"kind":"group","combinator":"and","entries":[
		{"kind":"property","of":{"kind":"trigger"},"key":"categories","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"group","combinator":"or","entries":[
				{"kind":"property","key":"subcategories","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[]}}}
			]}
		]}}}
	]}`
	const path = "condition.entries[0].test.filter.entries[0].entries[0].test"
	var nested map[string]any
	require.NoError(t, json.Unmarshal([]byte(invalid), &nested))
	corrupt := testhelper.EditBody(func(body map[string]any) { body["condition"] = nested })
	badSite := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(corrupt))
	badExternal := env.ExternalVia(t, bearer, externalapi.WithRequestEditor(corrupt))
	update := ruleEdit(t, site, created.ID)
	_, err = badSite.SiteRulesUpdate(ctx, &update, siteapi.SiteRulesUpdateParams{WorkspaceID: ws, RuleID: created.ID})
	siteProblem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(siteProblem.Fields), path)
	// test writes: the external update also refuses the nested list without overwriting the draft.
	_, err = badExternal.RulesUpdate(ctx, patch, externalapi.RulesUpdateParams{
		RuleID: id, IfMatch: testhelper.ETag(int64(updated.Response.Revision)),
	})
	externalProblem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(externalProblem.Errors), testhelper.FieldPointer(path))

	saved, err := site.SiteRulesGet(ctx, siteapi.SiteRulesGetParams{WorkspaceID: ws, RuleID: created.ID})
	require.NoError(t, err)
	savedDraft, ok := saved.Draft.Get()
	require.True(t, ok)
	savedCondition := testhelper.JSONOf(t, &savedDraft.Condition)
	assert.JSONEq(t, edited, savedCondition)
	assert.Equal(t, int64(updated.Response.Revision), int64(saved.Revision))
}

func TestRuleFiresOnlyForTheCurrentEventsListAndItsContact(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	site := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	intake := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	const action = "outdoor_list_checkout"

	record := func(email, body string) {
		t.Helper()
		var props externalapi.JSONObject
		require.NoError(t, json.Unmarshal([]byte(body), &props))
		// test writes: each recorded purchase is evaluated for a Firing by the published Rule.
		recorded, err := intake.EventsCreate(ctx, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{
			SubjectID: externalapi.NewOptNilString("user:" + email), Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)), Action: action,
			Properties: externalapi.NewOptNilJSONObject(props),
		}}}, externalapi.EventsCreateParams{})
		require.NoError(t, err)
		statuses := lo.Map(recorded.Results, func(result externalapi.EventResult, _ int) externalapi.EventResultStatus {
			return result.Status
		})
		require.Equal(t, []externalapi.EventResultStatus{externalapi.EventResultStatusAccepted}, statuses)
	}
	const qualifying = `{"status":"paid","categories":["books","outdoors"],"products":[{"sku":"Y","quantity":2}]}`
	params := siteapi.SiteRuleFiringsListParams{WorkspaceID: ws, RuleID: testhelper.EID[siteapi.EntityID](fixtures.RuleOutdoorPurchasesID)}

	record(fixtures.ContactAliceEmail, qualifying)
	env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{})
	first, err := site.SiteRuleFiringsList(ctx, params)
	require.NoError(t, err)
	contacts := lo.Map(first.Items, func(firing siteapi.RuleFiringResource, _ int) siteapi.EntityID {
		return firing.ContactID
	})
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.ContactAliceID)}, contacts)
	assert.Equal(t, action, first.Items[0].Action)

	record(fixtures.ContactAliceEmail, `{"status":"paid","categories":["outdoors"],"products":[{"sku":"Y","quantity":"2"}]}`)
	record(fixtures.ContactAliceEmail, `{"status":"paid","categories":["books"],"products":[{"sku":"Y","quantity":2}]}`)
	record(fixtures.ContactAliceEmail, `{"status":"pending","categories":["outdoors"],"products":[{"sku":"Y","quantity":2}]}`)
	record(fixtures.ContactBobEmail, qualifying)
	env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{})
	read, err := site.SiteRuleFiringsList(ctx, params)
	require.NoError(t, err)
	firings := lo.Map(read.Items, func(firing siteapi.RuleFiringResource, _ int) siteapi.EntityID {
		return firing.ID
	})
	assert.Equal(t, []siteapi.EntityID{first.Items[0].ID}, firings)
}
