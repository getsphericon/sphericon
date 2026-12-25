package site_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	entmembership "github.com/getsphericon/sphericon/ent/membership"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

const formPassword = "form-password-1"

type noticeHeader struct{ to, subject string }

func noticeHeaders(messages []messaging.EmailMessage) []noticeHeader {
	return lo.Map(messages, func(mail messaging.EmailMessage, _ int) noticeHeader { return noticeHeader{mail.To, mail.Subject} })
}

func workspaceNames(spaces []siteapi.SiteWorkspaceResource) []string {
	return lo.Map(spaces, func(space siteapi.SiteWorkspaceResource, _ int) string { return space.Name })
}

// signUpIn drives the Sign-up from one browser (a client with a cookie jar, see
// testhelper.SiteBrowser) and returns the token carried by the verification email it sent.
func signUpIn(t *testing.T, env *testhelper.TestEnv, browser *siteapi.Client, name, email, password string) string {
	t.Helper()
	// test writes: the sign-up is the operation under test: every caller asserts the mail, the link or the account it makes
	_, err := browser.SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: siteapi.UserName(name), Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString(password),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	return tokenFromEmail(t, body)
}

// signUpLink signs up from a browser that is not kept: the cookie it is given is lost, so
// the link opened by verify (another browser) asks for a password.
func signUpLink(t *testing.T, env *testhelper.TestEnv, name, email string) string {
	t.Helper()
	return signUpIn(t, env, env.SiteAnonymous(t), name, email, formPassword)
}

// verifyIn follows the verification link in one browser; an empty password sends none.
func verifyIn(t *testing.T, browser *siteapi.Client, token, password string) *siteapi.SiteVerifyEmailResultHeaders {
	t.Helper()
	// test writes: the verify link is the operation under test: every caller asserts the session and account it makes
	res, err := browser.SiteAuthEmailVerificationsCreate(t.Context(), verifyInput(token, password), siteapi.SiteAuthEmailVerificationsCreateParams{})
	require.NoError(t, err)
	return res
}

// tryVerifyIn follows the verification link in one browser, for a test that expects the refusal.
func tryVerifyIn(t *testing.T, browser *siteapi.Client, token, password string) error {
	t.Helper()
	// test writes: the verify link is the operation under test: every caller asserts its answer or refusal
	_, err := browser.SiteAuthEmailVerificationsCreate(t.Context(), verifyInput(token, password), siteapi.SiteAuthEmailVerificationsCreateParams{})
	return err
}

func verifyInput(token, password string) *siteapi.SiteVerifyEmailInput {
	input := &siteapi.SiteVerifyEmailInput{Token: token}
	if password != "" {
		input.Password = siteapi.NewOptString(password)
		// Outside the Sign-up browser the items are answered with the password (ADR 0062).
		input.SignupItems = testhelper.RequiredSignupAnswers()
	}
	return input
}

// verify follows the verification link in a browser that never signed up, sending a password.
func verify(t *testing.T, env *testhelper.TestEnv, token, password string) *siteapi.SiteVerifyEmailResultHeaders {
	t.Helper()
	return verifyIn(t, env.SiteAnonymous(t), token, password)
}

// tryVerify is verify for a test that expects the refusal.
func tryVerify(t *testing.T, env *testhelper.TestEnv, token, password string) error {
	t.Helper()
	return tryVerifyIn(t, env.SiteAnonymous(t), token, password)
}

func userByEmail(t *testing.T, env *testhelper.TestEnv, email string) *ent.User {
	t.Helper()
	u, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(email))).Only(t.Context())
	require.NoError(t, err)
	return u
}

// signUpAndVerify takes a new person through the whole sign-up.
func signUpAndVerify(t *testing.T, env *testhelper.TestEnv, name, email, password string) {
	t.Helper()
	verify(t, env, signUpLink(t, env, name, email), password)
}

func TestSigningUpCreatesAnUnverifiedUserWithNothingElse(t *testing.T) {
	env := testhelper.Setup(t)

	signUpLink(t, env, "Grace Hopper", "grace@example.com")

	msgs := env.SystemMail.Messages()
	notices := noticeHeaders(msgs)
	require.Equal(t, []noticeHeader{{"grace@example.com", "Verify your Sphericon email"}}, notices)
	assert.Equal(t, "grace@example.com", msgs[0].To)
	assert.Contains(t, msgs[0].Subject, "Verify")

	u, err := env.DB.User.Query().Where(entuser.Email("grace@example.com")).Only(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, u.PasswordHash, "the Sign-up password waits, hashed, on the Unverified User")
	assert.NotContains(t, u.PasswordHash, formPassword)
	assert.Nil(t, u.EmailVerifiedAt)
	memberships, err := env.Unscoped.Membership.Query().Where(entmembership.UserID(u.ID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, memberships, "no Workspace yet")
}

func TestSigningUpValidatesNameAndEmail(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{Name: "  ", Email: "blank@example.com", SignupItems: testhelper.RequiredSignupAnswers()})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "name")
	assert.NotContains(t, map[string]string(problem.Fields), "email")
	exists, err := env.DB.User.Query().Where(entuser.Email("blank@example.com")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists, "a rejected Sign-up creates no user")
}

// The form sends the name as typed (ADR 0206): the User has it without the spaces around it.
func TestASignUpKeepsTheNameWithoutTheSpacesAround(t *testing.T) {
	env := testhelper.Setup(t)

	signUpLink(t, env, "  Grace Hopper ", "grace@example.com")

	u := userByEmail(t, env, "grace@example.com")
	assert.Equal(t, "Grace Hopper", u.Name)
}

// An address no one can receive mail at and a password outside its length are refused per
// field, before any User or mail exists.
func TestSigningUpRefusesAnUnreachableAddressAndAShortPassword(t *testing.T) {
	env := testhelper.Setup(t)

	err := trySignUpWithPassword(t, env, "Grace Hopper", "grace@example", "1")
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string]string{
		"email":    "enter an email address you can receive mail at, like name@example.com",
		"password": "the password must be 8 to 256 characters long",
	}, map[string]string(problem.Fields))
	assert.Equal(t, "check the email and password", testhelper.SiteMessage(problem), "the detail names only the failed fields")
	exists, err := env.DB.User.Query().Where(entuser.Email("grace@example")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists, "a rejected Sign-up creates no user")
	assert.Empty(t, env.SystemMail.Messages())
}

