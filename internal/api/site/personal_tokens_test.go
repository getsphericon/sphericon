package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// A Personal token (ADR 0061) is like an Agent connection but of no agent: a member mints it on /ui
// for their own scripts, and it calls /api as them, bounded by their current Role.

// The fixture Personal tokens (fixtures/api_tokens.yml), as their Users were shown them at minting.
var (
	melsToken  = credentials.APIToken.Value(fixtures.VehementMemberPersonalTokenPrefix, fixtures.VehementMemberPersonalTokenSecret)
	ritasToken = credentials.APIToken.Value(fixtures.UmbrellaRitaPersonalTokenPrefix, fixtures.UmbrellaRitaPersonalTokenSecret)
)

// personalTokensNamed is the stored Personal tokens of the Membership with the name.
func personalTokensNamed(t *testing.T, env *testhelper.TestEnv, membershipID int64, name string) []*ent.APIToken {
	t.Helper()
	stored, err := env.Unscoped.APIToken.Query().Where(apitoken.MembershipID(membershipID), apitoken.Name(name)).All(t.Context())
	require.NoError(t, err)
	return stored
}

// personalTokenRevoked reports whether the token is stored as revoked.
func personalTokenRevoked(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	stored, err := env.Unscoped.APIToken.Get(t.Context(), id)
	require.NoError(t, err)
	return stored.RevokedAt != nil
}

// The secret is shown once: only a hash of it is stored.
func TestSitePersonalTokensCreateMakesATokenOfTheCaller(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SitePersonalTokensCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakePersonalTokenForm(gofakeit.New(1), fixtures.MemberMaryPassword)
	form.Name = "import script"

	minted, err := mary.SitePersonalTokensCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "import script", minted.Resource.Name)
	assert.Equal(t, []siteapi.PersonalScope{siteapi.PersonalScopeContactsRead}, minted.Resource.Scopes)
	assert.Equal(t, eid(fixtures.MemberMaryID), minted.Resource.UserID)
	assert.Equal(t, fixtures.MemberMaryName, minted.Resource.UserName)
	stored, err := env.Unscoped.APIToken.Get(t.Context(), testhelper.Key(minted.Resource.ID))
	require.NoError(t, err)
	assert.Equal(t, new(int64(fixtures.AcmeMemberMembershipID)), stored.MembershipID)
	value := credentials.APIToken.Parse(minted.Token)
	require.NotNil(t, value)
	assert.Equal(t, credentials.HashSecret(value.Secret), stored.SecretHash)
}

// utcOf is the stored moment in UTC, nil for none.
func utcOf(moment *time.Time) *time.Time {
	if moment == nil {
		return nil
	}
	return new(moment.UTC())
}

// The mint form offers a lifetime in days, which the contract takes as it is: the server sets the
// expiry that many days from the minting, and a token minted without one never expires (ADR 0206).
func TestSitePersonalTokensCreateSetsTheExpiryOfTheLifetime(t *testing.T) {
	now := time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	params := siteapi.SitePersonalTokensCreateParams{WorkspaceID: eid(fixtures.AcmeID)}

	for name, tc := range map[string]struct {
		lifetime siteapi.OptNilPersonalTokenLifetimeDays
		expires  time.Time
		never    bool
		stored   *time.Time
	}{
		"for a month": {siteapi.NewOptNilPersonalTokenLifetimeDays(30), time.Date(2026, 4, 13, 12, 0, 0, 0, time.UTC), false, new(time.Date(2026, 4, 13, 12, 0, 0, 0, time.UTC))},
		"for good":    {siteapi.OptNilPersonalTokenLifetimeDays{Set: true, Null: true}, time.Time{}, true, nil},
	} {
		t.Run(name, func(t *testing.T) {
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)
			form := fakePersonalTokenForm(gofakeit.New(1), fixtures.MemberMaryPassword)
			form.LifetimeDays = tc.lifetime

			minted, err := mary.SitePersonalTokensCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.never, minted.Resource.ExpiresAt.IsNull())
			assert.Equal(t, tc.expires, time.Time(minted.Resource.ExpiresAt.Value).UTC())
			stored, err := env.Unscoped.APIToken.Get(t.Context(), testhelper.Key(minted.Resource.ID))
			require.NoError(t, err)
			assert.Equal(t, tc.stored, utcOf(stored.ExpiresAt))
		})
	}
}

// A member cannot mint a scope whose Permission her Role lacks: the whole token is refused with
// 403 permission_required and nothing is stored.
func TestSitePersonalTokensCreateCarriesOnlyWhatTheRoleMayGrant(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SitePersonalTokensCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakePersonalTokenForm(gofakeit.New(1), fixtures.MemberMaryPassword)
	form.Name = "hooks"
	form.Scopes = []siteapi.PersonalScope{siteapi.PersonalScopeContactsRead, siteapi.PersonalScopeWebhooksRead}

	_, err := mary.SitePersonalTokensCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	message := testhelper.SiteMessage(refused)
	assert.NotEmpty(t, message)
	stored := personalTokensNamed(t, env, fixtures.AcmeMemberMembershipID, "hooks")
	assert.Empty(t, stored)
}

