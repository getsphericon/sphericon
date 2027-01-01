package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// Making a credential that acts as the User takes a proof of identity and is mailed to them (ADR
// 0382).

func TestSitePersonalTokensCreateTakesTheProofOfIdentity(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SitePersonalTokensCreateParams{WorkspaceID: eid(fixtures.AcmeID)}

	for name, tc := range map[string]struct {
		password siteapi.OptString
		status   int
		message  string
	}{
		"which is missing": {siteapi.OptString{}, http.StatusBadRequest, "current password is required"},
		"which is wrong":   {siteapi.NewOptString("not-the-password"), http.StatusForbidden, "current password is incorrect"},
	} {
		t.Run(name, func(t *testing.T) {
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			form := fakePersonalTokenForm(gofakeit.New(1), "")
			form.Name = "unproven"
			form.CurrentPassword = tc.password

			_, err := john.SitePersonalTokensCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, tc.status)
			message := testhelper.SiteMessage(refused)
			assert.Equal(t, tc.message, message)
			stored := personalTokensNamed(t, env, fixtures.AcmeOwnerMembershipID, "unproven")
			assert.Empty(t, stored)
			mail := env.SystemMail.Messages()
			assert.Empty(t, mail)
		})
	}
}

// What changed between the read of the User and of their Membership and the write of the token refuses the mint:
// no request can stand in that gap, so the test hands the module what the request had read.
func TestMintPersonalIsRefusedOnWhatChangedSinceTheRead(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		userID, membershipID int64
		password             string
		epochsBehind         int64
		readRole             memberrole.Role
		scope                tokenscope.PersonalScope
		refused              error
	}{
		// Every change of a password moves the session epoch.
		"a password changed":   {fixtures.OwnerJohnID, fixtures.AcmeOwnerMembershipID, fixtures.OwnerJohnPassword, 1, memberrole.Owner, tokenscope.PersonalScopeContactsRead, users.ErrSessionEnded},
		"a Membership ended":   {fixtures.AcmeDomainJoinerDeactivatedID, fixtures.AcmeDomainJoinerDeactivatedMembershipID, fixtures.AcmeDomainJoinerDeactivatedPassword, 0, memberrole.Member, tokenscope.PersonalScopeContactsRead, workspaces.ErrNotFound},
		"the Role was lowered": {fixtures.MemberMaryID, fixtures.AcmeMemberMembershipID, fixtures.MemberMaryPassword, 0, memberrole.Admin, tokenscope.PersonalScopeWebhooksRead, memberships.Refusal(memberships.PermWebhooksManage)},
	} {
		t.Run(name, func(t *testing.T) {
			proven := env.User(t, tc.userID)
			proven.SessionEpoch -= tc.epochsBehind
			caller, err := env.Unscoped.Membership.Get(t.Context(), tc.membershipID)
			require.NoError(t, err)
			caller.Role = tc.readRole
			// The Membership was read while it stood.
			caller.DeactivatedAt = nil
			in := apitokens.PersonalInput{
				Name: "outdated", Scopes: []tokenscope.PersonalScope{tc.scope}, User: proven, Proof: users.IdentityProof{Password: tc.password},
			}

			// test writes: the mint on the outdated read is the operation under test: its refusal is asserted
			_, err = testhelper.Module[*apitokens.Module](env).MintPersonal(t.Context(), env.Unscoped.Scoped(fixtures.AcmeID), caller, in)

			require.ErrorIs(t, err, tc.refused)
			stored := personalTokensNamed(t, env, tc.membershipID, "outdated")
			assert.Empty(t, stored)
		})
	}
}

func TestSitePersonalTokensCreateMailsTheOwnerOfTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SitePersonalTokensCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakePersonalTokenForm(gofakeit.New(1), fixtures.OwnerJohnPassword)
	form.Name = "import script"

	minted, err := john.SitePersonalTokensCreate(t.Context(), form, params)

	require.NoError(t, err)
	mail := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, recipients)
	assert.Equal(t, "A personal token was created for your Sphericon account", mail[0].Subject)
	assert.Contains(t, mail[0].Text, "import script")
	assert.Contains(t, mail[0].Text, pagelinks.WorkspacesWorkspaceIdSettingsApiKeys(testhelper.ID(fixtures.AcmeID)).String())
	assert.NotContains(t, mail[0].Text, minted.Token)
}

