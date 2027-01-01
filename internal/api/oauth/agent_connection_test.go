package oauth_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/oauthcode"
	"github.com/getsphericon/sphericon/ent/oauthrefreshtoken"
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

// A member may approve a client (ADR 0061): the code is of her own Membership.
func TestAMemberApprovesAClient(t *testing.T) {
	env := testhelper.Setup(t)
	in := consentInput("contacts:read contacts:write", false)

	back := consentAs(t, env, fixtures.MemberMaryEmail, in)

	code := issuedCode(t, env, back)
	assert.Equal(t, int64(fixtures.AcmeMemberMembershipID), code.MembershipID)
	assert.Equal(t, []string{"contacts:read", "contacts:write"}, code.Scopes)
}

// A member's Agent connection is of her Membership and pins the version of the external API that is
// current when it is made (ADR 0222).
func TestAMemberMakesAnAgentConnectionOfHerOwn(t *testing.T) {
	env := testhelper.Setup(t)
	form := tokenForm(fixtures.OAuthCodeTrailheadMemberCode)

	rec := exchange(t, env, form)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	tok := decodeToken(t, rec)
	assert.Equal(t, "contacts:read contacts:write", tok.Scope)
	row := agentConnectionOf(t, env, tok.AccessToken)
	assert.Equal(t, new(int64(fixtures.TrailheadMemberMembershipID)), row.MembershipID)
	assert.Equal(t, apiversion.Current, row.APIVersion)
}

func TestAMembersAgentConnectionIsListedAmongHers(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)
	params := siteapi.SiteAgentConnectionsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID)}

	listed, err := mel.SiteAgentConnectionsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(listed, func(r siteapi.SiteAgentConnectionResource, _ int) siteapi.EntityID { return r.ID })
	require.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.VehementMemberAgentConnectionID)}, ids, "a member sees only her own Agent connection")
	assert.Equal(t, "Fixture Connector", listed[0].Name)
	assert.Equal(t, fixtures.VehementMemberMelName, listed[0].UserName)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.VehementMemberMelID), listed[0].UserID)
}

func TestAnAgentConnectionIsNotShownWithTheAPITokens(t *testing.T) {
	env := testhelper.Setup(t)
	val := env.SiteActor(t, fixtures.VehementOwnerValEmail)
	params := siteapi.SiteTokensListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID)}

	tokens, err := val.SiteTokensList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(tokens, func(r siteapi.SiteAPITokenResource, _ int) siteapi.EntityID { return r.ID })
	assert.NotContains(t, ids, testhelper.EID[siteapi.EntityID](fixtures.VehementMemberAgentConnectionID))
}

func TestAnAgentConnectionIsNotAPersonalToken(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)
	params := siteapi.SitePersonalTokensListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID)}

	tokens, err := mel.SitePersonalTokensList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(tokens, func(r siteapi.SitePersonalTokenResource, _ int) siteapi.EntityID { return r.ID })
	assert.NotContains(t, ids, testhelper.EID[siteapi.EntityID](fixtures.VehementMemberAgentConnectionID))
}

// The consent screen learns what the User may grant.
func TestTheConsentScreenNamesThePermissionsOfScopes(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteOAuthDescribeParams{
		ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI,
		Scope: siteapi.NewOptString("contacts:read webhooks:read contacts:export suppressions:write"),
	}

	described, err := mary.SiteOAuthDescribe(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteOAuthAuthorizationRequestRequiredPermissions{
		string(siteapi.GrantableScopeWebhooksRead):      siteapi.PermissionWebhooksManage,
		string(siteapi.GrantableScopeContactsExport):    siteapi.PermissionContactsExport,
		string(siteapi.GrantableScopeSuppressionsWrite): siteapi.PermissionSuppressionsManage,
	}, described.RequiredPermissions)
}

// The server refuses a scope whose Permission the User's Role lacks: no code is issued.
func TestConsentBoundsTheScopesByTheUsersRole(t *testing.T) {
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
			env := testhelper.Setup(t)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)
			codes := env.Unscoped.OAuthCode.Query().Where(oauthcode.MembershipID(fixtures.AcmeMemberMembershipID)).Order(oauthcode.ByID())
			before := codes.Clone().IDsX(t.Context())

			// test writes: the consent decision is the operation under test: its refusal is asserted
			_, err := mary.SiteOAuthConsent(t.Context(), &in)

			refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
			assert.Equal(t, siteapi.NewOptSiteErrorCode(siteapi.SiteErrorCodePermissionRequired), refused.Code)
			after := codes.IDsX(t.Context())
			assert.Equal(t, before, after, "a refused consent issues no code")
		})
	}
}

