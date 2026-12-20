package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// inviteToAcme has Acme's Owner invite the address and returns the accept token.
func inviteToAcme(t *testing.T, env *testhelper.TestEnv, email string) string {
	t.Helper()
	// test writes: the invitation is the operation under test: the caller asserts that its address is stored lower-cased
	created, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{siteapi.SiteInvitationAddress(email)}, Role: siteapi.SiteInvitableRoleMember},
		siteapi.SiteInvitationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	return created.Invitations[0].InviteUrl[strings.LastIndex(created.Invitations[0].InviteUrl, "/")+1:]
}

func TestAnInvitationToAnUnverifiedAddressIsLikeOneToANewAddress(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeFreshUnverifiedToken // to FreshUnverifiedUser

	found, err := env.SiteAnonymous(t).SitePublicInvitationsLookup(t.Context(),
		siteapi.SitePublicInvitationsLookupParams{Token: token})
	require.NoError(t, err)
	assert.Equal(t, fixtures.FreshUnverifiedUserEmail, string(found.Email))

	err = env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{}, siteapi.SitePublicInvitationsAcceptParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	err = env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Victim"), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest, "a password is required too")
}

// The reported pre-hijacking: the attacker signs up the invitee's address (VictimGmailSquatter,
// with the attacker's pending password), an Owner invites it, the invitee accepts. The attacker
// ends with no way in.
func TestPreHijackingAnAttackerWhoSignedUpWithTheInviteesAddressGainsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeVictimGmailToken // to the squatted address

	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Victim"), Password: siteapi.NewOptString("victim-password-1"), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: token})
	require.NoError(t, err)

	// The password the attacker signed up with is gone.
	attacker := postLogin(t, env, fixtures.VictimGmailSquatterEmail, fixtures.VictimGmailSquatterPassword)
	assert.Equal(t, http.StatusUnauthorized, attacker.Code)
	assert.Nil(t, sessionCookie(attacker.Result()))

	// The invitee signs in with the password they set and holds the Membership.
	rec := postLogin(t, env, fixtures.VictimGmailSquatterEmail, "victim-password-1")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	cookie := sessionCookie(rec.Result())
	require.NotNil(t, cookie)
	spaces, err := env.SiteWithToken(t, cookie.Value).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	ids := make([]siteapi.EntityId, len(spaces))
	for i, s := range spaces {
		ids[i] = s.ID
	}
	assert.Contains(t, ids, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
}

// An Invitation that proves an address is a Verified email like a Sign-up link
// does, so the Staff member reading the Audit log sees who proved what (ADR 0030).
func TestAcceptingAnInvitationThatVerifiesTheAddressIsAuditedAsEmailVerified(t *testing.T) {
	type invitation struct{ token, email string }
	for name, invited := range map[string]invitation{
		"new address":        {fixtures.InvitationAcmeNewcomerToken, fixtures.InvitationAcmeNewcomerEmail},
		"unverified address": {fixtures.InvitationAcmeFreshUnverifiedToken, fixtures.InvitationAcmeFreshUnverifiedEmail}, // to FreshUnverifiedUser
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
				&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Invitee"), Password: siteapi.NewOptString("invitee-password-1"), SignupItems: testhelper.RequiredSignupAnswers()},
				siteapi.SitePublicInvitationsAcceptParams{Token: invited.token})
			require.NoError(t, err)

			got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), events.ActionUserEmailVerify)
			invitee := userByEmail(t, env, invited.email)
			targets := auditTargetIDs(got)
			require.Equal(t, []string{testhelper.ID(invitee.ID)}, targets)
			assert.Equal(t, "Invitee", got[0].Actor.Name.Value)
		})
	}
}
