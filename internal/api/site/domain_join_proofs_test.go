package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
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
	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionMembershipDomainJoin)
	targets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(joiner.ID)}, targets)
	assert.Equal(t, "system", string(got[0].Actor.Kind))
}

func requireNotInAcme(t *testing.T, env *testhelper.TestEnv, email string) {
	t.Helper()
	members := acmeMembers(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.Empty(t, acmeMembersNamed(members, email))
}

func TestAProviderSigninThatCreatesAUserJoinsTheWorkspaceOfTheAddressDomain(t *testing.T) {
	env, fake := githubEnv(t)
	enableAcmeJoin(t, env)

	signInWithGitHubByMail(t, env, fake, env.NewRedirectBrowser(t), colleague)

	requireDomainJoined(t, env, colleague.Email)
}

func TestAProviderSigninOfAKnownIdentityJoinsNobodyAgain(t *testing.T) {
	env, fake := githubEnv(t)
	signInWithGitHub(t, fake, env.NewRedirectBrowser(t), colleague)
	enableAcmeJoin(t, env)

	signInWithGitHub(t, fake, env.NewRedirectBrowser(t), colleague)

	requireNotInAcme(t, env, colleague.Email)
}

// ADR 0237: with sign-up open the Mode does not stop a new User from joining by domain.
func TestAProviderSigninThatCreatesAUserOnASelfHostedInstanceJoinsTheWorkspaceOfTheAddressDomain(t *testing.T) {
	env, fake := githubEnv(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen())
	enableAcmeJoin(t, env)

	signInWithGitHubByMail(t, env, fake, env.NewRedirectBrowser(t), colleague)

	requireDomainJoined(t, env, colleague.Email)
}

func TestAProviderLinkOfAnAddressNeverProvenJoinsTheUser(t *testing.T) {
	env, fake := githubEnv(t, testhelper.WithConfig(verificationOff))
	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Colleague", Email: siteapi.EmailAddress(colleague.Email), Password: siteapi.NewOptString(joinerPassword),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)
	enableAcmeJoin(t, env)

	signInWithGitHubByMail(t, env, fake, env.NewRedirectBrowser(t), colleague)

	requireDomainJoined(t, env, colleague.Email)
}

func TestAProviderLinkOfAnAlreadyProvenAddressJoinsNobody(t *testing.T) {
	env, fake := githubEnv(t)
	signUpAndVerify(t, env, "Colleague", colleague.Email, joinerPassword)
	enableAcmeJoin(t, env)

	signInWithGitHubByMail(t, env, fake, env.NewRedirectBrowser(t), colleague)

	requireNotInAcme(t, env, colleague.Email)
}

func TestAProviderTakeOverOfAPendingSignUpJoinsTheUser(t *testing.T) {
	env, fake := githubEnv(t)
	signUpPending(t, env, "Squatter", colleague.Email, joinerPassword)
	enableAcmeJoin(t, env)

	signInWithGitHubByMail(t, env, fake, env.NewRedirectBrowser(t), colleague)

	requireDomainJoined(t, env, colleague.Email)
}

// changeEmail runs the whole confirmed email change of the person's session.
func changeEmail(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client, to string) {
	t.Helper()
	// test writes: the email change and its confirmation are the proof under test: every caller asserts whether the confirmed address joins the domain Workspace
	err := c.SiteUserEmailChangesCreate(t.Context(), &siteapi.SiteEmailChangeInput{NewEmail: siteapi.EmailAddress(to), CurrentPassword: joinerPassword})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	// test writes: the email change and its confirmation are the proof under test: every caller asserts whether the confirmed address joins the domain Workspace
	_, err = env.SiteAnonymous(t).SiteAuthEmailChangeConfirmationsCreate(t.Context(),
		&siteapi.SiteConfirmEmailChangeInput{Token: tokenFromEmail(t, body)}, siteapi.SiteAuthEmailChangeConfirmationsCreateParams{})
	require.NoError(t, err)
}

func TestAConfirmedEmailChangeToTheDomainJoinsTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)
	person := signUp(t, env, "person@elsewhere.example")

	changeEmail(t, env, person.client, colleague.Email)

	requireDomainJoined(t, env, colleague.Email)
}

func TestAConfirmedEmailChangeBeforeTheSwitchIsOnJoinsNobody(t *testing.T) {
	env := testhelper.Setup(t)
	person := signUp(t, env, "person@elsewhere.example")

	changeEmail(t, env, person.client, colleague.Email)
	enableAcmeJoin(t, env)

	requireNotInAcme(t, env, colleague.Email)
}

// A Deactivation is the Owner's decision (ADR 0318): neither logging in nor confirming another
// address on the domain gives the same User their Membership back. Dana joined Acme by its domain
// and was deactivated (fixtures).
func TestADeactivatedMemberDoesNotRejoinByConfirmingAnotherAddressOnTheDomain(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	deactivated := acmeMembersNamed(acmeMembers(t, owner), fixtures.AcmeDomainJoinerDeactivatedEmail)
	require.Equal(t, []bool{false}, lo.Map(deactivated, func(m siteapi.SiteMembershipResource, _ int) bool { return m.DeactivatedAt.IsNull() }), "Dana is a Deactivated member")

	status := loginStatus(t, env, fixtures.AcmeDomainJoinerDeactivatedEmail, fixtures.AcmeDomainJoinerDeactivatedPassword)
	assert.Equal(t, http.StatusOK, status)

	changeEmail(t, env, env.SiteActor(t, fixtures.AcmeDomainJoinerDeactivatedEmail), "again@acme.com")
	// The one Membership is the old one, still deactivated: the proof made no second.
	members := acmeMembersNamed(acmeMembers(t, owner), "again@acme.com")
	assert.Equal(t, []siteapi.EntityID{deactivated[0].ID}, lo.Map(members, func(m siteapi.SiteMembershipResource, _ int) siteapi.EntityID { return m.ID }))
	assert.Equal(t, []bool{false}, lo.Map(members, func(m siteapi.SiteMembershipResource, _ int) bool { return m.DeactivatedAt.IsNull() }))
}