func TestASignUpFailingEveryFieldNamesThemAllInItsDetail(t *testing.T) {
	env := testhelper.Setup(t)

	err := trySignUpWithPassword(t, env, " ", "grace@example", "")
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, "check the name, email and password", testhelper.SiteMessage(problem))
}

func TestLoginSendsAnUnverifiedUserToVerifyWithoutASession(t *testing.T) {
	env := testhelper.Setup(t)
	signUpLink(t, env, "Grace Hopper", "grace@example.com")

	wrongPassword := postLogin(t, env, "grace@example.com", "wrong password")
	require.Equal(t, http.StatusUnauthorized, wrongPassword.Code, wrongPassword.Body.String())
	assert.Nil(t, sessionCookie(wrongPassword.Result()))

	rec := postLogin(t, env, "grace@example.com", formPassword)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var body siteapi.SiteLoginResult
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, siteapi.SiteLoginOutcomeUnverified, body.Outcome)
	assert.Nil(t, sessionCookie(rec.Result()))
}

// The pre-hijacking shape: the User exists with a password the attacker knows. The
// gate refuses a session and a second-factor challenge even with the right password.
func TestLoginGivesAnUnverifiedUserWithASecondFactorNoChallenge(t *testing.T) {
	env := testhelper.Setup(t)

	rec := postLogin(t, env, fixtures.UnverifiedUmaEmail, fixtures.UnverifiedUmaPassword)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.JSONEq(t, `{"outcome":"unverified"}`, rec.Body.String())
	assert.Nil(t, sessionCookie(rec.Result()))
}

func TestTheVerifyLinkSetsThePasswordCreatesTheWorkspaceAndAllowsLogin(t *testing.T) {
	env := testhelper.Setup(t)
	token := signUpLink(t, env, "Grace Hopper", "grace@example.com")

	verify(t, env, token, "grace-password-1")

	msgs := env.SystemMail.Messages()
	notices := noticeHeaders(msgs)
	require.Equal(t, []noticeHeader{{"grace@example.com", "Verify your Sphericon email"}, {"grace@example.com", "Welcome to Sphericon"}}, notices)
	assert.Equal(t, "grace@example.com", msgs[1].To)
	assert.Contains(t, msgs[1].Subject, "Welcome")

	rec := postLogin(t, env, "grace@example.com", "grace-password-1")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	cookie := sessionCookie(rec.Result())
	require.NotNil(t, cookie)

	spaces, err := env.SiteWithToken(t, cookie.Value).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	names := workspaceNames(spaces)
	require.Equal(t, []string{users.FirstWorkspaceName}, names)
	assert.Equal(t, "Personal", spaces[0].Name)
}

// The link starts the session: the cookie it sets works on an authenticated /site call
// and the session epoch bump ended every session issued before it.
func TestTheVerifyLinkStartsASessionIntoTheFirstWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	token := signUpLink(t, env, "Grace Hopper", "grace@example.com")

	res := verify(t, env, token, "grace-password-1")
	cookie, err := http.ParseSetCookie(res.SetCookie)
	require.NoError(t, err)
	assert.Equal(t, "JWT", cookie.Name)
	assert.True(t, cookie.HttpOnly)

	spaces, err := env.SiteWithToken(t, cookie.Value).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	names := workspaceNames(spaces)
	require.Equal(t, []string{users.FirstWorkspaceName}, names)
	assert.Equal(t, users.FirstWorkspaceName, spaces[0].Name)
}

func TestTheVerifyLinkWorksOnce(t *testing.T) {
	env := testhelper.Setup(t)
	token := signUpLink(t, env, "Grace Hopper", "grace@example.com")
	verify(t, env, token, "grace-password-1")

	testhelper.SiteRefusal(t, tryVerify(t, env, token, "attacker-password-1"), http.StatusBadRequest, "a replayed link sets nothing")

	login := loginStatus(t, env, "grace@example.com", "attacker-password-1")
	assert.Equal(t, http.StatusUnauthorized, login)
	login = loginStatus(t, env, "grace@example.com", "grace-password-1")
	assert.Equal(t, http.StatusOK, login)
}

func TestTheVerifyLinkRefusesBadInput(t *testing.T) {
	env := testhelper.Setup(t)
	signUpLink(t, env, "Grace Hopper", "grace@example.com")

	testhelper.SiteRefusal(t, tryVerify(t, env, "garbage", "grace-password-1"), http.StatusBadRequest)
	signInUnverified(t, env.SiteAnonymous(t), "grace@example.com", formPassword)
}

func TestAnOldLinkNeverVerifiesAChangedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	token := signUpLink(t, env, "Grace Hopper", "grace@example.com")
	u, err := env.DB.User.Query().Where(entuser.Email("grace@example.com")).Only(t.Context())
	require.NoError(t, err)
	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the address changing between the issue of a link and its use is the concurrent change the verification is tested against
		return tx.User.UpdateOneID(u.ID).SetEmail("grace@elsewhere.example").Exec(t.Context())
	})

	testhelper.SiteRefusal(t, tryVerify(t, env, token, "grace-password-1"), http.StatusBadRequest)

	after, err := env.DB.User.Get(t.Context(), u.ID)
	require.NoError(t, err)
	assert.Nil(t, after.EmailVerifiedAt)
	assert.Equal(t, u.PasswordHash, after.PasswordHash)
}

func TestVerifyingIsRecordedInTheNewWorkspacesAuditLog(t *testing.T) {
	env := testhelper.Setup(t)
	signUpAndVerify(t, env, "Grace Hopper", "grace@example.com", "grace-password-1")

	got := entriesNamed(t, env, "grace@example.com", firstWorkspaceID(t, env, "grace@example.com"), events.ActionUserEmailVerify)

	verifiedUser := userByEmail(t, env, "grace@example.com")
	targets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(verifiedUser.ID)}, targets)
	assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
	assert.Equal(t, "Grace Hopper", got[0].Actor.Name.Value)
	assert.Equal(t, "user", got[0].Target.Type)
}

