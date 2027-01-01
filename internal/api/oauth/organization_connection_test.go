package oauth_test

import (
	"context"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/organizationoauthcode"
	"github.com/getsphericon/sphericon/ent/organizationoauthrefreshtoken"
	"github.com/getsphericon/sphericon/ent/organizationtoken"
	"github.com/getsphericon/sphericon/ent/workspace"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixtures: Orla and Otto own Trailhead's Organization (organizations.yml id 4790000) and are members
// of none of its Workspaces; Tilly is a Workspace's Owner alone. Orla also owns Trailhead Spare (id
// 4790001), which has no Workspace. Their agent connections are in organization_tokens.yml.
const (
	trailheadOrganizationID = 4790000
	spareOrganizationID     = 4790001
)

var (
	trailheadOrganization = testhelper.EID[siteapi.EntityID](trailheadOrganizationID)

	orlasConnection = credentials.OrganizationToken.Value(fixtures.OrganizationAgentConnectionOrlaPrefix, fixtures.OrganizationAgentConnectionOrlaSecret)
	revokedOfOrlas  = credentials.OrganizationToken.Value(fixtures.OrganizationAgentConnectionRevokedPrefix, fixtures.OrganizationAgentConnectionRevokedSecret)
)

// organizationConsent is the consent of a User with password to the Organization id.
func organizationConsent(password string, id siteapi.EntityID) siteapi.SiteOAuthConsentInput {
	in := consentInput("contacts:read", false)
	in.WorkspaceID = siteapi.OptEntityID{}
	in.OrganizationID = siteapi.NewOptEntityID(id)
	in.CurrentPassword = siteapi.NewOptString(password)
	return in
}

// activeConnections is the agent connections to the Organization that the User made and nothing revoked.
func activeConnections(t *testing.T, env *testhelper.TestEnv, organizationID, userID int64) []int64 {
	t.Helper()
	return env.Unscoped.OrganizationToken.Query().Where(
		organizationtoken.OrganizationID(organizationID), organizationtoken.CreatedByID(userID),
		organizationtoken.OauthClientIDNotNil(), organizationtoken.RevokedAtIsNil(),
	).IDsX(t.Context())
}

// connectionOf is the agent connection the access token was issued for.
func connectionOf(t *testing.T, env *testhelper.TestEnv, accessToken string) *ent.OrganizationToken {
	t.Helper()
	parsed := credentials.OrganizationToken.Parse(accessToken)
	require.NotNil(t, parsed, "an access token is an Organization token")
	return env.Unscoped.OrganizationToken.Query().Where(organizationtoken.Prefix(parsed.Prefix)).OnlyX(t.Context())
}

func toolNames(t *testing.T, env *testhelper.TestEnv, bearer string) []string {
	t.Helper()
	listed, err := env.MCPClient(t, bearer).ListTools(t.Context(), nil)
	require.NoError(t, err)
	return lo.Map(listed.Tools, func(tool *mcp.Tool, _ int) string { return tool.Name })
}

// An Organization Owner connects an agent to the Organization, with no Membership anywhere in it.
func TestAnOrganizationOwnerConsentsToAnAgentOfTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	in := organizationConsent(fixtures.TrailheadOrgOwnerOrlaPassword, trailheadOrganization)

	back := consentAs(t, env, fixtures.TrailheadOrgOwnerOrlaEmail, in)

	issued := env.Unscoped.OrganizationOAuthCode.Query().
		Where(organizationoauthcode.CodeHash(credentials.HashSecret(back.Query().Get("code")))).OnlyX(t.Context())
	assert.Equal(t, int64(trailheadOrganizationID), issued.OrganizationID)
	assert.Equal(t, int64(fixtures.TrailheadOrgOwnerOrlaID), issued.UserID)
	assert.Equal(t, int64(fixtures.FixtureConnectorID), issued.ClientID)
	assert.Equal(t, in.CodeChallenge, issued.CodeChallenge)
	assert.Equal(t, fixtureRedirectURI, issued.RedirectURI)
	assert.Nil(t, issued.UsedAt)
	assert.WithinDuration(t, time.Now().Add(5*time.Minute), issued.ExpiresAt, time.Minute)
}

