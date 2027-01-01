package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// inviteToAcme has Acme's Owner invite the address and returns the accept token.
func inviteToAcme(t *testing.T, env *testhelper.TestEnv, email string) string {
	t.Helper()
	// test writes: the invitation is the operation under test: the caller asserts that its address is stored lower-cased
	created, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{siteapi.SiteInvitationAddress(email)}, Role: siteapi.SiteInvitableRoleMember},
		siteapi.SiteInvitationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)})
	require.NoError(t, err)
	return created.Invitations[0].InviteURL[strings.LastIndex(created.Invitations[0].InviteURL, "/")+1:]
}

func TestSitePublicInvitationsLookupNamesTheInvitedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicInvitationsLookupParams{Token: fixtures.InvitationAcmeFreshUnverifiedToken}

	offer, err := visitor.SitePublicInvitationsLookup(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.EmailAddress(fixtures.FreshUnverifiedUserEmail), offer.Email)
}

// An address with no account and one whose User is Unverified are alike: the invitee sets a name and a password.
func TestSitePublicInvitationsAcceptOfAnAddressNobodyVerifiedNeedsAnAccount(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		token        string
		invitationID int64
		form         siteapi.SiteAcceptInvitationInput
	}{
		"a new address with nothing": {fixtures.InvitationAcmePendingToken, fixtures.InvitationAcmePendingID, siteapi.SiteAcceptInvitationInput{}},
		"an unverified one with nothing": {
			fixtures.InvitationAcmeFreshUnverifiedToken, fixtures.InvitationAcmeFreshUnverifiedID, siteapi.SiteAcceptInvitationInput{},
		},
		"an unverified one with no password": {
			fixtures.InvitationAcmeFreshUnverifiedToken, fixtures.InvitationAcmeFreshUnverifiedID,
			siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Victim"), SignupItems: testhelper.RequiredSignupAnswers()},
		},
	} {
		t.Run(name, func(t *testing.T) {
			visitor := env.SiteAnonymous(t)
			params := siteapi.SitePublicInvitationsAcceptParams{Token: tc.token}

			err := visitor.SitePublicInvitationsAccept(t.Context(), &tc.form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			pending := storedInvitation(t, env, tc.invitationID)
			assert.Nil(t, pending.AcceptedAt)
		})
	}
}

// The form sends the name as typed (ADR 0206): the account has it without the spaces around it. An Invitation
// that proves an address is a Verified email like a Sign-up link does, so the Staff member who reads the Audit
// log sees who proved what (ADR 0030).
func TestSitePublicInvitationsAcceptSetsUpAVerifiedMember(t *testing.T) {
	for name, tc := range map[string]struct {
		token, email string
		invitationID int64
	}{
		"of a new address":         {fixtures.InvitationAcmePendingToken, fixtures.InvitationAcmePendingEmail, fixtures.InvitationAcmePendingID},
		"of an unverified address": {fixtures.InvitationAcmeFreshUnverifiedToken, fixtures.InvitationAcmeFreshUnverifiedEmail, fixtures.InvitationAcmeFreshUnverifiedID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			visitor := env.SiteAnonymous(t)
			params := siteapi.SitePublicInvitationsAcceptParams{Token: tc.token}
			form := fakeAcceptInvitationForm(gofakeit.New(1))
			form.Name = siteapi.NewOptUserName("  New Bie ")

			err := visitor.SitePublicInvitationsAccept(t.Context(), form, params)

			require.NoError(t, err)
			invitee := userByEmail(t, env, tc.email)
			assert.Equal(t, "New Bie", invitee.Name)
			assert.NotNil(t, invitee.EmailVerifiedAt)
			roles := activeRolesOf(t, env, invitee.ID)
			assert.Equal(t, map[int64]memberrole.Role{fixtures.AcmeID: memberrole.Member}, roles)
			accepted := storedInvitation(t, env, tc.invitationID)
			assert.NotNil(t, accepted.AcceptedAt)
			verified := env.AuditEntries(t, fixtures.AcmeID, auditaction.UserEmailVerify)
			targets := auditTargetIDs(verified)
			require.Equal(t, []string{testhelper.ID(invitee.ID)}, targets)
			assert.Equal(t, "New Bie", verified[0].Actor.Name)
		})
	}
}

// The reported pre-hijacking: the attacker signs up the invitee's address with a password of theirs
// (VictimGmailSquatter), an Owner invites it, the invitee accepts. The attacker's password opens nothing then.
func TestPreHijackingAnAttackerWhoSignedUpWithTheInviteesAddressGainsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	victim := env.SiteAnonymous(t)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationAcmeVictimGmailToken}
	form := fakeAcceptInvitationForm(gofakeit.New(1))
	form.Password = siteapi.NewOptString("victim-password-1")

	err := victim.SitePublicInvitationsAccept(t.Context(), form, params)

	require.NoError(t, err)
	owner := userByEmail(t, env, fixtures.VictimGmailSquatterEmail)
	attackers := credentials.VerifyPassword(owner.PasswordHash, fixtures.VictimGmailSquatterPassword)
	victims := credentials.VerifyPassword(owner.PasswordHash, "victim-password-1")
	assert.False(t, attackers)
	assert.True(t, victims)
	roles := activeRolesOf(t, env, owner.ID)
	assert.Equal(t, map[int64]memberrole.Role{fixtures.AcmeID: memberrole.Member}, roles)
}