// A User's first Workspace is created like any later one: its creation is in its own Audit log.
func TestTheFirstWorkspaceCreationIsRecordedInItsAuditLog(t *testing.T) {
	env := testhelper.Setup(t)
	signUpAndVerify(t, env, "Grace Hopper", "grace@example.com", "grace-password-1")
	first := firstWorkspaceID(t, env, "grace@example.com")

	got := entriesNamed(t, env, "grace@example.com", first, events.ActionWorkspaceCreate)

	targets := auditTargetIDs(got)
	require.Equal(t, []string{string(first)}, targets)
	assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
	assert.Equal(t, "Grace Hopper", got[0].Actor.Name.Value)
	assert.Equal(t, "workspace", got[0].Target.Type)
}

// assertNextRequestAt checks the nextRequestAt of an accepted verification request.
func assertNextRequestAt(t *testing.T, want string, got siteapi.OptTimestamp) {
	t.Helper()
	require.True(t, got.Set, "the answer carries nextRequestAt")
	assert.Equal(t, want, time.Time(got.Value).UTC().Format(time.RFC3339Nano))
}

// verificationRefusal is the 429 problem of a verification mail request the generated client returns as its error.
// setupWithClock is the Instance on a Clock that stands at the present and that the test moves.
func setupWithClock(t *testing.T) (*testhelper.Clock, *testhelper.TestEnv) {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	return clock, testhelper.Setup(t, testhelper.WithClock(clock.Now))
}

func verificationRefusal(t *testing.T, err error) *siteapi.SiteErrorStatusCodeWithHeaders {
	t.Helper()
	var refused *siteapi.SiteErrorStatusCodeWithHeaders
	require.ErrorAs(t, err, &refused, "expected verification request limit")
	assert.Equal(t, http.StatusTooManyRequests, refused.StatusCode)
	assert.Equal(t, refused.RetryAfter, refused.Response.RetryAfter)
	return refused
}

