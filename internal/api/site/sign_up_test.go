package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	entmembership "github.com/getsphericon/sphericon/ent/membership"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

const formPassword = "form-password-1"

type noticeHeader struct{ to, subject string }

func noticeHeaders(messages []messaging.EmailMessage) []noticeHeader {
	return lo.Map(messages, func(mail messaging.EmailMessage, _ int) noticeHeader { return noticeHeader{mail.To, mail.Subject} })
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

func resend(t *testing.T, env *testhelper.TestEnv, email string) error {
	t.Helper()
	// test writes: the resend of the verification mail is the operation under test: every caller asserts the fresh link or the activity it records
	_, err := env.SiteAnonymous(t).SiteAuthVerificationEmailsCreate(t.Context(),
		&siteapi.SiteResendVerificationInput{Email: siteapi.EmailAddress(email)})
	return err
}

func sessionOf(t *testing.T, res *siteapi.SiteVerifyEmailResultHeaders) *http.Cookie {
	t.Helper()
	cookie, err := http.ParseSetCookie(res.SetCookie)
	require.NoError(t, err)
	return cookie
}

// signupMemberships are the ids of the User's Memberships.
func signupMemberships(t *testing.T, env *testhelper.TestEnv, userID int64) []int64 {
	t.Helper()
	ids, err := env.Unscoped.Membership.Query().Where(entmembership.UserID(userID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// signupUserIDs are the ids of the Users with the address.
func signupUserIDs(t *testing.T, env *testhelper.TestEnv, email string) []int64 {
	t.Helper()
	ids, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(email))).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// signupNotices are the headers of the mails sent.
func signupNotices(env *testhelper.TestEnv) []noticeHeader {
	return noticeHeaders(env.SystemMail.Messages())
}

// assertSignUpBrowser checks that a Set-Cookie header marks the Sign-up browser: a cookie of /ui alone,
// for the life of the verification link, that no script and no other site's request reads, Secure as the
// test Instance is. It answers the cookie's value.
func assertSignUpBrowser(t *testing.T, setCookie string) string {
	t.Helper()
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	cookie := signinCookieOf(t, setCookie)
	assert.Equal(t, apiauth.SignUpBrowserCookie, cookie.Name)
	assert.Equal(t, "/ui", cookie.Path)
	assert.Equal(t, 24*60*60, cookie.MaxAge)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, http.SameSiteStrictMode, cookie.SameSite)
	assert.Equal(t, cfg.SecureCookies(), cookie.Secure)
	return cookie.Value
}

// signinVerification reads a verification link as a browser that carries the Sign-up browser cookie
// browser and sends no password.
func signinVerification(t *testing.T, env *testhelper.TestEnv, token, browser string) (users.VerificationLinkRead, error) {
	t.Helper()
	return signinLinks(env).Verification(t.Context(), users.VerificationInput{Token: token, Browser: browser})
}

// The form sends the name as typed (ADR 0206): the User has it without the spaces around it. The mailed
// link and the cookie complete the Sign-up together with no password asked.
func TestSignUpMakesAnUnverifiedUserAndMailsTheLink(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	form := fakeSignUpForm(gofakeit.New(1))
	form.Name, form.Email, form.Password = "  Grace Hopper ", "grace@example.com", siteapi.NewOptString(formPassword)

	accepted, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Timestamp(signinStep.Add(time.Minute)), signinUTC(accepted.Response.NextRequestAt.Value))
	browser := assertSignUpBrowser(t, accepted.SetCookie.Value)
	grace := userByEmail(t, env, "grace@example.com")
	assert.Equal(t, "Grace Hopper", grace.Name)
	assert.Nil(t, grace.EmailVerifiedAt)
	assertSigninPassword(t, env, grace.ID, formPassword)
	memberships := signupMemberships(t, env, grace.ID)
	assert.Empty(t, memberships, "no Workspace yet")
	messages := env.SystemMail.Messages()
	require.Equal(t, []noticeHeader{{"grace@example.com", "Verify your Sphericon email"}}, noticeHeaders(messages))
	link, err := signinVerification(t, env, tokenFromEmail(t, messages[0].Text), browser)
	require.NoError(t, err)
	assert.Equal(t, grace.ID, link.UserID)
	assert.True(t, link.SignUpBrowser)
}

// Every field at fault is named, and the detail names only those; no User or mail exists after.
func TestSignUpRefusesFieldsNoAccountMayHave(t *testing.T) {
	env := testhelper.Setup(t)
	for name, refusal := range map[string]struct {
		name, email, password string
		fields                siteapi.SiteErrorFields
		message               string
	}{
		"a blank name": {
			"  ", "blank@example.com", formPassword,
			siteapi.SiteErrorFields{"name": "name is required"}, "name is required",
		},
		"an address no mail reaches and a short password": {
			"Grace Hopper", "grace@example", "1",
			siteapi.SiteErrorFields{"email": badAddressMessage, "password": shortPasswordMessage}, "check the email and password",
		},
		"every field": {
			" ", "grace@example", "",
			siteapi.SiteErrorFields{"name": "name is required", "email": badAddressMessage, "password": "password is required"},
			"check the name, email and password",
		},
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeSignUpForm(gofakeit.New(1))
			form.Name, form.Email, form.Password = siteapi.UserName(refusal.name), siteapi.EmailAddress(refusal.email), siteapi.NewOptString(refusal.password)

			_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, refusal.fields, refused.Fields)
			assert.Equal(t, refusal.message, testhelper.SiteMessage(refused))
			made := signupUserIDs(t, env, refusal.email)
			assert.Empty(t, made)
			assert.Empty(t, env.SystemMail.Messages())
		})
	}
}