// An owner and an admin may grant exporting a Contact and adding a Suppression, which their Roles
// hold.
func TestAnOwnerOrAdminGrantsExportAndSuppressions(t *testing.T) {
	for name, email := range map[string]string{"owner": fixtures.OwnerJohnEmail, "admin": fixtures.AdminAliceEmail} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			in := consentInput("contacts:export suppressions:write", false)

			back := consentAs(t, env, email, in)

			issued := issuedCode(t, env, back)
			assert.Equal(t, []string{"contacts:export", "suppressions:write"}, issued.Scopes)
		})
	}
}

// trailheadOwnersConnection is Tilly's fixture Agent connection, which holds contacts:export and
// suppressions:write.
var trailheadOwnersConnection = credentials.APIToken.Value(fixtures.TrailheadOwnerAgentConnectionPrefix, fixtures.TrailheadOwnerAgentConnectionSecret)

func TestAnOwnersAgentConnectionExportsAContact(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalOverMCP(t, trailheadOwnersConnection)

	// test writes: the export through the Agent connection is the operation under test
	exported, err := api.PrivacyDataExportsCreate(t.Context(), &externalapi.PrivacyRequestInput{Email: externalapi.EmailAddress(fixtures.ContactTrailheadReaderEmail)})

	require.NoError(t, err)
	assert.IsType(t, &externalapi.PrivacyDataExportsCreateOKHeaders{}, exported)
}

func TestAnOwnersAgentConnectionAddsASuppression(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalOverMCP(t, trailheadOwnersConnection)

	// test writes: the suppression through the Agent connection is the operation under test
	_, err := api.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{Destination: "bounded@example.com"}, externalapi.SuppressionsCreateParams{})

	require.NoError(t, err)
	added := env.Unscoped.Suppression.Query().Where(suppression.Destination("bounded@example.com")).ExistX(t.Context())
	assert.True(t, added)
}

// Max is a member whose Agent connection holds the scopes it held as an admin.
var maxsAgentConnection = credentials.APIToken.Value(fixtures.ExportMemberMaxAgentConnectionPrefix, fixtures.ExportMemberMaxAgentConnectionSecret)

// The Role bounds the new scopes on every request (ADR 0061): an admin's Agent connection that exports
// and suppresses (here Max's, a member) answers 403 permission_required on both, and the
// refused write leaves no row.
func TestADemotionTakesExportAway(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalOverMCP(t, maxsAgentConnection)

	// test writes: the export through the Agent connection is the operation under test
	_, err := api.ContactDataExportsCreate(t.Context(), externalapi.ContactDataExportsCreateParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactVehementVicID)})

	refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, externalapi.ProblemCodePermissionRequired, refused.Code)
}

func TestADemotionTakesSuppressionsAway(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalOverMCP(t, maxsAgentConnection)

	// test writes: the suppression through the Agent connection is the operation under test
	_, err := api.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{Destination: "bounded@example.com"}, externalapi.SuppressionsCreateParams{})

	refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, externalapi.ProblemCodePermissionRequired, refused.Code)
	added := env.Unscoped.Suppression.Query().Where(suppression.Destination("bounded@example.com")).ExistX(t.Context())
	assert.False(t, added, "the refused call suppressed nothing")
}

func TestMCPShowsADemotedUsersConnectionNoToolTheRoleRefuses(t *testing.T) {
	env := testhelper.Setup(t)

	names := toolNames(t, env, maxsAgentConnection)

	assert.NotContains(t, names, "contact_data_exports_create")
	assert.NotContains(t, names, "suppressions_create")
}

