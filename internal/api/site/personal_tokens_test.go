package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/apitoken"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Personal token (ADR 0061) is like an Agent connection but of no agent: a member mints it on /ui
// for their own scripts, and it calls /api as them, bounded by their current Role.

// mintPersonal mints, as the User email, a Personal token named name with scopes in the Workspace
// workspaceID, and returns the answer.
func mintPersonal(t *testing.T, env *testhelper.TestEnv, email string, workspaceID siteapi.EntityID, name string, scopes ...siteapi.PersonalScope) (*siteapi.SiteCreatePersonalTokenResponse, error) {
	t.Helper()
	// test writes: minting the personal token is the operation under test: both callers assert the scopes it carries and the role it is limited to
	return env.SiteActor(t, email).SitePersonalTokensCreate(t.Context(),
		&siteapi.SiteCreatePersonalTokenInput{Name: siteapi.Name(name), Scopes: scopes, CurrentPassword: siteapi.NewOptString(fixturePassword)},
		siteapi.SitePersonalTokensCreateParams{WorkspaceID: workspaceID})
}

// mintedPersonal is mintPersonal that must succeed, and returns the token and its resource.
func mintedPersonal(t *testing.T, env *testhelper.TestEnv, email string, workspaceID siteapi.EntityID, scopes ...siteapi.PersonalScope) *siteapi.SiteCreatePersonalTokenResponse {
	t.Helper()
	minted, err := mintPersonal(t, env, email, workspaceID, "import script", scopes...)
	require.NoError(t, err)
	return minted
}

