package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	entuser "github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/useridentity"
	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

const (
	patEmail    = "pat@gmail.com"
	patPassword = "pat-password-1"
)

// patWithGoogle is Pat's Google account: the address Pat signed up with, vouched for by Google.
var patWithGoogle = testhelper.SigninIdentity{Subject: "google-subject-of-pat", Email: patEmail, EmailVerified: true, Name: "Pat at Google"}

// johnWithGoogle is a Google account of a hosted domain whose address is OwnerJohn's: an address
// the fixtures hold as Verified but never proved (no email_proven_at).
var johnWithGoogle = testhelper.SigninIdentity{
	Subject: "google-subject-of-a-john", Email: fixtures.OwnerJohnEmail, EmailVerified: true, HostedDomain: "getsphericon.com", Name: "John",
}

func identitiesOf(t *testing.T, env *testhelper.TestEnv, u *ent.User) []*ent.UserIdentity {
	t.Helper()
	identities, err := env.DB.UserIdentity.Query().Where(useridentity.UserID(u.ID)).All(t.Context())
	require.NoError(t, err)
	return identities
}

func userIDsWithEmail(t *testing.T, env *testhelper.TestEnv, email string) []int64 {
	t.Helper()
	ids, err := env.DB.User.Query().Where(entuser.EmailEqualFold(emailaddress.Address(email))).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// notMeLink is the token of the "this was not me" link in the newest system mail.
func notMeLink(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	subject, body := lastSystemEmail(t, env)
	require.Contains(t, subject, "provider was linked")
	require.Contains(t, body, "/sign-in-not-me?token=")
	return tokenFromEmail(t, body)
}

func TestSigninAProvenUserIsLinkedSilentlyAndKeepsThePassword(t *testing.T) {
	env, fake := signinEnv(t)
	signUpAndVerify(t, env, "Pat", patEmail, patPassword)
	pat := userByEmail(t, env, patEmail)
	patSession := sessionCookie(postLogin(t, env, patEmail, patPassword).Result())
	require.NotNil(t, patSession)
	b := env.NewRedirectBrowser(t)

	resp := signInWith(t, fake, b, patWithGoogle, "")

	assert.Equal(t, "/", resp.Header.Get("Location"))
	status := meStatus(t, b)
	assert.Equal(t, http.StatusOK, status, "the person is in")
	accounts := userIDsWithEmail(t, env, patEmail)
	assert.Equal(t, []int64{pat.ID}, accounts, "no duplicate account")
	identities := identitiesOf(t, env, pat)
	subjects := lo.Map(identities, func(i *ent.UserIdentity, _ int) string { return i.Subject })
	assert.Equal(t, []string{patWithGoogle.Subject}, subjects)
	login := loginStatus(t, env, patEmail, patPassword)
	assert.Equal(t, http.StatusOK, login, "the password still works")
	after := userByEmail(t, env, patEmail)
	assert.Equal(t, pat.SessionEpoch+1, after.SessionEpoch, "a link ends the other sessions")
	rec := sendWithSession(t, env, http.MethodGet, "/site/me", patSession.Value, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code, "Pat's earlier session ended")
	assert.Equal(t, "Pat", after.Name, "the account keeps its own name")
}

func TestSigninLinkingNoticesTheOwnerByMail(t *testing.T) {
	env, fake := signinEnv(t)
	signUpAndVerify(t, env, "Pat", patEmail, patPassword)
	previous := noticeHeaders(env.SystemMail.Messages())

	signInWith(t, fake, env.NewRedirectBrowser(t), patWithGoogle, "")

	messages := env.SystemMail.Messages()
	headers := noticeHeaders(messages)
	require.Equal(t, append(previous, noticeHeader{patEmail, "A sign-in provider was linked to your Sphericon account"}), headers)
	notice := messages[len(messages)-1]
	assert.Equal(t, patEmail, notice.To)
	assert.Contains(t, notice.Text, "Google")
	notMe := notMeLink(t, env)
	assert.NotEmpty(t, notMe)
}

func TestSigninAKnownIdentityOrANewPersonSendsNoLinkNotice(t *testing.T) {
	env, fake := signinEnv(t)
	before := env.SystemMail.Messages()

	signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "")
	signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "")

	after := env.SystemMail.Messages()
	assert.Equal(t, before, after)
}