func acceptAnonymously(t *testing.T, env *testhelper.TestEnv, token string) {
	t.Helper()
	// test writes: accepting the invitation anonymously is the proof under test: every caller asserts which Workspace it joins and the account it creates
	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Colleague"), Password: siteapi.NewOptString(joinerPassword), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: token})
	require.NoError(t, err)
}

// Accepting an Invitation proves no address (ADR 0158): a new address on Acme's Join domain invited
// to Globex joins Globex only, and joins Acme at its first real proof.
func TestAnInvitationToAnotherWorkspaceJoinsTheDomainWorkspaceOnlyAtALaterProof(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)
	token := fixtures.InvitationGlobexColleagueToken

	acceptAnonymously(t, env, token)
	requireNotInAcme(t, env, colleague.Email)
	resetPassword(t, env, colleague.Email)

	requireDomainJoined(t, env, colleague.Email)
}

// The inviter holds the copy link too, so a Globex owner who invites an address on Acme's Join
// domain and accepts the link themselves gets no Membership in Acme (ADR 0158).
func TestAnInviterWhoAcceptsTheirOwnCopyLinkJoinsNoDomainWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)
	created, err := env.SiteActor(t, fixtures.OwnerJaneEmail).SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"someone@acme.com"}, Role: siteapi.SiteInvitableRoleMember},
		siteapi.SiteInvitationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID)})
	require.NoError(t, err)

	acceptAnonymously(t, env, created.Invitations[0].InviteURL[strings.LastIndex(created.Invitations[0].InviteURL, "/")+1:])

	requireNotInAcme(t, env, "someone@acme.com")
	joins := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionMembershipDomainJoin)
	assert.Empty(t, joins)
}

func TestAnInvitationForAnAlreadyProvenAddressTriggersNoDomainJoin(t *testing.T) {
	env := testhelper.Setup(t)
	person := signUp(t, env, colleague.Email)
	enableAcmeJoin(t, env)
	token := fixtures.InvitationGlobexColleagueToken

	err := person.client.SitePublicInvitationsAccept(t.Context(), &siteapi.SiteAcceptInvitationInput{},
		siteapi.SitePublicInvitationsAcceptParams{Token: token})
	require.NoError(t, err)

	requireNotInAcme(t, env, colleague.Email)
}

func TestAnAdminInvitationToTheDomainWorkspaceMakesAnAdminAndNoDomainJoin(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)
	token := fixtures.InvitationAcmeColleagueToken

	acceptAnonymously(t, env, token)

	got := acmeMembersNamed(acmeMembers(t, env.SiteActor(t, fixtures.OwnerJohnEmail)), colleague.Email)
	roles := lo.Map(got, func(m siteapi.SiteMembershipResource, _ int) siteapi.SiteMembershipRole { return m.Role })
	require.Equal(t, []siteapi.SiteMembershipRole{siteapi.SiteMembershipRoleAdmin}, roles, "the domain rule never lowers an explicit Role")
	joins := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionMembershipDomainJoin)
	assert.Empty(t, joins)
}

func TestAnAdminInvitationRaisesADomainJoinedMember(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.InvitationAcmeColleagueToken
	enableAcmeJoin(t, env)
	person := signUp(t, env, colleague.Email)
	requireDomainJoined(t, env, colleague.Email)

	err := person.client.SitePublicInvitationsAccept(t.Context(), &siteapi.SiteAcceptInvitationInput{},
		siteapi.SitePublicInvitationsAcceptParams{Token: token})
	require.NoError(t, err)

	got := acmeMembersNamed(acmeMembers(t, env.SiteActor(t, fixtures.OwnerJohnEmail)), colleague.Email)
	roles := lo.Map(got, func(m siteapi.SiteMembershipResource, _ int) siteapi.SiteMembershipRole { return m.Role })
	require.Equal(t, []siteapi.SiteMembershipRole{siteapi.SiteMembershipRoleAdmin}, roles)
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

func TestAResetLinkThatProvesAnAddressNeverProvenJoinsTheUser(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(verificationOff))
	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Colleague", Email: siteapi.EmailAddress(colleague.Email), Password: siteapi.NewOptString(joinerPassword),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)
	enableAcmeJoin(t, env)

	resetPassword(t, env, colleague.Email)

	requireDomainJoined(t, env, colleague.Email)
}

func TestAResetLinkOfAnAlreadyProvenAddressJoinsNobody(t *testing.T) {
	env := testhelper.Setup(t)
	signUpAndVerify(t, env, "Colleague", colleague.Email, joinerPassword)
	enableAcmeJoin(t, env)

	resetPassword(t, env, colleague.Email)

	requireNotInAcme(t, env, colleague.Email)
}
