package oauth_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/oauthcode"
	"github.com/getsphericon/sphericon/ent/suppression"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// connectAs plays the consent of the User email to scope in the Workspace workspaceID and the
// code exchange, and returns the Agent connection's first token response.
func connectAs(t *testing.T, env *testhelper.TestEnv, email string, workspaceID siteapi.EntityId, scope string) tokenResponse {
	t.Helper()
	in := approval(scope, false)
	in.WorkspaceId = workspaceID
	back := consentAs(t, env, email, in)
	rec := exchange(t, env, tokenForm(back.Query().Get("code")))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	return decodeToken(t, rec)
}

// A member may approve a client (ADR 0061): the Agent connection is hers, listed among her Agent connections
// and not among the Workspace's API tokens.
func TestAMemberMakesAnAgentConnectionOfHerOwn(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	tok := connectAs(t, env, fixtures.MemberMaryEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), "contacts:read contacts:write")

	assert.Equal(t, "contacts:read contacts:write", tok.Scope)
	row := agentConnectionOf(t, env, tok.AccessToken)
	assert.Equal(t, new(int64(fixtures.AcmeMemberMembershipID)), row.MembershipID)
	_, err := env.MCPClient(t, tok.AccessToken).ListTools(t.Context(), nil)
	require.NoError(t, err)

	listed, err := mary.SiteAgentConnectionsList(t.Context(), siteapi.SiteAgentConnectionsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	agentConnections := listed
	agentConnectionIDs := lo.Map(agentConnections, func(r siteapi.SiteAgentConnectionResource, _ int) siteapi.EntityId { return r.ID })
	at := slices.Index(agentConnectionIDs, testhelper.EID[siteapi.EntityId](row.ID))
	require.NotEqual(t, -1, at, "the new Agent connection is among hers")
	assert.Equal(t, "Fixture Connector", agentConnections[at].Name)
	assert.Equal(t, fixtures.MemberMaryName, agentConnections[at].UserName)
	assert.Equal(t, testhelper.EID[siteapi.EntityId](fixtures.MemberMaryID), agentConnections[at].UserId)

	tokens, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteTokensList(t.Context(), siteapi.SiteTokensListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	for _, token := range tokens {
		assert.NotEqual(t, testhelper.EID[siteapi.EntityId](row.ID), token.ID, "an Agent connection is not shown with the API tokens")
	}
	personalTokens, err := mary.SitePersonalTokensList(t.Context(), siteapi.SitePersonalTokensListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	personalIDs := lo.Map(personalTokens, func(r siteapi.SitePersonalTokenResource, _ int) siteapi.EntityId { return r.ID })
	assert.NotContains(t, personalIDs, testhelper.EID[siteapi.EntityId](row.ID), "an Agent connection is not a Personal token")
}

// An Agent connection pins the version of the external API that is current when it is made (ADR 0222).
func TestAnAgentConnectionPinsTheCurrentAPIVersion(t *testing.T) {
	env := testhelper.Setup(t)

	tok := connectAs(t, env, fixtures.MemberMaryEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), "contacts:read")

	pinned := agentConnectionOf(t, env, tok.AccessToken).APIVersion
	assert.Equal(t, apiversion.Current, pinned)
}

// The consent screen learns what the User may grant, and the server refuses a scope whose
// Permission the User's Role lacks: no code is issued.
func TestConsentBoundsTheScopesByTheUsersRole(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	described, err := mary.SiteOAuthDescribe(t.Context(), siteapi.SiteOAuthDescribeParams{
		ClientId: fixtureClientID, RedirectUri: fixtureRedirectURI,
		Scope: siteapi.NewOptString("contacts:read webhooks:read contacts:export suppressions:write"),
	})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteOAuthAuthorizationRequestRequiredPermissions{
		string(siteapi.GrantableScopeWebhooksRead):      siteapi.PermissionWebhooksManage,
		string(siteapi.GrantableScopeContactsExport):    siteapi.PermissionContactsExport,
		string(siteapi.GrantableScopeSuppressionsWrite): siteapi.PermissionSuppressionsManage,
	}, described.RequiredPermissions)

	for name, in := range map[string]siteapi.SiteOAuthDecisionInput{
		"a granted scope":      approval("contacts:read webhooks:read", false),
		"exporting a Contact":  approval("contacts:read contacts:export", false),
		"adding a Suppression": approval("contacts:write suppressions:write", false),
		"a setup scope": func() siteapi.SiteOAuthDecisionInput {
			in := approval("contacts:read sending_domains:write", false)
			in.AllowSetup = siteapi.NewOptBool(true)
			return in
		}(),
	} {
		t.Run(name, func(t *testing.T) {
			// test writes: the consent decision is the operation under test: its refusal or issued code is asserted
			_, err := mary.SiteOAuthDecide(t.Context(), &in)

			refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
			assert.Equal(t, siteapi.ProblemCodePermissionRequired, refused.Code)
			issued, err := env.Unscoped.OAuthCode.Query().Where(oauthcode.MembershipID(fixtures.AcmeMemberMembershipID)).Exist(t.Context())
			require.NoError(t, err)
			assert.False(t, issued, "a refused consent issues no code")
		})
	}
}

