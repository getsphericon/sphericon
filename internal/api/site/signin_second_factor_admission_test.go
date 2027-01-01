package site_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/membership"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// samTrustedIdentity is samIdentity with the address the provider vouches for, which a flow that
// began from an Invitation compares with the invited one.
var samTrustedIdentity = testhelper.SigninIdentity{Subject: fixtures.SamGoogleIdentitySubject, Email: fixtures.SecondFactorSamEmail, EmailVerified: true, HostedDomain: "globex.test"}

// pageAfterSecondStep is the page the callback's redirect says the second step goes on to.
func pageAfterSecondStep(t *testing.T, resp testhelper.Reply) string {
	t.Helper()
	u, err := url.Parse(resp.Header.Get("Location"))
	require.NoError(t, err)
	return u.Query().Get("redirect")
}

// finishSecondStep gives Sam's Recovery code to the challenge of resp and returns the actor of the
// session it starts.
func finishSecondStep(t *testing.T, env *testhelper.TestEnv, resp testhelper.Reply) *siteapi.Client {
	t.Helper()
	rec := secondStepStatus(t, env, challengeOf(t, resp), fixtures.SecondFactorSamRecoveryCode)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	cookie := sessionCookie(rec.Result())
	require.NotNil(t, cookie)
	return env.SiteWithToken(t, cookie.Value)
}

// samRoles are the Roles Sam holds in the Workspace, none when Sam is no member.
func samRoles(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	rows, err := env.Unscoped.Membership.Query().
		Where(membership.UserID(fixtures.SecondFactorSamID), membership.WorkspaceID(workspaceID)).
		All(t.Context())
	require.NoError(t, err)
	roles := make([]string, 0, len(rows))
	for _, m := range rows {
		roles = append(roles, string(m.Role))
	}
	return roles
}

func TestSigninWithASecondFactorAnInvitationIsAcceptedOnlyAfterTheSecondStep(t *testing.T) {
	env, fake := signinEnv(t)
	token := fixtures.InvitationInitechSamAdminToken

	resp := signInToAcceptHolding(t, fake, env.NewRedirectBrowser(t), samTrustedIdentity, token)

	challengeOf(t, resp)
	page := pageAfterSecondStep(t, resp)
	assert.Equal(t, pagelinks.InvitationsToken(token).String(), page)
	before := samRoles(t, env, fixtures.InitechID)
	assert.Empty(t, before, "no Membership before the second step")
	pending := pendingInvitationIDs(t, env, fixtures.SecondFactorSamEmail)
	assert.Contains(t, pending, int64(fixtures.InvitationInitechSamAdminID))

	sam := finishSecondStep(t, env, resp)
	err := acceptInvitation(t, sam, token, &siteapi.SiteAcceptInvitationInput{})

	require.NoError(t, err)
	after := samRoles(t, env, fixtures.InitechID)
	assert.Equal(t, []string{"admin"}, after)
}

func TestSigninWithASecondFactorAnInvitationRaisesAMemberOnlyAfterTheSecondStep(t *testing.T) {
	env, fake := signinEnv(t)
	token := fixtures.InvitationGlobexSamAdminToken

	resp := signInToAcceptHolding(t, fake, env.NewRedirectBrowser(t), samTrustedIdentity, token)

	before := samRoles(t, env, fixtures.GlobexID)
	assert.Equal(t, []string{"member"}, before, "no Role is raised before the second step")
	pending := pendingInvitationIDs(t, env, fixtures.SecondFactorSamEmail)
	assert.Contains(t, pending, int64(fixtures.InvitationGlobexSamAdminID))

	sam := finishSecondStep(t, env, resp)
	err := acceptInvitation(t, sam, token, &siteapi.SiteAcceptInvitationInput{})

	require.NoError(t, err)
	after := samRoles(t, env, fixtures.GlobexID)
	assert.Equal(t, []string{"admin"}, after)
}

func TestSigninWithASecondFactorAJoinLinkJoinsOnlyAfterTheSecondStep(t *testing.T) {
	env, fake := signinEnv(t)
	token := fixtures.JoinLinkAcmeToken

	resp := signInFromJoinLink(t, fake, env.NewRedirectBrowser(t), samIdentity, token)

	challengeOf(t, resp)
	page := pageAfterSecondStep(t, resp)
	assert.Equal(t, pagelinks.JoinToken(token).String(), page)
	before := samRoles(t, env, fixtures.AcmeID)
	assert.Empty(t, before, "no Membership before the second step")

	sam := finishSecondStep(t, env, resp)
	_, err := sam.SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: token})

	require.NoError(t, err)
	after := samRoles(t, env, fixtures.AcmeID)
	assert.Equal(t, []string{"member"}, after)
}

func TestSigninAnInvitationForAnotherAccountIsRefusedBeforeItsSecondFactorIsAsked(t *testing.T) {
	env, fake := signinEnv(t)
	oscars := samTrustedIdentity
	oscars.Email = fixtures.OutsiderOscarEmail
	oscars.HostedDomain = "nowhere.test"

	resp := signInToAcceptHolding(t, fake, env.NewRedirectBrowser(t), oscars, fixtures.InvitationAcmeOscarToken)

	reason := refusalCode(t, resp, pagelinks.InvitationsToken(fixtures.InvitationAcmeOscarToken).String())
	assert.Equal(t, signinreason.InvitationEmailMismatch, reason)
}
