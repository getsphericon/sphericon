package oauth_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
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
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// connectAs plays the consent of the User email to scope in the Workspace workspaceID and the
// code exchange, and returns the Agent connection's first token response.
func connectAs(t *testing.T, env *testhelper.TestEnv, email string, workspaceID siteapi.EntityID, scope string) tokenResponse {
	t.Helper()
	in := consentInput(scope, false)
	in.WorkspaceID = siteapi.NewOptEntityID(workspaceID)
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

	tok := connectAs(t, env, fixtures.MemberMaryEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "contacts:read contacts:write")

	assert.Equal(t, "contacts:read contacts:write", tok.Scope)
	row := agentConnectionOf(t, env, tok.AccessToken)
	assert.Equal(t, new(int64(fixtures.AcmeMemberMembershipID)), row.MembershipID)
	_, err := env.MCPClient(t, tok.AccessToken).ListTools(t.Context(), nil)
	require.NoError(t, err)

	listed, err := mary.SiteAgentConnectionsList(t.Context(), siteapi.SiteAgentConnectionsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	agentConnections := listed
	agentConnectionIDs := lo.Map(agentConnections, func(r siteapi.SiteAgentConnectionResource, _ int) siteapi.EntityID { return r.ID })
	at := slices.Index(agentConnectionIDs, testhelper.EID[siteapi.EntityID](row.ID))
	require.NotEqual(t, -1, at, "the new Agent connection is among hers")
	assert.Equal(t, "Fixture Connector", agentConnections[at].Name)
	assert.Equal(t, fixtures.MemberMaryName, agentConnections[at].UserName)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.MemberMaryID), agentConnections[at].UserID)

	tokens, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteTokensList(t.Context(), siteapi.SiteTokensListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	for _, token := range tokens {
		assert.NotEqual(t, testhelper.EID[siteapi.EntityID](row.ID), token.ID, "an Agent connection is not shown with the API tokens")
	}
	personalTokens, err := mary.SitePersonalTokensList(t.Context(), siteapi.SitePersonalTokensListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	personalIDs := lo.Map(personalTokens, func(r siteapi.SitePersonalTokenResource, _ int) siteapi.EntityID { return r.ID })
	assert.NotContains(t, personalIDs, testhelper.EID[siteapi.EntityID](row.ID), "an Agent connection is not a Personal token")
}

// An Agent connection pins the version of the external API that is current when it is made (ADR 0222).
func TestAnAgentConnectionPinsTheCurrentAPIVersion(t *testing.T) {
	env := testhelper.Setup(t)

	tok := connectAs(t, env, fixtures.MemberMaryEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "contacts:read")

	pinned := agentConnectionOf(t, env, tok.AccessToken).APIVersion
	assert.Equal(t, apiversion.Current, pinned)
}

// The consent screen learns what the User may grant, and the server refuses a scope whose
// Permission the User's Role lacks: no code is issued.
func TestConsentBoundsTheScopesByTheUsersRole(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	described, err := mary.SiteOAuthDescribe(t.Context(), siteapi.SiteOAuthDescribeParams{
		ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI,
		Scope: siteapi.NewOptString("contacts:read webhooks:read contacts:export suppressions:write"),
	})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteOAuthAuthorizationRequestRequiredPermissions{
		string(siteapi.GrantableScopeWebhooksRead):      siteapi.PermissionWebhooksManage,
		string(siteapi.GrantableScopeContactsExport):    siteapi.PermissionContactsExport,
		string(siteapi.GrantableScopeSuppressionsWrite): siteapi.PermissionSuppressionsManage,
	}, described.RequiredPermissions)

	for name, in := range map[string]siteapi.SiteOAuthConsentInput{
		"a granted scope":      consentInput("contacts:read webhooks:read", false),
		"exporting a Contact":  consentInput("contacts:read contacts:export", false),
		"adding a Suppression": consentInput("contacts:write suppressions:write", false),
		"a setup scope": func() siteapi.SiteOAuthConsentInput {
			in := consentInput("contacts:read sending_domains:write", false)
			in.AllowSetup = siteapi.NewOptBool(true)
			return in
		}(),
	} {
		t.Run(name, func(t *testing.T) {
			// test writes: the consent decision is the operation under test: its refusal or issued code is asserted
			_, err := mary.SiteOAuthConsent(t.Context(), &in)

			refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
			assert.Equal(t, siteapi.NewOptSiteErrorCode(siteapi.SiteErrorCodePermissionRequired), refused.Code)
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
	api := env.ExternalOverMCP(t, adasAgentConnection)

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
			tok := connectAs(t, env, email, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "contacts:export suppressions:write")
			assert.Equal(t, "contacts:export suppressions:write", tok.Scope)
			api := env.ExternalOverMCP(t, tok.AccessToken)

			// test writes: the export through the Agent connection is the operation under test
			exported, err := api.PrivacyDataExportsCreate(t.Context(), &externalapi.PrivacyRequestInput{Email: externalapi.EmailAddress(fixtures.ContactBobEmail)})
			require.NoError(t, err)
			assert.IsType(t, &externalapi.PrivacyDataExportsCreateOKHeaders{}, exported)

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
	api := env.ExternalOverMCP(t, credentials.APIToken.Value(fixtures.ExportMemberMaxAgentConnectionPrefix, fixtures.ExportMemberMaxAgentConnectionSecret))

	// test writes: the export through the Agent connection is the operation under test
	_, err := api.ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactVehementVicID)})
	refusedExport := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, externalapi.ProblemCodePermissionRequired, refusedExport.Code)

	// test writes: the suppression through the Agent connection is the operation under test
	_, err = api.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{Destination: "bounded@example.com"}, externalapi.SuppressionsCreateParams{})
	refusedSuppression := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, externalapi.ProblemCodePermissionRequired, refusedSuppression.Code)
	added, err := env.Unscoped.Suppression.Query().Where(suppression.Destination("bounded@example.com")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, added, "the refused call suppressed nothing")
	listed, err := env.MCPClient(t, credentials.APIToken.Value(fixtures.ExportMemberMaxAgentConnectionPrefix, fixtures.ExportMemberMaxAgentConnectionSecret)).ListTools(t.Context(), nil)
	require.NoError(t, err)
	names := lo.Map(listed.Tools, func(tool *mcp.Tool, _ int) string { return tool.Name })
	assert.NotContains(t, names, "contact_data_exports_create", "/mcp shows no tool the Role refuses")
	assert.NotContains(t, names, "suppressions_create")
}