// The connection has the Organization's scopes, whatever the client asked for.
func TestTheExchangeOfAnOrganizationCodeMakesAConnectionOfItsUser(t *testing.T) {
	env := testhelper.Setup(t)
	form := tokenForm(fixtures.OrganizationOAuthCodeOrlaCode)

	rec := exchange(t, env, form)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	tok := decodeToken(t, rec)
	assert.Equal(t, "workspaces:read workspaces:write people:read people:write", tok.Scope)
	assert.NotEmpty(t, tok.RefreshToken)
	made := connectionOf(t, env, tok.AccessToken)
	assert.Equal(t, int64(trailheadOrganizationID), made.OrganizationID)
	assert.Equal(t, new(int64(fixtures.TrailheadOrgOwnerOrlaID)), made.CreatedByID)
	assert.Equal(t, new(int64(fixtures.FixtureConnectorID)), made.OauthClientID)
	issued := credentials.OrganizationToken.Parse(tok.AccessToken)
	require.NotNil(t, issued)
	assert.Equal(t, credentials.HashSecret(issued.Secret), made.SecretHash, "the returned token works")
	assert.Equal(t, strings.Fields(tok.Scope), made.Scopes)
	require.NotNil(t, made.ExpiresAt)
	assert.WithinDuration(t, time.Now().Add(time.Hour), *made.ExpiresAt, time.Minute)
	assert.Nil(t, made.RevokedAt)
	refresh := env.Unscoped.OrganizationOAuthRefreshToken.Query().
		Where(organizationoauthrefreshtoken.OrganizationTokenID(made.ID)).OnlyX(t.Context())
	assert.Equal(t, credentials.HashSecret(tok.RefreshToken), refresh.TokenHash, "the returned refresh token works")
	code := env.Unscoped.OrganizationOAuthCode.GetX(t.Context(), fixtures.OrganizationOAuthCodeOrlaID)
	assert.NotNil(t, code.UsedAt)
}

// A code makes one connection.
func TestAUsedOrganizationCodeIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	form := tokenForm(fixtures.OrganizationOAuthCodeUsedCode)
	connections := env.Unscoped.OrganizationToken.Query().Order(organizationtoken.ByID())
	before := connections.Clone().IDsX(t.Context())

	rec := exchange(t, env, form)

	refusal := decodeToken(t, rec)
	assert.Equal(t, "invalid_grant", refusal.Error, rec.Body.String())
	after := connections.IDsX(t.Context())
	assert.Equal(t, before, after, "a used code makes no connection")
}

// An Organization's code is its client's, and PKCE's.
func TestAnOrganizationCodeIsExchangedOnlyAsItWasAskedFor(t *testing.T) {
	for name, edit := range map[string]url.Values{
		"wrong verifier": {"code_verifier": {strings.Repeat("a", 43)}},
		"another client": {"client_id": {"native-client"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := tokenForm(fixtures.OrganizationOAuthCodeOrlaCode)
			maps.Copy(form, edit)
			connections := env.Unscoped.OrganizationToken.Query().Order(organizationtoken.ByID())
			before := connections.Clone().IDsX(t.Context())

			rec := exchange(t, env, form)

			refusal := decodeToken(t, rec)
			assert.Equal(t, "invalid_grant", refusal.Error, rec.Body.String())
			after := connections.IDsX(t.Context())
			assert.Equal(t, before, after, "a refused exchange makes no connection")
			code := env.Unscoped.OrganizationOAuthCode.GetX(t.Context(), fixtures.OrganizationOAuthCodeOrlaID)
			assert.Nil(t, code.UsedAt, "the code stays the right request's")
		})
	}
}

// It is offered the Organization's operations and no Workspace's.
func TestAnOrganizationConnectionIsOfferedTheOrganizationsTools(t *testing.T) {
	env := testhelper.Setup(t)

	names := toolNames(t, env, orlasConnection)

	assert.ElementsMatch(t, []string{
		"organization_workspaces_list", "organization_workspaces_create", "organization_workspaces_get", "organization_workspaces_update",
		"organization_people_list", "organization_people_invite", "organization_people_change_role", "organization_people_deactivate",
	}, names)
}

