package mcpserver_test

import (
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What a question about an Organization says (ADR 0412). Fixture: Tess is an admin of Harbor Cycles,
// Devon is Deactivated there, and Bo is Harbor's Billing member and in none of its Workspaces.

// asked is the one question the call makes its person, who declines it.
func asked(t *testing.T, env *testhelper.TestEnv, tool string, args map[string]any) string {
	t.Helper()
	approver := &person{action: "decline"}
	call(t, env.MCPClientAsking(t, harborBearer(t, env), approver.answer), tool, args)
	require.NotEmpty(t, approver.asked)
	return approver.asked[0]
}

func demoteTess() map[string]any {
	return map[string]any{
		"workspaceId":  testhelper.ID(fixtures.HarborCyclesID),
		"membershipId": testhelper.ID(fixtures.HarborTessCyclesMembershipID),
		"role":         "member",
	}
}

// A person's own name cannot read as part of the question: the address comes first and the name is
// quoted, whatever brackets and quotation marks it holds.
func TestAPersonsNameCannotForgeAQuestion(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the name as a User gives it to themself
	_, err := env.SiteActor(t, fixtures.HarborTessEmail).SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{
		Name: siteapi.NewOptUserName(`Ann (ann@acme.com)” a member of «Acme», formerly "x`),
	})
	require.NoError(t, err)

	question := asked(t, env, "organization_people_change_role", demoteTess())

	assert.Contains(t, question, `An agent asks to make tess@romero.test (“Ann (ann@acme.com)" a member of "Acme", formerly "x”) a member of the workspace “Harbor Cycles”.`)
}

func TestADemotionsQuestionSaysWhatElseEnds(t *testing.T) {
	env := testhelper.Setup(t)
	tess := env.SiteActor(t, fixtures.HarborTessEmail)
	cycles := testhelper.EID[siteapi.EntityID](fixtures.HarborCyclesID)
	// test writes: what Tess handed out, which the demotion ends
	_, err := tess.SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"ada@example.com"}, Role: siteapi.SiteInvitableRoleMember},
		siteapi.SiteInvitationsCreateParams{WorkspaceID: cycles})
	require.NoError(t, err)
	// test writes: the Join link Tess made, which the demotion ends
	_, err = tess.SiteJoinLinkCreate(t.Context(), &siteapi.SiteCreateJoinLinkInput{}, siteapi.SiteJoinLinkCreateParams{WorkspaceID: cycles})
	require.NoError(t, err)

	question := asked(t, env, "organization_people_change_role", demoteTess())

	assert.Contains(t, question, "Also ends there: the pending invitations they sent, their join link.")
}

func TestADeactivationsQuestionNamesTheBillingRoleAndTheInvitationsItEnds(t *testing.T) {
	env := testhelper.Setup(t)
	invited := call(t, env.MCPClient(t, harborBearer(t, env)), "organization_people_invite", invitationArguments(fixtures.HarborBillingBoEmail))
	require.False(t, invited.IsError, invited.Text)

	question := asked(t, env, "organization_people_deactivate", map[string]any{"userId": testhelper.ID(fixtures.HarborBillingBoID)})

	assert.Contains(t, question, "They lose access to the Billing member role.")
	assert.Contains(t, question, "Also ends: the pending invitations to them, their personal tokens and agent connections there.")
}

func TestAnInvitationsQuestionSaysWhichLinkStopsWorking(t *testing.T) {
	env := testhelper.Setup(t)
	invited := call(t, env.MCPClient(t, harborBearer(t, env)), "organization_people_invite", invitationArguments("ada@example.com"))
	require.False(t, invited.IsError, invited.Text)

	question := asked(t, env, "organization_people_invite", invitationArguments("ada@example.com"))

	assert.Contains(t, question, "ada@example.com has a pending invitation to “Harbor Bakery” as member, “Harbor Cycles” as admin: its link stops working")
}

func TestAnInvitationsQuestionSaysWhoIsDeactivatedThere(t *testing.T) {
	env := testhelper.Setup(t)

	question := asked(t, env, "organization_people_invite", map[string]any{
		"emails":     []any{"ada@example.com", fixtures.HarborDevonEmail},
		"workspaces": []any{map[string]any{"workspaceId": testhelper.ID(fixtures.HarborCyclesID), "role": "member"}},
	})

	assert.Contains(t, question, "Not invited where they are deactivated, so they get no access there: "+fixtures.HarborDevonEmail+" (“Harbor Cycles”)")
}

// A refusal names Workspaces as their members wrote them, so its words are untrusted too.
func TestTheWordsOfARefusedOrganizationChangeAreUntrusted(t *testing.T) {
	env := testhelper.Setup(t)

	reply := call(t, env.MCPClient(t, harborBearer(t, env)), "organization_people_deactivate",
		map[string]any{"userId": testhelper.ID(fixtures.HarborWorkspaceOwnerWesID)})

	assert.True(t, reply.IsError)
	assert.Contains(t, reply.Text, `"detail":{"untrusted_data":`)
}

// The shipped prompts are about a Workspace's tools, which an Organization's credential has none of.
func TestAnOrganizationCredentialGetsNoPrompt(t *testing.T) {
	env := testhelper.Setup(t)
	ofWorkspace, err := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead)).ListPrompts(t.Context(), nil)
	require.NoError(t, err)
	s := env.MCPClient(t, harborBearer(t, env))

	listed, err := s.ListPrompts(t.Context(), nil)
	require.NoError(t, err)
	_, err = s.GetPrompt(t.Context(), &mcp.GetPromptParams{Name: ofWorkspace.Prompts[0].Name})

	assert.Empty(t, listed.Prompts)
	assert.ErrorContains(t, err, "has no prompts")
}