// personalTokensOf is what the User email sees in the Personal tokens of the Workspace workspaceID.
func personalTokensOf(t *testing.T, env *testhelper.TestEnv, email string, workspaceID siteapi.EntityID) []siteapi.SitePersonalTokenResource {
	t.Helper()
	listed, err := env.SiteActor(t, email).SitePersonalTokensList(t.Context(), siteapi.SitePersonalTokensListParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	return listed
}

// fixturePassword is the password of every fixture User these tests mint as: minting takes it
// (ADR 0382).
const fixturePassword = fixtures.OwnerJohnPassword

// The fixture Personal tokens (fixtures/api_tokens.yml), as their Users were shown them at minting.
var (
	melsToken  = credentials.APIToken.Value(fixtures.VehementMemberPersonalTokenPrefix, fixtures.VehementMemberPersonalTokenSecret)
	adasToken  = credentials.APIToken.Value(fixtures.VehementAdminPersonalTokenPrefix, fixtures.VehementAdminPersonalTokenSecret)
	ritasToken = credentials.APIToken.Value(fixtures.UmbrellaRitaPersonalTokenPrefix, fixtures.UmbrellaRitaPersonalTokenSecret)
)

// A member mints a Personal token of her own: its secret is shown once, it calls /api within its
// scopes and it is hers, listed among her Personal tokens and neither with the Workspace's API
// tokens nor with the Agent connections.
func TestAMemberMintsAPersonalTokenOfHerOwn(t *testing.T) {
	env := testhelper.Setup(t)

	minted := mintedPersonal(t, env, fixtures.MemberMaryEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), siteapi.PersonalScopeContactsRead)

	assert.Equal(t, "import script", minted.Resource.Name)
	assert.Equal(t, []siteapi.PersonalScope{siteapi.PersonalScopeContactsRead}, minted.Resource.Scopes)
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.MemberMaryID), minted.Resource.UserID)
	assert.Equal(t, fixtures.MemberMaryName, minted.Resource.UserName)
	listed := env.ListContactsWith(t, minted.Token)
	require.NoError(t, listed)
	row, err := env.Unscoped.APIToken.Query().Where(apitoken.Prefix(minted.Resource.Prefix)).Only(t.Context())
	require.NoError(t, err)
	assert.NotContains(t, row.SecretHash, minted.Token, "only a hash of the secret is stored")
	marysMembership := new(int64(fixtures.AcmeMemberMembershipID))
	assert.Equal(t, marysMembership, row.MembershipID)

	marys := personalTokensOf(t, env, fixtures.MemberMaryEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	marysIDs := lo.Map(marys, func(r siteapi.SitePersonalTokenResource, _ int) siteapi.EntityID { return r.ID })
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.AcmeMaryPersonalTokenID), minted.Resource.ID}, marysIDs, "the one Mary holds already, then the minted one")

	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceTokens, err := john.SiteTokensList(t.Context(), siteapi.SiteTokensListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	tokenIDs := lo.Map(workspaceTokens, func(r siteapi.SiteAPITokenResource, _ int) siteapi.EntityID { return r.ID })
	assert.NotContains(t, tokenIDs, minted.Resource.ID, "a Personal token is not the Workspace's API token")
	connected, err := john.SiteAgentConnectionsList(t.Context(), siteapi.SiteAgentConnectionsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	connectedIDs := lo.Map(connected, func(r siteapi.SiteAgentConnectionResource, _ int) siteapi.EntityID { return r.ID })
	assert.NotContains(t, connectedIDs, minted.Resource.ID, "a Personal token is not an Agent connection")
}

// The mint form offers a lifetime in days, which the contract takes as it is: the server sets the
// expiry that many days from the minting, and a token minted without one never expires (ADR 0206).
func TestAPersonalTokenLastsTheDaysItIsMintedFor(t *testing.T) {
	now := time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SitePersonalTokensCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	scopes := []siteapi.PersonalScope{siteapi.PersonalScopeContactsRead}

	monthly, err := mary.SitePersonalTokensCreate(t.Context(), &siteapi.SiteCreatePersonalTokenInput{
		Name: "monthly", Scopes: scopes, CurrentPassword: siteapi.NewOptString(fixturePassword), LifetimeDays: siteapi.NewOptNilPersonalTokenLifetimeDays(30),
	}, params)
	require.NoError(t, err)
	lasting, err := mary.SitePersonalTokensCreate(t.Context(), &siteapi.SiteCreatePersonalTokenInput{
		Name: "lasting", Scopes: scopes, CurrentPassword: siteapi.NewOptString(fixturePassword), LifetimeDays: siteapi.OptNilPersonalTokenLifetimeDays{Set: true, Null: true},
	}, params)
	require.NoError(t, err)

	expiry, ok := monthly.Resource.ExpiresAt.Get()
	require.True(t, ok)
	assert.Equal(t, now.AddDate(0, 0, 30), time.Time(expiry).UTC())
	assert.True(t, lasting.Resource.ExpiresAt.IsNull(), "a token minted for no days never expires")
}

// A Personal token can do no more than its scopes: a call that needs another one is refused.
func TestAPersonalTokenIsBoundedByItsScopes(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.ExternalWithToken(t, melsToken).SegmentsList(t.Context(), externalapi.SegmentsListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// The mint form offers the scopes the caller's Role may grant: a member none whose Permission she
// lacks, an admin every one.
func TestTheGrantableScopesFollowTheRole(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SitePersonalTokensGrantableScopesParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

	memberScopes, err := env.SiteActor(t, fixtures.MemberMaryEmail).SitePersonalTokensGrantableScopes(t.Context(), params)
	require.NoError(t, err)
	adminScopes, err := env.SiteActor(t, fixtures.AdminAliceEmail).SitePersonalTokensGrantableScopes(t.Context(), params)
	require.NoError(t, err)

	everyPersonalScope := siteapi.PersonalScope("").AllValues()

	assert.Contains(t, memberScopes, siteapi.PersonalScopeContactsWrite)
	assert.NotContains(t, memberScopes, siteapi.PersonalScopeWebhooksRead)
	assert.NotContains(t, memberScopes, siteapi.PersonalScopeContactsExport)
	assert.NotContains(t, memberScopes, siteapi.PersonalScopeSendingDomainsWrite)
	assert.Equal(t, everyPersonalScope, adminScopes)
}

// A member cannot mint a scope whose Permission her Role lacks: the whole token is refused with
// 403 permission_required and nothing is stored.
func TestAPersonalTokenCarriesOnlyWhatTheRoleMayGrant(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := mintPersonal(t, env, fixtures.MemberMaryEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "hooks",
		siteapi.PersonalScopeContactsRead, siteapi.PersonalScopeWebhooksRead)

	refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.NotEmpty(t, testhelper.SiteMessage(refused))
	stored, err := env.Unscoped.APIToken.Query().Where(apitoken.MembershipID(fixtures.AcmeMemberMembershipID), apitoken.Name("hooks")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, stored)
}

// A Personal token never carries a scope only the Workspace's API token may hold, whatever the
// Role: tokens:write would let it mint a token that outlives its User, and contacts:erase and
// audit:read are no User's to give (ADR 0061). The contract types the scopes as PersonalScope, so
// even an owner's request naming one is not decoded (400), and nothing is stored.
func TestAPersonalTokenNeverCarriesATokenOnlyScope(t *testing.T) {
	for _, scope := range []externalapi.APITokenScope{externalapi.APITokenScopeTokensWrite, externalapi.APITokenScopeContactsErase, externalapi.APITokenScopeAuditRead} {
		t.Run(string(scope), func(t *testing.T) {
			env := testhelper.Setup(t)
			body := testhelper.JSONOf(t, &siteapi.SiteCreatePersonalTokenInput{
				Name: "script", CurrentPassword: siteapi.NewOptString("password"),
				Scopes: []siteapi.PersonalScope{siteapi.PersonalScopeContactsRead, siteapi.PersonalScope(scope)},
			})
			owner := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.RawBody(body)))
			valid := &siteapi.SiteCreatePersonalTokenInput{
				Name: "script", Scopes: []siteapi.PersonalScope{siteapi.PersonalScopeContactsRead}, CurrentPassword: siteapi.NewOptString(fixturePassword),
			}

			_, mintErr := owner.SitePersonalTokensCreate(t.Context(), valid, siteapi.SitePersonalTokensCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
			stored, err := env.Unscoped.APIToken.Query().Where(apitoken.MembershipID(fixtures.AcmeOwnerMembershipID), apitoken.Name("script")).Exist(t.Context())
			require.NoError(t, err)

			testhelper.SiteRefusal(t, mintErr, http.StatusBadRequest)
			assert.False(t, stored, "a refused mint stores nothing")
		})
	}
}

// The Role bounds a Personal token on every request: an admin's token to the webhook endpoints
// loses them on the request after the admin is made a member.
func TestADemotionTakesEffectOnAPersonalTokensNextRequest(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalWithToken(t, adasToken)
	_, err := api.WebhooksList(t.Context(), externalapi.WebhooksListParams{})
	require.NoError(t, err)

	// test writes: the demotion is the transition under test: it must take effect on the token's next request
	env.DemoteVehementAdmin(t)
	_, err = api.WebhooksList(t.Context(), externalapi.WebhooksListParams{})

	refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, externalapi.ProblemCodePermissionRequired, refused.Code)
}

// assertPersonalTokenEnded checks that Mel's Personal token is refused on /api and its row is gone.
func assertPersonalTokenEnded(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	testhelper.ExternalRefusal(t, env.ListContactsWith(t, melsToken), http.StatusUnauthorized)
	left, err := env.Unscoped.APIToken.Query().Where(apitoken.ID(fixtures.VehementMemberPersonalTokenID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, left)
}

// A Personal token ends with its Membership: its User leaving, or deleting themself.
func TestAPersonalTokenEndsWithItsMembership(t *testing.T) {
	for name, end := range map[string]func(t *testing.T, env *testhelper.TestEnv){
		"leaving": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			err := env.SiteActor(t, fixtures.VehementMemberMelEmail).SiteWorkspacesDeleteMembership(t.Context(), siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID)})
			require.NoError(t, err)
		},
		"user deletion": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			err := deleteUser(t, env, env.SiteActor(t, fixtures.VehementMemberMelEmail), &deleteUserInput{
				Email:           fixtures.VehementMemberMelEmail,
				CurrentPassword: siteapi.NewOptString(fixtures.VehementMemberMelPassword),
			})
			require.NoError(t, err)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := env.ListContactsWith(t, melsToken)
			require.NoError(t, before)

			end(t, env)

			assertPersonalTokenEnded(t, env)
		})
	}
}

