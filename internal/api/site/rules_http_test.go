package site_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	ht "github.com/ogen-go/ogen/http"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// hookAction is an http Action as a new Rule's form sends it: its URL, a header and its signing
// secret, none of which a read gives back.
var hookAction = siteapi.SiteRuleActionInput{
	Type: siteapi.RuleActionTypeHTTP, Body: siteapi.NewOptString(`{"text":"{{ first_name }}"}`),
	URL:     siteapi.NewOptString("https://hooks.slack.com/services/T0/SECRETPATH"),
	Headers: []siteapi.SiteRuleHttpHeaderInput{{Name: "Authorization", Value: "Bearer hunter2"}},
	Secret:  siteapi.NewOptString(httpSecret),
}

// storedHook is what the Rule's draft holds of its http Action at index i, opened as its call is.
func storedHook(t *testing.T, env *testhelper.TestEnv, id siteapi.EntityId, i int) httpcall.Opened {
	t.Helper()
	m := testhelper.Module[*rules.Module](env)
	r, err := m.Get(t.Context(), env.DB.Scoped(fixtures.AcmeID), testhelper.Key(id))
	require.NoError(t, err)
	_, draft := versioneddefinition.LiveAndDraft(r)
	require.NotNil(t, draft)
	opened, err := m.OpenHTTP(draft.Actions[i])
	require.NoError(t, err)
	return opened
}

// A read http Action has its URL, its header values and its secret blank; sent back as read, it
// keeps the stored ones.
func TestSiteRuleHTTPActionIsMaskedOnReadAndKeptOnEdit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	created, err := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("Call Slack"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "signup"),
		Actions: []siteapi.SiteRuleActionInput{hookAction},
	}, siteapi.SiteRulesCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)

	action := created.Actions[0]
	assert.NotEmpty(t, action.ID)
	assert.True(t, action.HasSecret)
	assert.Empty(t, action.URL, "the url is never returned")
	assert.Empty(t, action.Secret)
	headerNames := lo.Map(action.Headers, func(h siteapi.SiteRuleHttpHeader, _ int) string { return h.Name })
	require.Equal(t, []string{"Authorization"}, headerNames)
	assert.Empty(t, action.Headers[0].Value, "header values are never returned")

	edit := testhelper.Resend[siteapi.SiteUpdateRuleInput](t, created)
	edit.Actions[0].Body = `{"text":"edited"}`
	updated, err := c.SiteRulesUpdate(ctx, &edit, siteapi.SiteRulesUpdateParams{WorkspaceId: workspaceID, RuleId: created.ID})

	require.NoError(t, err)
	assert.True(t, updated.Actions[0].HasSecret)
	assert.Equal(t, action.ID, updated.Actions[0].ID)
	opened := storedHook(t, env, created.ID, 0)
	assert.Equal(t, "https://hooks.slack.com/services/T0/SECRETPATH", opened.URL)
	assert.Equal(t, "Bearer hunter2", opened.Headers["Authorization"])
	assert.Equal(t, httpSecret, opened.Secret)
}

// A Rule read is its edit: sent back as it was read, it saves the same Trigger events, Condition
// and Actions, every kind of Action among them, and the http Action keeps its stored values.
func TestSiteRuleSentBackAsReadChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	vip := ruleEdit(t, c, testhelper.EID[siteapi.EntityId](fixtures.RuleVipOnlyID))
	greeting := ruleEdit(t, c, testhelper.EID[siteapi.EntityId](fixtures.RuleEnrollGreetingID))
	created, err := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("Every kind"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "signup", "purchase"),
		Condition: siteapi.NewOptRuleConditionInput(vip.Condition),
		Actions: []siteapi.SiteRuleActionInput{
			{Type: siteapi.RuleActionTypeApplyTag, Tag: siteapi.NewOptString("seen")},
			{Type: siteapi.RuleActionTypeRemoveTag, Tag: siteapi.NewOptString("trial")},
			{Type: siteapi.RuleActionTypeEnroll, AutomationId: siteapi.NewOptNilEntityId(greeting.Actions[0].AutomationId.Value)},
			hookAction,
		},
	}, siteapi.SiteRulesCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)

	edit := testhelper.Resend[siteapi.SiteUpdateRuleInput](t, created)
	updated, err := c.SiteRulesUpdate(ctx, &edit, siteapi.SiteRulesUpdateParams{WorkspaceId: workspaceID, RuleId: created.ID})

	require.NoError(t, err)
	read := testhelper.JSONOf(t, &created.Draft.Value)
	saved := testhelper.JSONOf(t, &updated.Draft.Value)
	assert.JSONEq(t, read, saved)
	opened := storedHook(t, env, created.ID, 3)
	assert.Equal(t, "https://hooks.slack.com/services/T0/SECRETPATH", opened.URL)
	assert.Equal(t, httpSecret, opened.Secret)
}

