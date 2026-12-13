package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The review of an Automation's draft is an authoring read (ADR 0132): an Agent connection without
// mcp:send that edited the draft reads it over MCP, its client wrapped as data, and it reads the
// same through /site and /api. Fixture: Acme's Welcome series, with a live version and a draft.
func TestAnAgentConnectionReadsTheAutomationDraftReviewAsOverSiteAndAPI(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	s := env.MCPClient(t, bearer)
	id := testhelper.ID(fixtures.AutomationWelcomeSeriesID)
	read := call(t, s, "automations_get", map[string]any{"id": id})
	require.False(t, read.IsError, read.Text)
	edited := call(t, s, "automations_update", map[string]any{
		"id": id, "ifMatch": testhelper.ETag(int64(decode(t, read.Text)["revision"].(float64))), "trigger": map[string]any{"kind": "event", "action": "signup_by_agent"},
	})
	require.False(t, edited.IsError, edited.Text)

	res := call(t, s, "automations_review", map[string]any{"id": id})

	require.False(t, res.IsError, res.Text)
	review := decode(t, res.Text)
	author := item(t, review, "authors", 0)
	assert.Equal(t, "agent_connection", author["kind"])
	clientInfo := object(t, author, "client")
	assert.Equal(t, map[string]any{"name": wrapped("Example Agent"), "host": wrapped("agent.example")}, clientInfo)
	api, err := env.ExternalWithToken(t, bearer).AutomationsReview(t.Context(), externalapi.AutomationsReviewParams{ID: testhelper.EID[externalapi.EntityId](fixtures.AutomationWelcomeSeriesID)})
	require.NoError(t, err)
	site, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationsReview(t.Context(),
		siteapi.SiteAutomationsReviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.AutomationWelcomeSeriesID)})
	require.NoError(t, err)
	assert.InDelta(t, float64(api.Revision), review["revision"], 0)
	assert.Equal(t, int64(api.Revision), int64(site.Revision))
	assert.Equal(t, api.Authors[0].Client.Value.Host.Value, site.Authors[0].Client.Value.Host.Value)
	assert.Equal(t, api.Authors[0].User.Value.ID.Value, externalapi.EntityId(site.Authors[0].User.Value.ID.Value))
}

// The review of a Rule's draft reads the same over MCP, /site and /api. Fixture: Acme's "Tag a
// Contact who clicked", with a live version and a draft.
func TestAnAgentConnectionReadsTheRuleDraftReviewAsOverSiteAndAPI(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	s := env.MCPClient(t, bearer)
	id := testhelper.ID(fixtures.RuleTagClickedID)
	read := call(t, s, "rules_get", map[string]any{"id": id})
	require.False(t, read.IsError, read.Text)
	edited := call(t, s, "rules_update", map[string]any{
		"id": id, "ifMatch": testhelper.ETag(int64(decode(t, read.Text)["revision"].(float64))), "triggerEvents": []any{"rule_click", "rule_by_agent"},
	})
	require.False(t, edited.IsError, edited.Text)

	res := call(t, s, "rules_review", map[string]any{"id": id})

	require.False(t, res.IsError, res.Text)
	review := decode(t, res.Text)
	author := item(t, review, "authors", 0)
	assert.Equal(t, "agent_connection", author["kind"])
	clientInfo := object(t, author, "client")
	assert.Equal(t, map[string]any{"name": wrapped("Example Agent"), "host": wrapped("agent.example")}, clientInfo)
	api, err := env.ExternalWithToken(t, bearer).RulesReview(t.Context(), externalapi.RulesReviewParams{ID: testhelper.EID[externalapi.EntityId](fixtures.RuleTagClickedID)})
	require.NoError(t, err)
	site, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteRulesReview(t.Context(),
		siteapi.SiteRulesReviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.RuleTagClickedID)})
	require.NoError(t, err)
	assert.InDelta(t, float64(api.Revision), review["revision"], 0)
	assert.Equal(t, int64(api.Revision), int64(site.Revision))
	assert.Equal(t, api.Authors[0].Client.Value.Name, site.Authors[0].Client.Value.Name)
	assert.Equal(t, api.Authors[0].User.Value.ID.Value, externalapi.EntityId(site.Authors[0].User.Value.ID.Value))
}

// The host of an http Action a Rule's draft adds reaches an agent wrapped as data, used by HTTP,
// and nothing of its URL past the host does: the path and query may carry a secret. Fixture: Acme's
// "Execute HTTP actions", live with an http Action and no draft.
func TestTheHostOfAnAddedHTTPActionReachesAnAgentWithoutItsURL(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.RuleHTTPExecutionID)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	read, err := owner.SiteRulesGet(ctx, siteapi.SiteRulesGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	edit := testhelper.Resend[siteapi.SiteUpdateRuleInput](t, read)
	edit.Actions = []siteapi.SiteRuleActionEdit{{
		Type: siteapi.RuleActionTypeHTTP, AutomationId: siteapi.NilEntityId{Null: true}, Body: "{}",
		URL: "https://crm.shopfront.io/hooks/contacts?token=s3cret", Headers: []siteapi.SiteRuleHttpHeaderInput{},
	}}
	// test writes: the Rule draft with an added http Action is the write whose agent read the test checks
	_, err = owner.SiteRulesUpdate(ctx, &edit, siteapi.SiteRulesUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	s := env.MCPClient(t, env.AgentConnectionBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeAutomationsRead))

	res := call(t, s, "rules_review", map[string]any{"id": testhelper.ID(id)})

	require.False(t, res.IsError, res.Text)
	raw := res.Text
	review := decode(t, raw)
	firstHost := item(t, review, "hosts", 0)
	assert.Equal(t, map[string]any{"host": wrapped("crm.shopfront.io"), "new": true, "uses": []any{"http"}}, firstHost)
	assert.NotContains(t, raw, "/hooks/contacts")
	assert.NotContains(t, raw, "s3cret")
}