// Deactivating a member revokes their Personal token and keeps the Membership (ADR 0318): the token
// is refused from then on, and a Reactivation does not bring it back.
func TestDeactivationRevokesThePersonalTokenForGood(t *testing.T) {
	env := testhelper.Setup(t)
	before := env.ListContactsWith(t, melsToken)
	require.NoError(t, before)
	admin := env.SiteActor(t, fixtures.VehementAdminAdaEmail)
	vehement := testhelper.EID[siteapi.EntityID](fixtures.VehementID)
	member := testhelper.EID[siteapi.EntityID](fixtures.VehementMemberMembershipID)

	// test writes: the Deactivation and the Reactivation are the operations under test: neither returns the token
	_, err := admin.SiteMembershipsDeactivate(t.Context(), siteapi.SiteMembershipsDeactivateParams{WorkspaceID: vehement, MembershipID: member})
	require.NoError(t, err)
	testhelper.ExternalRefusal(t, env.ListContactsWith(t, melsToken), http.StatusUnauthorized)
	// test writes: see above
	_, err = admin.SiteMembershipsReactivate(t.Context(), siteapi.SiteMembershipsReactivateParams{WorkspaceID: vehement, MembershipID: member})
	require.NoError(t, err)

	testhelper.ExternalRefusal(t, env.ListContactsWith(t, melsToken), http.StatusUnauthorized)
	token, err := env.Unscoped.APIToken.Get(t.Context(), fixtures.VehementMemberPersonalTokenID)
	require.NoError(t, err)
	assert.NotNil(t, token.RevokedAt, "the token is revoked, not deleted")
}