// assertRefusedAt checks the nextRequestAt of a 429 problem as it is on the wire.
func assertRefusedAt(t *testing.T, want string, rec *httptest.ResponseRecorder) {
	t.Helper()
	var body struct {
		NextRequestAt string `json:"nextRequestAt"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, want, body.NextRequestAt)
}

// signUpWithPassword drives the Sign-up of an install with the gate off.
func signUpWithPassword(t *testing.T, env *testhelper.TestEnv, name, email, password string) {
	t.Helper()
	// test writes: the sign-up with a password is the operation under test: every caller asserts the account it makes or the refusal of the address
	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: siteapi.UserName(name), Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString(password),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)
}

// trySignUpWithPassword is signUpWithPassword for a test that expects the refusal.
func trySignUpWithPassword(t *testing.T, env *testhelper.TestEnv, name, email, password string) error {
	t.Helper()
	return trySignUpAnswering(t, env, name, email, password, testhelper.RequiredSignupAnswers())
}

// trySignUpAnswering is a password Sign-up that sends exactly the answers given.
func trySignUpAnswering(t *testing.T, env *testhelper.TestEnv, name, email, password string, answers []siteapi.SiteSignupItemAnswer) error {
	t.Helper()
	// test writes: the sign-up is the operation under test: both callers assert its answer on an open or closed Instance
	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: siteapi.UserName(name), Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString(password),
		SignupItems: answers,
	})
	return err
}

func gateOff(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = false }))
}

func TestWithTheGateOffSigningUpCreatesAVerifiedUserWithAWorkspaceAndSignInWorks(t *testing.T) {
	env := gateOff(t)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/site/sign-ups", strings.NewReader(
		signUpJSON(t, "grace@example.com", "grace-password-1")))
	req.Header.Set("Content-Type", "application/json")
	accepted := env.Serve(req)
	require.Equal(t, http.StatusAccepted, accepted.Code)
	assert.JSONEq(t, `{}`, accepted.Body.String())
	assert.Empty(t, accepted.Header().Get("Set-Cookie"))

	u, err := env.DB.User.Query().Where(entuser.Email("grace@example.com")).Only(t.Context())
	require.NoError(t, err)
	assert.NotNil(t, u.EmailVerifiedAt)
	assert.NotEmpty(t, u.PasswordHash)

	msgs := env.SystemMail.Messages()
	notices := noticeHeaders(msgs)
	require.Equal(t, []noticeHeader{{"grace@example.com", "Welcome to Sphericon"}}, notices)
	assert.Contains(t, msgs[0].Subject, "Welcome")

	rec := postLogin(t, env, "grace@example.com", "grace-password-1")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	cookie := sessionCookie(rec.Result())
	require.NotNil(t, cookie)
	spaces, err := env.SiteWithToken(t, cookie.Value).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	names := workspaceNames(spaces)
	require.Equal(t, []string{users.FirstWorkspaceName}, names)
	assert.Equal(t, "Personal", spaces[0].Name)

	got := entriesNamed(t, env, "grace@example.com", firstWorkspaceID(t, env, "grace@example.com"), events.ActionUserEmailVerify)
	targets := auditTargetIDs(got)
	assert.Equal(t, []string{testhelper.ID(u.ID)}, targets)
}

func TestWithTheGateOffSigningUpNeedsAPasswordAndRefusesATakenAddress(t *testing.T) {
	env := gateOff(t)

	missing := trySignUpWithPassword(t, env, "Grace Hopper", "grace@example.com", "")
	problem := testhelper.SiteRefusal(t, missing, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "password")
	exists, err := env.DB.User.Query().Where(entuser.Email("grace@example.com")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists, "a rejected Sign-up creates no user")

	dup := trySignUpWithPassword(t, env, "John again", fixtures.OwnerJohnEmail, "some-password-1")
	testhelper.SiteRefusal(t, dup, http.StatusConflict)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestWithTheGateOffLoginHasNoVerificationCheck(t *testing.T) {
	env := gateOff(t)

	login := loginStatus(t, env, fixtures.VirtuconOwnerVeraEmail, fixtures.VirtuconOwnerVeraPassword)
	assert.Equal(t, http.StatusOK, login)
}

// An Unverified User who lost the verification mail can recover through a password
// reset: the reset link reaches the same inbox, so it proves the address too (ADR 0030).
func TestPasswordResetProvesTheAddressOfAnUnverifiedUser(t *testing.T) {
	env := testhelper.Setup(t)
	signUpLink(t, env, "Grace Hopper", "grace@example.com")
	c := env.SiteAnonymous(t)

	err := c.SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: "grace@example.com"})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)

	err = c.SiteAuthPasswordUpdate(t.Context(),
		&siteapi.SiteResetPasswordInput{Token: tokenFromEmail(t, body), Password: "grace-password-2", SignupItems: testhelper.RequiredSignupAnswers()}, siteapi.SiteAuthPasswordUpdateParams{})
	require.NoError(t, err)

	msgs := env.SystemMail.Messages()
	notices := noticeHeaders(msgs)
	require.Equal(t, []noticeHeader{{"grace@example.com", "Verify your Sphericon email"}, {"grace@example.com", "Reset your Sphericon password"}, {"grace@example.com", "Welcome to Sphericon"}}, notices)
	assert.Contains(t, msgs[2].Subject, "Welcome")

	rec := postLogin(t, env, "grace@example.com", "grace-password-2")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	spaces, err := env.SiteWithToken(t, sessionCookie(rec.Result()).Value).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	names := workspaceNames(spaces)
	require.Equal(t, []string{users.FirstWorkspaceName}, names)
	assert.Equal(t, "Personal", spaces[0].Name)
}

// The reset of a Verified User is only a password change: no second Workspace, no welcome.
func TestPasswordResetOfAVerifiedUserCreatesNoWorkspaceAndSendsNoWelcome(t *testing.T) {
	env := testhelper.Setup(t)
	signUpAndVerify(t, env, "Grace Hopper", "grace@example.com", "grace-password-1")
	c := env.SiteAnonymous(t)
	err := c.SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: "grace@example.com"})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	before := env.SystemMail.Messages()

	err = c.SiteAuthPasswordUpdate(t.Context(),
		&siteapi.SiteResetPasswordInput{Token: tokenFromEmail(t, body), Password: "grace-password-2"}, siteapi.SiteAuthPasswordUpdateParams{})
	require.NoError(t, err)

	after := env.SystemMail.Messages()
	assert.Equal(t, append(noticeHeaders(before), noticeHeader{"grace@example.com", "Your Sphericon password changed"}), noticeHeaders(after))
	rec := postLogin(t, env, "grace@example.com", "grace-password-2")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	spaces, err := env.SiteWithToken(t, sessionCookie(rec.Result()).Value).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	names := workspaceNames(spaces)
	require.Equal(t, []string{users.FirstWorkspaceName}, names)
}

func resend(t *testing.T, env *testhelper.TestEnv, email string) error {
	t.Helper()
	// test writes: the resend of the verification mail is the operation under test: every caller asserts the fresh link or the activity it records
	_, err := env.SiteAnonymous(t).SiteAuthVerificationEmailsCreate(t.Context(),
		&siteapi.SiteResendVerificationInput{Email: siteapi.EmailAddress(email)})
	return err
}

func TestResendSendsAFreshLinkThatCompletesTheSignUp(t *testing.T) {
	clock, env := setupWithClock(t)
	signUpLink(t, env, "Grace Hopper", "grace@example.com")

	clock.Advance(time.Minute)
	err := resend(t, env, "grace@example.com")
	require.NoError(t, err)

	msgs := env.SystemMail.Messages()
	notices := noticeHeaders(msgs)
	require.Equal(t, []noticeHeader{{"grace@example.com", "Verify your Sphericon email"}, {"grace@example.com", "Verify your Sphericon email"}}, notices)
	assert.Equal(t, "grace@example.com", msgs[1].To)
	assert.Contains(t, msgs[1].Subject, "Verify")
	fresh := tokenFromEmail(t, msgs[1].Text)

	verify(t, env, fresh, "grace-password-1")
	login := loginStatus(t, env, "grace@example.com", "grace-password-1")
	assert.Equal(t, http.StatusOK, login)
}

func TestSettingThePasswordEndsEveryEarlierVerifyLinkAfterAResend(t *testing.T) {
	clock, env := setupWithClock(t)
	first := signUpLink(t, env, "Grace Hopper", "grace@example.com")
	clock.Advance(time.Minute)
	err := resend(t, env, "grace@example.com")
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	fresh := tokenFromEmail(t, body)

	verify(t, env, fresh, "grace-password-1")
	testhelper.SiteRefusal(t, tryVerify(t, env, first, "attacker-password-1"), http.StatusBadRequest)
}

// Story 18: setting the password through the verify link bumps the session epoch,
// so no session issued before it survives (none can exist for an Unverified User, so
// the epoch itself is what is observable).
func TestVerifyingBumpsTheSessionEpoch(t *testing.T) {
	env := testhelper.Setup(t)
	token := signUpLink(t, env, "Grace Hopper", "grace@example.com")
	before, err := env.DB.User.Query().Where(entuser.Email("grace@example.com")).Only(t.Context())
	require.NoError(t, err)

	verify(t, env, token, "grace-password-1")

	after, err := env.DB.User.Get(t.Context(), before.ID)
	require.NoError(t, err)
	assert.Greater(t, after.SessionEpoch, before.SessionEpoch)
}

// Story 18: a password reset ends every session issued before it.
func TestPasswordResetEndsEveryEarlierSession(t *testing.T) {
	env := testhelper.Setup(t)
	signUpAndVerify(t, env, "Grace Hopper", "grace@example.com", "grace-password-1")
	rec := postLogin(t, env, "grace@example.com", "grace-password-1")
	require.Equal(t, http.StatusOK, rec.Code)
	earlier := sessionCookie(rec.Result()).Value
	sessionStatus := workspacesStatus(t, env, earlier)
	require.Equal(t, http.StatusOK, sessionStatus)

	c := env.SiteAnonymous(t)
	err := c.SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: "grace@example.com"})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	err = c.SiteAuthPasswordUpdate(t.Context(),
		&siteapi.SiteResetPasswordInput{Token: tokenFromEmail(t, body), Password: "grace-password-2"}, siteapi.SiteAuthPasswordUpdateParams{})
	require.NoError(t, err)

	sessionStatus = workspacesStatus(t, env, earlier)
	assert.Equal(t, http.StatusUnauthorized, sessionStatus)
}

// signUpQuiet drives the public Sign-up without assuming what it answers.
func signUpQuiet(t *testing.T, env *testhelper.TestEnv, name, email string) error {
	t.Helper()
	// test writes: the repeated sign-up is the operation under test: every caller asserts the mail, the notice or the budget it counts
	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(),
		&siteapi.SiteSignUpInput{Name: siteapi.UserName(name), Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString(formPassword), SignupItems: testhelper.RequiredSignupAnswers()})
	return err
}

func TestSigningUpAVerifiedAddressMailsTheOwnerATokenlessNoticeAndChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	before, err := env.DB.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)

	err = signUpQuiet(t, env, "Mallory", fixtures.OwnerJohnEmail)
	require.NoError(t, err, "a taken address is accepted like a new one")

	msgs := env.SystemMail.Messages()
	notices := noticeHeaders(msgs)
	require.Equal(t, []noticeHeader{{fixtures.OwnerJohnEmail, "Someone tried to use your email on Sphericon"}}, notices)
	assert.Equal(t, fixtures.OwnerJohnEmail, msgs[0].To)
	assert.Contains(t, msgs[0].Subject, "Someone tried")
	assert.NotContains(t, msgs[0].Text, "token=", "a notice must never carry a token")
	assert.Contains(t, msgs[0].Text, "/sign-in")
	assert.Contains(t, msgs[0].Text, "/forgot-password")
	after, err := env.DB.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.Equal(t, before.Name, after.Name)
	assert.Equal(t, before.PasswordHash, after.PasswordHash)
}

func TestSigningUpAnUnverifiedAddressAgainMailsAFreshLinkAndKeepsTheName(t *testing.T) {
	clock, env := setupWithClock(t)
	signUpLink(t, env, "Grace Hopper", "grace@example.com")

	clock.Advance(time.Minute)
	err := signUpQuiet(t, env, "Mallory", "grace@example.com")
	require.NoError(t, err, "an unverified address is accepted again")

	msgs := env.SystemMail.Messages()
	notices := noticeHeaders(msgs)
	require.Equal(t, []noticeHeader{{"grace@example.com", "Verify your Sphericon email"}, {"grace@example.com", "Verify your Sphericon email"}}, notices)
	assert.Equal(t, "grace@example.com", msgs[1].To)
	assert.Contains(t, msgs[1].Subject, "Verify")
	u := userByEmail(t, env, "grace@example.com")
	assert.Equal(t, "Grace Hopper", u.Name)
}

func TestVerificationRequestsGiveTheSameScheduleForEveryKindOfAddress(t *testing.T) {
	start := time.Date(2026, time.January, 1, 14, 0, 0, 0, time.UTC)
	clock := testhelper.NewClock(start)
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 1}))
	for _, email := range []string{"nobody@example.com", fixtures.FreshUnverifiedUserEmail, fixtures.OwnerJohnEmail} {
		c := env.SiteBrowser(t)
		res, err := tryResendVerification(t, c, email)
		require.NoError(t, err, email)
		assertNextRequestAt(t, "2026-01-01T15:00:00Z", res.NextRequestAt)

		refused := signUpHTTP(t, env, email)
		require.Equal(t, http.StatusTooManyRequests, refused.Code)
		assertRefusedAt(t, "2026-01-01T15:00:00Z", refused)
		assert.Equal(t, "3600", refused.Header().Get("Retry-After"))
	}

	assert.Equal(t, []noticeHeader{{fixtures.FreshUnverifiedUserEmail, "Verify your Sphericon email"}}, noticeHeaders(env.SystemMail.Messages()))
	status := loginStatus(t, env, "nobody@example.com", formPassword)
	assert.Equal(t, http.StatusUnauthorized, status)
}

func TestVerificationAndPasswordRecoveryKeepSeparateRequestBudgets(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 1}))
	const email = fixtures.OwnerJohnEmail
	client := env.SiteBrowser(t)

	err := signUpQuiet(t, env, "Someone", email)
	require.NoError(t, err)
	_, err = client.SiteAuthVerificationEmailsCreate(t.Context(), &siteapi.SiteResendVerificationInput{Email: email})
	refused := verificationRefusal(t, err)
	require.NotNil(t, refused)
	err = client.SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: email})
	require.NoError(t, err)
	err = client.SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: email})
	require.NoError(t, err)

	assert.Equal(t, []noticeHeader{
		{email, "Someone tried to use your email on Sphericon"},
		{email, "Reset your Sphericon password"},
	}, noticeHeaders(env.SystemMail.Messages()))
}

func TestSigningUpAndResendingAtTheSameTimeShareOneSlot(t *testing.T) {
	start := time.Date(2026, time.January, 1, 14, 0, 0, 0, time.UTC)
	clock := testhelper.NewClock(start)
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now), testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 1}))
	const email = fixtures.FreshUnverifiedUserEmail
	signUpBrowser := env.SiteBrowser(t)
	resendBrowser := env.SiteBrowser(t)
	begin := make(chan struct{})
	signUpResult := make(chan error, 1)
	resendResult := make(chan error, 1)
	go func() {
		<-begin
		_, err := signUpBrowser.SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
			Name: "Someone", Email: email, Password: siteapi.NewOptString(formPassword),
			SignupItems: testhelper.RequiredSignupAnswers(),
		})
		signUpResult <- err
	}()
	go func() {
		<-begin
		_, err := resendBrowser.SiteAuthVerificationEmailsCreate(t.Context(), &siteapi.SiteResendVerificationInput{Email: email})
		resendResult <- err
	}()
	close(begin)
	answers := []error{<-signUpResult, <-resendResult}
	statuses := lo.Map(answers, func(err error, _ int) int {
		if err == nil {
			return http.StatusAccepted
		}
		if refused, ok := errors.AsType[*siteapi.SiteErrorStatusCodeWithHeaders](err); ok {
			assert.Equal(t, siteapi.NewOptInt32(3600), refused.Response.RetryAfter)
			assert.True(t, refused.Response.NextRequestAt.Set)
			return refused.StatusCode
		}
		return 0
	})
	assert.ElementsMatch(t, []int{http.StatusAccepted, http.StatusTooManyRequests}, statuses)

	assert.Equal(t, []noticeHeader{{email, "Verify your Sphericon email"}}, noticeHeaders(env.SystemMail.Messages()))
}

func TestVerifyingAnEmailCreatesAWorkspaceNamedPersonalOwnedByTheUser(t *testing.T) {
	env := testhelper.Setup(t)

	signUpAndVerify(t, env, "Grace Hopper", "grace@example.com", "password123")
	signUpAndVerify(t, env, "Ada Lovelace", "ada@example.com", "password123")

	for _, email := range []string{"grace@example.com", "ada@example.com"} {
		u, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(email))).Only(t.Context())
		require.NoError(t, err)
		member, err := env.Unscoped.Membership.Query().Where(entmembership.UserID(u.ID)).WithWorkspace().Only(t.Context())
		require.NoError(t, err)
		assert.Equal(t, memberrole.Owner, member.Role)
		assert.Equal(t, "Personal", member.Edges.Workspace.Name)
	}
}

// firstWorkspaceID is the id of the one Workspace the User has, as their own list shows it.
func firstWorkspaceID(t *testing.T, env *testhelper.TestEnv, email string) siteapi.EntityID {
	t.Helper()
	spaces, err := env.SiteActor(t, email).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	names := workspaceNames(spaces)
	require.Equal(t, []string{users.FirstWorkspaceName}, names)
	return spaces[0].ID
}

func sessionOf(t *testing.T, res *siteapi.SiteVerifyEmailResultHeaders) *http.Cookie {
	t.Helper()
	cookie, err := http.ParseSetCookie(res.SetCookie)
	require.NoError(t, err)
	return cookie
}

func landsInFirstWorkspace(t *testing.T, env *testhelper.TestEnv, session *http.Cookie) {
	t.Helper()
	spaces, err := env.SiteWithToken(t, session.Value).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	names := workspaceNames(spaces)
	require.Equal(t, []string{users.FirstWorkspaceName}, names)
	assert.Equal(t, users.FirstWorkspaceName, spaces[0].Name)
}

func TestSigningUpNeedsAPassword(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(),
		&siteapi.SiteSignUpInput{Name: "Grace Hopper", Email: "grace@example.com", SignupItems: testhelper.RequiredSignupAnswers()})

	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "password")
	exists, err := env.DB.User.Query().Where(entuser.Email("grace@example.com")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestASignUpSetsAScopedStrictHttpOnlyCookieForTheLifeOfTheLink(t *testing.T) {
	env := testhelper.Setup(t)

	accepted, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace Hopper", Email: "grace@example.com", Password: siteapi.NewOptString(formPassword),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)

	cookie, err := http.ParseSetCookie(accepted.SetCookie.Value)
	require.NoError(t, err)
	assert.NotEmpty(t, cookie.Value)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, http.SameSiteStrictMode, cookie.SameSite)
	assert.Equal(t, "/site", cookie.Path)
	assert.Equal(t, 24*60*60, cookie.MaxAge)
}

func TestAVerificationMailWaitIsSharedAcrossBrowsersAndPreservesTheOriginalSignUp(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2026, time.January, 1, 14, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 3}))
	original := env.SiteBrowser(t)
	second := env.SiteBrowser(t)
	const email = "grace@example.com"
	accepted, err := original.SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace Hopper", Email: email, Password: siteapi.NewOptString(formPassword),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)
	assertNextRequestAt(t, "2026-01-01T14:01:00Z", accepted.Response.NextRequestAt)
	_, body := lastSystemEmail(t, env)
	token := tokenFromEmail(t, body)

	clock.Advance(20 * time.Second)
	_, err = second.SiteAuthVerificationEmailsCreate(t.Context(), &siteapi.SiteResendVerificationInput{Email: "GRACE@example.com"})
	refused := verificationRefusal(t, err)
	assertNextRequestAt(t, "2026-01-01T14:01:00Z", refused.Response.NextRequestAt)
	assert.Equal(t, siteapi.NewOptInt32(40), refused.RetryAfter)

	limited := signUpHTTP(t, env, email)
	require.Equal(t, http.StatusTooManyRequests, limited.Code)
	assert.Equal(t, "40", limited.Header().Get("Retry-After"))
	assertRefusedAt(t, "2026-01-01T14:01:00Z", limited)
	assert.Empty(t, limited.Header().Get("Set-Cookie"))

	landsInFirstWorkspace(t, env, sessionOf(t, verifyIn(t, original, token, "")))
	status := loginStatus(t, env, email, formPassword)
	assert.Equal(t, http.StatusOK, status)

	clock.Advance(40 * time.Second)
	resend, err := tryResendVerification(t, original, email)
	require.NoError(t, err)
	assertNextRequestAt(t, "2026-01-01T14:02:00Z", resend.NextRequestAt)
}

// signUpJSON is the body of a Sign-up form of the fixture Instance, with the required acceptance
// ticked.
func signUpJSON(t *testing.T, email, password string) string {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"name": "Grace Hopper", "email": email, "password": password, "signupItems": testhelper.RequiredSignupAnswers()})
	require.NoError(t, err)
	return string(raw)
}

// signUpHTTP reads the wire response, including the absence of a Sign-up cookie.
func signUpHTTP(t *testing.T, env *testhelper.TestEnv, email string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/site/sign-ups", strings.NewReader(signUpJSON(t, email, "another-password-1")))
	req.Header.Set("Content-Type", "application/json")
	return env.Serve(req)
}

func TestTheDefaultVerificationBudgetReopensAnHourAfterTheLastAcceptedRequest(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2026, time.January, 1, 14, 0, 0, 0, time.UTC))
	// The harness disables configurable limits by default. Restore the Instance's default here.
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 3}))
	original := env.SiteBrowser(t)
	second := env.SiteBrowser(t)
	const email = "grace@example.com"
	signUpIn(t, env, original, "Grace Hopper", email, formPassword)

	clock.Advance(time.Minute)
	next, err := tryResendVerification(t, second, "GRACE@example.com")
	require.NoError(t, err)
	assertNextRequestAt(t, "2026-01-01T14:02:00Z", next.NextRequestAt)

	clock.Advance(time.Minute + 123456*time.Microsecond)
	last, err := tryResendVerification(t, original, email)
	require.NoError(t, err)
	assertNextRequestAt(t, "2026-01-01T15:02:01Z", last.NextRequestAt)
	_, body := lastSystemEmail(t, env)
	token := tokenFromEmail(t, body)

	clock.Advance(time.Hour - time.Microsecond)
	limited := signUpHTTP(t, env, email)
	require.Equal(t, http.StatusTooManyRequests, limited.Code)
	assert.Equal(t, "1", limited.Header().Get("Retry-After"))
	assertRefusedAt(t, "2026-01-01T15:02:01Z", limited)
	assert.Empty(t, limited.Header().Get("Set-Cookie"))
	_, err = second.SiteAuthVerificationEmailsCreate(t.Context(), &siteapi.SiteResendVerificationInput{Email: email})
	refused := verificationRefusal(t, err)
	assertNextRequestAt(t, "2026-01-01T15:02:01Z", refused.Response.NextRequestAt)
	assert.Equal(t, siteapi.NewOptInt32(1), refused.RetryAfter)
	landsInFirstWorkspace(t, env, sessionOf(t, verifyIn(t, original, token, "")))
	status := loginStatus(t, env, email, formPassword)
	assert.Equal(t, http.StatusOK, status)

	clock.Advance(time.Microsecond)
	reopened, err := tryResendVerification(t, second, email)
	require.NoError(t, err)
	assertNextRequestAt(t, "2026-01-01T15:03:01Z", reopened.NextRequestAt)
}

func TestTheLinkOpenedInTheSignUpBrowserKeepsThePasswordAndSignsIn(t *testing.T) {
	env := testhelper.Setup(t)
	browser := env.SiteBrowser(t)
	token := signUpIn(t, env, browser, "Grace Hopper", "grace@example.com", formPassword)

	res := verifyIn(t, browser, token, "")

	session := sessionOf(t, res)
	landsInFirstWorkspace(t, env, session)
	login := loginStatus(t, env, "grace@example.com", formPassword)
	assert.Equal(t, http.StatusOK, login)
}

func TestTheLinkInAnotherBrowserWithoutAPasswordNeedsOneAndChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	token := signUpIn(t, env, env.SiteBrowser(t), "Grace Hopper", "grace@example.com", formPassword)
	before := userByEmail(t, env, "grace@example.com")
	mails := env.SystemMail.Messages()

	err := tryVerifyIn(t, env.SiteBrowser(t), token, "")

	testhelper.SiteRefusal(t, err, http.StatusPreconditionRequired)
	after := userByEmail(t, env, "grace@example.com")
	assert.Nil(t, after.EmailVerifiedAt)
	assert.Equal(t, before.PasswordHash, after.PasswordHash)
	assert.Equal(t, before.SessionEpoch, after.SessionEpoch)
	afterMail := env.SystemMail.Messages()
	assert.Equal(t, mails, afterMail, "no welcome yet")
	memberships, err := env.Unscoped.Membership.Query().Where(entmembership.UserID(after.ID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, memberships)

	again := tryVerifyIn(t, env.SiteBrowser(t), token, "grace-password-2")
	assert.NoError(t, again, "the scanner-style request consumed nothing")
}

func TestTheLinkInAnotherBrowserWithAPasswordMakesThatPasswordLiveAndDiscardsTheFormOne(t *testing.T) {
	env := testhelper.Setup(t)
	token := signUpIn(t, env, env.SiteBrowser(t), "Grace Hopper", "grace@example.com", formPassword)

	res := verifyIn(t, env.SiteBrowser(t), token, "grace-password-2")

	session := sessionOf(t, res)
	landsInFirstWorkspace(t, env, session)
	login := loginStatus(t, env, "grace@example.com", "grace-password-2")
	assert.Equal(t, http.StatusOK, login)
	login = loginStatus(t, env, "grace@example.com", formPassword)
	assert.Equal(t, http.StatusUnauthorized, login)
}

// Pre-hijacking: the attacker signs up the victim's address with a password they know;
// the victim follows the mail in their own browser and sets their own.
func TestAnAttackersPasswordNeverGoesLiveWhenTheVictimFollowsTheLink(t *testing.T) {
	env := testhelper.Setup(t)
	attacker := env.SiteBrowser(t)
	token := signUpIn(t, env, attacker, "Victim", "victim@example.com", "attacker-password-1")
	victim := env.SiteBrowser(t)

	testhelper.SiteRefusal(t, tryVerifyIn(t, victim, token, ""), http.StatusPreconditionRequired)
	verifyIn(t, victim, token, "victim-password-1")

	login := loginStatus(t, env, "victim@example.com", "victim-password-1")
	assert.Equal(t, http.StatusOK, login)
	login = loginStatus(t, env, "victim@example.com", "attacker-password-1")
	assert.Equal(t, http.StatusUnauthorized, login)
}

func TestSigningUpTheSameUnverifiedAddressTwiceLeavesOnlyTheLatestMailAndPassword(t *testing.T) {
	clock, env := setupWithClock(t)
	browser := env.SiteBrowser(t)
	first := signUpIn(t, env, browser, "Grace Hopper", "grace@example.com", "first-password-1")
	clock.Advance(time.Minute)
	latest := signUpIn(t, env, browser, "Grace Hopper", "grace@example.com", "latest-password-1")

	testhelper.SiteRefusal(t, tryVerifyIn(t, browser, first, ""), http.StatusBadRequest, "the earlier mail is dead")
	testhelper.SiteRefusal(t, tryVerifyIn(t, browser, first, "attacker-password-1"), http.StatusBadRequest)
	verifyIn(t, browser, latest, "")

	login := loginStatus(t, env, "grace@example.com", "latest-password-1")
	assert.Equal(t, http.StatusOK, login)
	login = loginStatus(t, env, "grace@example.com", "first-password-1")
	assert.Equal(t, http.StatusUnauthorized, login)
}

// ADR 0031: a Verified address answers the same as a new one, cookie included, and its
// password is not stored.
func TestSigningUpAVerifiedAddressSetsTheSameCookieAndStoresNothing(t *testing.T) {
	env := testhelper.Setup(t)
	before, err := env.DB.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	cookieOf := func(email string) *http.Cookie {
		accepted, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
			Name: "Mallory", Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString("mallory-password-1"),
			SignupItems: testhelper.RequiredSignupAnswers(),
		})
		require.NoError(t, err)
		cookie, err := http.ParseSetCookie(accepted.SetCookie.Value)
		require.NoError(t, err)
		return cookie
	}

	fresh := cookieOf("new@example.com")
	taken := cookieOf(fixtures.OwnerJohnEmail)

	assert.Equal(t, fresh.Name, taken.Name)
	assert.Equal(t, fresh.Path, taken.Path)
	assert.Equal(t, fresh.MaxAge, taken.MaxAge)
	assert.Equal(t, fresh.SameSite, taken.SameSite)
	assert.Equal(t, fresh.HttpOnly, taken.HttpOnly)
	assert.Equal(t, fresh.Secure, taken.Secure)
	assert.NotEmpty(t, taken.Value)
	after, err := env.DB.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.Equal(t, before.PasswordHash, after.PasswordHash)
	login := loginStatus(t, env, fixtures.OwnerJohnEmail, "mallory-password-1")
	assert.Equal(t, http.StatusUnauthorized, login)
}

// resendIn asks for the link again from one browser and returns the token of the new mail.
func resendIn(t *testing.T, env *testhelper.TestEnv, browser *siteapi.Client, email string) string {
	t.Helper()
	// test writes: the resend from a browser is the operation under test: both callers assert the link it gives
	_, err := browser.SiteAuthVerificationEmailsCreate(t.Context(), &siteapi.SiteResendVerificationInput{Email: siteapi.EmailAddress(email)})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	return tokenFromEmail(t, body)
}

func TestResendFromTheSignUpBrowserGivesALinkThatKeepsThePasswordAndSignsIn(t *testing.T) {
	clock, env := setupWithClock(t)
	browser := env.SiteBrowser(t)
	signUpIn(t, env, browser, "Grace Hopper", "grace@example.com", formPassword)
	clock.Advance(time.Minute)
	resent := resendIn(t, env, browser, "grace@example.com")

	session := sessionOf(t, verifyIn(t, browser, resent, ""))

	landsInFirstWorkspace(t, env, session)
	login := loginStatus(t, env, "grace@example.com", formPassword)
	assert.Equal(t, http.StatusOK, login)
}

func TestResendFromABrowserWithoutTheCookieGivesALinkThatAsksForAPassword(t *testing.T) {
	clock, env := setupWithClock(t)
	signUpIn(t, env, env.SiteBrowser(t), "Grace Hopper", "grace@example.com", formPassword)
	clock.Advance(time.Minute)
	resent := resendIn(t, env, env.SiteBrowser(t), "grace@example.com")
	browser := env.SiteBrowser(t)

	testhelper.SiteRefusal(t, tryVerifyIn(t, browser, resent, ""), http.StatusPreconditionRequired)
	err := tryVerifyIn(t, browser, resent, "grace-password-2")
	require.NoError(t, err)
	login := loginStatus(t, env, "grace@example.com", formPassword)
	assert.Equal(t, http.StatusUnauthorized, login)
}

// signInUnverified enters the address and the password in browser and is sent to verify the address.
func signInUnverified(t *testing.T, browser *siteapi.Client, email, password string) {
	t.Helper()
	// test writes: the sign-in that marks the browser is the operation under test
	res, err := browser.SiteAuthSessionCreate(t.Context(), &siteapi.SiteLoginInput{Email: email, Password: password})
	require.NoError(t, err)
	require.Equal(t, siteapi.SiteLoginOutcomeUnverified, res.Response.Outcome)
}

// ADR 0358: the password entered at a sign-in stays when the link is opened in that browser,
// the link mailed at Sign-up included.
func TestTheLinkOpenedWhereAnUnverifiedUserSignedInKeepsThePassword(t *testing.T) {
	env := testhelper.Setup(t)
	token := signUpIn(t, env, env.SiteBrowser(t), "Grace Hopper", "grace@example.com", formPassword)
	second := env.SiteBrowser(t)
	signInUnverified(t, second, "grace@example.com", formPassword)

	session := sessionOf(t, verifyIn(t, second, token, ""))

	landsInFirstWorkspace(t, env, session)
	login := loginStatus(t, env, "grace@example.com", formPassword)
	assert.Equal(t, http.StatusOK, login)
}

func TestSigningInWhereTheUserSignedUpKeepsTheFirstLinkWorkingThere(t *testing.T) {
	env := testhelper.Setup(t)
	browser := env.SiteBrowser(t)
	token := signUpIn(t, env, browser, "Grace Hopper", "grace@example.com", formPassword)
	signInUnverified(t, browser, "grace@example.com", formPassword)

	err := tryVerifyIn(t, browser, token, "")

	assert.NoError(t, err)
}

// ADR 0358: a browser stands for the password entered in it. Once another Sign-up of the address
// replaces that password, the link asks this browser for one too.
func TestABrowserDoesNotVouchForAPasswordAnotherSignUpStored(t *testing.T) {
	clock, env := setupWithClock(t)
	owner := env.SiteBrowser(t)
	signUpIn(t, env, owner, "Grace Hopper", "grace@example.com", formPassword)
	signInUnverified(t, owner, "grace@example.com", formPassword)
	clock.Advance(time.Minute)
	signUpIn(t, env, env.SiteBrowser(t), "Mallory", "grace@example.com", "mallory-password-1")
	clock.Advance(time.Minute)
	resent := resendIn(t, env, owner, "grace@example.com")

	testhelper.SiteRefusal(t, tryVerifyIn(t, owner, resent, ""), http.StatusPreconditionRequired)
	verifyIn(t, owner, resent, "grace-password-2")

	login := loginStatus(t, env, "grace@example.com", "mallory-password-1")
	assert.Equal(t, http.StatusUnauthorized, login)
}

// Story 24: verifying ends every session issued before it.
func TestVerifyingEndsASessionIssuedBeforeIt(t *testing.T) {
	env := testhelper.Setup(t)
	token := signUpLink(t, env, "Grace Hopper", "grace@example.com")
	earlier := env.SiteToken(t, "grace@example.com", nil)

	verify(t, env, token, "grace-password-1")

	sessionStatus := workspacesStatus(t, env, earlier)
	assert.Equal(t, http.StatusUnauthorized, sessionStatus)
}

func TestABrowsersCookieDoesNotVouchForAnotherSignUpsLink(t *testing.T) {
	env := testhelper.Setup(t)
	browser := env.SiteBrowser(t)
	token := signUpIn(t, env, browser, "Grace Hopper", "grace@example.com", formPassword)

	// The link of a Sign-up made in another browser still needs a password.
	other := signUpLink(t, env, "Alan Turing", "alan@example.com")
	testhelper.SiteRefusal(t, tryVerifyIn(t, browser, other, ""), http.StatusPreconditionRequired)
	err := tryVerifyIn(t, browser, token, "")
	assert.NoError(t, err)
}