// melsTokens is the rows of Mel's Membership and of her connection's refresh token.
func melsTokens(t *testing.T, env *testhelper.TestEnv) (apiTokens, refreshTokens []int64) {
	t.Helper()
	apiTokens = env.Unscoped.APIToken.Query().Where(apitoken.MembershipID(fixtures.VehementMemberMembershipID)).IDsX(t.Context())
	refreshTokens = env.Unscoped.OAuthRefreshToken.Query().Where(oauthrefreshtoken.ID(fixtures.VehementMemberRefreshID)).IDsX(t.Context())
	return apiTokens, refreshTokens
}

// An Agent connection ends with its Membership: Leaving the Workspace removes it, its access and
// refresh tokens with it.
func TestLeavingEndsTheUsersAgentConnections(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)
	params := siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID)}

	// test writes: leaving the Workspace is the operation whose end of the Agent connection the test checks
	err := mel.SiteWorkspacesDeleteMembership(t.Context(), params)

	require.NoError(t, err)
	apiTokens, refreshTokens := melsTokens(t, env)
	assert.Empty(t, apiTokens)
	assert.Empty(t, refreshTokens)
}

// An Agent connection is revoked when an Owner or Admin deactivates its User's Membership (ADR 0318).
func TestDeactivationRevokesTheUsersAgentConnections(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.VehementAdminAdaEmail)
	params := siteapi.SiteMembershipsDeactivateParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID), MembershipID: testhelper.EID[siteapi.EntityID](fixtures.VehementMemberMembershipID),
	}

	// test writes: deactivating the Membership is the operation whose revocation of the Agent connection the test checks
	_, err := ada.SiteMembershipsDeactivate(t.Context(), params)

	require.NoError(t, err)
	active := env.Unscoped.APIToken.Query().Where(apitoken.MembershipID(fixtures.VehementMemberMembershipID), apitoken.RevokedAtIsNil()).IDsX(t.Context())
	assert.Empty(t, active, "every credential of the member is revoked")
}

// An Agent connection ends when its User deletes themself.
func TestUserDeletionEndsTheUsersAgentConnections(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActorProven(t, fixtures.VehementMemberMelEmail)

	// test writes: deleting the User is the operation whose end of the Agent connection the test checks
	_, err := mel.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	apiTokens, refreshTokens := melsTokens(t, env)
	assert.Empty(t, apiTokens)
	assert.Empty(t, refreshTokens)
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
func TestAMemberDoesNotRevokeAnothersAgentConnection(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)
	params := siteapi.SiteAgentConnectionsDeleteParams{
		WorkspaceID:       testhelper.EID[siteapi.EntityID](fixtures.VehementID),
		AgentConnectionID: testhelper.EID[siteapi.EntityID](fixtures.VehementOwnerAgentConnectionID),
	}

	// test writes: revoking the Agent connection is the operation under test: its refusal is asserted
	err := mel.SiteAgentConnectionsDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	row := agentConnection(t, env, fixtures.VehementOwnerAgentConnectionID)
	assert.Nil(t, row.RevokedAt)
}

func TestAManagerSeesAnyonesAgentConnections(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.VehementAdminAdaEmail)
	params := siteapi.SiteAgentConnectionsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID)}

	listed, err := ada.SiteAgentConnectionsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(listed, func(r siteapi.SiteAgentConnectionResource, _ int) siteapi.EntityID { return r.ID })
	assert.ElementsMatch(t, []siteapi.EntityID{
		testhelper.EID[siteapi.EntityID](fixtures.VehementOwnerAgentConnectionID),
		testhelper.EID[siteapi.EntityID](fixtures.VehementAdminAgentConnectionID),
		testhelper.EID[siteapi.EntityID](fixtures.VehementMemberAgentConnectionID),
	}, ids)
}

func TestAManagerRevokesAnyonesAgentConnection(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.VehementAdminAdaEmail)
	params := siteapi.SiteAgentConnectionsDeleteParams{
		WorkspaceID:       testhelper.EID[siteapi.EntityID](fixtures.VehementID),
		AgentConnectionID: testhelper.EID[siteapi.EntityID](fixtures.VehementOwnerAgentConnectionID),
	}

	// test writes: revoking the Agent connection is the operation under test
	err := ada.SiteAgentConnectionsDelete(t.Context(), params)

	require.NoError(t, err)
	row := agentConnection(t, env, fixtures.VehementOwnerAgentConnectionID)
	assert.NotNil(t, row.RevokedAt)
}

