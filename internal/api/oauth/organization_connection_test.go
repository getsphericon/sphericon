package oauth_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/workspace"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixture: Nadia owns Harbor's Organization and is a member of none of its Workspaces, Wes is a
// Workspace's Owner alone.
var harborID = testhelper.EID[siteapi.EntityID](fixtures.HarborOrganizationID)

// organizationConsent is the consent of the User email to the Organization id.
func organizationConsent(password string, id siteapi.EntityID) siteapi.SiteOAuthConsentInput {
	in := consentInput("contacts:read", false)
	in.WorkspaceID = siteapi.OptEntityID{}
	in.OrganizationID = siteapi.NewOptEntityID(id)
	in.CurrentPassword = siteapi.NewOptString(password)
	return in
}

// connectNadia plays Nadia's consent to Harbor and the code exchange.
func connectNadia(t *testing.T, env *testhelper.TestEnv) tokenResponse {
	t.Helper()
	back := consentAs(t, env, fixtures.HarborOrgOwnerNadiaEmail, organizationConsent(fixtures.HarborOrgOwnerNadiaPassword, harborID))
	rec := exchange(t, env, tokenForm(back.Query().Get("code")))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	return decodeToken(t, rec)
}

func connectionsOfHarbor(t *testing.T, env *testhelper.TestEnv) []siteapi.SiteOrganizationAgentConnectionResource {
	t.Helper()
	found, err := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail).SiteOrganizationAgentConnectionsList(t.Context(),
		siteapi.SiteOrganizationAgentConnectionsListParams{OrganizationID: harborID})
	require.NoError(t, err)
	return found
}

func toolNames(t *testing.T, env *testhelper.TestEnv, bearer string) []string {
	t.Helper()
	listed, err := env.MCPClient(t, bearer).ListTools(t.Context(), nil)
	require.NoError(t, err)
	return lo.Map(listed.Tools, func(tool *mcp.Tool, _ int) string { return tool.Name })
}

// An Organization Owner connects an agent to the Organization, with no Membership anywhere in it. It
// is offered the Organization's operations and no Workspace's, and is listed on the Organization.
func TestAnOrganizationOwnerConnectsAnAgentToTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)

	tok := connectNadia(t, env)

	assert.Equal(t, "workspaces:read workspaces:write people:read people:write", tok.Scope)
	names := toolNames(t, env, tok.AccessToken)
	assert.ElementsMatch(t, []string{
		"organization_workspaces_list", "organization_workspaces_create", "organization_workspaces_get", "organization_workspaces_update",
		"organization_people_list", "organization_people_invite", "organization_people_change_role", "organization_people_deactivate",
	}, names)
	listed := lo.Map(connectionsOfHarbor(t, env), func(c siteapi.SiteOrganizationAgentConnectionResource, _ int) string {
		return c.Name + " by " + c.UserName
	})
	assert.Equal(t, []string{"Fixture Connector by " + fixtures.HarborOrgOwnerNadiaName}, listed)
	tokens, err := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail).SiteOrganizationTokensList(t.Context(),
		siteapi.SiteOrganizationTokensListParams{OrganizationID: harborID})
	require.NoError(t, err)
	assert.Empty(t, tokens, "an agent connection is not listed with the Organization tokens")
}

// The connection's token was issued for /mcp: /api refuses it.
func TestAnOrganizationConnectionDoesNotReachTheAPI(t *testing.T) {
	env := testhelper.Setup(t)
	tok := connectNadia(t, env)

	_, err := env.ExternalWithToken(t, tok.AccessToken).OrganizationPeopleList(t.Context(), externalapi.OrganizationPeopleListParams{
		OrganizationID: testhelper.EID[externalapi.EntityID](fixtures.HarborOrganizationID),
	})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Who is no Organization Owner is offered no connection to it.
func TestOnlyAnOrganizationOwnerConnectsAnAgentToTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	in := organizationConsent(fixtures.HarborWorkspaceOwnerWesPassword, harborID)

	// test writes: the consent decision is the operation under test: its refusal is asserted
	_, err := env.SiteActor(t, fixtures.HarborWorkspaceOwnerWesEmail).SiteOAuthConsent(t.Context(), &in)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	connections := connectionsOfHarbor(t, env)
	assert.Empty(t, connections)
}

