package site_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/invitation"
	"github.com/getsphericon/sphericon/ent/membership"
	entuser "github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// inviteAdminToAcme invites email to Acme as an Admin and returns the raw link token.
func inviteAdminToAcme(t *testing.T, env *testhelper.TestEnv, email string) string {
	t.Helper()
	// test writes: the invitation is the operation under test: every caller asserts that an address of any case or form accepts it
	res, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{siteapi.SiteInvitationAddress(email)}, Role: siteapi.SiteInvitableRoleAdmin},
		siteapi.SiteInvitationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	created := res.Invitations[0]
	return created.InviteUrl[strings.LastIndex(created.InviteUrl, "/")+1:]
}

// signInToAcceptHolding is the round trip of a person who follows an Invitation link and chooses the
// provider (`start` carries the link's token), answered by the callback itself: for a new person of
// the fixture Instance the redirect to the pending sign-up.
func signInToAcceptHolding(t *testing.T, fake *testhelper.FakeSignin, b *testhelper.RedirectBrowser, who testhelper.SigninIdentity, token string) testhelper.Reply {
	t.Helper()
	resp := b.Get(t, signinStartPath+"?"+url.Values{"invitation": {token}}.Encode())
	require.Equal(t, http.StatusFound, resp.StatusCode)
	return b.Get(t, fake.Authorize(t, resp.Header.Get("Location"), who))
}

// signInToAccept is signInToAcceptHolding for a person who answers the pending sign-up.
func signInToAccept(t *testing.T, fake *testhelper.FakeSignin, b *testhelper.RedirectBrowser, who testhelper.SigninIdentity, token string) testhelper.Reply {
	t.Helper()
	return b.AnswerPending(t, signInToAcceptHolding(t, fake, b, who, token))
}

// acmeRoleOf is the role email holds in Acme; the test fails when the User or the Membership is missing.
func acmeRoleOf(t *testing.T, env *testhelper.TestEnv, email string) string {
	t.Helper()
	u, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(email))).Only(t.Context())
	require.NoError(t, err)
	m, err := env.Unscoped.Membership.Query().Where(membership.UserID(u.ID), membership.WorkspaceID(fixtures.AcmeID)).Only(t.Context())
	require.NoError(t, err)
	return string(m.Role)
}

// pendingInvitationIDs are the ids of the Invitations of email that are not accepted yet.
func pendingInvitationIDs(t *testing.T, env *testhelper.TestEnv, email string) []int64 {
	t.Helper()
	ids, err := env.Unscoped.Invitation.Query().Where(invitation.Email(emailaddress.Address(email)), invitation.AcceptedAtIsNil()).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

func TestSigninAnInvitationIsAcceptedWithTheMatchingProviderEmailWithTheInvitedRole(t *testing.T) {
	env, fake := signinEnv(t)
	token := fixtures.InvitationAcmeNinaToken
	b := env.NewRedirectBrowser(t)

	resp := signInToAccept(t, fake, b, newcomer, token)

	assert.Equal(t, "/", resp.Header.Get("Location"))
	status := meStatus(t, b)
	assert.Equal(t, http.StatusOK, status)
	role := acmeRoleOf(t, env, newcomer.Email)
	assert.Equal(t, "admin", role, "the Membership has the invited Role")
	pending := pendingInvitationIDs(t, env, newcomer.Email)
	assert.Empty(t, pending, "the Invitation is accepted")
	u, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(newcomer.Email))).Only(t.Context())
	require.NoError(t, err)
	joined, err := u.QueryMemberships().QueryWorkspace().Select(workspace.FieldName).Strings(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{fixtures.AcmeName, users.FirstWorkspaceName}, joined, "the invited Workspace comes beside the first Workspace every new User gets")
}

func TestSigninAnInvitationMatchesTheAddressWhateverItsCase(t *testing.T) {
	env, fake := signinEnv(t)
	token := inviteAdminToAcme(t, env, "Nina@Gmail.com")

	resp := signInToAccept(t, fake, env.NewRedirectBrowser(t), newcomer, token)

	assert.Equal(t, "/", resp.Header.Get("Location"))
	role := acmeRoleOf(t, env, newcomer.Email)
	assert.Equal(t, "admin", role)
}

