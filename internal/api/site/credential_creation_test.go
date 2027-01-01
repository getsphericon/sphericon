package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/apitoken"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/tokenscope"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Making a credential that acts as the User takes a proof of identity and is mailed to them (ADR
// 0382).

func TestMintingAPersonalTokenTakesTheProofOfIdentity(t *testing.T) {
	for name, tc := range map[string]struct {
		password siteapi.OptString
		refused  int
	}{
		"none":             {refused: http.StatusBadRequest},
		"a wrong password": {password: siteapi.NewOptString("not-the-password"), refused: http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			// test writes: minting without the proof is the operation under test: its refusal is asserted
			_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SitePersonalTokensCreate(t.Context(),
				&siteapi.SiteCreatePersonalTokenInput{Name: "unproven", Scopes: []siteapi.PersonalScope{siteapi.PersonalScopeContactsRead}, CurrentPassword: tc.password},
				siteapi.SitePersonalTokensCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

			testhelper.SiteRefusal(t, err, tc.refused)
			stored, err := env.Unscoped.APIToken.Query().Where(apitoken.Name("unproven")).Exist(t.Context())
			require.NoError(t, err)
			assert.False(t, stored)
			assert.Empty(t, env.SystemMail.Messages())
		})
	}
}

// A password change that lands after the proof and before the write refuses the token.
func TestAProofGivenBeforeAPasswordChangeMintsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	proven := env.User(t, fixtures.OwnerJohnID)
	// test writes: the password changes between the read of the User and the mint
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{
		CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword),
		NewPassword:     siteapi.NewOptString("changed-meanwhile-1"),
	})
	require.NoError(t, err)
	caller, err := env.Unscoped.Membership.Get(t.Context(), fixtures.AcmeOwnerMembershipID)
	require.NoError(t, err)

	// test writes: the mint on the outdated proof is the operation under test: its refusal is asserted
	_, err = testhelper.Module[*apitokens.Module](env).MintPersonal(t.Context(), env.Unscoped.Scoped(fixtures.AcmeID), caller, apitokens.PersonalInput{
		Name: "outdated", Scopes: []tokenscope.PersonalScope{tokenscope.PersonalScopeContactsRead},
		User: proven, Proof: users.IdentityProof{Password: fixtures.OwnerJohnPassword},
	})

	require.ErrorIs(t, err, users.ErrSessionEnded)
}

// A Personal token is minted only for a Membership that has access where the token is written.
func TestAMembershipWithoutAccessMintsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	proven := env.User(t, fixtures.AcmeDomainJoinerDeactivatedID)
	caller, err := env.Unscoped.Membership.Get(t.Context(), fixtures.AcmeDomainJoinerDeactivatedMembershipID)
	require.NoError(t, err)

	// test writes: the mint for a Deactivated member is the operation under test: its refusal is asserted
	_, err = testhelper.Module[*apitokens.Module](env).MintPersonal(t.Context(), env.Unscoped.Scoped(fixtures.AcmeID), caller, apitokens.PersonalInput{
		Name: "no access", Scopes: []tokenscope.PersonalScope{tokenscope.PersonalScopeContactsRead},
		User: proven, Proof: users.IdentityProof{Password: fixtures.AcmeDomainJoinerDeactivatedPassword},
	})

	require.ErrorIs(t, err, workspaces.ErrNotFound)
	stored, err := env.Unscoped.APIToken.Query().Where(apitoken.Name("no access")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, stored)
}

// The scopes are bounded by the Role as it stands where the token is written.
func TestAPersonalTokenIsBoundedByTheStoredRole(t *testing.T) {
	env := testhelper.Setup(t)
	proven := env.User(t, fixtures.AdminAliceID)
	caller, err := env.Unscoped.Membership.Get(t.Context(), fixtures.AcmeAdminMembershipID)
	require.NoError(t, err)
	// test writes: the Role is lowered between the read of the Membership and the mint
	_, err = env.SiteActor(t, fixtures.OwnerJohnEmail).SiteMembershipsUpdate(t.Context(),
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleMember},
		siteapi.SiteMembershipsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), MembershipID: idStr(fixtures.AcmeAdminMembershipID)})
	require.NoError(t, err)

	// test writes: the mint on the outdated Role is the operation under test: its refusal is asserted
	_, err = testhelper.Module[*apitokens.Module](env).MintPersonal(t.Context(), env.Unscoped.Scoped(fixtures.AcmeID), caller, apitokens.PersonalInput{
		Name: "lowered meanwhile", Scopes: []tokenscope.PersonalScope{tokenscope.PersonalScopeWebhooksRead},
		User: proven, Proof: users.IdentityProof{Password: fixtures.AdminAlicePassword},
	})

	require.ErrorIs(t, err, memberships.Refusal(memberships.PermWebhooksManage))
	stored, err := env.Unscoped.APIToken.Query().Where(apitoken.Name("lowered meanwhile")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, stored)
}