// An Agent connection can do what its scopes and its User's current Role allow: an admin's Agent connection to
// the webhook endpoints loses them on the request after the admin is made a member.
func TestADemotionTakesEffectOnTheNextRequest(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalWithToken(t, adasAgentConnection)

	_, err := api.WebhooksList(t.Context(), externalapi.WebhooksListParams{})
	require.NoError(t, err)

	// test writes: the demotion is the operation whose effect on the Agent connection the test checks
	env.DemoteVehementAdmin(t)

	_, err = api.WebhooksList(t.Context(), externalapi.WebhooksListParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, externalapi.ProblemCodePermissionRequired, refused.Code)
}

// An owner and an admin may grant exporting a Contact and adding a Suppression, which their Roles
// hold, and their Agent connection does both.
func TestAnOwnerOrAdminGrantsExportAndSuppressions(t *testing.T) {
	for name, email := range map[string]string{"owner": fixtures.OwnerJohnEmail, "admin": fixtures.AdminAliceEmail} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			tok := connectAs(t, env, email, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), "contacts:export suppressions:write")
			assert.Equal(t, "contacts:export suppressions:write", tok.Scope)
			api := env.ExternalWithToken(t, tok.AccessToken)

			// test writes: the export through the Agent connection is the operation under test
			exported, err := api.ContactExportsCreate(t.Context(), &externalapi.ContactExportInput{Email: externalapi.NewOptEmailAddress(fixtures.ContactBobEmail)}, externalapi.ContactExportsCreateParams{})
			require.NoError(t, err)
			assert.IsType(t, &externalapi.ContactExportsCreateOKApplicationOctetStreamHeaders{}, exported)

			// test writes: the suppression through the Agent connection is the operation under test
			_, err = api.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{Destination: "bounded@example.com"}, externalapi.SuppressionsCreateParams{})
			require.NoError(t, err)
		})
	}
}

// The Role bounds the new scopes on every request (ADR 0061): an admin's Agent connection that exports
// and suppresses (here Max's, a member) answers 403 permission_required on both, and the
// refused write leaves no row.
func TestADemotionTakesExportAndSuppressionsAway(t *testing.T) {
	env := testhelper.Setup(t)
	// Max is a member whose Agent connection holds the scopes it held as an admin.
	api := env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.ExportMemberMaxAgentConnectionPrefix, fixtures.ExportMemberMaxAgentConnectionSecret))

	// test writes: the export through the Agent connection is the operation under test
	_, err := api.ContactExportsCreate(t.Context(), &externalapi.ContactExportInput{ID: externalapi.NewOptEntityId(testhelper.EID[externalapi.EntityId](fixtures.ContactVehementVicID))}, externalapi.ContactExportsCreateParams{})
	refusedExport := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, externalapi.ProblemCodePermissionRequired, refusedExport.Code)

	// test writes: the suppression through the Agent connection is the operation under test
	_, err = api.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{Destination: "bounded@example.com"}, externalapi.SuppressionsCreateParams{})
	refusedSuppression := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, externalapi.ProblemCodePermissionRequired, refusedSuppression.Code)
	added, err := env.Unscoped.Suppression.Query().Where(suppression.Destination("bounded@example.com")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, added, "the refused call suppressed nothing")
}