func TestSigninTheNotMeLinkUnlinksTheIdentityAndEndsEverySession(t *testing.T) {
	env, fake := signinEnv(t)
	signUpAndVerify(t, env, "Pat", patEmail, patPassword)
	pat := userByEmail(t, env, patEmail)
	patSession := sessionCookie(postLogin(t, env, patEmail, patPassword).Result())
	require.NotNil(t, patSession)
	linked := env.NewRedirectBrowser(t)
	signInWith(t, fake, linked, patWithGoogle, "")
	token := notMeLink(t, env)

	err := env.SiteAnonymous(t).SiteAuthLinkedIdentityRevocationsCreate(t.Context(), &siteapi.SiteSigninNotMeInput{Token: token})

	require.NoError(t, err)
	identities := identitiesOf(t, env, pat)
	assert.Empty(t, identities, "the identity is gone")
	sessionStatus := workspacesStatus(t, env, patSession.Value)
	assert.Equal(t, http.StatusUnauthorized, sessionStatus, "the old session ended")
	status := meStatus(t, linked)
	assert.Equal(t, http.StatusUnauthorized, status, "so did the one the link started")
	login := loginStatus(t, env, patEmail, patPassword)
	assert.Equal(t, http.StatusOK, login, "the password still works")
}

func TestSigninTheNotMeLinkWorksOnce(t *testing.T) {
	env, fake := signinEnv(t)
	signUpAndVerify(t, env, "Pat", patEmail, patPassword)
	signInWith(t, fake, env.NewRedirectBrowser(t), patWithGoogle, "")
	token := notMeLink(t, env)
	anonymous := env.SiteAnonymous(t)
	err := anonymous.SiteAuthLinkedIdentityRevocationsCreate(t.Context(), &siteapi.SiteSigninNotMeInput{Token: token})
	require.NoError(t, err)
	b := env.NewRedirectBrowser(t)
	signed := signInWith(t, fake, b, patWithGoogle, "")
	require.Equal(t, "/", signed.Header.Get("Location"))

	err = anonymous.SiteAuthLinkedIdentityRevocationsCreate(t.Context(), &siteapi.SiteSigninNotMeInput{Token: token})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	status := meStatus(t, b)
	assert.Equal(t, http.StatusOK, status, "the old link ended nothing of the new link")
}