// ADR 0031: a Verified address answers as a new one does (TestSignUpMakesAnUnverifiedUserAndMailsTheLink),
// the cookie and the schedule included. Its owner is told, with no token in the mail, and nothing changes.
func TestSignUpOfAVerifiedAddressTellsItsOwnerAndStoresNothing(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	form := fakeSignUpForm(gofakeit.New(1))
	form.Name, form.Email = "Mallory", fixtures.OwnerJohnEmail

	accepted, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Timestamp(signinStep.Add(time.Minute)), signinUTC(accepted.Response.NextRequestAt.Value))
	assertSignUpBrowser(t, accepted.SetCookie.Value)
	messages := env.SystemMail.Messages()
	require.Equal(t, []noticeHeader{{fixtures.OwnerJohnEmail, "Someone tried to use your email on Sphericon"}}, noticeHeaders(messages))
	assert.NotContains(t, messages[0].Text, "token=", "a notice must never carry a token")
	assert.Contains(t, messages[0].Text, "/sign-in")
	assert.Contains(t, messages[0].Text, "/forgot-password")
	john := env.User(t, fixtures.OwnerJohnID)
	assert.Equal(t, fixtures.OwnerJohnName, john.Name)
	assertSigninPassword(t, env, fixtures.OwnerJohnID, fixtures.OwnerJohnPassword)
}

// The test Instance is served over HTTP, where neither cookie is Secure: over HTTPS both are, so the flag
// does not tell a Taken address either.
func TestSignUpCookieIsSecureOverHTTPSWhetherTheAddressIsNewOrTaken(t *testing.T) {
	for name, email := range map[string]siteapi.EmailAddress{"a new address": "grace@example.com", "a Taken address": fixtures.OwnerJohnEmail} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.AppURL = origin.HTTPS("app.example.com") }))
			form := fakeSignUpForm(gofakeit.New(1))
			form.Email = email

			accepted, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

			require.NoError(t, err)
			cookie := signinCookieOf(t, accepted.SetCookie.Value)
			assert.Equal(t, apiauth.SignUpBrowserCookie, cookie.Name)
			assert.True(t, cookie.Secure)
		})
	}
}

