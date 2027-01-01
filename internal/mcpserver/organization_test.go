package mcpserver_test

import (
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixture: Harbor's Organization, owned by Nadia. Tess is a member of Harbor Bakery, an admin of
// Harbor Cycles and the only Owner of Harbor Dental.

// harborBearer is an Organization token of Harbor with every scope, made by Nadia. It is asked what
// an agent connection to the Organization is asked.
func harborBearer(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	// test writes: the token is made as a person makes it
	made, err := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail).SiteOrganizationTokensCreate(t.Context(),
		&siteapi.SiteCreateOrganizationTokenInput{Name: "agent", Scopes: []siteapi.OrganizationTokenScope{
			siteapi.OrganizationTokenScopeWorkspacesRead, siteapi.OrganizationTokenScopeWorkspacesWrite,
			siteapi.OrganizationTokenScopePeopleRead, siteapi.OrganizationTokenScopePeopleWrite,
		}},
		siteapi.SiteOrganizationTokensCreateParams{OrganizationID: testhelper.EID[siteapi.EntityID](fixtures.HarborOrganizationID)})
	require.NoError(t, err)
	return made.Token
}

func harborWorkspaces(t *testing.T, env *testhelper.TestEnv, name string) int {
	t.Helper()
	n, err := env.Unscoped.Workspace.Query().
		Where(workspace.OrganizationID(fixtures.HarborOrganizationID), workspace.Name(name)).Count(t.Context())
	require.NoError(t, err)
	return n
}

func invitationArguments(email string) map[string]any {
	return map[string]any{
		"emails": []any{email},
		"workspaces": []any{
			map[string]any{"workspaceId": testhelper.ID(fixtures.HarborBakeryID), "role": "member"},
			map[string]any{"workspaceId": testhelper.ID(fixtures.HarborCyclesID), "role": "admin"},
		},
	}
}

func TestReadingAnOrganizationAsksNobody(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "decline"}
	s := env.MCPClientAsking(t, harborBearer(t, env), approver.answer)

	workspaces := call(t, s, "organization_workspaces_list", nil)
	people := call(t, s, "organization_people_list", nil)

	require.False(t, workspaces.IsError, workspaces.Text)
	require.False(t, people.IsError, people.Text)
	assert.Contains(t, people.Text, fixtures.HarborWorkspaceOwnerWesEmail)
	assert.Empty(t, approver.asked)
}

// Each change asks, in the server's words with the Workspaces' names, and happens once approved.
func TestCreatingAWorkspaceOfAnOrganizationAsksAPerson(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "accept"}
	s := env.MCPClientAsking(t, harborBearer(t, env), approver.answer)

	reply := call(t, s, "organization_workspaces_create", map[string]any{"name": "Harbor Bikes"})

	require.False(t, reply.IsError, reply.Text)
	acts := approver.acts()
	assert.Equal(t, []string{"An agent asks to create the workspace “Harbor Bikes” in the organization “" + fixtures.HarborOrganizationName + "”."}, acts)
	assert.Contains(t, approver.asked[0], fixtures.HarborOrgOwnerNadiaEmail)
	created := harborWorkspaces(t, env, "Harbor Bikes")
	assert.Equal(t, 1, created)
}

func TestAWorkspaceAPersonDidNotApproveIsNotCreated(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "decline"}
	s := env.MCPClientAsking(t, harborBearer(t, env), approver.answer)

	reply := call(t, s, "organization_workspaces_create", map[string]any{"name": "Harbor Bikes"})

	assert.True(t, reply.IsError)
	created := harborWorkspaces(t, env, "Harbor Bikes")
	assert.Zero(t, created)
}

func TestAClientThatCannotAskChangesNoOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClientAsking(t, harborBearer(t, env), nil)

	reply := call(t, s, "organization_workspaces_create", map[string]any{"name": "Harbor Bikes"})

	assert.True(t, reply.IsError)
	assert.Contains(t, reply.Text, pagelinks.OrganizationsOrganizationIdWorkspaces(testhelper.ID(fixtures.HarborOrganizationID)).String())
	created := harborWorkspaces(t, env, "Harbor Bikes")
	assert.Zero(t, created)
}

