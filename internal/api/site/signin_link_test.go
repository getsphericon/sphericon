package site_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/useridentity"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/authtoken"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// johnWithGoogle is a Google account of a hosted domain whose address is OwnerJohn's: an address
// the fixtures hold as Verified but never proved (no email_proven_at).
var johnWithGoogle = testhelper.SigninIdentity{
	Subject: "google-subject-of-a-john", Email: fixtures.OwnerJohnEmail, EmailVerified: true, HostedDomain: "getsphericon.com", Name: "John",
}

// siaWithGoogle is Sia's Google account: the address of hers, which she has proven, vouched for by Google.
var siaWithGoogle = testhelper.SigninIdentity{
	Subject: "google-subject-of-sia", Email: fixtures.SignetOwnerSiaEmail, EmailVerified: true, HostedDomain: "signet.test", Name: "Sia at Google",
}

// notMeLink is the token of the "this was not me" link in the newest system mail.
func notMeLink(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	subject, body := lastSystemEmail(t, env)
	require.Contains(t, subject, "provider was linked")
	require.Contains(t, body, "/sign-in-not-me?token=")
	return tokenFromEmail(t, body)
}

// signinNotMeToken is the token of the "this was not me" link mailed when the identity was linked to the User.
func signinNotMeToken(t *testing.T, env *testhelper.TestEnv, userID, identityID int64) string {
	t.Helper()
	token, err := signinLinks(env).NotMeLink(env.User(t, userID), identityID)
	require.NoError(t, err)
	return token
}

// A silent link to the Verified User of the address ends the other sessions and keeps the account's own
// name. The owner is told by a mail whose link undoes it. The visitor sees what a new person does
// (TestSigninMakesANewPersonAVerifiedUserWithNoMailAndNoPassword).
func TestSigninLinksTheVerifiedUserOfTheAddress(t *testing.T) {
	fake := testhelper.NewFakeSignin(t)
	env, at := signinEnvNow(t, testhelper.WithSignin(fake))
	params := signinReturn(t, env, fake, "google", siaWithGoogle, func(f *signinprovider.Flow) { f.ReturnTo = "/w/abc/contacts?tab=1" })

	landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "/w/abc/contacts?tab=1", landed.Location)
	session := signinSessionOf(t, env, landed.SetCookie.Value)
	assert.Equal(t, signinSession{UserID: fixtures.SignetOwnerSiaID, Epoch: 1, Method: sessions.MethodProvider, ProviderLoginAt: at}, session)
	accounts := signupUserIDs(t, env, fixtures.SignetOwnerSiaEmail)
	assert.Equal(t, []int64{fixtures.SignetOwnerSiaID}, accounts, "no duplicate account")
	subjects := signinSubjectsOf(t, env, fixtures.SignetOwnerSiaID)
	assert.Equal(t, []string{"google " + siaWithGoogle.Subject}, subjects)
	sia := env.User(t, fixtures.SignetOwnerSiaID)
	assert.Equal(t, int64(1), sia.SessionEpoch)
	assert.Equal(t, fixtures.SignetOwnerSiaName, sia.Name)
	assertSigninPassword(t, env, fixtures.SignetOwnerSiaID, fixtures.SignetOwnerSiaPassword)
	messages := env.SystemMail.Messages()
	require.Equal(t, []noticeHeader{{fixtures.SignetOwnerSiaEmail, "A sign-in provider was linked to your Sphericon account"}}, noticeHeaders(messages))
	assert.Contains(t, messages[0].Text, "Google")
	require.Contains(t, messages[0].Text, "/sign-in-not-me?token=")
	undoes, claims, err := signer(t).Parse(tokenFromEmail(t, messages[0].Text), authtoken.PurposeIdentityNotMe, func(int64) (string, error) { return "", nil })
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.SignetOwnerSiaID), undoes)
	linked, err := env.Unscoped.UserIdentity.Query().Where(useridentity.UserID(fixtures.SignetOwnerSiaID)).OnlyID(t.Context())
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"identity": strconv.FormatInt(linked, 10)}, claims)
}

