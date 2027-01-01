package mcpserver_test

import (
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Each change of an Organization (ADR 0412): declined it does nothing, approved it happens once.
// Fixture: Devon is a member of Harbor Bakery and Harbor Dental; Tess is an admin of Harbor Cycles.

type organizationChange struct {
	tool string
	args map[string]any
	// done is what the change leaves behind, "" while it has not happened.
	done func(t *testing.T, env *testhelper.TestEnv) string
}

func organizationChanges() map[string]organizationChange {
	return map[string]organizationChange{
		"creating a Workspace": {
			tool: "organization_workspaces_create",
			args: map[string]any{"name": "Harbor Bikes"},
			done: func(t *testing.T, env *testhelper.TestEnv) string {
				t.Helper()
				return lo.Ternary(harborWorkspaces(t, env, "Harbor Bikes") == 1, "created once", "")
			},
		},
		"renaming a Workspace": {
			tool: "organization_workspaces_update",
			args: map[string]any{"workspaceId": testhelper.ID(fixtures.HarborBakeryID), "ifMatch": testhelper.ETag(1), "name": "Harbor Bread"},
			done: func(t *testing.T, env *testhelper.TestEnv) string {
				t.Helper()
				return once(t, env, fixtures.HarborBakeryID, auditaction.WorkspaceUpdate)
			},
		},
		"inviting": {
			tool: "organization_people_invite",
			args: invitationArguments("ada@example.com"),
			done: func(t *testing.T, env *testhelper.TestEnv) string {
				t.Helper()
				n, err := env.Unscoped.Invitation.Query().Where(invitation.Email("ada@example.com")).Count(t.Context())
				require.NoError(t, err)
				return lo.Ternary(n == 1, "invited once", "")
			},
		},
		"changing a Role": {
			tool: "organization_people_change_role",
			args: map[string]any{
				"workspaceId":  testhelper.ID(fixtures.HarborCyclesID),
				"membershipId": testhelper.ID(fixtures.HarborTessCyclesMembershipID),
				"role":         "member",
			},
			done: func(t *testing.T, env *testhelper.TestEnv) string {
				t.Helper()
				return once(t, env, fixtures.HarborCyclesID, auditaction.MembershipUpdate)
			},
		},
		"deactivating everywhere": {
			tool: "organization_people_deactivate",
			args: map[string]any{"userId": testhelper.ID(fixtures.HarborDevonID)},
			done: func(t *testing.T, env *testhelper.TestEnv) string {
				t.Helper()
				return once(t, env, fixtures.HarborBakeryID, auditaction.MembershipDeactivate)
			},
		},
	}
}

// once reads the Workspace's Audit log, which tells a change made once from one made again: "" unless
// it holds the action exactly once.
func once(t *testing.T, env *testhelper.TestEnv, workspaceID int64, action auditaction.Action) string {
	t.Helper()
	entries := env.AuditEntries(t, workspaceID, action)
	return lo.Ternary(len(entries) == 1, string(action), "")
}

// approveByHand asks for the change and answers the repeat that approves it, without making it.
func approveByHand(t *testing.T, env *testhelper.TestEnv, token string, change organizationChange) *mcp.CallToolParams {
	t.Helper()
	params := &mcp.CallToolParams{Name: change.tool, Arguments: change.args}
	asked, err := env.MCPClientByHand(t, token).CallTool(t.Context(), params)
	require.NoError(t, err)
	require.True(t, asked.NeedsInput(), "%v", asked.Content)
	params.RequestState = asked.RequestState
	params.InputResponses = mcp.InputResponseMap{}
	for id := range asked.InputRequests {
		params.InputResponses[id] = &mcp.ElicitResult{Action: "accept"}
	}
	return params
}

func TestADeclinedChangeOfAnOrganizationDoesNothing(t *testing.T) {
	for name, change := range organizationChanges() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			approver := &person{action: "decline"}

			reply := call(t, env.MCPClientAsking(t, harborBearer(t, env), approver.answer), change.tool, change.args)

			assert.True(t, reply.IsError)
			done := change.done(t, env)
			assert.Empty(t, done)
		})
	}
}

func TestAnApprovedChangeOfAnOrganizationHappensOnce(t *testing.T) {
	for name, change := range organizationChanges() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			token := harborBearer(t, env)
			params := approveByHand(t, env, token, change)
			session := env.MCPClientByHand(t, token)

			first, err := session.CallTool(t.Context(), params)
			require.NoError(t, err)
			require.False(t, first.IsError, "%v", first.Content)
			_, err = session.CallTool(t.Context(), params)
			require.NoError(t, err)

			done := change.done(t, env)
			assert.NotEmpty(t, done)
		})
	}
}

func TestAnApprovalOfAnOrganizationChangeHoldsForItsArgumentsAndItsHour(t *testing.T) {
	now := time.Now()
	for name, spoil := range map[string]func(params *mcp.CallToolParams, clock *time.Time){
		"other arguments": func(params *mcp.CallToolParams, _ *time.Time) {
			params.Arguments = map[string]any{"name": "Harbor Boats"}
		},
		"an hour later": func(_ *mcp.CallToolParams, clock *time.Time) { *clock = clock.Add(time.Hour + time.Second) },
	} {
		t.Run(name, func(t *testing.T) {
			clock := now
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return clock }))
			token := harborBearer(t, env)
			params := approveByHand(t, env, token, organizationChanges()["creating a Workspace"])
			spoil(params, &clock)

			res, err := env.MCPClientByHand(t, token).CallTool(t.Context(), params)

			require.NoError(t, err)
			assert.True(t, res.IsError)
			created := harborWorkspaces(t, env, "Harbor Bikes") + harborWorkspaces(t, env, "Harbor Boats")
			assert.Zero(t, created)
		})
	}
}

// An Organization's credential has no tool of a Workspace, and calling one is refused.
func TestAnOrganizationCredentialCallsNoToolOfAWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, harborBearer(t, env))

	reply := call(t, s, "contacts_list", nil)

	assert.True(t, reply.IsError)
	assert.Contains(t, reply.Text, "api_token_required")
}

// Names people wrote are marked as untrusted in the answers.
func TestNamesOfAnOrganizationsPeopleAndWorkspacesAreUntrusted(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, harborBearer(t, env))

	workspaces := call(t, s, "organization_workspaces_list", nil)
	people := call(t, s, "organization_people_list", nil)

	assert.Contains(t, workspaces.Text, `{"untrusted_data":"Harbor Bakery"}`)
	wesName := testhelper.Document(t, map[string]any{"untrusted_data": fixtures.HarborWorkspaceOwnerWesName})
	assert.Contains(t, people.Text, wesName)
}
