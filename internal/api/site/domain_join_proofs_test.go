package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
)

// colleague is a person whose provider vouches for an address on Acme's verified Join domain.
var colleague = testhelper.SigninIdentity{Subject: "771204", Login: "colleague", Email: "colleague@acme.com", EmailVerified: true, Name: "Colleague"}

func verificationOff(c *config.Config) { c.RequireEmailVerification = false }

// requireDomainJoined asserts that email is a `member` of Acme with source `domain` and that
// the one `membership.domain_join` entry has the system as its actor.
func requireDomainJoined(t *testing.T, env *testhelper.TestEnv, email string) {
	t.Helper()
	members := acmeMembers(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	joined := membershipFacts(acmeMembersNamed(members, email))
	require.Equal(t, []memberFacts{domainJoiner(email)}, joined, "%s is a member of Acme", email)
	joiner := userByEmail(t, env, email)
	got := env.AuditEntries(t, fixtures.AcmeID, auditaction.MembershipDomainJoin)
	targets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(joiner.ID)}, targets)
	assert.Equal(t, "system", got[0].Actor.Kind)
}

// The address a Sign-in provider vouches for joins a User who never proved it before: one the sign-in
// creates, also on a self-hosted Instance (ADR 0237: with sign-up open the Mode does not stop a new
// User from joining by domain), one whose account it links, and one whose pending Sign-up it takes over.
// Who proved the address before the sign-in is not added.
func TestAProviderSigninJoinsWhoProvesTheirAddressByIt(t *testing.T) {
	selfHosted := []testhelper.Option{testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen()}
	for name, tc := range map[string]struct {
		opts   []testhelper.Option
		email  string
		places []joinedPlace
	}{
		"a new User":                          {nil, "octo@joinder.test", byDomain(fixtures.JoinderID)},
		"a new User of a self-hosted server":  {selfHosted, "octo@joinder.test", byDomain(fixtures.JoinderID)},
		"a User with an address never proven": {nil, fixtures.JoinderUnprovenEmail, byDomain(fixtures.JoinderID)},
		"a pending Sign-up":                   {nil, fixtures.NewcomerEmail, byDomain(fixtures.JoinderID)},
		"a User with a proven address":        {nil, fixtures.JoinderSettledEmail, []joinedPlace{}},
	} {
		t.Run(name, func(t *testing.T) {
			env, fake := githubEnv(t, tc.opts...)
			browser := env.NewRedirectBrowser(t)
			octo := testhelper.SigninIdentity{Subject: "3902199", Login: "octo", Email: tc.email, EmailVerified: true, Name: "Octo"}

			// test writes: one sign-in is a round trip through GitHub and a mailed link in one browser, whose steps no row holds: the whole of it is the proof under test
			signInWithGitHubByMail(t, env, fake, browser, octo)

			user := userByEmail(t, env, tc.email)
			places := joinedPlaces(t, env, user.ID)
			assert.Equal(t, tc.places, places)
		})
	}
}

// A User whose GitHub identity is linked already proves nothing new by signing in with it.
func TestAProviderSigninOfAKnownIdentityJoinsNobody(t *testing.T) {
	env, fake := githubEnv(t)
	browser := env.NewRedirectBrowser(t)
	pru := testhelper.SigninIdentity{Subject: fixtures.JoinderProvenGithubSubject, Login: "pru", Email: fixtures.JoinderProvenEmail, EmailVerified: true, Name: fixtures.JoinderProvenName}

	// test writes: one sign-in is a round trip through GitHub in one browser, whose state no row holds: the whole of it is under test
	signedIn := signInWithGitHub(t, fake, browser, pru)

	assert.Equal(t, http.StatusFound, signedIn.StatusCode)
	places := joinedPlaces(t, env, fixtures.JoinderProvenID)
	assert.Empty(t, places)
}

// joinEmailChangeToken is the token of the link mailed to newEmail for the User's change to it. The link
// is signed, so no row holds it.
func joinEmailChangeToken(t *testing.T, env *testhelper.TestEnv, userID int64, newEmail string) string {
	t.Helper()
	user := env.User(t, userID)
	token, err := testhelper.Module[*users.Links](env).EmailChangeLink(user, newEmail)
	require.NoError(t, err)
	return token
}

// A confirmed change to an address on the domain joins the User. A Deactivation is the Owner's
// decision (ADR 0318): confirming another address on the domain gives Dee, who joined Joinder by its
// domain and was deactivated (fixtures), no Membership back.
func TestAConfirmedEmailChangeToTheDomainJoinsTheUser(t *testing.T) {
	for name, tc := range map[string]struct {
		userID   int64
		newEmail string
		places   []joinedPlace
	}{
		"a User of no Workspace":         {fixtures.JoinMoverID, "mo@joinder.test", byDomain(fixtures.JoinderID)},
		"a domain with domain join off":  {fixtures.JoinMoverID, "mo@joinoff.test", []joinedPlace{}},
		"a member the owner deactivated": {fixtures.JoinderDeactivatedID, "again@joinder.test", []joinedPlace{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			browser := env.SiteAnonymous(t)
			form := &siteapi.SiteConfirmEmailChangeInput{Token: joinEmailChangeToken(t, env, tc.userID, tc.newEmail)}

			_, err := browser.SiteAuthEmailChangeConfirmationsCreate(t.Context(), form, siteapi.SiteAuthEmailChangeConfirmationsCreateParams{})

			require.NoError(t, err)
			user := env.User(t, tc.userID)
			assert.Equal(t, tc.newEmail, string(user.Email))
			places := joinedPlaces(t, env, tc.userID)
			assert.Equal(t, tc.places, places)
		})
	}
}