// Only the latest password and mail stand: a link mailed before is bound to the password it replaced
// (TestVerifyLinkRefusesOneThatDoesNotStand).
func TestSignUpOfAnUnverifiedAddressAgainReplacesThePasswordAndKeepsTheName(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeSignUpForm(gofakeit.New(1))
	form.Name, form.Email, form.Password = "Mallory", fixtures.SignetUnverifiedUllaEmail, siteapi.NewOptString("latest-password-1")

	accepted, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	browser := assertSignUpBrowser(t, accepted.SetCookie.Value)
	ulla := env.User(t, fixtures.SignetUnverifiedUllaID)
	assert.Equal(t, fixtures.SignetUnverifiedUllaName, ulla.Name)
	assert.Nil(t, ulla.EmailVerifiedAt)
	assertSigninPassword(t, env, fixtures.SignetUnverifiedUllaID, "latest-password-1")
	messages := env.SystemMail.Messages()
	require.Equal(t, []noticeHeader{{fixtures.SignetUnverifiedUllaEmail, "Verify your Sphericon email"}}, noticeHeaders(messages))
	link, err := signinVerification(t, env, tokenFromEmail(t, messages[0].Text), browser)
	require.NoError(t, err)
	assert.True(t, link.SignUpBrowser)
}

// ADR 0158: with the gate off nobody proved the address.
func TestSignUpWithTheGateOffMakesAVerifiedUserWithNoLinkAndNoCookie(t *testing.T) {
	env := gateOff(t)
	form := fakeSignUpForm(gofakeit.New(1))
	form.Email, form.Password = "grace@example.com", siteapi.NewOptString(formPassword)

	accepted, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, &siteapi.SiteVerificationRequestAcceptedHeaders{}, accepted)
	grace := userByEmail(t, env, "grace@example.com")
	assert.NotNil(t, grace.EmailVerifiedAt)
	assert.Nil(t, grace.EmailProvenAt)
	assertSigninPassword(t, env, grace.ID, formPassword)
	memberships := signupMemberships(t, env, grace.ID)
	assert.Empty(t, memberships)
	assert.Equal(t, []noticeHeader{{"grace@example.com", "Welcome to Sphericon"}}, signupNotices(env))
}

func TestSignUpWithTheGateOffRefusals(t *testing.T) {
	env := gateOff(t)
	for name, refusal := range map[string]struct {
		email, password string
		status          int
		made            []int64
	}{
		"without a password": {"grace@example.com", "", http.StatusBadRequest, nil},
		"of a Taken address": {fixtures.OwnerJohnEmail, formPassword, http.StatusConflict, []int64{fixtures.OwnerJohnID}},
	} {
		t.Run(name, func(t *testing.T) {
			err := trySignUpWithPassword(t, env, "Mallory", refusal.email, refusal.password)

			testhelper.SiteRefusal(t, err, refusal.status)
			made := signupUserIDs(t, env, refusal.email)
			assert.Equal(t, refusal.made, made)
			assertSigninPassword(t, env, fixtures.OwnerJohnID, fixtures.OwnerJohnPassword)
			assert.Empty(t, env.SystemMail.Messages())
		})
	}
}

// The pre-hijacking shape: the User exists with a password the attacker knows. The right password gives no
// session and no challenge of a Second factor, Uma's included. The browser it was entered in vouches for it when
// the link is opened there (ADR 0358).
func TestLoginSendsAnUnverifiedUserToVerifyAndMarksTheBrowser(t *testing.T) {
	env := testhelper.Setup(t)
	for name, person := range map[string]struct {
		id              int64
		email, password string
	}{
		"with a password alone": {fixtures.SignetUnverifiedUllaID, fixtures.SignetUnverifiedUllaEmail, fixtures.SignetUnverifiedUllaPassword},
		"with a Second factor":  {fixtures.UnverifiedUmaID, fixtures.UnverifiedUmaEmail, fixtures.UnverifiedUmaPassword},
	} {
		t.Run(name, func(t *testing.T) {
			form := &siteapi.SiteLoginInput{Email: person.email, Password: person.password}

			login, err := env.SiteAnonymous(t).SiteAuthSessionCreate(t.Context(), form)

			require.NoError(t, err)
			assert.Equal(t, siteapi.SiteLoginResult{Outcome: siteapi.SiteLoginOutcomeUnverified}, login.Response)
			browser := assertSignUpBrowser(t, login.SetCookie.Value)
			link, err := signinVerification(t, env, signinVerifyToken(t, env, person.id), browser)
			require.NoError(t, err)
			assert.True(t, link.SignUpBrowser)
		})
	}
}