func TestSigninTheNotMeLinkRefusesATokenOfAnotherKind(t *testing.T) {
	env, _ := signinEnv(t)

	err := env.SiteAnonymous(t).SiteAuthLinkedIdentityRevocationsCreate(t.Context(), &siteapi.SiteSigninNotMeInput{Token: "not-a-token"})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSigninLinkingAnUnprovenAddressClearsThePasswordAndEndsTheSessions(t *testing.T) {
	env, fake := signinEnv(t)
	john := userByEmail(t, env, fixtures.OwnerJohnEmail)
	require.Nil(t, john.EmailProvenAt, "the fixture's address was never proven")
	oldSession := sessionCookie(postLogin(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword).Result())
	require.NotNil(t, oldSession)
	b := env.NewRedirectBrowser(t)

	resp := signInWith(t, fake, b, johnWithGoogle, "")

	assert.Equal(t, "/", resp.Header.Get("Location"))
	status := meStatus(t, b)
	assert.Equal(t, http.StatusOK, status, "the provider's proof signs in")
	login := loginStatus(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, http.StatusUnauthorized, login, "the old password stops working")
	sessionStatus := workspacesStatus(t, env, oldSession.Value)
	assert.Equal(t, http.StatusUnauthorized, sessionStatus, "the old session ended")
	after := userByEmail(t, env, fixtures.OwnerJohnEmail)
	assert.Empty(t, after.PasswordHash)
	assert.Greater(t, after.SessionEpoch, john.SessionEpoch)
	assert.NotNil(t, after.EmailProvenAt, "the provider proved the address")
	accounts := userIDsWithEmail(t, env, fixtures.OwnerJohnEmail)
	assert.Equal(t, []int64{fixtures.OwnerJohnID}, accounts)
}

func TestSigninLinkingAnUnprovenAddressNoticesTheOwnerToo(t *testing.T) {
	env, fake := signinEnv(t)

	signInWith(t, fake, env.NewRedirectBrowser(t), johnWithGoogle, "")

	notMe := notMeLink(t, env)
	assert.NotEmpty(t, notMe)
}

func TestSigninTheNotMeLinkOfAnUnprovenTakeoverLeavesNoWayInButTheReset(t *testing.T) {
	env, fake := signinEnv(t)
	signInWith(t, fake, env.NewRedirectBrowser(t), johnWithGoogle, "")
	token := notMeLink(t, env)

	err := env.SiteAnonymous(t).SiteAuthLinkedIdentityRevocationsCreate(t.Context(), &siteapi.SiteSigninNotMeInput{Token: token})

	require.NoError(t, err)
	err = env.SiteAnonymous(t).SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: fixtures.OwnerJohnEmail})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	err = env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), &siteapi.SiteResetPasswordInput{Token: tokenFromEmail(t, body), Password: "brandnewpass1"}, siteapi.SiteAuthPasswordUpdateParams{})
	require.NoError(t, err, "the owner takes the account back by resetting the password")
	login := loginStatus(t, env, fixtures.OwnerJohnEmail, "brandnewpass1")
	assert.Equal(t, http.StatusOK, login)
}

func TestSigninTheVisitorSeesTheSameWhetherOrNotTheAddressExisted(t *testing.T) {
	env, fake := signinEnv(t)
	signUpAndVerify(t, env, "Pat", patEmail, patPassword)
	existing := env.NewRedirectBrowser(t)
	fresh := env.NewRedirectBrowser(t)

	linked := signInWith(t, fake, existing, patWithGoogle, "/w/abc/contacts")
	created := signInWith(t, fake, fresh, newcomer, "/w/abc/contacts")

	assert.Equal(t, created.StatusCode, linked.StatusCode)
	assert.Equal(t, created.Header.Get("Location"), linked.Header.Get("Location"))
	cookieName := func(c *http.Cookie, _ int) string { return c.Name }
	createdCookies := lo.Map(created.Cookies(), cookieName)
	linkedCookies := lo.Map(linked.Cookies(), cookieName)
	assert.Equal(t, createdCookies, linkedCookies)
	assert.Equal(t, created.Body, linked.Body)
}

func TestSigninAnUnverifiedUserIsTakenOverAndItsPendingPasswordRejected(t *testing.T) {
	env, fake := signinEnv(t)
	squatter := userByEmail(t, env, fixtures.VictimGmailSquatterEmail)
	require.Nil(t, squatter.EmailVerifiedAt)
	victim := testhelper.SigninIdentity{Subject: "google-subject-of-victim", Email: fixtures.VictimGmailSquatterEmail, EmailVerified: true, Name: "Victim"}
	b := env.NewRedirectBrowser(t)

	resp := signInWith(t, fake, b, victim, "")

	assert.Equal(t, "/", resp.Header.Get("Location"))
	status := meStatus(t, b)
	assert.Equal(t, http.StatusOK, status)
	after := userByEmail(t, env, fixtures.VictimGmailSquatterEmail)
	assert.Equal(t, squatter.ID, after.ID, "the same row, no duplicate")
	assert.NotNil(t, after.EmailVerifiedAt, "the provider's proof makes it Verified")
	assert.NotNil(t, after.EmailProvenAt)
	assert.Empty(t, after.PasswordHash, "the stranger's pending password is gone")
	assert.Equal(t, "Victim", after.Name)
	login := loginStatus(t, env, fixtures.VictimGmailSquatterEmail, fixtures.VictimGmailSquatterPassword)
	assert.Equal(t, http.StatusUnauthorized, login)
	workspaces, err := after.QueryMemberships().QueryWorkspace().Select(workspace.FieldName).Strings(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{users.FirstWorkspaceName}, workspaces, "the first Workspace is made as a verify link makes it")
}