// An agent never receives a credential (ADR 0016).
func TestAnAgentIsOfferedNoAPITokenForANewWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "accept"}
	s := env.MCPClientAsking(t, harborBearer(t, env), approver.answer)

	listed, err := s.ListTools(t.Context(), nil)
	require.NoError(t, err)
	create, ok := lo.Find(listed.Tools, func(tool *mcp.Tool) bool { return tool.Name == "organization_workspaces_create" })
	require.True(t, ok)
	schema, ok := create.InputSchema.(map[string]any)
	require.True(t, ok)
	assert.ElementsMatch(t, []string{"name", "ownerEmail", "idempotencyKey"}, lo.Keys(schema["properties"].(map[string]any)))

	reply := call(t, s, "organization_workspaces_create", map[string]any{
		"name": "Harbor Bikes", "apiToken": map[string]any{"name": "mine", "scopes": []any{"contacts:read"}},
	})

	assert.True(t, reply.IsError)
	assert.Contains(t, reply.Text, "never receives a credential")
	assert.Empty(t, approver.asked)
	created := harborWorkspaces(t, env, "Harbor Bikes")
	assert.Zero(t, created)
}

func TestAnInvitationsQuestionNamesWhoGetsAccessToWhat(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "accept"}
	s := env.MCPClientAsking(t, harborBearer(t, env), approver.answer)

	reply := call(t, s, "organization_people_invite", invitationArguments("ada@example.com"))

	require.False(t, reply.IsError, reply.Text)
	acts := approver.acts()
	require.Equal(t, []string{"An agent asks to invite people into workspaces of the organization “" + fixtures.HarborOrganizationName + "”. Each gets an email."}, acts)
	assert.Contains(t, approver.asked[0], "Gets access to “Harbor Bakery” as member, “Harbor Cycles” as admin: ada@example.com")
}

// What the domain would refuse is refused before anyone is asked.
func TestARefusedChangeOfAnOrganizationAsksNobody(t *testing.T) {
	for name, refused := range map[string]struct {
		tool string
		args map[string]any
	}{
		"deactivating an Organization Owner":         {"organization_people_deactivate", map[string]any{"userId": testhelper.ID(fixtures.HarborOrgOwnerNadiaID)}},
		"deactivating the only Owner of a Workspace": {"organization_people_deactivate", map[string]any{"userId": testhelper.ID(fixtures.HarborWorkspaceOwnerWesID)}},
		"inviting into another Organization's Workspace": {"organization_people_invite", map[string]any{
			"emails":     []any{"ada@example.com"},
			"workspaces": []any{map[string]any{"workspaceId": testhelper.ID(fixtures.AcmeID), "role": "member"}},
		}},
		"inviting an Owner": {"organization_people_invite", map[string]any{
			"emails":     []any{"ada@example.com"},
			"workspaces": []any{map[string]any{"workspaceId": testhelper.ID(fixtures.HarborBakeryID), "role": "owner"}},
		}},
		"naming an Owner who is no Organization Owner": {"organization_workspaces_create",
			map[string]any{"name": "Harbor Bikes", "ownerEmail": fixtures.HarborWorkspaceOwnerWesEmail}},
		"a Workspace with no name": {"organization_workspaces_create", map[string]any{"name": " "}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			approver := &person{action: "accept"}
			s := env.MCPClientAsking(t, harborBearer(t, env), approver.answer)

			reply := call(t, s, refused.tool, refused.args)

			assert.True(t, reply.IsError, reply.Text)
			assert.Empty(t, approver.asked)
		})
	}
}

// An Approval given to one credential holds for no other.
func TestAnApprovalOfAnOrganizationChangeIsOfOneCredential(t *testing.T) {
	env := testhelper.Setup(t)
	params := &mcp.CallToolParams{Name: "organization_workspaces_create", Arguments: map[string]any{"name": "Harbor Bikes"}}
	asked, err := env.MCPClientByHand(t, harborBearer(t, env)).CallTool(t.Context(), params)
	require.NoError(t, err)
	require.True(t, asked.NeedsInput())
	params.RequestState = asked.RequestState
	params.InputResponses = mcp.InputResponseMap{}
	for id := range asked.InputRequests {
		params.InputResponses[id] = &mcp.ElicitResult{Action: "accept"}
	}

	res, err := env.MCPClientByHand(t, harborBearer(t, env)).CallTool(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, res.IsError)
	created := harborWorkspaces(t, env, "Harbor Bikes")
	assert.Zero(t, created)
}