func TestLoginRefusesAnUnverifiedUserAWrongPasswordAsAnyOther(t *testing.T) {
	env := testhelper.Setup(t)

	refused := postLogin(t, env, fixtures.SignetUnverifiedUllaEmail, "wrong password")

	assert.Equal(t, http.StatusUnauthorized, refused.Code)
	expected, err := json.Marshal(&siteapi.SiteError{Form: siteapi.NewOptString("invalid email or password"), Fields: siteapi.SiteErrorFields{}})
	require.NoError(t, err)
	assert.JSONEq(t, string(expected), refused.Body.String())
	assert.Empty(t, refused.Header().Values("Set-Cookie"))
}

func TestLoginWithTheGateOffHasNoVerificationCheck(t *testing.T) {
	env := gateOff(t)
	form := &siteapi.SiteLoginInput{Email: fixtures.VirtuconOwnerVeraEmail, Password: fixtures.VirtuconOwnerVeraPassword}

	login, err := env.SiteAnonymous(t).SiteAuthSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteLoginResult{Outcome: siteapi.SiteLoginOutcomeSession}, login.Response)
	session := signinSessionOf(t, env, login.SetCookie.Value)
	assert.Equal(t, signinSession{UserID: fixtures.VirtuconOwnerVeraID, Method: sessions.MethodPassword}, session)
}

// Pre-hijacking: whoever signed the address up knows its first password. The person who reads the mail sets
// their own, and the first one never goes live; every session of before ends (stories 18 and 24). The link
// makes no Workspace, so the session lands nowhere until the Organization is named.
func TestVerifyLinkInAnotherBrowserMakesThePasswordSentThereLive(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeVerifyEmailForm(gofakeit.New(1), signinVerifyToken(t, env, fixtures.SignetUnverifiedUllaID))
	form.Password = siteapi.NewOptString("ulla-password-2")

	verified, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteVerifyEmailResult{LandingWorkspaceID: siteapi.NilEntityID{Null: true}}, verified.Response)
	session := signinSessionOf(t, env, verified.SetCookie)
	assert.Equal(t, signinSession{UserID: fixtures.SignetUnverifiedUllaID, Epoch: 1, Method: sessions.MethodEmail}, session)
	ulla := env.User(t, fixtures.SignetUnverifiedUllaID)
	assert.NotNil(t, ulla.EmailVerifiedAt)
	assert.NotNil(t, ulla.EmailProvenAt)
	assert.NotNil(t, ulla.SignupSurveyDueAt, "the Sign-up survey is still owed")
	assert.Equal(t, int64(1), ulla.SessionEpoch)
	assertSigninPassword(t, env, fixtures.SignetUnverifiedUllaID, "ulla-password-2")
	memberships := signupMemberships(t, env, fixtures.SignetUnverifiedUllaID)
	assert.Empty(t, memberships)
	assert.Equal(t, []noticeHeader{{fixtures.SignetUnverifiedUllaEmail, "Welcome to Sphericon"}}, signupNotices(env))
}

func TestVerifyLinkInTheSignUpBrowserKeepsThePasswordAndSignsIn(t *testing.T) {
	env := testhelper.Setup(t)
	form := &siteapi.SiteVerifyEmailInput{Token: signinVerifyToken(t, env, fixtures.SignetUnverifiedUllaID)}
	params := siteapi.SiteAuthEmailVerificationsCreateParams{SIGNUPBROWSER: signinOwnBrowser(t, env, fixtures.SignetUnverifiedUllaID)}

	verified, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, verified.Response.LandingWorkspaceID.Null)
	session := signinSessionOf(t, env, verified.SetCookie)
	assert.Equal(t, signinSession{UserID: fixtures.SignetUnverifiedUllaID, Epoch: 1, Method: sessions.MethodEmail}, session)
	ulla := env.User(t, fixtures.SignetUnverifiedUllaID)
	assert.NotNil(t, ulla.EmailVerifiedAt)
	assertSigninPassword(t, env, fixtures.SignetUnverifiedUllaID, fixtures.SignetUnverifiedUllaPassword)
}