// An Action carries the fields of every kind, as the console's form holds them; a write reads its
// own kind's and ignores the others, a secret no call could sign with among them.
func TestSiteRuleActionIgnoresTheFieldsOfOtherKinds(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteRulesCreate(t.Context(), &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("Tag them"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "signup"),
		Actions: []siteapi.SiteRuleActionInput{{
			Type: siteapi.RuleActionTypeApplyTag, Tag: siteapi.NewOptString("vip"),
			AutomationId: siteapi.NewOptNilEntityId(testhelper.EID[siteapi.EntityId](fixtures.AutomationWelcomeSeriesID)),
			URL:          siteapi.NewOptString("not a url"), Body: siteapi.NewOptString("{{"),
			Headers: []siteapi.SiteRuleHttpHeaderInput{{Name: "Host"}},
			Secret:  siteapi.NewOptString("not a secret!"),
		}},
	}, siteapi.SiteRulesCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	require.NoError(t, err)
	got := created.Actions[0]
	assert.Equal(t, "vip", got.Tag)
	assert.True(t, got.AutomationId.Null)
	assert.Empty(t, got.ID)
	assert.Empty(t, got.Headers)
	assert.False(t, got.HasSecret)
}

// An http Action switched to a tag Action in the console's form keeps its id, its header names and
// whether a secret is stored: the update reads a tag Action's tag and ignores them.
func TestSiteRuleUpdateReadsAnActionSwitchedToAnotherKindByItsKind(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	created, err := c.SiteRulesCreate(ctx, &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("Call Slack"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "signup"),
		Actions: []siteapi.SiteRuleActionInput{hookAction},
	}, siteapi.SiteRulesCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	edit := testhelper.Resend[siteapi.SiteUpdateRuleInput](t, created)
	edit.Actions[0].Type, edit.Actions[0].Tag = siteapi.RuleActionTypeApplyTag, "slack"

	updated, err := c.SiteRulesUpdate(ctx, &edit, siteapi.SiteRulesUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), RuleId: created.ID})

	require.NoError(t, err)
	got := updated.Actions[0]
	assert.Equal(t, siteapi.RuleActionTypeApplyTag, got.Type)
	assert.Equal(t, "slack", got.Tag)
	assert.Empty(t, got.ID)
	assert.Empty(t, got.Headers)
	assert.False(t, got.HasSecret)
}

// A refused field of an Action is named by its place in the Rule, as the console's form names it.
func TestSiteRuleRefusesAnActionFieldByItsPlace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	badSecret := hookAction
	badSecret.Secret = siteapi.NewOptString("not a secret!")

	_, err := c.SiteRulesCreate(t.Context(), &siteapi.SiteCreateRuleInput{
		Name: siteapi.NewOptName("Call"), TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "signup"),
		Actions: []siteapi.SiteRuleActionInput{{Type: siteapi.RuleActionTypeApplyTag, Tag: siteapi.NewOptString("seen")}, badSecret},
	}, siteapi.SiteRulesCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"/actions/1/secret"}, lo.Keys(testhelper.FieldDetails(problem.Errors)))
}

// The contract holds an http Action to five request headers, so a sixth is refused before the
// Rule is read.
func TestSiteRuleHTTPActionRefusesASixthHeader(t *testing.T) {
	env := testhelper.Setup(t)
	headers := make([]string, 6)
	for i := range headers {
		headers[i] = fmt.Sprintf(`{"name":"X-H%d","value":"v"}`, i)
	}
	body := `{"name":"Call","triggerEvents":[{"selection":{"kind":"customer","action":"signup"}}],"actions":[{"type":"http","url":"https://hooks.example.com/x",` +
		`"body":"{}","headers":[` + strings.Join(headers, ",") + `]}]}`
	raw := env.SiteActorVia(t, fixtures.OwnerJohnEmail, func(inner ht.Client) ht.Client {
		return rawBody{inner: inner, body: body}
	})

	_, err := raw.SiteRulesCreate(t.Context(), &siteapi.SiteCreateRuleInput{},
		siteapi.SiteRulesCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	bad := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.NewOptInt32(http.StatusBadRequest), bad.Status)
}