func TestTheAgentConnectionsOfAnOrganizationAreListedOnIt(t *testing.T) {
	env := testhelper.Setup(t)
	orla := env.SiteActor(t, fixtures.TrailheadOrgOwnerOrlaEmail)
	params := siteapi.SiteOrganizationAgentConnectionsListParams{OrganizationID: trailheadOrganization}

	found, err := orla.SiteOrganizationAgentConnectionsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(found, func(c siteapi.SiteOrganizationAgentConnectionResource, _ int) int64 { return testhelper.Key(c.ID) })
	assert.ElementsMatch(t, []int64{fixtures.OrganizationAgentConnectionOrlaID, fixtures.OrganizationAgentConnectionOttoID}, ids)
	listed := lo.Map(found, func(c siteapi.SiteOrganizationAgentConnectionResource, _ int) string {
		return c.Name + " by " + c.UserName
	})
	assert.ElementsMatch(t, []string{
		"Fixture Connector by " + fixtures.TrailheadOrgOwnerOrlaName,
		"Fixture Connector by " + fixtures.TrailheadOrgOwnerOttoName,
	}, listed)
}

func TestAnAgentConnectionIsNotListedWithTheOrganizationTokens(t *testing.T) {
	env := testhelper.Setup(t)
	orla := env.SiteActor(t, fixtures.TrailheadOrgOwnerOrlaEmail)
	params := siteapi.SiteOrganizationTokensListParams{OrganizationID: trailheadOrganization}

	tokens, err := orla.SiteOrganizationTokensList(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, tokens)
}

// The connection's token was issued for /mcp: /api refuses it.
func TestAnOrganizationConnectionDoesNotReachTheAPI(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalWithToken(t, orlasConnection)

	_, err := api.OrganizationPeopleList(t.Context(), externalapi.OrganizationPeopleListParams{
		OrganizationID: testhelper.EID[externalapi.EntityID](trailheadOrganizationID),
	})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Who is no Organization Owner is offered no connection to it.
func TestOnlyAnOrganizationOwnerConnectsAnAgentToTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	tilly := env.SiteActor(t, fixtures.TrailheadOwnerTillyEmail)
	in := organizationConsent(fixtures.TrailheadOwnerTillyPassword, trailheadOrganization)

	// test writes: the consent decision is the operation under test: its refusal is asserted
	_, err := tilly.SiteOAuthConsent(t.Context(), &in)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	issued := env.Unscoped.OrganizationOAuthCode.Query().Where(organizationoauthcode.UserID(fixtures.TrailheadOwnerTillyID)).IDsX(t.Context())
	assert.Empty(t, issued)
}

// A refresh rotates the connection's secret and keeps the connection.
func TestAnOrganizationConnectionRefreshes(t *testing.T) {
	env := testhelper.Setup(t)
	before := env.Unscoped.OrganizationToken.GetX(t.Context(), fixtures.OrganizationAgentConnectionOrlaID)
	form := refreshForm(fixtures.OrganizationRefreshOrlaToken)

	rec := exchange(t, env, form)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	next := decodeToken(t, rec)
	issued := credentials.OrganizationToken.Parse(next.AccessToken)
	require.NotNil(t, issued)
	assert.Equal(t, before.Prefix, issued.Prefix)
	after := env.Unscoped.OrganizationToken.GetX(t.Context(), fixtures.OrganizationAgentConnectionOrlaID)
	assert.Equal(t, credentials.HashSecret(issued.Secret), after.SecretHash)
	assert.NotEqual(t, before.SecretHash, after.SecretHash, "the old secret is dead")
	assert.Nil(t, after.RevokedAt)
	spent := env.Unscoped.OrganizationOAuthRefreshToken.GetX(t.Context(), fixtures.OrganizationRefreshOrlaID)
	assert.NotNil(t, spent.UsedAt)
	made := env.Unscoped.OrganizationOAuthRefreshToken.Query().
		Where(organizationoauthrefreshtoken.TokenHash(credentials.HashSecret(next.RefreshToken))).OnlyX(t.Context())
	assert.Equal(t, int64(fixtures.OrganizationAgentConnectionOrlaID), made.OrganizationTokenID)
}

// A refresh token rotated away and presented again may be stolen: the connection ends (ADR 0016).
func TestAReusedRefreshTokenEndsAnOrganizationConnection(t *testing.T) {
	env := testhelper.Setup(t)
	form := refreshForm(fixtures.OrganizationRefreshUsedToken)

	rec := exchange(t, env, form)

	refusal := decodeToken(t, rec)
	assert.Equal(t, "invalid_grant", refusal.Error)
	row := env.Unscoped.OrganizationToken.GetX(t.Context(), fixtures.OrganizationAgentConnectionOrlaID)
	assert.NotNil(t, row.RevokedAt)
}