// A browser stands for the password entered in it (ADR 0358), and for no other. The scanner-style request
// consumes nothing: the link still stands.
func TestVerifyLinkAsksEveryOtherBrowserForAPasswordAndChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	formerPassword, err := signinLinks(env).SignUpBrowser("the hash of a password another Sign-up replaced")
	require.NoError(t, err)
	before := env.User(t, fixtures.SignetUnverifiedUllaID)
	for name, browser := range map[string]siteapi.OptString{
		"one with no cookie":                           {},
		"the Sign-up browser of another User":          signinOwnBrowser(t, env, fixtures.VictimGmailSquatterID),
		"one a password replaced since was entered in": siteapi.NewOptString(formerPassword),
	} {
		t.Run(name, func(t *testing.T) {
			token := signinVerifyToken(t, env, fixtures.SignetUnverifiedUllaID)
			form := &siteapi.SiteVerifyEmailInput{Token: token}
			params := siteapi.SiteAuthEmailVerificationsCreateParams{SIGNUPBROWSER: browser}

			_, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusPreconditionRequired)
			ulla := env.User(t, fixtures.SignetUnverifiedUllaID)
			assert.Nil(t, ulla.EmailVerifiedAt)
			assert.Equal(t, before.PasswordHash, ulla.PasswordHash)
			assert.Equal(t, before.SessionEpoch, ulla.SessionEpoch)
			memberships := signupMemberships(t, env, fixtures.SignetUnverifiedUllaID)
			assert.Empty(t, memberships)
			assert.Empty(t, env.SystemMail.Messages(), "no welcome yet")
			_, err = signinVerification(t, env, token, signinOwnBrowser(t, env, fixtures.SignetUnverifiedUllaID).Value)
			assert.NoError(t, err)
		})
	}
}

// A link stands for one address and one password, and works once: a replayed one sets no password. then makes
// the User the one the link was mailed to.
func TestVerifyLinkRefusesOneThatDoesNotStand(t *testing.T) {
	env := testhelper.Setup(t)
	for name, link := range map[string]struct {
		userID int64
		then   func(u *ent.User)
	}{
		"mailed to an address changed since":     {fixtures.SignetUnverifiedUllaID, func(u *ent.User) { u.Email = "ulla@elsewhere.example" }},
		"mailed before another password was set": {fixtures.SignetUnverifiedUllaID, func(u *ent.User) { u.PasswordHash = "an-earlier-hash" }},
		"used already, its User being Verified":  {fixtures.SignetSpentSteveID, func(*ent.User) {}},
	} {
		t.Run(name, func(t *testing.T) {
			before, mailed := env.User(t, link.userID), env.User(t, link.userID)
			link.then(mailed)
			token, err := signinLinks(env).VerificationLink(mailed)
			require.NoError(t, err)
			form := fakeVerifyEmailForm(gofakeit.New(1), token)

			_, err = env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			after := env.User(t, link.userID)
			assert.Equal(t, before.EmailVerifiedAt, after.EmailVerifiedAt)
			assert.Equal(t, before.PasswordHash, after.PasswordHash)
			assert.Equal(t, before.SessionEpoch, after.SessionEpoch)
		})
	}
}

// An Unverified User who lost the verification mail can recover through a password reset: the reset link
// reaches the same inbox, so it proves the address too (ADR 0030).
func TestPasswordResetCompletesTheSignUpOfAnUnverifiedUser(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakePasswordResetForm(gofakeit.New(1), signinResetToken(t, env, fixtures.SignetUnverifiedUllaID))
	form.Password, form.SignupItems = "ulla-password-2", testhelper.RequiredSignupAnswers()

	err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

	require.NoError(t, err)
	ulla := env.User(t, fixtures.SignetUnverifiedUllaID)
	assert.NotNil(t, ulla.EmailVerifiedAt)
	assert.NotNil(t, ulla.EmailProvenAt)
	assertSigninPassword(t, env, fixtures.SignetUnverifiedUllaID, "ulla-password-2")
	memberships := signupMemberships(t, env, fixtures.SignetUnverifiedUllaID)
	assert.Empty(t, memberships)
	assert.Equal(t, []noticeHeader{{fixtures.SignetUnverifiedUllaEmail, "Welcome to Sphericon"}}, signupNotices(env))
}