// A Personal token never carries a scope only the Workspace's API token may hold, whatever the
// Role: tokens:write would let it mint a token that outlives its User, and contacts:erase and
// audit:read are no User's to give (ADR 0061). The contract types the scopes as PersonalScope, so
// even an owner's request naming one is not decoded (400), and nothing is stored.
func TestSitePersonalTokensCreateNeverCarriesATokenOnlyScope(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SitePersonalTokensCreateParams{WorkspaceID: eid(fixtures.AcmeID)}

	for name, scope := range map[string]siteapi.PersonalScope{
		"to mint tokens":        siteapi.PersonalScope(apitokens.ScopeTokensWrite),
		"to erase contacts":     siteapi.PersonalScope(apitokens.ScopeContactsErase),
		"to read the Audit log": siteapi.PersonalScope(apitokens.ScopeAuditRead),
	} {
		t.Run(name, func(t *testing.T) {
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			form := fakePersonalTokenForm(gofakeit.New(1), fixtures.OwnerJohnPassword)
			form.Name = "script"
			form.Scopes = []siteapi.PersonalScope{siteapi.PersonalScopeContactsRead, scope}

			_, err := john.SitePersonalTokensCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			stored := personalTokensNamed(t, env, fixtures.AcmeOwnerMembershipID, "script")
			assert.Empty(t, stored)
		})
	}
}

// The mint form offers the scopes the caller's Role may grant: a member none whose Permission she
// lacks, an admin every one.
func TestSitePersonalTokensGrantableScopesFollowTheRole(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SitePersonalTokensGrantableScopesParams{WorkspaceID: eid(fixtures.AcmeID)}
	every := siteapi.PersonalScope("").AllValues()

	for name, tc := range map[string]struct {
		email string
		lacks []siteapi.PersonalScope
	}{
		"a member": {fixtures.MemberMaryEmail, membersUngrantable},
		"an admin": {fixtures.AdminAliceEmail, []siteapi.PersonalScope{}},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)

			scopes, err := actor.SitePersonalTokensGrantableScopes(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, lo.Without(every, tc.lacks...), scopes)
		})
	}
}

// membersUngrantable is the scopes whose Permission a member lacks (ADR 0061).
var membersUngrantable = []siteapi.PersonalScope{
	siteapi.PersonalScopeWebhooksRead,
	siteapi.PersonalScopeAdSpendWrite,
	siteapi.PersonalScopeContactsExport,
	siteapi.PersonalScopeSuppressionsWrite,
	siteapi.PersonalScopeResultsWrite,
	siteapi.PersonalScopeWebhooksRotate,
	siteapi.PersonalScopeWebhooksTest,
	siteapi.PersonalScopeCustomFieldsWrite,
	siteapi.PersonalScopeContactsImport,
	siteapi.PersonalScopeSendingDomainsWrite,
	siteapi.PersonalScopeTrackingDomainsWrite,
	siteapi.PersonalScopeIntegrationsWrite,
	siteapi.PersonalScopeWebhooksWrite,
}

// Each User sees their own Personal tokens; members:manage sees anyone's. A revoked one is no longer listed.
func TestSitePersonalTokensListAnswersTheUsersOwnOrEverybodysToAManager(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
		ids         []siteapi.EntityID
	}{
		"to a member":                      {fixtures.VehementMemberMelEmail, fixtures.VehementID, []siteapi.EntityID{eid(fixtures.VehementMemberPersonalTokenID)}},
		"to an admin":                      {fixtures.VehementAdminAdaEmail, fixtures.VehementID, []siteapi.EntityID{eid(fixtures.VehementMemberPersonalTokenID), eid(fixtures.VehementAdminPersonalTokenID)}},
		"to an owner, without the revoked": {fixtures.LarchOwnerLeaEmail, fixtures.LarchID, []siteapi.EntityID{eid(fixtures.LarchNeilPersonalTokenID)}},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			params := siteapi.SitePersonalTokensListParams{WorkspaceID: eid(tc.workspaceID)}

			tokens, err := actor.SitePersonalTokensList(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(tokens, func(token siteapi.SitePersonalTokenResource, _ int) siteapi.EntityID { return token.ID })
			assert.ElementsMatch(t, tc.ids, ids)
		})
	}
}

