package site_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/membership"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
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
		siteapi.SiteInvitationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	created := res.Invitations[0]
	return created.InviteURL[strings.LastIndex(created.InviteURL, "/")+1:]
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

// signinFromInvitation is a flow begun on the page of the Invitation with token.
func signinFromInvitation(token string) func(*signinprovider.Flow) {
	return func(f *signinprovider.Flow) { f.Invitation = token }
}

// oscarWithGoogle is the Google account with Oscar's address, not linked to him yet.
var oscarWithGoogle = testhelper.SigninIdentity{Subject: "google-subject-of-oscar", Email: fixtures.OutsiderOscarEmail, EmailVerified: true, HostedDomain: "nowhere.test"}

// The Invitation waits with the pending sign-up, whose answers accept it
// (TestSubmittingTheAnswersAcceptsTheInvitationTheSignInBeganFrom). The address matches in any case.
func TestSigninAnInvitationOfANewPersonWaitsForTheItems(t *testing.T) {
	for name, email := range map[string]string{"the invited address": newcomer.Email, "the same in another case": "Nina@Gmail.com"} {
		t.Run(name, func(t *testing.T) {
			env, fake := signinEnv(t)
			who := newcomer
			who.Email = email
			params := signinReturn(t, env, fake, "google", who, signinFromInvitation(fixtures.InvitationAcmeNinaToken))

			held, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			landing := signinLandingOf(t, held.Location)
			assert.Equal(t, signinPendingPage, landing.Path)
			pending, err := signinLinks(env).PendingSignup(t.Context(), landing.Query.Get("token"))
			require.NoError(t, err)
			require.NotNil(t, pending.InvitationID)
			assert.Equal(t, int64(fixtures.InvitationAcmeNinaID), *pending.InvitationID)
			invited := signinPendingInvitations(t, env, newcomer.Email)
			assert.Equal(t, []int64{fixtures.InvitationAcmeNinaID}, invited, "nothing is accepted before the answers")
		})
	}
}

func TestSigninAnInvitationOfAVerifiedUserIsAcceptedThroughTheirProvider(t *testing.T) {
	env, fake := signinEnv(t)
	params := signinReturn(t, env, fake, "google", oscarWithGoogle, signinFromInvitation(fixtures.InvitationAcmeOscarToken))

	landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "/", landed.Location)
	session := signinSessionOf(t, env, landed.SetCookie.Value)
	assert.Equal(t, int64(fixtures.OutsiderOscarID), session.UserID)
	assert.Equal(t, sessions.MethodProvider, session.Method)
	roles := signinRolesIn(t, env, fixtures.OutsiderOscarID, fixtures.AcmeID)
	assert.Equal(t, []string{"admin"}, roles)
	invited := signinPendingInvitations(t, env, fixtures.OutsiderOscarEmail)
	assert.Empty(t, invited)
}

// The person lands back on the Invitation, which stays pending: no session, User or Membership.
func TestSigninAnInvitationIsRefusedToWhoeverItIsNotFor(t *testing.T) {
	unproven := newcomer
	unproven.EmailVerified = false
	samsForOscar := testhelper.SigninIdentity{Subject: fixtures.SamGoogleIdentitySubject, Email: fixtures.OutsiderOscarEmail, EmailVerified: true, HostedDomain: "nowhere.test"}
	marysForOscar := samsForOscar
	marysForOscar.Subject = fixtures.MaryGoogleIdentitySubject
	for name, signin := range map[string]struct {
		who            testhelper.SigninIdentity
		token, invited string
		reason         signinreason.Reason
		pending        []int64
	}{
		"another address": {
			newcomer, fixtures.InvitationAcmeElsewhereToken, fixtures.InvitationAcmeElsewhereEmail,
			signinreason.InvitationEmailMismatch, []int64{fixtures.InvitationAcmeElsewhereID},
		},
		"the Linked identity of another account": {
			marysForOscar, fixtures.InvitationAcmeOscarToken, fixtures.OutsiderOscarEmail,
			signinreason.InvitationEmailMismatch, []int64{fixtures.InvitationAcmeOscarID},
		},
		"another account, before its Second factor is asked": {
			samsForOscar, fixtures.InvitationAcmeOscarToken, fixtures.OutsiderOscarEmail,
			signinreason.InvitationEmailMismatch, []int64{fixtures.InvitationAcmeOscarID},
		},
		"the address, not proven": {
			unproven, fixtures.InvitationAcmeNinaToken, newcomer.Email,
			signinreason.EmailUnverified, []int64{fixtures.InvitationAcmeNinaID},
		},
		"no such Invitation": {newcomer, "not-a-token", "nobody@example.com", signinreason.InvitationInvalid, nil},
	} {
		t.Run(name, func(t *testing.T) {
			env, fake := signinEnv(t)
			params := signinReturn(t, env, fake, "google", signin.who, signinFromInvitation(signin.token))

			refused, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			landing := signinLandingOf(t, refused.Location)
			assert.Equal(t, signinRefusedOn(pagelinks.InvitationsToken(signin.token).String(), signin.reason), landing)
			assertSigninNoSession(t, refused.SetCookie)
			pending := signinPendingInvitations(t, env, signin.invited)
			assert.Equal(t, signin.pending, pending)
			made, err := env.DB.User.Query().Where(entuser.EmailIn(emailaddress.Address(newcomer.Email), fixtures.InvitationAcmeElsewhereEmail)).IDs(t.Context())
			require.NoError(t, err)
			assert.Empty(t, made)
			joined := signinRolesIn(t, env, fixtures.OutsiderOscarID, fixtures.AcmeID)
			assert.Empty(t, joined)
		})
	}
}
