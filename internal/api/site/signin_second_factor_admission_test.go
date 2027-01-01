package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// samTrustedIdentity is samIdentity with the address the provider vouches for, which a flow that
// began from an Invitation compares with the invited one.
var samTrustedIdentity = testhelper.SigninIdentity{Subject: fixtures.SamGoogleIdentitySubject, Email: fixtures.SecondFactorSamEmail, EmailVerified: true, HostedDomain: "globex.test"}

// Before the second step nobody joins and no Role is raised: the step leads to the page the flow began
// from, where the signed-in User accepts (ADR 0048).
func TestSigninWithASecondFactorAdmitsNobodyBeforeTheSecondStep(t *testing.T) {
	for name, admission := range map[string]struct {
		flow        func(*signinprovider.Flow)
		page        string
		workspaceID int64
		roles       []string
	}{
		"an Invitation": {
			signinFromInvitation(fixtures.InvitationInitechSamAdminToken), pagelinks.InvitationsToken(fixtures.InvitationInitechSamAdminToken).String(),
			fixtures.InitechID, []string{},
		},
		"an Invitation that raises a member": {
			signinFromInvitation(fixtures.InvitationGlobexSamAdminToken), pagelinks.InvitationsToken(fixtures.InvitationGlobexSamAdminToken).String(),
			fixtures.GlobexID, []string{"member"},
		},
		"a Join link": {
			func(f *signinprovider.Flow) { f.JoinLink = fixtures.JoinLinkAcmeToken }, pagelinks.JoinToken(fixtures.JoinLinkAcmeToken).String(),
			fixtures.AcmeID, []string{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env, fake := signinEnv(t)
			params := signinReturn(t, env, fake, "google", samTrustedIdentity, admission.flow)

			held, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			landing := signinLandingOf(t, held.Location)
			assert.Equal(t, "/sign-in/second-factor", landing.Path)
			assert.NotEmpty(t, landing.Query.Get("challenge"))
			assert.Equal(t, admission.page, landing.Query.Get("redirect"))
			assertSigninNoSession(t, held.SetCookie)
			roles := signinRolesIn(t, env, fixtures.SecondFactorSamID, admission.workspaceID)
			assert.Equal(t, admission.roles, roles)
			pending := signinPendingInvitations(t, env, fixtures.SecondFactorSamEmail)
			assert.ElementsMatch(t, []int64{fixtures.InvitationInitechSamAdminID, fixtures.InvitationGlobexSamAdminID}, pending)
		})
	}
}

// Sam's session is the one the second step starts. A Join link followed with a session is in join_link_test.go.
func TestTheSignedInUserAcceptsTheInvitationAfterTheSecondStep(t *testing.T) {
	for name, invitation := range map[string]struct {
		token       string
		workspaceID int64
	}{
		"to a Workspace of others":         {fixtures.InvitationInitechSamAdminToken, fixtures.InitechID},
		"to a higher Role in one of Sam's": {fixtures.InvitationGlobexSamAdminToken, fixtures.GlobexID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			sam := env.SiteWithToken(t, env.SiteToken(t, fixtures.SecondFactorSamEmail, func(c *apiauth.SessionClaims) {
				c.Method = sessions.MethodSecondFactor
			}))

			err := sam.SitePublicInvitationsAccept(t.Context(), &siteapi.SiteAcceptInvitationInput{}, siteapi.SitePublicInvitationsAcceptParams{Token: invitation.token})

			require.NoError(t, err)
			roles := signinRolesIn(t, env, fixtures.SecondFactorSamID, invitation.workspaceID)
			assert.Equal(t, []string{"admin"}, roles)
		})
	}
}
