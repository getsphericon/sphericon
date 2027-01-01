package site_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/rule"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// hookAction is an http Action as a new Rule's form sends it: its URL, a header and its signing
// secret, none of which a read gives back.
var hookAction = siteapi.SiteRuleActionInput{
	Type: siteapi.RuleActionTypeHTTP, Body: siteapi.NewOptString(`{"text":"{{ first_name }}"}`),
	URL:     siteapi.NewOptString("https://hooks.example.com/services/T0/SECRETPATH"),
	Headers: []siteapi.SiteRuleHTTPHeaderInput{{Name: "Authorization", Value: "Bearer hunter2"}},
	Secret:  siteapi.NewOptString(httpSecret),
}

// ruleBookHookID is the id of the http Action of RuleBookEverything.
const ruleBookHookID = "01J00000000000000000000001"

// ruleBookHookAsRead is the http Action of RuleBookEverything as an editor that read it sends it back: its
// URL, its header's value and its secret blank.
func ruleBookHookAsRead() siteapi.SiteRuleActionEdit {
	action := actionEdit(siteapi.SiteRuleActionInput{
		Type: siteapi.RuleActionTypeHTTP, ID: siteapi.NewOptString(ruleBookHookID), Body: siteapi.NewOptString("{}"),
		Headers: []siteapi.SiteRuleHTTPHeaderInput{{Name: "Authorization"}}, HasSecret: siteapi.NewOptBool(true),
	})
	return action
}

// draftHook is what the draft of the Rule id holds of its first Action, an http one, opened as its call is.
func draftHook(t *testing.T, env *testhelper.TestEnv, id int64) httpcall.Opened {
	t.Helper()
	stored, err := env.Unscoped.Rule.Query().Where(rule.ID(id)).WithLiveAndDraftVersions().Only(t.Context())
	require.NoError(t, err)
	opened, err := testhelper.Module[*rules.Module](env).OpenHTTP(stored.DraftVersion().Actions[0])
	require.NoError(t, err)
	return opened
}

func TestSiteRuleHTTPActionIsMaskedOnRead(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.RuleBookID)}
	form := fakeNewRuleForm(gofakeit.New(1))
	form.Actions = []siteapi.SiteRuleActionInput{hookAction}

	created, err := rose.SiteRulesCreate(t.Context(), form, params)

	require.NoError(t, err)
	action := created.Actions[0]
	assert.NotEmpty(t, action.ID)
	assert.True(t, action.HasSecret)
	assert.Empty(t, action.URL, "the url is never returned")
	assert.Empty(t, action.Secret)
	assert.Equal(t, []siteapi.SiteRuleHTTPHeader{{Name: "Authorization"}}, action.Headers, "header values are never returned")
	stored := draftHook(t, env, testhelper.Key(created.ID))
	assert.Equal(t, "https://hooks.example.com/services/T0/SECRETPATH", stored.URL)
	assert.Equal(t, map[string]string{"Authorization": "Bearer hunter2"}, stored.Headers)
	assert.Equal(t, httpSecret, stored.Secret)
}

// Sent back with its URL, header value and secret blank, as it was read, an http Action keeps the stored ones.
func TestSiteRuleHTTPActionKeepsWhatAnEditLeavesBlank(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookEverythingID)}
	hook := ruleBookHookAsRead()
	hook.Body = `{"text":"edited"}`
	form := fakeRuleForm(gofakeit.New(1))
	form.Actions = []siteapi.SiteRuleActionEdit{hook}

	updated, err := rose.SiteRulesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, ruleBookHookID, updated.Actions[0].ID)
	assert.JSONEq(t, `{"text":"edited"}`, updated.Actions[0].Body)
	assert.True(t, updated.Actions[0].HasSecret)
	stored := draftHook(t, env, fixtures.RuleBookEverythingID)
	assert.Equal(t, "https://hooks.example.com/services/T0/SECRETPATH", stored.URL)
	assert.Equal(t, map[string]string{"Authorization": "Bearer hunter2"}, stored.Headers)
	assert.Equal(t, "dGVzdC1zZWNyZXQ=", stored.Secret)
}