// assertMelsAgentConnectionEnded checks that Mel's Agent connection is over: its access token is refused on
// /mcp and /api, its refresh token is no grant, and no row of her Membership is left.
func assertMelsAgentConnectionEnded(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	status := mcpStatus(t, env, melsAgentConnection)
	assert.Equal(t, http.StatusUnauthorized, status)
	_, err := env.ExternalWithToken(t, melsAgentConnection).ContactsList(t.Context(), externalapi.ContactsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
	refreshed := exchange(t, env, refreshForm(fixtures.VehementMemberRefreshToken))
	refresh := decodeToken(t, refreshed)
	assert.Equal(t, "invalid_grant", refresh.Error)
	remaining, err := env.Unscoped.ApiToken.Query().Where(apitoken.MembershipID(fixtures.VehementMemberMembershipID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, remaining)
}

// An Agent connection ends with its Membership: Leaving the Workspace removes it and its token is
// refused from then on.
func TestLeavingEndsTheUsersAgentConnections(t *testing.T) {
	env := testhelper.Setup(t)
	status := mcpStatus(t, env, melsAgentConnection)
	require.NotEqual(t, http.StatusUnauthorized, status)

	// test writes: leaving the Workspace is the operation whose end of the Agent connection the test checks
	err := env.SiteActor(t, fixtures.VehementMemberMelEmail).SiteWorkspacesLeave(t.Context(), siteapi.SiteWorkspacesLeaveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.VehementID)})
	require.NoError(t, err)

	assertMelsAgentConnectionEnded(t, env)
}

// An Agent connection is revoked when an Owner or Admin deactivates its User's Membership (ADR 0318).
func TestDeactivationRevokesTheUsersAgentConnections(t *testing.T) {
	env := testhelper.Setup(t)
	status := mcpStatus(t, env, melsAgentConnection)
	require.NotEqual(t, http.StatusUnauthorized, status)

	// test writes: deactivating the Membership is the operation whose revocation of the Agent connection the test checks
	_, err := env.SiteActor(t, fixtures.VehementAdminAdaEmail).SiteMembershipsDeactivate(t.Context(),
		siteapi.SiteMembershipsDeactivateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.VehementID), MembershipId: testhelper.EID[siteapi.EntityId](fixtures.VehementMemberMembershipID)})
	require.NoError(t, err)

	status = mcpStatus(t, env, melsAgentConnection)
	assert.Equal(t, http.StatusUnauthorized, status)
	refresh := decodeToken(t, exchange(t, env, refreshForm(fixtures.VehementMemberRefreshToken)))
	assert.Equal(t, "invalid_grant", refresh.Error)
	active, err := env.Unscoped.ApiToken.Query().Where(apitoken.MembershipID(fixtures.VehementMemberMembershipID), apitoken.RevokedAtIsNil()).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, active, "every credential of the member is revoked")
}

// An Agent connection ends when its User deletes themself.
func TestUserDeletionEndsTheUsersAgentConnections(t *testing.T) {
	env := testhelper.Setup(t)
	status := mcpStatus(t, env, melsAgentConnection)
	require.NotEqual(t, http.StatusUnauthorized, status)

	// test writes: deleting the User is the operation whose end of the Agent connection the test checks
	_, err := env.SiteActor(t, fixtures.VehementMemberMelEmail).SiteUserDeleteUser(t.Context(), &siteapi.SiteDeleteUserInput{
		Email:           fixtures.VehementMemberMelEmail,
		CurrentPassword: siteapi.NewOptString(fixtures.VehementMemberMelPassword),
	})
	require.NoError(t, err)

	assertMelsAgentConnectionEnded(t, env)
}

// What an Agent connection does is recorded in the Audit log as done by its User, with the Agent connection as
// the credential: the token and its client's self-declared name (ADR 0061, ADR 0132). The fixture
// client registered itself dynamically, so it has no host.
func TestAnAgentConnectionActsAsItsUser(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the update through the Agent connection is the operation whose Audit log entry the test checks
	_, err := env.ExternalWithToken(t, melsAgentConnection).ContactsUpdate(t.Context(),
		&externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilString("Renamed")},
		externalapi.ContactsUpdateParams{ContactId: testhelper.EID[externalapi.EntityId](fixtures.ContactVehementVicID), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, testhelper.Key(testhelper.EID[externalapi.EntityId](fixtures.ContactVehementVicID))))})
	require.NoError(t, err)

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	targets := lo.Map(got, func(e *events.AuditEntry, _ int) string { return e.TargetID })
	require.Equal(t, []string{testhelper.ID(fixtures.ContactVehementVicID)}, targets)
	assert.Equal(t, events.Actor{
		Kind: events.ActorUser, ID: testhelper.ID(fixtures.VehementMemberMelID), Name: fixtures.VehementMemberMelName,
		Credential: events.Credential{
			Kind:       events.CredentialAgentConnection,
			TokenID:    testhelper.ID(fixtures.VehementMemberAgentConnectionID),
			TokenName:  fixtures.VehementMemberAgentConnectionName,
			ClientName: "Fixture Connector",
		},
	}, got[0].Actor)
}