// A Personal token is neither the Workspace's API token nor an Agent connection: neither list holds it.
func TestSiteTokensListHoldsNoPersonalToken(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteTokensListParams{WorkspaceID: eid(fixtures.LarchID)}

	tokens, err := lea.SiteTokensList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(tokens, func(token siteapi.SiteAPITokenResource, _ int) siteapi.EntityID { return token.ID })
	assert.ElementsMatch(t, []siteapi.EntityID{eid(fixtures.LarchTokenID), eid(fixtures.LarchWriterTokenID)}, ids)
}

func TestSiteAgentConnectionsListHoldsNoPersonalToken(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteAgentConnectionsListParams{WorkspaceID: eid(fixtures.LarchID)}

	connections, err := lea.SiteAgentConnectionsList(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, connections)
}

func TestSitePersonalTokensDeleteRevokesTheTokenOfAUserOrOfAnyoneForAManager(t *testing.T) {
	for name, email := range map[string]string{"her own": fixtures.VehementMemberMelEmail, "a member's for an admin": fixtures.VehementAdminAdaEmail} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			actor := env.SiteActor(t, email)
			params := siteapi.SitePersonalTokensDeleteParams{WorkspaceID: eid(fixtures.VehementID), PersonalTokenID: eid(fixtures.VehementMemberPersonalTokenID)}

			err := actor.SitePersonalTokensDelete(t.Context(), params)

			require.NoError(t, err)
			revoked := personalTokenRevoked(t, env, fixtures.VehementMemberPersonalTokenID)
			assert.True(t, revoked)
		})
	}
}

// Another User's Personal token is not the member's to find.
func TestSitePersonalTokensDeleteOfAnotherUsersIsNotFoundToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)
	params := siteapi.SitePersonalTokensDeleteParams{WorkspaceID: eid(fixtures.VehementID), PersonalTokenID: eid(fixtures.VehementAdminPersonalTokenID)}

	err := mel.SitePersonalTokensDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	revoked := personalTokenRevoked(t, env, fixtures.VehementAdminPersonalTokenID)
	assert.False(t, revoked)
}

func TestAPersonalTokenReadsWhatItsScopesAndItsUsersRoleAllow(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.ExternalWithToken(t, melsToken)

	contacts, err := mel.ContactsList(t.Context(), externalapi.ContactsListParams{})

	require.NoError(t, err)
	assert.NotEmpty(t, contacts.Items)
}

// A Personal token can do no more than its scopes: a call that needs another one is refused.
func TestAPersonalTokenIsBoundedByItsScopes(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.ExternalWithToken(t, melsToken)

	_, err := mel.SegmentsList(t.Context(), externalapi.SegmentsListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// The Role bounds a Personal token on every request: Neil's was minted to read the webhook endpoints, and as a
// member he no longer may.
func TestAPersonalTokenIsBoundedByTheRoleItsUserHasNow(t *testing.T) {
	env := testhelper.Setup(t)
	neil := env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.LarchNeilPersonalTokenPrefix, fixtures.LarchNeilPersonalTokenSecret))

	_, err := neil.WebhooksList(t.Context(), externalapi.WebhooksListParams{})

	refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, externalapi.ProblemCodePermissionRequired, refused.Code)
}

// Ash is still an active admin, so only the revocation refuses the token.
func TestARevokedPersonalTokenIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ash := env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.LarchAshRevokedPersonalTokenPrefix, fixtures.LarchAshRevokedPersonalTokenSecret))

	_, err := ash.ContactsList(t.Context(), externalapi.ContactsListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
}

// A Personal token ends with its Membership: its User leaving, or deleting themself.
func TestSiteWorkspacesDeleteMembershipEndsThePersonalTokens(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)
	params := siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: eid(fixtures.VehementID)}

	err := mel.SiteWorkspacesDeleteMembership(t.Context(), params)

	require.NoError(t, err)
	left := personalTokensNamed(t, env, fixtures.VehementMemberMembershipID, fixtures.VehementMemberPersonalTokenName)
	assert.Empty(t, left)
}

func TestSiteUserDeleteMeEndsThePersonalTokens(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActorProven(t, fixtures.VehementMemberMelEmail)

	_, err := mel.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	left := personalTokensNamed(t, env, fixtures.VehementMemberMembershipID, fixtures.VehementMemberPersonalTokenName)
	assert.Empty(t, left)
}

// Deactivating a member revokes their Personal token and keeps it with the Membership (ADR 0318).
func TestSiteMembershipsDeactivateRevokesThePersonalTokens(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.VehementAdminAdaEmail)
	params := siteapi.SiteMembershipsDeactivateParams{WorkspaceID: eid(fixtures.VehementID), MembershipID: eid(fixtures.VehementMemberMembershipID)}

	_, err := ada.SiteMembershipsDeactivate(t.Context(), params)

	require.NoError(t, err)
	revoked := personalTokenRevoked(t, env, fixtures.VehementMemberPersonalTokenID)
	assert.True(t, revoked)
}