func TestSigninATakeoverWithANameNoUserMayHaveKeepsTheRegisteredName(t *testing.T) {
	env, fake := signinEnv(t)
	victim := testhelper.SigninIdentity{Subject: "google-subject-of-victim", Email: fixtures.VictimGmailSquatterEmail, EmailVerified: true, Name: "Victim\nBcc: all@example.com"}

	resp := signInWith(t, fake, env.NewRedirectBrowser(t), victim, "")

	assert.Equal(t, "/", resp.Header.Get("Location"))
	user := userByEmail(t, env, fixtures.VictimGmailSquatterEmail)
	assert.Equal(t, fixtures.VictimGmailSquatterName, user.Name)
}

func TestSigninATakenOverSignUpKeepsThePendingInvitation(t *testing.T) {
	env, fake := signinEnv(t)
	token := fixtures.InvitationAcmeVictimGmailToken // to the squatted address
	victim := testhelper.SigninIdentity{Subject: "google-subject-of-victim", Email: fixtures.VictimGmailSquatterEmail, EmailVerified: true, Name: "Victim"}
	b := env.NewRedirectBrowser(t)
	signInWith(t, fake, b, victim, "")

	found, err := env.SiteAnonymous(t).SitePublicInvitationsLookup(t.Context(), siteapi.SitePublicInvitationsLookupParams{Token: token})

	require.NoError(t, err)
	assert.Equal(t, fixtures.VictimGmailSquatterEmail, string(found.Email))
}

func TestSigninATakeoverOfAnUnverifiedAddressSendsNoNotice(t *testing.T) {
	env, fake := signinEnv(t)
	before := env.SystemMail.Messages()

	signInWith(t, fake, env.NewRedirectBrowser(t), testhelper.SigninIdentity{Subject: "google-subject-of-victim", Email: fixtures.VictimGmailSquatterEmail, EmailVerified: true, Name: "Victim"}, "")

	after := env.SystemMail.Messages()
	assert.Equal(t, before, after, "the address's owner is the one signing in")
}

func TestSigninALinkedUserWithASecondFactorStillGetsTheChallenge(t *testing.T) {
	env, fake := signinEnv(t)
	sam := testhelper.SigninIdentity{Subject: "another-google-account-of-sam", Email: fixtures.SecondFactorSamEmail, EmailVerified: true, HostedDomain: "globex.test"}

	resp := signInWith(t, fake, env.NewRedirectBrowser(t), sam, "")

	challengeOf(t, resp)
}

// An accepted Invitation verifies the address but proves it not (ADR 0158): its link reaches the
// inviter too.
func TestAnAcceptedInvitationProvesNoAddress(t *testing.T) {
	t.Run("a new address", func(t *testing.T) {
		env := testhelper.Setup(t)
		token := fixtures.InvitationAcmeNewcomerToken
		err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
			&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Newbie"), Password: siteapi.NewOptString("newbie-password-1"), SignupItems: testhelper.RequiredSignupAnswers()},
			siteapi.SitePublicInvitationsAcceptParams{Token: token})
		require.NoError(t, err)
		u := userByEmail(t, env, fixtures.InvitationAcmeNewcomerEmail)
		assert.NotNil(t, u.EmailVerifiedAt)
		assert.Nil(t, u.EmailProvenAt)
	})
	t.Run("a Verified User", func(t *testing.T) {
		env := testhelper.Setup(t)
		token := fixtures.InvitationAcmeOscarToken
		before := userByEmail(t, env, fixtures.OutsiderOscarEmail).EmailProvenAt
		err := env.SiteActor(t, fixtures.OutsiderOscarEmail).SitePublicInvitationsAccept(t.Context(),
			&siteapi.SiteAcceptInvitationInput{}, siteapi.SitePublicInvitationsAcceptParams{Token: token})
		require.NoError(t, err)
		assert.Nil(t, before, "the fixture's address was never proven")
		user := userByEmail(t, env, fixtures.OutsiderOscarEmail)
		assert.Nil(t, user.EmailProvenAt)
	})
}