// assertMelsAgentConnectionEnded checks that Mel's Agent connection is over: its access token is refused on
// /mcp and /api, its refresh token is no grant, and no row of her Membership is left.
func assertMelsAgentConnectionEnded(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	status := mcpStatus(t, env, melsAgentConnection)
	assert.Equal(t, http.StatusUnauthorized, status)
	_, err := env.ExternalOverMCP(t, melsAgentConnection).ContactsList(t.Context(), externalapi.ContactsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
	refreshed := exchange(t, env, refreshForm(fixtures.VehementMemberRefreshToken))
	refresh := decodeToken(t, refreshed)
	assert.Equal(t, "invalid_grant", refresh.Error)
	remaining, err := env.Unscoped.APIToken.Query().Where(apitoken.MembershipID(fixtures.VehementMemberMembershipID)).Exist(t.Context())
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
	err := env.SiteActor(t, fixtures.VehementMemberMelEmail).SiteWorkspacesDeleteMembership(t.Context(), siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID)})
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
		siteapi.SiteMembershipsDeactivateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID), MembershipID: testhelper.EID[siteapi.EntityID](fixtures.VehementMemberMembershipID)})
	require.NoError(t, err)

	status = mcpStatus(t, env, melsAgentConnection)
	assert.Equal(t, http.StatusUnauthorized, status)
	refresh := decodeToken(t, exchange(t, env, refreshForm(fixtures.VehementMemberRefreshToken)))
	assert.Equal(t, "invalid_grant", refresh.Error)
	active, err := env.Unscoped.APIToken.Query().Where(apitoken.MembershipID(fixtures.VehementMemberMembershipID), apitoken.RevokedAtIsNil()).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, active, "every credential of the member is revoked")
}

// An Agent connection ends when its User deletes themself.
func TestUserDeletionEndsTheUsersAgentConnections(t *testing.T) {
	env := testhelper.Setup(t)
	status := mcpStatus(t, env, melsAgentConnection)
	require.NotEqual(t, http.StatusUnauthorized, status)

	// test writes: deleting the User is the operation whose end of the Agent connection the test checks
	_, err := env.SiteActorProven(t, fixtures.VehementMemberMelEmail).SiteUserDeleteMe(t.Context())
	require.NoError(t, err)

	assertMelsAgentConnectionEnded(t, env)
}