// A refresh rotates the connection's secret and keeps the connection; a used refresh token ends it.
func TestAnOrganizationConnectionRefreshesAndAReusedRefreshTokenEndsIt(t *testing.T) {
	env := testhelper.Setup(t)
	tok := connectNadia(t, env)

	rec := exchange(t, env, refreshForm(tok.RefreshToken))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	next := decodeToken(t, rec)
	status := mcpStatus(t, env, tok.AccessToken)
	assert.Equal(t, http.StatusUnauthorized, status)
	names := toolNames(t, env, next.AccessToken)
	assert.Contains(t, names, "organization_people_list")

	replayed := decodeToken(t, exchange(t, env, refreshForm(tok.RefreshToken)))

	assert.Equal(t, "invalid_grant", replayed.Error)
	status2 := mcpStatus(t, env, next.AccessToken)
	assert.Equal(t, http.StatusUnauthorized, status2)
	connections := connectionsOfHarbor(t, env)
	assert.Empty(t, connections)
}

// A disconnected agent's credentials are over.
func TestDisconnectingAnAgentOfTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	tok := connectNadia(t, env)

	// test writes: the revocation is the transition under test
	err := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail).SiteOrganizationAgentConnectionsRevoke(t.Context(),
		siteapi.SiteOrganizationAgentConnectionsRevokeParams{OrganizationID: harborID, AgentConnectionID: connectionsOfHarbor(t, env)[0].ID})

	require.NoError(t, err)
	status := mcpStatus(t, env, tok.AccessToken)
	assert.Equal(t, http.StatusUnauthorized, status)
	refused := decodeToken(t, exchange(t, env, refreshForm(tok.RefreshToken))).Error
	assert.Equal(t, "invalid_grant", refused)
}

// The connection ends with its User's Organization Owner role, and a code not yet exchanged with it.
func TestAnOrganizationConnectionEndsWithTheOwnerRole(t *testing.T) {
	env := testhelper.Setup(t)
	tok := connectNadia(t, env)
	back := consentAs(t, env, fixtures.HarborOrgOwnerNadiaEmail, organizationConsent(fixtures.HarborOrgOwnerNadiaPassword, harborID))
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	// test writes: the handover is how the role is lost
	err := nadia.SiteOrganizationOwnersHandOver(t.Context(), siteapi.SiteOrganizationOwnersHandOverParams{
		OrganizationID: harborID, UserID: testhelper.EID[siteapi.EntityID](fixtures.HarborWorkspaceOwnerWesID),
	})

	require.NoError(t, err)
	status := mcpStatus(t, env, tok.AccessToken)
	assert.Equal(t, http.StatusUnauthorized, status)
	refused := decodeToken(t, exchange(t, env, refreshForm(tok.RefreshToken))).Error
	assert.Equal(t, "invalid_grant", refused)
	refused2 := decodeToken(t, exchange(t, env, tokenForm(back.Query().Get("code")))).Error
	assert.Equal(t, "invalid_grant", refused2)
}

// "Sign out everywhere" of a User's credentials ends their connection to an Organization too.
func TestRevokingAllOfAUsersCredentialsEndsTheirOrganizationConnection(t *testing.T) {
	env := testhelper.Setup(t)
	tok := connectNadia(t, env)

	// test writes: the revocation is the transition under test
	err := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail).SiteUserCredentialsDelete(t.Context())

	require.NoError(t, err)
	status := mcpStatus(t, env, tok.AccessToken)
	assert.Equal(t, http.StatusUnauthorized, status)
}

// What the agent does is done as its User: a new Workspace has them as its Owner, and its
// Invitations outlive the hour of its access token.
func TestAnOrganizationConnectionActsAsItsUser(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	s := env.MCPClient(t, connectNadia(t, env).AccessToken)

	created, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "organization_workspaces_create", Arguments: map[string]any{"name": "Harbor Bikes"}})
	require.NoError(t, err)
	require.False(t, created.IsError, "%v", created.Content)
	invited, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "organization_people_invite", Arguments: map[string]any{
		"emails":     []any{"ada@example.com"},
		"workspaces": []any{map[string]any{"workspaceId": testhelper.ID(fixtures.HarborBakeryID), "role": "member"}},
	}})
	require.NoError(t, err)
	require.False(t, invited.IsError, "%v", invited.Content)

	ws, err := env.Unscoped.Workspace.Query().Where(workspace.Name("Harbor Bikes")).Only(t.Context())
	require.NoError(t, err)
	owner, err := env.Unscoped.Membership.Query().Where(membership.WorkspaceID(ws.ID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.HarborOrgOwnerNadiaID), owner.UserID)
	sent, err := env.Unscoped.Invitation.Query().Where(invitation.Email("ada@example.com")).Only(t.Context())
	require.NoError(t, err)
	assert.Greater(t, sent.ExpiresAt, clock.Now().Add(24*time.Hour))
	// The mail names the User of the connection as the inviter.
	mail := env.SystemMail.Messages()
	toAda := lo.Filter(mail, func(m messaging.EmailMessage, _ int) bool { return m.To == "ada@example.com" })
	require.NotEmpty(t, toAda)
	assert.Contains(t, toAda[0].Text, fixtures.HarborOrgOwnerNadiaName)
}