// A Rule read is its edit: sent back as it was read, it saves the same Trigger events, Condition and Actions,
// every kind of Action among them, and the http Action keeps its stored values.
func TestSiteRuleSentBackAsReadChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookEverythingID)}
	before := env.Unscoped.RuleVersion.GetX(t.Context(), fixtures.RuleBookEverythingVersionID)
	form := fakeRuleForm(gofakeit.New(1))
	form.Name = fixtures.RuleBookEverythingName
	form.TriggerEvents = []siteapi.RuleTriggerEventInput{ruleTrigger("book_read"), ruleTrigger("book_bought")}
	form.Condition = testhelper.ConditionInput[siteapi.RuleConditionInput](t, vipCondition)
	form.Actions = []siteapi.SiteRuleActionEdit{
		ruleBookHookAsRead(),
		actionEdit(tagAction(siteapi.RuleActionTypeApplyTag, "seen")),
		actionEdit(tagAction(siteapi.RuleActionTypeRemoveTag, "trial")),
		actionEdit(siteapi.SiteRuleActionInput{
			Type: siteapi.RuleActionTypeEnroll, AutomationID: siteapi.NewOptNilEntityID(eid(fixtures.AutomationRuleBookGreetingID)),
		}),
		actionEdit(setFieldInput("courses_completed", siteapi.SetFieldValueKindLiteral, `3`, "")),
		actionEdit(setFieldInput("plan", siteapi.SetFieldValueKindProperty, "", "plan")),
		actionEdit(setFieldInput("is_trial", siteapi.SetFieldValueKindClear, "", "")),
	}

	updated, err := rose.SiteRulesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), updated.Draft.Value.Number)
	triggers := testhelper.RuleTriggerActions(t, updated.Draft.Value.TriggerEvents)
	assert.Equal(t, []string{"book_read", "book_bought"}, triggers)
	after := env.Unscoped.RuleVersion.GetX(t.Context(), fixtures.RuleBookEverythingVersionID)
	assert.Equal(t, before.Condition, after.Condition)
	assert.Equal(t, before.Actions, after.Actions)
}

// An Action carries the fields of every kind, as the frontend's form holds them; a write reads its
// own kind's and ignores the others, a secret no call could sign with among them.
func TestSiteRuleActionIgnoresTheFieldsOfOtherKinds(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.RuleBookID)}
	form := fakeNewRuleForm(gofakeit.New(1))
	form.Actions = []siteapi.SiteRuleActionInput{{
		Type: siteapi.RuleActionTypeApplyTag, Tag: siteapi.NewOptString("vip"),
		AutomationID: siteapi.NewOptNilEntityID(eid(fixtures.AutomationRuleBookGreetingID)),
		URL:          siteapi.NewOptString("not a url"), Body: siteapi.NewOptString("{{"),
		Headers: []siteapi.SiteRuleHTTPHeaderInput{{Name: "Host"}},
		Secret:  siteapi.NewOptString("not a secret!"),
	}}

	created, err := rose.SiteRulesCreate(t.Context(), form, params)

	require.NoError(t, err)
	action := created.Actions[0]
	assert.Equal(t, "vip", action.Tag)
	assert.True(t, action.AutomationID.Null)
	assert.Empty(t, action.ID)
	assert.Empty(t, action.Headers)
	assert.False(t, action.HasSecret)
	stored := definedRuleOf(t, env, testhelper.Key(created.ID))
	assert.Equal(t, []ruleaction.Action{applyTag("vip")}, stored.Versions[0].Actions)
}

// An http Action switched to a tag Action in the frontend's form keeps its id, its header names and
// whether a secret is stored: the update reads a tag Action's tag and ignores them.
func TestSiteRuleUpdateReadsAnActionSwitchedToAnotherKindByItsKind(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesUpdateParams{WorkspaceID: eid(fixtures.RuleBookID), RuleID: eid(fixtures.RuleBookEverythingID)}
	switched := ruleBookHookAsRead()
	switched.Type, switched.Tag = siteapi.RuleActionTypeApplyTag, "slack"
	form := fakeRuleForm(gofakeit.New(1))
	form.Actions = []siteapi.SiteRuleActionEdit{switched}

	updated, err := rose.SiteRulesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	action := updated.Actions[0]
	assert.Equal(t, siteapi.RuleActionTypeApplyTag, action.Type)
	assert.Equal(t, "slack", action.Tag)
	assert.Empty(t, action.ID)
	assert.Empty(t, action.Headers)
	assert.False(t, action.HasSecret)
	stored := definedRuleOf(t, env, fixtures.RuleBookEverythingID)
	assert.Equal(t, []ruleaction.Action{applyTag("slack")}, stored.Versions[0].Actions)
}

// A refused field of an Action is named by its place in the Rule, as the frontend's form names it.
func TestSiteRuleRefusesAnActionFieldByItsPlace(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.RuleBookID)}
	unsigned := hookAction
	unsigned.Secret = siteapi.NewOptString("not a secret!")
	form := fakeNewRuleForm(gofakeit.New(1))
	form.Actions = append(form.Actions, unsigned)

	_, err := rose.SiteRulesCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"actions[1].secret"}, lo.Keys(refused.Fields))
}

// The contract holds an http Action to five request headers.
func TestSiteRuleHTTPActionRefusesASixthHeader(t *testing.T) {
	env := testhelper.Setup(t)
	rose := env.SiteActor(t, fixtures.RuleBookOwnerEmail)
	params := siteapi.SiteRulesCreateParams{WorkspaceID: eid(fixtures.RuleBookID)}
	crowded := hookAction
	crowded.Headers = lo.Times(6, func(i int) siteapi.SiteRuleHTTPHeaderInput {
		return siteapi.SiteRuleHTTPHeaderInput{Name: fmt.Sprintf("X-H%d", i), Value: "v"}
	})
	form := fakeNewRuleForm(gofakeit.New(1))
	form.Actions = []siteapi.SiteRuleActionInput{crowded}

	_, err := rose.SiteRulesCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"actions[0].headers"}, lo.Keys(refused.Fields))
}
