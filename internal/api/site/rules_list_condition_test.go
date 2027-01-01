package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

func TestSiteRuleSavesATestOfAListProperty(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookDraftID)}
	const camping = `{"kind":"property","of":{"kind":"trigger"},"key":"categories","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
		{"kind":"property","test":{"kind":"text","operator":"eq","value":"camping"}}
	]}}}`
	form := fakeRuleForm(gofakeit.New(1))
	form.Condition = ruleConditionOf(t, camping)

	updated, err := rose.SiteRulesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	saved := testhelper.JSONOf(t, &updated.Draft.Value.Condition)
	group := testhelper.GroupOf(t, conditiontree.And, camping)
	assert.JSONEq(t, group, saved)
	stored := definedRuleOf(t, env, fixtures.RuleBookDraftID)
	want := jsonValue(t, group)
	assert.Equal(t, want, stored.Versions[0].Condition)
}

// An element of a list is no list to test: a list test inside another is refused at its place, and the draft
// keeps its Condition.
func TestSiteRuleRefusesAListTestInsideAnother(t *testing.T) {
	env := testhelper.Setup(t)
	const nested = `{"kind":"group","combinator":"and","entries":[
		{"kind":"property","of":{"kind":"trigger"},"key":"categories","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[
			{"kind":"group","combinator":"or","entries":[
				{"kind":"property","key":"subcategories","test":{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[]}}}
			]}
		]}}}
	]}`
	var condition map[string]any
	require.NoError(t, json.Unmarshal([]byte(nested), &condition))
	rose := env.SiteActorVia(t, fixtures.RuleBookOwnerEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["condition"] = condition
	})))
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookEverythingID)}
	form := fakeRuleForm(gofakeit.New(1))

	_, err := rose.SiteRulesUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"condition.entries[0].test.filter.entries[0].entries[0].test"}, lo.Keys(refused.Fields))
	kept := env.Unscoped.RuleVersion.GetX(t.Context(), fixtures.RuleBookEverythingVersionID)
	stored, err := json.Marshal(kept.Condition)
	require.NoError(t, err)
	assert.JSONEq(t, vipCondition, string(stored))
}

// RuleOutdoorPurchases fires for Lia's paid purchase of an outdoor category with more than one of the
// product Y in it: every test reads the Event at hand, and a list's element is tested whole. Lia's history holds
// a qualifying purchase already, which fires nothing again.
func TestRuleFiresOnlyForTheCurrentEventsListAndItsContact(t *testing.T) {
	const qualifying = `{"status":"paid","categories":["books","outdoors"],"products":[{"sku":"Y","quantity":2}]}`
	for name, tc := range map[string]struct {
		email, properties string
		fired             []int64
	}{
		"a qualifying purchase": {fixtures.ContactRuleReturnsLiaEmail, qualifying, []int64{fixtures.ContactRuleReturnsLiaID}},
		"a quantity that is text": {fixtures.ContactRuleReturnsLiaEmail,
			`{"status":"paid","categories":["outdoors"],"products":[{"sku":"Y","quantity":"2"}]}`, []int64{}},
		"no such category": {fixtures.ContactRuleReturnsLiaEmail,
			`{"status":"paid","categories":["books"],"products":[{"sku":"Y","quantity":2}]}`, []int64{}},
		"not paid": {fixtures.ContactRuleReturnsLiaEmail,
			`{"status":"pending","categories":["outdoors"],"products":[{"sku":"Y","quantity":2}]}`, []int64{}},
		"another Contact": {fixtures.ContactRuleReturnsRonEmail, qualifying, []int64{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			intake := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RuleReturnsID, apitokens.ScopeEventsWrite))
			var properties externalapi.JSONObject
			require.NoError(t, json.Unmarshal([]byte(tc.properties), &properties))
			form := &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{
				SubjectID: externalapi.NewOptNilString("user:" + tc.email), Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(tc.email)),
				Action: "outdoor_list_checkout", Properties: externalapi.NewOptNilJSONObject(properties),
			}}}

			// test writes: recording the event is the operation under test, and the Firing is its outcome.
			recorded, err := intake.EventsCreate(t.Context(), form, externalapi.EventsCreateParams{})
			env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{})

			require.NoError(t, err)
			require.Equal(t, externalapi.EventResultStatusAccepted, recorded.Results[0].Status)
			firings := env.Unscoped.RuleFiring.Query().Where(rulefiring.RuleID(fixtures.RuleOutdoorPurchasesID)).AllX(t.Context())
			fired := lo.Map(firings, func(f *ent.RuleFiring, _ int) int64 { return f.ContactID })
			assert.Equal(t, tc.fired, fired)
		})
	}
}