func TestAnOrganizationConnectionEndsWhenItsUserDeletesThemself(t *testing.T) {
	env := testhelper.Setup(t)
	tok := connectNadia(t, env)
	// test writes: a second Owner, without whom the last one cannot delete themself
	err := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail).SiteOrganizationOwnersAppoint(t.Context(),
		siteapi.SiteOrganizationOwnersAppointParams{OrganizationID: harborID, UserID: testhelper.EID[siteapi.EntityID](fixtures.HarborWorkspaceOwnerWesID)})
	require.NoError(t, err)

	// test writes: the User deletion is the transition under test
	_, err = env.SiteActorProven(t, fixtures.HarborOrgOwnerNadiaEmail).SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	status := mcpStatus(t, env, tok.AccessToken)
	assert.Equal(t, http.StatusUnauthorized, status)
}

// A connection reads the people with nobody asked.
func TestAnOrganizationConnectionReadsThePeopleUnasked(t *testing.T) {
	env := testhelper.Setup(t)
	var questions []string
	s := env.MCPClientAsking(t, connectNadia(t, env).AccessToken, func(_ context.Context, r *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		questions = append(questions, r.Params.Message)
		return &mcp.ElicitResult{Action: "decline"}, nil
	})

	people, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "organization_people_list"})

	require.NoError(t, err)
	assert.False(t, people.IsError, "%v", people.Content)
	assert.Empty(t, questions)
}

// Fixture: Dan owns Bluth's Organization, which has no live Workspace.
func TestAnOrganizationConnectionEndsWithItsOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	bluth := testhelper.EID[siteapi.EntityID](12)
	back := consentAs(t, env, fixtures.DeletedWorkspaceOwnerDanEmail, organizationConsent(fixtures.DeletedWorkspaceOwnerDanPassword, bluth))
	tok := decodeToken(t, exchange(t, env, tokenForm(back.Query().Get("code"))))

	// test writes: the deletion is the transition under test
	err := env.SiteActor(t, fixtures.DeletedWorkspaceOwnerDanEmail).SiteOrganizationsDelete(t.Context(),
		siteapi.SiteOrganizationsDeleteParams{OrganizationID: bluth})

	require.NoError(t, err)
	status := mcpStatus(t, env, tok.AccessToken)
	assert.Equal(t, http.StatusUnauthorized, status)
	refused := decodeToken(t, exchange(t, env, refreshForm(tok.RefreshToken))).Error
	assert.Equal(t, "invalid_grant", refused)
}

// The exchange of a code and the loss of the role meet on the Organization Owners' lock: whichever
// is first, no live connection is left.
func TestACodeExchangedBesideTheLossOfTheRoleLeavesNoConnection(t *testing.T) {
	for name, exchangeFirst := range map[string]bool{"the exchange first": true, "the loss first": false} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			back := consentAs(t, env, fixtures.HarborOrgOwnerNadiaEmail, organizationConsent(fixtures.HarborOrgOwnerNadiaPassword, harborID))
			nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
			writers := []testhelper.Writer{
				{Name: "exchange", Run: func() error {
					exchange(t, env, tokenForm(back.Query().Get("code")))
					return nil
				}},
				{Name: "hand over", Run: func() error {
					// test writes: the handover is how the role is lost
					return nadia.SiteOrganizationOwnersHandOver(t.Context(), siteapi.SiteOrganizationOwnersHandOverParams{
						OrganizationID: harborID, UserID: testhelper.EID[siteapi.EntityID](fixtures.HarborWorkspaceOwnerWesID),
					})
				}},
			}
			reversed := slices.Clone(writers)
			slices.Reverse(reversed)
			order := lo.Ternary(exchangeFirst, writers, reversed)

			errs := env.QueueBehindKey(t, postgres.OrganizationOwnersKey(fixtures.HarborOrganizationID), order...)

			require.NoError(t, errs["hand over"])
			left, err := env.SiteActor(t, fixtures.HarborWorkspaceOwnerWesEmail).SiteOrganizationAgentConnectionsList(t.Context(),
				siteapi.SiteOrganizationAgentConnectionsListParams{OrganizationID: harborID})
			require.NoError(t, err)
			assert.Empty(t, left)
		})
	}
}