// A connection is its User's: without one it does nothing and renews nothing.
func TestAnOrganizationConnectionWithNoUserIsRefused(t *testing.T) {
	t.Run("on /mcp", func(t *testing.T) {
		env := testhelper.Setup(t)
		bearer := credentials.OrganizationToken.Value(fixtures.OrganizationAgentConnectionOrphanPrefix, fixtures.OrganizationAgentConnectionOrphanSecret)

		status := mcpStatus(t, env, bearer)

		assert.Equal(t, http.StatusUnauthorized, status)
	})
	t.Run("its refresh token", func(t *testing.T) {
		env := testhelper.Setup(t)
		form := refreshForm(fixtures.OrganizationRefreshOrphanToken)

		rec := exchange(t, env, form)

		refusal := decodeToken(t, rec)
		assert.Equal(t, "invalid_grant", refusal.Error, rec.Body.String())
	})
}

func TestDisconnectingAnAgentOfTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	orla := env.SiteActor(t, fixtures.TrailheadOrgOwnerOrlaEmail)
	params := siteapi.SiteOrganizationAgentConnectionsRevokeParams{
		OrganizationID: trailheadOrganization, AgentConnectionID: testhelper.EID[siteapi.EntityID](fixtures.OrganizationAgentConnectionOrlaID),
	}

	// test writes: the revocation is the transition under test
	err := orla.SiteOrganizationAgentConnectionsRevoke(t.Context(), params)

	require.NoError(t, err)
	row := env.Unscoped.OrganizationToken.GetX(t.Context(), fixtures.OrganizationAgentConnectionOrlaID)
	assert.NotNil(t, row.RevokedAt)
}

// A revoked connection's credentials are over: the fixtures hold one already revoked, its secret and
// its refresh token unexpired.
func TestARevokedOrganizationConnectionsTokensAreRefused(t *testing.T) {
	t.Run("on /mcp", func(t *testing.T) {
		env := testhelper.Setup(t)

		status := mcpStatus(t, env, revokedOfOrlas)

		assert.Equal(t, http.StatusUnauthorized, status)
	})
	t.Run("its refresh token", func(t *testing.T) {
		env := testhelper.Setup(t)
		form := refreshForm(fixtures.OrganizationRefreshRevokedToken)

		rec := exchange(t, env, form)

		refusal := decodeToken(t, rec)
		assert.Equal(t, "invalid_grant", refusal.Error)
	})
}

// The connection ends with its User's Organization Owner role, and a code not yet exchanged with it.
func TestAnOrganizationConnectionEndsWithTheOwnerRole(t *testing.T) {
	env := testhelper.Setup(t)
	orla := env.SiteActor(t, fixtures.TrailheadOrgOwnerOrlaEmail)
	params := siteapi.SiteOrganizationOwnersHandOverParams{
		OrganizationID: trailheadOrganization, UserID: testhelper.EID[siteapi.EntityID](fixtures.TrailheadOwnerTillyID),
	}

	// test writes: the handover is how the role is lost
	err := orla.SiteOrganizationOwnersHandOver(t.Context(), params)

	require.NoError(t, err)
	left := activeConnections(t, env, trailheadOrganizationID, fixtures.TrailheadOrgOwnerOrlaID)
	assert.Empty(t, left)
	codes := env.Unscoped.OrganizationOAuthCode.Query().Where(organizationoauthcode.UserID(fixtures.TrailheadOrgOwnerOrlaID)).IDsX(t.Context())
	assert.Empty(t, codes)
	spares := activeConnections(t, env, spareOrganizationID, fixtures.TrailheadOrgOwnerOrlaID)
	assert.Equal(t, []int64{fixtures.OrganizationAgentConnectionSpareID}, spares, "the role of another Organization stands")
}