// An Agent connection of a client whose id is the URL of its Client ID Metadata Document carries the
// host of that URL beside the client's name.
func TestAnAgentConnectionOfAMetadataDocumentClientCarriesItsHost(t *testing.T) {
	env := testhelper.Setup(t)
	lenas := credentials.APIToken.Value(fixtures.LacunaOwnerAgentConnectionPrefix, fixtures.LacunaOwnerAgentConnectionSecret)

	// test writes: the update through the Agent connection is the operation whose Audit log entry the test checks
	_, err := env.ExternalWithToken(t, lenas).ContactsUpdate(t.Context(),
		&externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilString("Renamed")},
		externalapi.ContactsUpdateParams{ContactId: testhelper.EID[externalapi.EntityId](fixtures.ContactLacunaAdaID), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, testhelper.Key(testhelper.EID[externalapi.EntityId](fixtures.ContactLacunaAdaID))))})
	require.NoError(t, err)

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	targets := lo.Map(got, func(e *events.AuditEntry, _ int) string { return e.TargetID })
	require.Equal(t, []string{testhelper.ID(fixtures.ContactLacunaAdaID)}, targets)
	assert.Equal(t, events.Credential{
		Kind:       events.CredentialAgentConnection,
		TokenID:    testhelper.ID(fixtures.LacunaOwnerAgentConnectionID),
		TokenName:  fixtures.LacunaOwnerAgentConnectionName,
		ClientName: "Example Agent",
		ClientHost: "agent.example",
	}, got[0].Actor.Credential)
	assert.Equal(t, events.ActorUser, got[0].Actor.Kind, "an Agent connection acts as its User")
}

// Each User sees and revokes their own Agent connections; members:manage sees and revokes anyone's.
func TestAgentConnectionsAreTheirUsersOrAManagersToRevoke(t *testing.T) {
	env := testhelper.Setup(t)
	owners := testhelper.EID[siteapi.EntityId](fixtures.VehementOwnerAgentConnectionID)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)
	params := siteapi.SiteAgentConnectionsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.VehementID)}
	agentConnectionIDs := func(r siteapi.SiteAgentConnectionResource, _ int) siteapi.EntityId { return r.ID }

	melList, err := mel.SiteAgentConnectionsList(t.Context(), params)
	require.NoError(t, err)
	melSees := lo.Map(melList, agentConnectionIDs)
	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.VehementMemberAgentConnectionID)}, melSees, "a member sees only her own Agent connection")
	// test writes: revoking the Agent connection is the operation under test: who may revoke whose
	err = mel.SiteAgentConnectionsDelete(t.Context(), siteapi.SiteAgentConnectionsDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.VehementID), AgentConnectionId: owners})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	admin := env.SiteActor(t, fixtures.VehementAdminAdaEmail)
	adminList, err := admin.SiteAgentConnectionsList(t.Context(), params)
	require.NoError(t, err)
	adminSees := lo.Map(adminList, agentConnectionIDs)
	assert.ElementsMatch(t, []siteapi.EntityId{owners, testhelper.EID[siteapi.EntityId](fixtures.VehementAdminAgentConnectionID), testhelper.EID[siteapi.EntityId](fixtures.VehementMemberAgentConnectionID)}, adminSees, "members:manage sees anyone's")
	// test writes: revoking the Agent connection is the operation under test: who may revoke whose
	err = admin.SiteAgentConnectionsDelete(t.Context(), siteapi.SiteAgentConnectionsDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.VehementID), AgentConnectionId: owners})
	require.NoError(t, err)
	revoked := agentConnection(t, env, fixtures.VehementOwnerAgentConnectionID)
	assert.NotNil(t, revoked.RevokedAt)
}

// The Workspace's Two-factor requirement applies to an Agent connection as to its User's session: once
// the User's grace has ended without a Second factor, the Agent connection is refused (ADR 0020).
func TestTheTwoFactorRequirementWithholdsAnAgentConnection(t *testing.T) {
	// Umbrella requires a Second factor since 2026-03-01; Rita's grace ends a week later.
	graceEnds := time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)
	clock := testhelper.NewClock(graceEnds.Add(-time.Hour))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	status := mcpStatus(t, env, ritasAgentConnection)
	require.NotEqual(t, http.StatusForbidden, status)

	clock.Set(graceEnds.Add(time.Hour))

	rec := env.Serve(mcpRequest(t, ritasAgentConnection))
	assert.Equal(t, http.StatusForbidden, rec.Code)
	var problem struct {
		Code string `json:"code"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &problem))
	assert.Equal(t, string(siteapi.ProblemCodeSecondFactorRequired), problem.Code)
}