// Whoever proves the address is the one who controls it: where nobody had, the password whoever signed up
// set goes with the sessions. The Audit entry names the provider and never the subject.
func TestSigninLinkingAnUnprovenAddressClearsThePasswordAndEndsTheSessions(t *testing.T) {
	env, fake := signinEnv(t)
	params := signinReturn(t, env, fake, "google", johnWithGoogle)

	landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "/", landed.Location)
	john := env.User(t, fixtures.OwnerJohnID)
	assert.Empty(t, john.PasswordHash)
	assert.NotNil(t, john.EmailProvenAt)
	assert.Equal(t, int64(1), john.SessionEpoch)
	session := signinSessionOf(t, env, landed.SetCookie.Value)
	assert.Equal(t, int64(fixtures.OwnerJohnID), session.UserID)
	assert.Equal(t, int64(1), session.Epoch)
	accounts := signupUserIDs(t, env, fixtures.OwnerJohnEmail)
	assert.Equal(t, []int64{fixtures.OwnerJohnID}, accounts)
	assert.Equal(t, []noticeHeader{{fixtures.OwnerJohnEmail, "A sign-in provider was linked to your Sphericon account"}}, signupNotices(env))
	linked := env.AuditEntries(t, fixtures.AcmeID, auditaction.UserIdentityLink)
	targets := auditTargetIDs(linked)
	require.Equal(t, []string{testhelper.ID(fixtures.OwnerJohnID)}, targets)
	diff := diffOf(t, linked[0])
	assert.JSONEq(t, `{"provider":"google"}`, diff)
}

// An Instance with no Sign-up items takes the Unverified User over at the callback, as the answers do
// (TestSubmittingTheAnswersTakesTheUnverifiedUserOver). A name no User may have leaves the registered one.
func TestSigninATakeoverTakesTheProvidersNameUnlessNoUserMayHaveIt(t *testing.T) {
	for name, taken := range map[string]struct{ provider, stored string }{
		"a name":                  {"Victim", "Victim"},
		"a name with line breaks": {"Victim\nBcc: all@example.com", fixtures.VictimGmailSquatterName},
	} {
		t.Run(name, func(t *testing.T) {
			env, fake := signinEnv(t, testhelper.WithFirstRunKeeping("users.yml"))
			victim := victimWithGoogle
			victim.Name = taken.provider
			params := signinReturn(t, env, fake, "google", victim)

			landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, "/", landed.Location)
			squatter := env.User(t, fixtures.VictimGmailSquatterID)
			assert.Equal(t, taken.stored, squatter.Name)
			assert.NotNil(t, squatter.EmailVerifiedAt)
			assert.Empty(t, squatter.PasswordHash, "the stranger's pending password is gone")
			assert.Empty(t, env.SystemMail.Messages())
		})
	}
}

// The identity goes and every session ends, the one the link started too. Whatever password is left still
// works.
func TestSigninTheNotMeLinkUnlinksTheIdentityAndEndsEverySession(t *testing.T) {
	env := testhelper.Setup(t)
	form := &siteapi.SiteSigninNotMeInput{Token: signinNotMeToken(t, env, fixtures.MemberMaryID, fixtures.MaryGoogleIdentityID)}

	err := env.SiteAnonymous(t).SiteAuthLinkedIdentityRevocationsCreate(t.Context(), form)

	require.NoError(t, err)
	subjects := signinSubjectsOf(t, env, fixtures.MemberMaryID)
	assert.Empty(t, subjects)
	mary := env.User(t, fixtures.MemberMaryID)
	assert.Equal(t, int64(1), mary.SessionEpoch)
	assertSigninPassword(t, env, fixtures.MemberMaryID, fixtures.MemberMaryPassword)
	unlinked := env.AuditEntries(t, fixtures.AcmeID, auditaction.UserIdentityUnlink)
	targets := auditTargetIDs(unlinked)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, targets)
	diff := diffOf(t, unlinked[0])
	assert.JSONEq(t, `{"provider":"google"}`, diff)
}

