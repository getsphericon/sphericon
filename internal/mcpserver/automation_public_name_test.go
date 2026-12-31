package mcpserver_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAutomationPublishRequiresPublicNameInFrontendAndMCP(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	frontend := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	agent := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish, apitokens.ScopeMcpSend))

	// test writes: Publish a sending Automation from the frontend and MCP before and after naming it.
	draft, err := frontend.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Internal welcome campaign", Trigger: testhelper.SiteTrigger("signup"),
		Steps: testhelper.SitePathEdit(siteapi.EmailStepInput{
			Subject: "Welcome", Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Your first lesson is ready")),
		}),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)

	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: workspaceID, AutomationID: draft.ID}
	// test writes: verify that Publish through the frontend refuses the missing Public name.
	_, err = frontend.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: draft.Revision}, params)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "publicName")
	mcpRefusal := call(t, agent, "automations_publish", map[string]any{
		"automationId": draft.ID, "ifMatch": testhelper.ETag(int64(draft.Revision)),
	})
	require.True(t, mcpRefusal.IsError, mcpRefusal.Text)
	assert.Contains(t, mcpRefusal.Text, "publicName")

	// test writes: save the Public name whose effect the MCP Publish below verifies.
	named, err := frontend.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		PublicName: siteapi.NewOptNilName("Welcome messages"),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: draft.ID})
	require.NoError(t, err)
	published := call(t, agent, "automations_publish", map[string]any{
		"automationId": draft.ID, "ifMatch": testhelper.ETag(int64(named.Revision)),
	})
	require.False(t, published.IsError, published.Text)
	resource := decode(t, published.Text)
	assert.Equal(t, "Welcome messages", resource["publicName"])

	// test writes: verify that frontend Publish accepts the named Automation.
	live, err := frontend.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: named.Revision + 1}, params)
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilName("Welcome messages"), live.PublicName)
}