func TestTheOwnerIsMailedAboutANewPersonalToken(t *testing.T) {
	env := testhelper.Setup(t)

	minted := mintedPersonal(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), siteapi.PersonalScopeContactsRead)

	subject, body := lastSystemEmail(t, env)
	assert.Equal(t, "A personal token was created for your Sphericon account", subject)
	assert.Contains(t, body, "import script")
	assert.Contains(t, body, pagelinks.WorkspacesWorkspaceIdSettingsApiKeys(testhelper.ID(fixtures.AcmeID)).String())
	assert.NotContains(t, body, minted.Token)
}

// passwordNotice changes John's password and returns the mail about it.
func passwordNotice(t *testing.T, env *testhelper.TestEnv) (subject, body string) {
	t.Helper()
	// test writes: the password change is the operation under test: its Notice is asserted
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{
		CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword),
		NewPassword:     siteapi.NewOptString("changed-password-1"),
	})
	require.NoError(t, err)
	return lastSystemEmail(t, env)
}

func TestThePasswordNoticeSaysThatTokensStayAndRevokesNone(t *testing.T) {
	env := testhelper.Setup(t)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	minted := mintedPersonal(t, env, fixtures.OwnerJohnEmail, acme, siteapi.PersonalScopeContactsRead)

	subject, body := passwordNotice(t, env)

	assert.Equal(t, "Your Sphericon password changed", subject)
	assert.Contains(t, body, "keep working")
	assert.Contains(t, body, pagelinks.WorkspacesWorkspaceIdSettingsApiKeys(testhelper.ID(fixtures.AcmeID)).String())
	works := env.ListContactsWith(t, minted.Token)
	require.NoError(t, works)
}

func TestThePasswordNoticeOfAUserWithNoCredentialSaysNothingOfThem(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: John's fixture credentials, if any, are revoked so that he holds none
	revoked := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteUserCredentialsDelete(t.Context())
	require.NoError(t, revoked)

	subject, body := passwordNotice(t, env)

	assert.Equal(t, "Your Sphericon password changed", subject)
	assert.NotContains(t, body, "keep working")
	assert.NotContains(t, body, "/settings/api-keys")
}

// Revoking all ends the caller's Personal tokens, records each as a single revocation is recorded,
// takes no proof and leaves everyone else's.
func TestAUserRevokesAllOfTheirCredentialsAtOnce(t *testing.T) {
	env := testhelper.Setup(t)
	vehement := testhelper.EID[siteapi.EntityID](fixtures.VehementID)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)

	err := mel.SiteUserCredentialsDelete(t.Context())
	require.NoError(t, err)

	melsAfter := env.ListContactsWith(t, melsToken)
	testhelper.ExternalRefusal(t, melsAfter, http.StatusUnauthorized)
	adasAfter := env.ListContactsWith(t, adasToken)
	require.NoError(t, adasAfter)
	listed := personalTokensOf(t, env, fixtures.VehementMemberMelEmail, vehement)
	assert.Empty(t, listed)
	recorded := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(entry *events.AuditEntry, _ int) bool {
		return entry.TargetID == testhelper.ID(fixtures.VehementMemberPersonalTokenID)
	})
	actors := lo.Map(recorded, func(entry *events.AuditEntry, _ int) string { return entry.Actor.ID })
	assert.Equal(t, []string{testhelper.ID(fixtures.VehementMemberMelID)}, actors)

	// With nothing left it still succeeds.
	again := mel.SiteUserCredentialsDelete(t.Context())
	require.NoError(t, again)
}

func TestRevokingAllTakesASession(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.SiteAnonymous(t).SiteUserCredentialsDelete(t.Context())

	require.ErrorContains(t, err, "code 401")
	works := env.ListContactsWith(t, melsToken)
	require.NoError(t, works)
}