// It takes the only way in away too: the owner of the mailbox then resets the password
// (TestPasswordResetGivesAUserWithoutAPasswordOne).
func TestSigninTheNotMeLinkUnlinksTheOnlyWayIn(t *testing.T) {
	env := testhelper.Setup(t)
	form := &siteapi.SiteSigninNotMeInput{Token: signinNotMeToken(t, env, fixtures.ProviderOnlyPiaID, fixtures.PiaGoogleIdentityID)}

	err := env.SiteAnonymous(t).SiteAuthLinkedIdentityRevocationsCreate(t.Context(), form)

	require.NoError(t, err)
	subjects := signinSubjectsOf(t, env, fixtures.ProviderOnlyPiaID)
	assert.Empty(t, subjects)
	pia := env.User(t, fixtures.ProviderOnlyPiaID)
	assert.Equal(t, int64(1), pia.SessionEpoch)
}

func TestPasswordResetGivesAUserWithoutAPasswordOne(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakePasswordResetForm(gofakeit.New(1), signinResetToken(t, env, fixtures.ProviderOnlyPiaID))
	form.Password = "brandnewpass1"

	err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

	require.NoError(t, err)
	assertSigninPassword(t, env, fixtures.ProviderOnlyPiaID, "brandnewpass1")
}

// A link names one identity and works once: after an undo, the same account linked again is another identity,
// of which the old link ends nothing.
func TestSigninTheNotMeLinkRefusesOneThatDoesNotStand(t *testing.T) {
	now := time.Now()
	clock := testhelper.NewClock(now.Add(-14*24*time.Hour - time.Minute))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	expired := signinNotMeToken(t, env, fixtures.MemberMaryID, fixtures.MaryGoogleIdentityID)
	clock.Set(now)
	for name, token := range map[string]string{
		"used already":                  signinNotMeToken(t, env, fixtures.MemberMaryID, 3800099),
		"of another User's identity":    signinNotMeToken(t, env, fixtures.MemberMaryID, fixtures.SamGoogleIdentityID),
		"expired":                       expired,
		"a mailed link of another kind": signinResetToken(t, env, fixtures.MemberMaryID),
		"forged":                        "not-a-token",
	} {
		t.Run(name, func(t *testing.T) {
			err := env.SiteAnonymous(t).SiteAuthLinkedIdentityRevocationsCreate(t.Context(), &siteapi.SiteSigninNotMeInput{Token: token})

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			marys := signinSubjectsOf(t, env, fixtures.MemberMaryID)
			assert.Equal(t, []string{"google " + fixtures.MaryGoogleIdentitySubject}, marys)
			sams := signinSubjectsOf(t, env, fixtures.SecondFactorSamID)
			assert.Equal(t, []string{"google " + fixtures.SamGoogleIdentitySubject}, sams)
			mary := env.User(t, fixtures.MemberMaryID)
			assert.Equal(t, int64(0), mary.SessionEpoch)
		})
	}
}

// An accepted Invitation verifies the address but proves it not (ADR 0158): its link reaches the
// inviter too. Every link mailed to the address alone proves it: the verification link and the password reset
// (sign_up_test.go), the email change (session_revocation_test.go).
func TestAnAcceptedInvitationProvesNoAddressOfANewUser(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeInvitedAccountForm(gofakeit.New(1))
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationAcmeNewcomerToken}

	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(), form, params)

	require.NoError(t, err)
	member := userByEmail(t, env, fixtures.InvitationAcmeNewcomerEmail)
	assert.NotNil(t, member.EmailVerifiedAt)
	assert.Nil(t, member.EmailProvenAt)
}

func TestAnAcceptedInvitationProvesNoAddressOfAVerifiedUser(t *testing.T) {
	env := testhelper.Setup(t)
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationAcmeOscarToken}

	err := oscar.SitePublicInvitationsAccept(t.Context(), &siteapi.SiteAcceptInvitationInput{}, params)

	require.NoError(t, err)
	member := env.User(t, fixtures.OutsiderOscarID)
	assert.Nil(t, member.EmailProvenAt)
}