// A password change ends the sessions and no credential: its Notice says so and where they are.
func TestThePasswordNoticeSaysThatTokensStayAndRevokesNone(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)
	form := fakeProfilePasswordForm(gofakeit.New(1), fixtures.VehementMemberMelPassword)

	_, err := mel.SiteUserUpdateMe(t.Context(), form)

	require.NoError(t, err)
	mail := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.VehementMemberMelEmail}, recipients)
	assert.Equal(t, "Your Sphericon password changed", mail[0].Subject)
	assert.Contains(t, mail[0].Text, "keep working")
	assert.Contains(t, mail[0].Text, pagelinks.WorkspacesWorkspaceIdSettingsApiKeys(testhelper.ID(fixtures.VehementID)).String())
	revoked := personalTokenRevoked(t, env, fixtures.VehementMemberPersonalTokenID)
	assert.False(t, revoked)
}

// A revoked credential does not keep working: Ash has one, and no other.
func TestThePasswordNoticeOfAUserWithOnlyARevokedCredentialSaysNothingOfThem(t *testing.T) {
	env := testhelper.Setup(t)
	ash := env.SiteActor(t, fixtures.LarchAdminAshEmail)
	form := fakeProfilePasswordForm(gofakeit.New(1), fixtures.LarchAdminAshPassword)

	_, err := ash.SiteUserUpdateMe(t.Context(), form)

	require.NoError(t, err)
	mail := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.LarchAdminAshEmail}, recipients)
	assert.Equal(t, "Your Sphericon password changed", mail[0].Subject)
	assert.NotContains(t, mail[0].Text, "keep working")
	assert.NotContains(t, mail[0].Text, "/settings/api-keys")
}

// Revoking all ends the caller's Personal tokens, records each as a single revocation is recorded,
// takes no proof and leaves everyone else's.
func TestSiteUserCredentialsDeleteRevokesEveryCredentialOfTheCaller(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)

	err := mel.SiteUserCredentialsDelete(t.Context())

	require.NoError(t, err)
	mels := personalTokenRevoked(t, env, fixtures.VehementMemberPersonalTokenID)
	assert.True(t, mels)
	adas := personalTokenRevoked(t, env, fixtures.VehementAdminPersonalTokenID)
	assert.False(t, adas)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	recorded := lo.Map(entries, func(entry *events.AuditEntry, _ int) lo.Tuple2[string, string] {
		return lo.T2(entry.TargetID, entry.Actor.ID)
	})
	assert.ElementsMatch(t, []lo.Tuple2[string, string]{
		lo.T2(testhelper.ID(fixtures.VehementMemberPersonalTokenID), testhelper.ID(fixtures.VehementMemberMelID)),
		lo.T2(testhelper.ID(fixtures.VehementMemberAgentConnectionID), testhelper.ID(fixtures.VehementMemberMelID)),
	}, recorded)
}

func TestSiteUserCredentialsDeleteWithNothingLeftSucceeds(t *testing.T) {
	env := testhelper.Setup(t)
	ash := env.SiteActor(t, fixtures.LarchAdminAshEmail)

	err := ash.SiteUserCredentialsDelete(t.Context())

	require.NoError(t, err)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Empty(t, entries)
}

func TestSiteUserCredentialsDeleteTakesASession(t *testing.T) {
	env := testhelper.Setup(t)
	anonymous := env.SiteAnonymous(t)

	err := anonymous.SiteUserCredentialsDelete(t.Context())

	testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
	revoked := personalTokenRevoked(t, env, fixtures.VehementMemberPersonalTokenID)
	assert.False(t, revoked)
}