func TestSigninAnInvitationOfAVerifiedUserIsAcceptedThroughTheirProvider(t *testing.T) {
	env, fake := signinEnv(t)
	token := fixtures.InvitationAcmeOscarToken
	oscar := testhelper.SigninIdentity{Subject: "google-subject-of-oscar", Email: fixtures.OutsiderOscarEmail, EmailVerified: true, HostedDomain: "nowhere.test"}
	b := env.NewRedirectBrowser(t)

	resp := signInToAccept(t, fake, b, oscar, token)

	assert.Equal(t, "/", resp.Header.Get("Location"))
	status := meStatus(t, b)
	assert.Equal(t, http.StatusOK, status)
	role := acmeRoleOf(t, env, fixtures.OutsiderOscarEmail)
	assert.Equal(t, "admin", role)
}

func TestSigninAnInvitationForAnotherAddressIsRefusedAndCreatesNothing(t *testing.T) {
	env, fake := signinEnv(t)
	token := fixtures.InvitationAcmeElsewhereToken
	b := env.NewRedirectBrowser(t)

	resp := signInToAccept(t, fake, b, newcomer, token)

	require.Equal(t, http.StatusFound, resp.StatusCode)
	u, err := url.Parse(resp.Header.Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, "/invitations/"+token, u.Path, "the person lands back on the Invitation")
	assert.Equal(t, string(signinreason.InvitationEmailMismatch), u.Query().Get("error"))
	status := meStatus(t, b)
	assert.NotEqual(t, http.StatusOK, status, "no session")
	newcomers := userIDsWithEmail(t, env, newcomer.Email)
	assert.Empty(t, newcomers, "no User is created")
	invitees := userIDsWithEmail(t, env, fixtures.InvitationAcmeElsewhereEmail)
	assert.Empty(t, invitees)
	pending := pendingInvitationIDs(t, env, fixtures.InvitationAcmeElsewhereEmail)
	assert.Equal(t, []int64{fixtures.InvitationAcmeElsewhereID}, pending, "the Invitation stays pending")
}

func TestSigninAnInvitationIsRefusedForALinkedIdentityOfAnotherAccount(t *testing.T) {
	env, fake := signinEnv(t)
	token := fixtures.InvitationAcmeOscarToken
	mary := testhelper.SigninIdentity{Subject: fixtures.MaryGoogleIdentitySubject, Email: fixtures.OutsiderOscarEmail, EmailVerified: true, HostedDomain: "nowhere.test"}
	b := env.NewRedirectBrowser(t)

	resp := signInToAccept(t, fake, b, mary, token)

	require.Equal(t, http.StatusFound, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Location"), "error="+string(signinreason.InvitationEmailMismatch))
	status := meStatus(t, b)
	assert.NotEqual(t, http.StatusOK, status, "Mary's account is not Oscar's")
	joined, err := env.Unscoped.Membership.Query().Where(membership.UserID(fixtures.OutsiderOscarID), membership.WorkspaceID(fixtures.AcmeID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, joined, "Oscar did not join Acme")
	pending := pendingInvitationIDs(t, env, fixtures.OutsiderOscarEmail)
	assert.Equal(t, []int64{fixtures.InvitationAcmeOscarID}, pending)
}

func TestSigninAnUnprovenEmailCannotAcceptAnInvitation(t *testing.T) {
	env, fake := signinEnv(t)
	token := fixtures.InvitationAcmeNinaToken
	unverified := newcomer
	unverified.EmailVerified = false

	resp := signInToAccept(t, fake, env.NewRedirectBrowser(t), unverified, token)

	assert.Contains(t, resp.Header.Get("Location"), "error=email_unverified")
	newcomers := userIDsWithEmail(t, env, newcomer.Email)
	assert.Empty(t, newcomers)
	pending := pendingInvitationIDs(t, env, newcomer.Email)
	assert.Equal(t, []int64{fixtures.InvitationAcmeNinaID}, pending)
}

func TestSigninAnInvitationThatIsNotPendingIsRefusedAndCreatesNothing(t *testing.T) {
	env, fake := signinEnv(t)
	b := env.NewRedirectBrowser(t)

	resp := signInToAccept(t, fake, b, newcomer, "not-a-token")

	require.Equal(t, http.StatusFound, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Location"), "error=invitation_invalid")
	newcomers := userIDsWithEmail(t, env, newcomer.Email)
	assert.Empty(t, newcomers)
}