// Logging in proves no address: a member the owner deactivated stays so.
func TestADeactivatedMemberDoesNotRejoinByLoggingIn(t *testing.T) {
	env := testhelper.Setup(t)

	status := loginStatus(t, env, fixtures.JoinderDeactivatedEmail, fixtures.JoinderDeactivatedPassword)

	assert.Equal(t, http.StatusOK, status)
	places := joinedPlaces(t, env, fixtures.JoinderDeactivatedID)
	assert.Empty(t, places)
}

func acceptAnonymously(t *testing.T, env *testhelper.TestEnv, token string) {
	t.Helper()
	// test writes: accepting the invitation anonymously is the proof under test: every caller asserts which Workspace it joins and the account it creates
	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Colleague"), Password: siteapi.NewOptString(joinerPassword), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: token})
	require.NoError(t, err)
}

// Accepting an Invitation proves no address (ADR 0158): the inviter holds the copy link too, and could
// invite an address on another Workspace's Join domain and accept the link themselves. A new address on
// Joinder's domain invited to JoinOff joins JoinOff only; Joinder admits it at its first real proof
// (TestAResetLinkJoinsWhoProvesTheirAddressByIt).
func TestAnInvitationToAnotherWorkspaceDoesNotJoinTheDomainWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	browser := env.SiteAnonymous(t)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationJoinOffNewcomerToken}
	form := fakeJoinAcceptForm(gofakeit.New(1))

	err := browser.SitePublicInvitationsAccept(t.Context(), form, params)

	require.NoError(t, err)
	user := userByEmail(t, env, fixtures.InvitationJoinOffNewcomerEmail)
	places := joinedPlaces(t, env, user.ID)
	assert.Equal(t, []joinedPlace{{fixtures.JoinOffID, memberrole.Member, membershipsource.Invitation}}, places)
	joins := env.AuditEntries(t, fixtures.JoinderID, auditaction.MembershipDomainJoin)
	assert.Empty(t, joins)
}

func TestAnInvitationForAnAlreadyProvenAddressTriggersNoDomainJoin(t *testing.T) {
	env := testhelper.Setup(t)
	pru := env.SiteActor(t, fixtures.JoinderProvenEmail)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationJoinOffProvenToken}

	err := pru.SitePublicInvitationsAccept(t.Context(), &siteapi.SiteAcceptInvitationInput{}, params)

	require.NoError(t, err)
	places := joinedPlaces(t, env, fixtures.JoinderProvenID)
	assert.Equal(t, []joinedPlace{{fixtures.JoinOffID, memberrole.Member, membershipsource.Invitation}}, places)
}

// The domain rule never lowers an explicit Role: an admin Invitation to the domain's own Workspace
// makes an admin and no domain join.
func TestAnAdminInvitationToTheDomainWorkspaceMakesAnAdminAndNoDomainJoin(t *testing.T) {
	env := testhelper.Setup(t)
	browser := env.SiteAnonymous(t)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationJoinderNewAdminToken}
	form := fakeJoinAcceptForm(gofakeit.New(1))

	err := browser.SitePublicInvitationsAccept(t.Context(), form, params)

	require.NoError(t, err)
	user := userByEmail(t, env, fixtures.InvitationJoinderNewAdminEmail)
	places := joinedPlaces(t, env, user.ID)
	assert.Equal(t, []joinedPlace{{fixtures.JoinderID, memberrole.Admin, membershipsource.Invitation}}, places)
	joins := env.AuditEntries(t, fixtures.JoinderID, auditaction.MembershipDomainJoin)
	assert.Empty(t, joins)
}

func TestAnAdminInvitationRaisesADomainJoinedMember(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.JoinderMemberEmail)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationJoinderRaiseToken}

	err := mel.SitePublicInvitationsAccept(t.Context(), &siteapi.SiteAcceptInvitationInput{}, params)

	require.NoError(t, err)
	places := joinedPlaces(t, env, fixtures.JoinderMemberID)
	assert.Equal(t, []joinedPlace{{fixtures.JoinderID, memberrole.Admin, membershipsource.Domain}}, places)
}

func resetPassword(t *testing.T, env *testhelper.TestEnv, email string) {
	t.Helper()
	c := env.SiteAnonymous(t)
	// test writes: the password reset is the proof under test: every caller asserts whether the proven address joins and what the reset keeps of the account
	err := c.SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: siteapi.EmailAddress(email)})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	// test writes: the password reset is the proof under test: every caller asserts whether the proven address joins and what the reset keeps of the account
	err = c.SiteAuthPasswordUpdate(t.Context(), &siteapi.SiteResetPasswordInput{Token: tokenFromEmail(t, body), Password: "brandnewpass1", SignupItems: testhelper.RequiredSignupAnswers()}, siteapi.SiteAuthPasswordUpdateParams{})
	require.NoError(t, err)
}

// A followed reset link proves the address: it joins a User who never proved it, and nobody who did.
func TestAResetLinkJoinsWhoProvesTheirAddressByIt(t *testing.T) {
	for name, tc := range map[string]struct {
		userID int64
		places []joinedPlace
	}{
		"an address never proven": {fixtures.JoinderUnprovenID, byDomain(fixtures.JoinderID)},
		"a proven address":        {fixtures.JoinderProvenID, []joinedPlace{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			browser := env.SiteAnonymous(t)
			user := env.User(t, tc.userID)
			token, err := testhelper.Module[*users.Links](env).PasswordResetLink(user)
			require.NoError(t, err)
			form := &siteapi.SiteResetPasswordInput{Token: token, Password: gofakeit.New(1).Password(true, true, true, false, false, 16)}

			err = browser.SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

			require.NoError(t, err)
			places := joinedPlaces(t, env, tc.userID)
			assert.Equal(t, tc.places, places)
		})
	}
}