// The reset of a Verified User is only a password change: no second Workspace, no welcome. The link
// proves an address nobody had proved.
func TestPasswordResetOfAVerifiedUserIsOnlyAPasswordChange(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakePasswordResetForm(gofakeit.New(1), signinResetToken(t, env, fixtures.OwnerJohnID))
	before := signupMemberships(t, env, fixtures.OwnerJohnID)

	err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

	require.NoError(t, err)
	assert.Equal(t, []noticeHeader{{fixtures.OwnerJohnEmail, "Your Sphericon password changed"}}, signupNotices(env))
	after := signupMemberships(t, env, fixtures.OwnerJohnID)
	assert.ElementsMatch(t, before, after)
	john := env.User(t, fixtures.OwnerJohnID)
	assert.NotNil(t, john.EmailProvenAt)
}

// The fresh link is one more of the same password: opened in the Sign-up browser it keeps it, and any other
// browser is asked for one (TestVerifyLinkAsksEveryOtherBrowserForAPasswordAndChangesNothing).
func TestResendMailsAFreshLinkOfTheSamePassword(t *testing.T) {
	env := testhelper.Setup(t)

	err := resend(t, env, fixtures.SignetUnverifiedUllaEmail)

	require.NoError(t, err)
	messages := env.SystemMail.Messages()
	require.Equal(t, []noticeHeader{{fixtures.SignetUnverifiedUllaEmail, "Verify your Sphericon email"}}, noticeHeaders(messages))
	browser := signinOwnBrowser(t, env, fixtures.SignetUnverifiedUllaID)
	link, err := signinVerification(t, env, tokenFromEmail(t, messages[0].Text), browser.Value)
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.SignetUnverifiedUllaID), link.UserID)
	assert.True(t, link.SignUpBrowser)
	assertSigninPassword(t, env, fixtures.SignetUnverifiedUllaID, fixtures.SignetUnverifiedUllaPassword)
}

// The answer never tells whether the address has an account: only the mail differs. The harness switches the
// configurable limits off, so the tests of the budget set the Instance's default of three an hour.
func TestResendGivesEveryKindOfAddressTheSameSchedule(t *testing.T) {
	for name, address := range map[string]struct {
		email   string
		notices []noticeHeader
	}{
		"of nobody":             {"nobody@example.com", []noticeHeader{}},
		"of a Verified User":    {fixtures.OwnerJohnEmail, []noticeHeader{}},
		"of an Unverified User": {fixtures.FreshUnverifiedUserEmail, []noticeHeader{{fixtures.FreshUnverifiedUserEmail, "Verify your Sphericon email"}}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return signinStep }), testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 3}))

			accepted, err := tryResendVerification(t, env.SiteAnonymous(t), address.email)

			require.NoError(t, err)
			assert.Equal(t, siteapi.Timestamp(signinStep.Add(time.Minute)), signinUTC(accepted.NextRequestAt.Value))
			assert.Equal(t, address.notices, signupNotices(env))
		})
	}
}

// The mail that spends the budget says so: the next one waits for the hour, in whole seconds rounded up.
func TestResendOfTheLastMailOfTheHourWaitsOutTheHour(t *testing.T) {
	at := signinStep.Add(123456 * time.Microsecond)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }), testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 1}))

	accepted, err := tryResendVerification(t, env.SiteAnonymous(t), fixtures.FreshUnverifiedUserEmail)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Timestamp(signinStep.Add(time.Hour+time.Second)), signinUTC(accepted.NextRequestAt.Value))
}

// signupAttemptsAt is the moment of the attempts in fixtures/auth_attempts.yml.
func signupAttemptsAt(env *testhelper.TestEnv) time.Time {
	return env.FixturesNow().Truncate(time.Second).UTC()
}