// "Sign out everywhere" of a User's credentials ends their connections to an Organization too.
func TestRevokingAllOfAUsersCredentialsEndsTheirOrganizationConnections(t *testing.T) {
	env := testhelper.Setup(t)
	orla := env.SiteActor(t, fixtures.TrailheadOrgOwnerOrlaEmail)

	// test writes: the revocation is the transition under test
	err := orla.SiteUserCredentialsDelete(t.Context())

	require.NoError(t, err)
	left := activeConnections(t, env, trailheadOrganizationID, fixtures.TrailheadOrgOwnerOrlaID)
	assert.Empty(t, left)
	spare := env.Unscoped.OrganizationToken.GetX(t.Context(), fixtures.OrganizationAgentConnectionSpareID)
	assert.NotNil(t, spare.RevokedAt, "every Organization's connection ends")
	codes := env.Unscoped.OrganizationOAuthCode.Query().
		Where(organizationoauthcode.UserID(fixtures.TrailheadOrgOwnerOrlaID)).IDsX(t.Context())
	assert.Empty(t, codes, "no code is left to become a connection")
}

// What the agent does is done as its User: a new Workspace has them as its Owner.
func TestAWorkspaceAnOrganizationConnectionCreatesIsItsUsers(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, orlasConnection)

	created, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "organization_workspaces_create", Arguments: map[string]any{"name": "Trailhead Bikes"}})

	require.NoError(t, err)
	require.False(t, created.IsError, "%v", created.Content)
	ws := env.Unscoped.Workspace.Query().Where(workspace.Name("Trailhead Bikes")).OnlyX(t.Context())
	owner := env.Unscoped.Membership.Query().Where(membership.WorkspaceID(ws.ID)).OnlyX(t.Context())
	assert.Equal(t, int64(fixtures.TrailheadOrgOwnerOrlaID), owner.UserID)
}

// An Invitation it sends outlives the hour of its access token, and names its User as the inviter.
func TestAnInvitationOfAnOrganizationConnectionIsItsUsers(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, orlasConnection)

	invited, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "organization_people_invite", Arguments: map[string]any{
		"emails":     []any{"ada@example.com"},
		"workspaces": []any{map[string]any{"workspaceId": testhelper.ID(fixtures.TrailheadID), "role": "member"}},
	}})

	require.NoError(t, err)
	require.False(t, invited.IsError, "%v", invited.Content)
	sent := env.Unscoped.Invitation.Query().Where(invitation.Email("ada@example.com")).OnlyX(t.Context())
	assert.Greater(t, sent.ExpiresAt, time.Now().Add(24*time.Hour))
	mail := env.SystemMail.Messages()
	toAda := lo.Filter(mail, func(m messaging.EmailMessage, _ int) bool { return m.To == "ada@example.com" })
	require.NotEmpty(t, toAda)
	assert.Contains(t, toAda[0].Text, fixtures.TrailheadOrgOwnerOrlaName)
}

// Otto is Trailhead's second Organization Owner, so he may delete himself.
func TestAnOrganizationConnectionEndsWhenItsUserDeletesThemself(t *testing.T) {
	env := testhelper.Setup(t)
	otto := env.SiteActorProven(t, fixtures.TrailheadOrgOwnerOttoEmail)

	// test writes: the User deletion is the transition under test
	_, err := otto.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	row := env.Unscoped.OrganizationToken.GetX(t.Context(), fixtures.OrganizationAgentConnectionOttoID)
	assert.NotNil(t, row.RevokedAt)
}

// A connection reads the people with nobody asked.
func TestAnOrganizationConnectionReadsThePeopleUnasked(t *testing.T) {
	env := testhelper.Setup(t)
	var questions []string
	s := env.MCPClientAsking(t, orlasConnection, func(_ context.Context, r *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		questions = append(questions, r.Params.Message)
		return &mcp.ElicitResult{Action: "decline"}, nil
	})

	people, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "organization_people_list"})

	require.NoError(t, err)
	assert.False(t, people.IsError, "%v", people.Content)
	assert.Empty(t, questions)
}

// Trailhead Spare has no live Workspace, so it can be deleted.
func TestAnOrganizationConnectionEndsWithItsOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	orla := env.SiteActor(t, fixtures.TrailheadOrgOwnerOrlaEmail)
	params := siteapi.SiteOrganizationsDeleteParams{OrganizationID: testhelper.EID[siteapi.EntityID](spareOrganizationID)}

	// test writes: the deletion is the transition under test
	err := orla.SiteOrganizationsDelete(t.Context(), params)

	require.NoError(t, err)
	left := activeConnections(t, env, spareOrganizationID, fixtures.TrailheadOrgOwnerOrlaID)
	assert.Empty(t, left)
}