func TestTheAddressIsProvenByEveryLinkItIsMailedTo(t *testing.T) {
	t.Run("a verify link", func(t *testing.T) {
		env := testhelper.Setup(t)
		signUpAndVerify(t, env, "Pat", patEmail, patPassword)
		user := userByEmail(t, env, patEmail)
		assert.NotNil(t, user.EmailProvenAt)
	})
	t.Run("a Sign-up with verification off proves nothing", func(t *testing.T) {
		env := gateOff(t)
		signUpWithPassword(t, env, "Pat", patEmail, patPassword)
		u := userByEmail(t, env, patEmail)
		assert.NotNil(t, u.EmailVerifiedAt)
		assert.Nil(t, u.EmailProvenAt)
	})
	t.Run("a confirmed email change", func(t *testing.T) {
		env := testhelper.Setup(t)
		err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteUserEmailChangesCreate(t.Context(), &siteapi.SiteEmailChangeInput{
			NewEmail: "moved@example.com", CurrentPassword: fixtures.OwnerJohnPassword,
		})
		require.NoError(t, err)
		_, body := lastSystemEmail(t, env)
		_, err = env.SiteAnonymous(t).SiteAuthEmailChangeConfirmationsCreate(t.Context(),
			&siteapi.SiteConfirmEmailChangeInput{Token: tokenFromEmail(t, body)}, siteapi.SiteAuthEmailChangeConfirmationsCreateParams{})
		require.NoError(t, err)
		user := userByEmail(t, env, "moved@example.com")
		assert.NotNil(t, user.EmailProvenAt)
	})
	t.Run("a reset link", func(t *testing.T) {
		env := testhelper.Setup(t)
		err := env.SiteAnonymous(t).SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: fixtures.OwnerJohnEmail})
		require.NoError(t, err)
		_, body := lastSystemEmail(t, env)
		err = env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), &siteapi.SiteResetPasswordInput{Token: tokenFromEmail(t, body), Password: "brandnewpass1"}, siteapi.SiteAuthPasswordUpdateParams{})
		require.NoError(t, err)
		user := userByEmail(t, env, fixtures.OwnerJohnEmail)
		assert.NotNil(t, user.EmailProvenAt)
	})
}

func TestAuditASilentLinkAndItsNotMeUndoNameOnlyTheProvider(t *testing.T) {
	env, fake := signinEnv(t)
	signInWith(t, fake, env.NewRedirectBrowser(t), johnWithGoogle, "")

	linked := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionUserIdentityLink)

	linkedTargets := auditTargetIDs(linked)
	require.Equal(t, []string{testhelper.ID(fixtures.OwnerJohnID)}, linkedTargets)
	linkDiff := diffOf(t, linked[0])
	assert.JSONEq(t, `{"provider":"google"}`, linkDiff)
	assert.NotContains(t, linkDiff, johnWithGoogle.Subject)

	token := notMeLink(t, env)
	err := env.SiteAnonymous(t).SiteAuthLinkedIdentityRevocationsCreate(t.Context(), &siteapi.SiteSigninNotMeInput{Token: token})
	require.NoError(t, err)

	unlinked := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionUserIdentityUnlink)
	unlinkedTargets := auditTargetIDs(unlinked)
	require.Equal(t, []string{testhelper.ID(fixtures.OwnerJohnID)}, unlinkedTargets)
	unlinkDiff := diffOf(t, unlinked[0])
	assert.JSONEq(t, `{"provider":"google"}`, unlinkDiff)
}

// signUpPending signs up an address and leaves its verify link unused: an
// Unverified User with a pending password.
func signUpPending(t *testing.T, env *testhelper.TestEnv, name, email, password string) {
	t.Helper()
	signUpIn(t, env, env.SiteAnonymous(t), name, email, password)
}