// signupEnvAfterNow is an Instance with the default mail budget whose clock stands after past the moment of
// the attempts in fixtures/auth_attempts.yml, which are stored in whole seconds.
func signupEnvAfterNow(t *testing.T, after time.Duration) *testhelper.TestEnv {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 3}))
	clock.Set(signupAttemptsAt(env).Add(after))
	return env
}

// signupWaits are the addresses that must wait for another verification mail, by why: when one was asked
// for (after the fixtures' now), how long is left and when it reopens. An address is one in any case.
var signupWaits = map[string]struct {
	email      string
	after      time.Duration
	retryAfter int32
	reopens    time.Duration
}{
	"a minute after a mail":                {"WAITING@signet.test", 20 * time.Second, 40, time.Minute},
	"an hour after the last of the budget": {fixtures.SignetSpentSteveEmail, time.Hour - time.Microsecond, 1, time.Hour},
}

// assertSignupWait checks a 429 of a verification mail: the wait in its header and body, and when it ends.
func assertSignupWait(t *testing.T, err error, retryAfter int32, reopens time.Time) {
	t.Helper()
	var refused *siteapi.SiteErrorStatusCodeWithHeaders
	require.ErrorAs(t, err, &refused)
	assert.Equal(t, http.StatusTooManyRequests, refused.StatusCode)
	assert.Equal(t, siteapi.NewOptInt32(retryAfter), refused.RetryAfter)
	assert.Equal(t, siteapi.NewOptInt32(retryAfter), refused.Response.RetryAfter)
	assert.Equal(t, siteapi.Timestamp(reopens), signinUTC(refused.Response.NextRequestAt.Value))
}

// The Sign-up and the resend count together, whichever browser asks, and a refused Sign-up stores nothing.
func TestSignUpWaitsForTheNextVerificationMail(t *testing.T) {
	for name, wait := range signupWaits {
		t.Run(name, func(t *testing.T) {
			env := signupEnvAfterNow(t, wait.after)
			form := fakeSignUpForm(gofakeit.New(1))
			form.Email = siteapi.EmailAddress(wait.email)

			_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

			assertSignupWait(t, err, wait.retryAfter, signupAttemptsAt(env).Add(wait.reopens))
			assert.Empty(t, env.SystemMail.Messages())
			waiting := signupUserIDs(t, env, "waiting@signet.test")
			assert.Empty(t, waiting)
			assertSigninPassword(t, env, fixtures.SignetSpentSteveID, fixtures.SignetSpentStevePassword)
		})
	}
}

func TestResendWaitsForTheNextVerificationMail(t *testing.T) {
	for name, wait := range signupWaits {
		t.Run(name, func(t *testing.T) {
			env := signupEnvAfterNow(t, wait.after)

			_, err := tryResendVerification(t, env.SiteAnonymous(t), wait.email)

			assertSignupWait(t, err, wait.retryAfter, signupAttemptsAt(env).Add(wait.reopens))
			assert.Empty(t, env.SystemMail.Messages())
		})
	}
}

// Both waits start a new minute once they end; the hour starts a new budget.
func TestResendIsGrantedOnceTheWaitEnds(t *testing.T) {
	for name, wait := range signupWaits {
		t.Run(name, func(t *testing.T) {
			env := signupEnvAfterNow(t, wait.reopens)

			accepted, err := tryResendVerification(t, env.SiteAnonymous(t), wait.email)

			require.NoError(t, err)
			next := signupAttemptsAt(env).Add(wait.reopens + time.Minute)
			assert.Equal(t, siteapi.Timestamp(next), signinUTC(accepted.NextRequestAt.Value))
		})
	}
}

// Penny's address has had its verification mails of the hour (fixtures/auth_attempts.yml), and a password
// reset counts apart.
func TestASpentVerificationBudgetLeavesThePasswordResetItsOwn(t *testing.T) {
	env := signupEnvAfterNow(t, 0)
	form := &siteapi.SiteForgotPasswordInput{Email: fixtures.SignetPendingPennyEmail}

	err := env.SiteAnonymous(t).SiteAuthPasswordResetsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, []noticeHeader{{fixtures.SignetPendingPennyEmail, "Reset your Sphericon password"}}, signupNotices(env))
}