// Sage's Personal token was revoked by her Deactivation: a Reactivation does not bring it back.
func TestSiteMembershipsReactivateBringsNoPersonalTokenBack(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteMembershipsReactivateParams{WorkspaceID: eid(fixtures.LarchID), MembershipID: eid(fixtures.LarchSageMembershipID)}

	_, err := lea.SiteMembershipsReactivate(t.Context(), params)

	require.NoError(t, err)
	revoked := personalTokenRevoked(t, env, fixtures.LarchSagePersonalTokenID)
	assert.True(t, revoked)
}

// What a Personal token does is recorded in the Audit log as done by its User, with the token as the
// credential (ADR 0061, ADR 0132).
func TestAPersonalTokenActsAsItsUser(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.ExternalWithToken(t, melsToken)
	vic, err := env.Unscoped.Contact.Get(t.Context(), fixtures.ContactVehementVicID)
	require.NoError(t, err)
	params := externalapi.ContactsUpdateParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactVehementVicID), IfMatch: testhelper.ETag(vic.Revision)}
	form := &externalapi.UpdateContactInput{FirstName: externalapi.NewOptNilContactName("Renamed")}

	// test writes: the edit by a Personal token is the operation under test: its Audit entry is asserted
	_, err = mel.ContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	entries := env.AuditEntries(t, fixtures.VehementID, auditaction.ContactUpdate)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{testhelper.ID(fixtures.ContactVehementVicID)}, targets)
	assert.Equal(t, events.Actor{
		Kind: events.ActorUser, ID: testhelper.ID(fixtures.VehementMemberMelID), Name: fixtures.VehementMemberMelName,
		Credential: events.Credential{
			Kind:      events.CredentialPersonalToken,
			TokenID:   testhelper.ID(fixtures.VehementMemberPersonalTokenID),
			TokenName: fixtures.VehementMemberPersonalTokenName,
		},
	}, entries[0].Actor)
}

// umbrellaGraceEnds is a week after Umbrella and ArmedBearer required a Second factor, on 2026-03-01: the end of
// the grace of their members (ADR 0020).
var umbrellaGraceEnds = time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)

// afterTheGrace sets the clock an hour past umbrellaGraceEnds.
var afterTheGrace = testhelper.WithClock(func() time.Time { return umbrellaGraceEnds.Add(time.Hour) })

func TestTheTwoFactorRequirementAllowsAPersonalTokenInTheGrace(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return umbrellaGraceEnds.Add(-time.Hour) }))
	rita := env.ExternalWithToken(t, ritasToken)

	_, err := rita.ContactsList(t.Context(), externalapi.ContactsListParams{})

	require.NoError(t, err)
}

// The Workspace's Two-factor requirement applies to a credential of a User as to their session: once their grace
// has ended without a Second factor, the credential is refused, on /api and over MCP (ADR 0020).
func TestTheTwoFactorRequirementWithholdsTheCredentialsOfAUserAfterTheGrace(t *testing.T) {
	env := testhelper.Setup(t, afterTheGrace)

	for name, client := range map[string]*externalapi.Client{
		"a Personal token":    env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.ArmedBearerPersonalTokenPrefix, fixtures.ArmedBearerPersonalTokenSecret)),
		"an Agent connection": env.ExternalOverMCP(t, credentials.APIToken.Value(fixtures.ArmedBearerAgentConnectionPrefix, fixtures.ArmedBearerAgentConnectionSecret)),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := client.ContactsList(t.Context(), externalapi.ContactsListParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
			assert.Equal(t, externalapi.ProblemCodeSecondFactorRequired, refused.Code)
		})
	}
}

// The requirement is of people: a token of the Workspace itself has no Second factor to have.
func TestTheTwoFactorRequirementLeavesTheTokensOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t, afterTheGrace)
	service := env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.ArmedBearerScopedTokenPrefix, fixtures.ArmedBearerScopedTokenSecret))

	_, err := service.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{})

	require.NoError(t, err)
}

// Kit has a Passkey, which meets the requirement.
func TestAPasskeyKeepsTheAccessOfTheCredentialsOfItsUserAfterTheGrace(t *testing.T) {
	env := testhelper.Setup(t, afterTheGrace)

	for name, client := range map[string]*externalapi.Client{
		"a Personal token":    env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.ArmedBearerKitPersonalTokenPrefix, fixtures.ArmedBearerKitPersonalTokenSecret)),
		"an Agent connection": env.ExternalOverMCP(t, credentials.APIToken.Value(fixtures.ArmedBearerKitAgentConnectionPrefix, fixtures.ArmedBearerKitAgentConnectionSecret)),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := client.ContactsList(t.Context(), externalapi.ContactsListParams{})

			require.NoError(t, err)
		})
	}
}