// What a Personal token does is recorded in the Audit log as done by its User, with the token as the
// credential (ADR 0061, ADR 0132).
func TestAPersonalTokenActsAsItsUser(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the update with the personal token is the operation under test: it acts as its User
	_, err := env.ExternalWithToken(t, melsToken).ContactsUpdate(t.Context(),
		&externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilContactName("Renamed")},
		externalapi.ContactsUpdateParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactVehementVicID), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, testhelper.Key(testhelper.EID[externalapi.EntityID](fixtures.ContactVehementVicID))))})
	require.NoError(t, err)

	entries := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(entry *events.AuditEntry, _ int) bool {
		return entry.Action == "contact.update"
	})
	mel := events.Actor{
		Kind: events.ActorUser, ID: testhelper.ID(fixtures.VehementMemberMelID), Name: fixtures.VehementMemberMelName,
		Credential: events.Credential{
			Kind:      events.CredentialPersonalToken,
			TokenID:   testhelper.ID(fixtures.VehementMemberPersonalTokenID),
			TokenName: fixtures.VehementMemberPersonalTokenName,
		},
	}
	targets := lo.Map(entries, func(entry *events.AuditEntry, _ int) string { return entry.TargetID })
	require.Equal(t, []string{testhelper.ID(fixtures.ContactVehementVicID)}, targets)
	assert.Equal(t, mel, entries[0].Actor)
}