// The Workspace's Two-factor requirement applies to an Agent connection as to its User's session: once
// the User's grace has ended without a Second factor, the Agent connection is refused (ADR 0020).
func TestTheTwoFactorRequirementWithholdsAnAgentConnection(t *testing.T) {
	// Umbrella requires a Second factor since 2026-03-01; Rita's grace ends a week later.
	graceEnds := time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		at      time.Time
		refused bool
	}{
		"within the grace": {at: graceEnds.Add(-time.Hour)},
		"after it":         {at: graceEnds.Add(time.Hour), refused: true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(testhelper.NewClock(tc.at).Now))
			req := mcpRequest(t, ritasAgentConnection)

			rec := env.Serve(req)

			assert.Equal(t, tc.refused, rec.Code == http.StatusForbidden, rec.Code)
			assert.Equal(t, tc.refused, strings.Contains(rec.Body.String(), string(externalapi.ProblemCodeSecondFactorRequired)), rec.Body.String())
		})
	}
}

// Approving takes the proof of identity (ADR 0382). A proof that is missing or wrong is told apart
// from a Role that lacks a Permission: it carries no permission_required.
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
			codes := env.Unscoped.OAuthCode.Query().Where(oauthcode.MembershipID(tc.membershipID)).Order(oauthcode.ByID())
			before := codes.Clone().IDsX(t.Context())

			// test writes: the consent decision is the operation under test: its refusal is asserted
			_, err := approver.SiteOAuthConsent(t.Context(), &in)

			refused := testhelper.SiteRefusal(t, err, tc.refused)
			assert.Contains(t, testhelper.SiteMessage(refused), tc.message)
			assert.NotEqual(t, siteapi.NewOptSiteErrorCode(siteapi.SiteErrorCodePermissionRequired), refused.Code)
			after := codes.IDsX(t.Context())
			assert.Equal(t, before, after, "no code without the proof")
		})
	}
}

// Refusing takes no proof of identity (ADR 0382).
func TestRefusingAnAgentConnectionTakesNoProofOfIdentity(t *testing.T) {
	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
	}{
		"a User with a password":    {email: fixtures.OwnerJohnEmail, workspaceID: fixtures.AcmeID},
		"a User of a provider only": {email: fixtures.ProviderOnlyOwnerPruEmail, workspaceID: fixtures.CyberdyneID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			approver := env.SiteActor(t, tc.email)
			in := &siteapi.SiteOAuthDenialInput{
				ClientID: fixtureClientID, RedirectURI: fixtureRedirectURI,
				WorkspaceID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](tc.workspaceID)),
			}

			// test writes: the denial is the operation under test: it takes no proof
			_, err := approver.SiteOAuthDenialsCreate(t.Context(), in)

			require.NoError(t, err)
		})
	}
}

func TestTheUserIsMailedAboutANewAgentConnection(t *testing.T) {
	env := testhelper.Setup(t)
	form := tokenForm(fixtures.OAuthCodeTrailheadOwnerCode)

	rec := exchange(t, env, form)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	mails := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(mails)
	require.Equal(t, []string{fixtures.TrailheadOwnerTillyEmail}, recipients)
	assert.Equal(t, "An agent was connected to your Sphericon account", mails[0].Subject)
	assert.Contains(t, mails[0].Text, "Fixture Connector")
	testhelper.TextLinkTo(t, mails[0].Text, pagelinks.WorkspacesWorkspaceIdSettingsAiAgents(testhelper.ID(fixtures.TrailheadID)))
	tok := decodeToken(t, rec)
	assert.NotContains(t, mails[0].Text, tok.AccessToken)
}

// Revoking all ends an Agent connection with the rest (ADR 0382).
func TestRevokingAllEndsAnAgentConnection(t *testing.T) {
	env := testhelper.Setup(t)
	val := env.SiteActor(t, fixtures.VehementOwnerValEmail)

	// test writes: revoking all is the operation under test
	err := val.SiteUserCredentialsDelete(t.Context())

	require.NoError(t, err)
	active := env.Unscoped.APIToken.Query().
		Where(apitoken.ID(fixtures.VehementOwnerAgentConnectionID), apitoken.RevokedAtIsNil()).IDsX(t.Context())
	assert.Empty(t, active)
}