// What an Agent connection does is recorded in the Audit log as done by its User, with the Agent connection as
// the credential: the token and its client's self-declared name (ADR 0061, ADR 0132). The fixture
// client registered itself dynamically, so it has no host.
func TestAnAgentConnectionActsAsItsUser(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the update through the Agent connection is the operation whose Audit log entry the test checks
	_, err := env.ExternalOverMCP(t, melsAgentConnection).ContactsUpdate(t.Context(),
		&externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilContactName("Renamed")},
		externalapi.ContactsUpdateParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactVehementVicID), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, testhelper.Key(testhelper.EID[externalapi.EntityID](fixtures.ContactVehementVicID))))})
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
	_, err := env.ExternalOverMCP(t, lenas).ContactsUpdate(t.Context(),
		&externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilContactName("Renamed")},
		externalapi.ContactsUpdateParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactLacunaAdaID), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, testhelper.Key(testhelper.EID[externalapi.EntityID](fixtures.ContactLacunaAdaID))))})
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
	owners := testhelper.EID[siteapi.EntityID](fixtures.VehementOwnerAgentConnectionID)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)
	params := siteapi.SiteAgentConnectionsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID)}
	agentConnectionIDs := func(r siteapi.SiteAgentConnectionResource, _ int) siteapi.EntityID { return r.ID }

	melList, err := mel.SiteAgentConnectionsList(t.Context(), params)
	require.NoError(t, err)
	melSees := lo.Map(melList, agentConnectionIDs)
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.VehementMemberAgentConnectionID)}, melSees, "a member sees only her own Agent connection")
	// test writes: revoking the Agent connection is the operation under test: who may revoke whose
	err = mel.SiteAgentConnectionsDelete(t.Context(), siteapi.SiteAgentConnectionsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID), AgentConnectionID: owners})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	admin := env.SiteActor(t, fixtures.VehementAdminAdaEmail)
	adminList, err := admin.SiteAgentConnectionsList(t.Context(), params)
	require.NoError(t, err)
	adminSees := lo.Map(adminList, agentConnectionIDs)
	assert.ElementsMatch(t, []siteapi.EntityID{owners, testhelper.EID[siteapi.EntityID](fixtures.VehementAdminAgentConnectionID), testhelper.EID[siteapi.EntityID](fixtures.VehementMemberAgentConnectionID)}, adminSees, "members:manage sees anyone's")
	// test writes: revoking the Agent connection is the operation under test: who may revoke whose
	err = admin.SiteAgentConnectionsDelete(t.Context(), siteapi.SiteAgentConnectionsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID), AgentConnectionID: owners})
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
	assert.Equal(t, string(externalapi.ProblemCodeSecondFactorRequired), problem.Code)
}

// Approving takes the proof of identity; refusing takes none (ADR 0382). A proof that is
// missing or wrong is told apart from a Role that lacks a Permission: it carries no permission_required.
func TestApprovingAnAgentConnectionTakesTheProofOfIdentity(t *testing.T) {
	for name, tc := range map[string]struct {
		email        string
		workspaceID  int64
		membershipID int64
		password     siteapi.OptString
		refused      int
		message      string
	}{
		"none": {
			email: fixtures.OwnerJohnEmail, workspaceID: fixtures.AcmeID, membershipID: fixtures.AcmeOwnerMembershipID,
			refused: http.StatusBadRequest, message: "current password is required",
		},
		"a wrong password": {
			email: fixtures.OwnerJohnEmail, workspaceID: fixtures.AcmeID, membershipID: fixtures.AcmeOwnerMembershipID, password: siteapi.NewOptString("not-the-password"),
			refused: http.StatusForbidden, message: "current password is incorrect",
		},
		"no password and no fresh proof": {
			email: fixtures.ProviderOnlyOwnerPruEmail, workspaceID: fixtures.CyberdyneID, membershipID: fixtures.CyberdynePruMembershipID,
			refused: http.StatusForbidden, message: "this step needs a fresh proof",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			approver := env.SiteActor(t, tc.email)
			in := consentInput("contacts:read", false)
			in.WorkspaceID = siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](tc.workspaceID))
			in.CurrentPassword = tc.password
			codes := func() int {
				n, err := env.Unscoped.OAuthCode.Query().Where(oauthcode.MembershipID(tc.membershipID)).Count(t.Context())
				require.NoError(t, err)
				return n
			}
			before := codes()

			// test writes: the consent decision is the operation under test: its refusal is asserted
			_, err := approver.SiteOAuthConsent(t.Context(), &in)

			refused := testhelper.SiteRefusal(t, err, tc.refused)
			assert.Contains(t, testhelper.SiteMessage(refused), tc.message)
			assert.NotEqual(t, siteapi.NewOptSiteErrorCode(siteapi.SiteErrorCodePermissionRequired), refused.Code)
			assert.Equal(t, before, codes(), "no code without the proof")

			// test writes: the denial is the operation under test: it takes no proof
			_, err = approver.SiteOAuthDenialsCreate(t.Context(), &siteapi.SiteOAuthDenialInput{
				ClientID: in.ClientID, RedirectURI: in.RedirectURI, State: in.State, WorkspaceID: in.WorkspaceID,
			})
			require.NoError(t, err)
		})
	}
}

func TestTheOwnerIsMailedAboutANewAgentConnection(t *testing.T) {
	env := testhelper.Setup(t)

	tok := connectAs(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "contacts:read")

	mails := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(mails)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, recipients)
	assert.Equal(t, "An agent was connected to your Sphericon account", mails[0].Subject)
	assert.Contains(t, mails[0].Text, "Fixture Connector")
	assert.Contains(t, mails[0].Text, pagelinks.WorkspacesWorkspaceIdSettingsAiAgents(testhelper.ID(fixtures.AcmeID)).String())
	assert.NotContains(t, mails[0].Text, tok.AccessToken)
}

// Revoking all ends an Agent connection with the rest (ADR 0382).
func TestRevokingAllEndsAnAgentConnection(t *testing.T) {
	env := testhelper.Setup(t)
	tok := connectAs(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "contacts:read")

	// test writes: revoking all is the operation under test
	err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteUserCredentialsDelete(t.Context())
	require.NoError(t, err)

	status := mcpStatus(t, env, tok.AccessToken)
	assert.Equal(t, http.StatusUnauthorized, status)
}