// Each User sees and revokes their own Personal tokens; members:manage sees and revokes anyone's.
func TestPersonalTokensAreTheirUsersOrAManagersToRevoke(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)
	admin := env.SiteActor(t, fixtures.VehementAdminAdaEmail)
	mels := testhelper.EID[siteapi.EntityID](fixtures.VehementMemberPersonalTokenID)
	adas := testhelper.EID[siteapi.EntityID](fixtures.VehementAdminPersonalTokenID)

	tokenIDs := func(r siteapi.SitePersonalTokenResource, _ int) siteapi.EntityID { return r.ID }

	melsView := personalTokensOf(t, env, fixtures.VehementMemberMelEmail, testhelper.EID[siteapi.EntityID](fixtures.VehementID))
	melIDs := lo.Map(melsView, tokenIDs)
	assert.Equal(t, []siteapi.EntityID{mels}, melIDs, "a member sees only her own")
	err := mel.SitePersonalTokensDelete(t.Context(), siteapi.SitePersonalTokensDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID), PersonalTokenID: adas})
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "another User's Personal token is not the member's to find")
	adasStillWorks := env.ListContactsWith(t, adasToken)
	require.NoError(t, adasStillWorks)

	adminsView := personalTokensOf(t, env, fixtures.VehementAdminAdaEmail, testhelper.EID[siteapi.EntityID](fixtures.VehementID))
	adminIDs := lo.Map(adminsView, tokenIDs)
	assert.ElementsMatch(t, []siteapi.EntityID{mels, adas}, adminIDs, "members:manage sees anyone's")
	revoked := admin.SitePersonalTokensDelete(t.Context(), siteapi.SitePersonalTokensDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VehementID), PersonalTokenID: mels})
	melsAfter := env.ListContactsWith(t, melsToken)
	melsViewAfter := personalTokensOf(t, env, fixtures.VehementMemberMelEmail, testhelper.EID[siteapi.EntityID](fixtures.VehementID))

	require.NoError(t, revoked)
	testhelper.ExternalRefusal(t, melsAfter, http.StatusUnauthorized)
	assert.Empty(t, melsViewAfter, "a revoked Personal token is no longer listed")
}

// The Workspace's Two-factor requirement applies to a Personal token as to its User's session:
// once the User's grace has ended without a Second factor, the token is refused (ADR 0020).
func TestTheTwoFactorRequirementWithholdsAPersonalToken(t *testing.T) {
	// Umbrella requires a Second factor since 2026-03-01; Rita's grace ends a week later.
	graceEnds := time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)
	at := graceEnds.Add(-time.Hour)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	inGrace := env.ListContactsWith(t, ritasToken)
	require.NoError(t, inGrace)

	at = graceEnds.Add(time.Hour)
	res := env.ListContactsWith(t, ritasToken)

	refused := testhelper.ExternalRefusal(t, res, http.StatusForbidden)
	assert.Equal(t, externalapi.ProblemCodeSecondFactorRequired, refused.Code)
}

func TestEnrollingAPasskeyRestoresAccessThroughUserOwnedTokens(t *testing.T) {
	graceEnds := time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)
	env := requirementEnv(t, graceEnds.Add(time.Hour))
	personal := credentials.APIToken.Value(fixtures.ArmedBearerPersonalTokenPrefix, fixtures.ArmedBearerPersonalTokenSecret)
	connection := credentials.APIToken.Value(fixtures.ArmedBearerAgentConnectionPrefix, fixtures.ArmedBearerAgentConnectionSecret)
	clients := []*externalapi.Client{env.ExternalWithToken(t, personal), env.ExternalOverMCP(t, connection)}
	for _, client := range clients {
		_, err := client.ContactsList(t.Context(), externalapi.ContactsListParams{})
		refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
		assert.Equal(t, externalapi.ProblemCodeSecondFactorRequired, refused.Code)
	}

	scopedToken := credentials.APIToken.Value(fixtures.ArmedBearerScopedTokenPrefix, fixtures.ArmedBearerScopedTokenSecret)
	scoped := env.ExternalWithToken(t, scopedToken)
	_, err := scoped.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{})
	require.NoError(t, err)

	owner := env.SiteToken(t, fixtures.ArmedBearerOwnerEmail, nil)
	authenticator := env.NewAuthenticator(t)
	creation, registration := begin(t, env, owner)
	// test writes: enrolling a Passkey is the operation that restores both credentials
	added := passkeyCall(t, env, http.MethodPost, passkeyFinishPath, owner, registration,
		finishBody(t, fixtures.ArmedBearerOwnerPassword, "Owner’s laptop", authenticator.Attest(creation)))
	require.Equal(t, http.StatusOK, added.Code, added.Body.String())

	for _, client := range clients {
		_, err := client.ContactsList(t.Context(), externalapi.ContactsListParams{})
		require.NoError(t, err)
	}
}
