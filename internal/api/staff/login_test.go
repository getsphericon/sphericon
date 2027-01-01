package staff_test

import (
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
	"github.com/getsphericon/sphericon/ent/instanceauditentry"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The core /ui-staff surface runs on every Instance without a License key (ADR 0063), so every
// test here runs unlicensed unless it says otherwise.

type harness struct {
	env   *testhelper.TestEnv
	clock *testhelper.Clock
}

// newHarness is a self-hosted Instance without a License key (a saas one refuses to start
// without the `staff` feature).
func newHarness(t *testing.T, opts ...testhelper.Option) *harness {
	t.Helper()
	return newLicensedHarness(t, append([]testhelper.Option{testhelper.WithoutLicense(), testhelper.WithMode(config.ModeSelfHosted)}, opts...)...)
}

// newLicensedHarness is an Instance licensed for the Staff console.
func newLicensedHarness(t *testing.T, opts ...testhelper.Option) *harness {
	t.Helper()
	c := testhelper.NewClock(time.Now())
	return &harness{env: testhelper.Setup(t, append([]testhelper.Option{testhelper.WithClock(c.Now)}, opts...)...), clock: c}
}

// code is the authenticator code of secret at the env clock.
func (h *harness) code(t *testing.T, secret string) string {
	t.Helper()
	return testhelper.TOTPCode(t, secret, h.clock.Now())
}

// signedIn is the session cookie of an enrolled Staff member for a test that only needs one: the
// Instance's issuer signs it on the harness clock, with no login.
func (h *harness) signedIn(t *testing.T, email string) *http.Cookie {
	t.Helper()
	return h.env.StaffSessionFor(t, email)
}

// actor is the core /ui-staff client of the fixture Staff member, signed in.
func (h *harness) actor(t *testing.T, email string) *staffapi.Client {
	t.Helper()
	cookie := h.signedIn(t, email)
	return h.env.StaffWithToken(t, cookie.Value)
}

// staff is the Staff member module, for the state a request starts from that no row holds.
func (h *harness) staff() *staffmembers.Module {
	return testhelper.Module[*staffmembers.Module](h.env)
}

// session is the session behind cookie, as the security handler reads it: what the module takes to
// act as its Staff member.
func (h *harness) session(t *testing.T, cookie *http.Cookie) *staffmembers.AuthenticatedSession {
	t.Helper()
	session, err := h.staff().Sessions().Verify(t.Context(), cookie.Value)
	require.NoError(t, err)
	return session
}

// loginChallenge is the challenge the password step grants: a signed token no row holds.
func (h *harness) loginChallenge(t *testing.T, email, password string) string {
	t.Helper()
	// test writes: the challenge is a credential the test mints, no fixture row can hold it
	step, err := h.staff().CheckPassword(t.Context(), email, password)
	require.NoError(t, err)
	return step.Challenge
}

// spendCode signs the member in with code, so that the code and the challenge are spent.
func (h *harness) spendCode(t *testing.T, challenge, code string) {
	t.Helper()
	// test writes: the accepted code is part of the rule under test, what is refused once it is spent
	_, err := h.staff().Complete(t.Context(), challenge, code)
	require.NoError(t, err)
}

// member is the Staff member's row.
func (h *harness) member(t *testing.T, id int64) *ent.StaffMember {
	t.Helper()
	row, err := h.env.DB.StaffMember.Get(t.Context(), id)
	require.NoError(t, err)
	return row
}

// staffAudit is what the Instance audit log holds of one change: who made it (0 for the Instance)
// and its diff as JSON.
type staffAudit struct {
	By   int64
	Diff string
}

// auditLog is the Instance audit log's entries of action, oldest first.
func (h *harness) auditLog(t *testing.T, action string) []staffAudit {
	t.Helper()
	rows, err := h.env.DB.InstanceAuditEntry.Query().
		Where(instanceauditentry.Action(action)).
		Order(ent.Asc(instanceauditentry.FieldID)).
		All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(row *ent.InstanceAuditEntry, _ int) staffAudit {
		return staffAudit{By: lo.FromPtr(row.StaffMemberID), Diff: testhelper.Document(t, row.Diff)}
	})
}

func parseCookie(t *testing.T, setCookie string) *http.Cookie {
	t.Helper()
	cookie, err := http.ParseSetCookie(setCookie)
	require.NoError(t, err, "the header sets one cookie")
	return cookie
}

// requireProblem fails unless err is a refusal with status and a problem body carrying it, and
// returns the problem.
func requireProblem(t *testing.T, err error, status int) staffapi.ProblemDetails {
	t.Helper()
	problem := testhelper.StaffRefusal(t, err, status)
	assert.Equal(t, status, int(problem.Status.Value))
	return problem
}

// requireReconfirmation fails unless err is the refusal that asks for a fresh authenticator code.
func requireReconfirmation(t *testing.T, err error) {
	t.Helper()
	p := requireProblem(t, err, http.StatusForbidden)
	assert.Equal(t, staffapi.ProblemCodeStaffTotpReconfirmationRequired, p.Code)
}

func get(t *testing.T, h http.Handler, path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	return testhelper.ServeHandler(h, req)
}

func post(t *testing.T, h http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return testhelper.ServeHandler(h, req)
}

func TestWithoutALicenseTheEnterpriseRoutesAnswer404(t *testing.T) {
	for _, path := range []string{"/ui-staff/workspaces", applink.At(paths.Staff, "workspaces", testhelper.ID(fixtures.AcmeID)).String(), applink.At(paths.Staff, "workspaces", testhelper.ID(fixtures.AcmeID), "audit-entries").String(), "/ui-staff/sign-up-survey", "/ui-staff/unknown"} {
		t.Run(path, func(t *testing.T) {
			h := newHarness(t)
			cookie := h.signedIn(t, fixtures.StaffEnrolledEmail)

			rec := get(t, h.env.Server, path, cookie)

			assert.Equal(t, http.StatusNotFound, rec.Code)
			assert.NotContains(t, rec.Header().Get("Content-Type"), "text/html", "must not fall through to the SPA shell")
		})
	}
}

func TestWithoutALicenseTheCoreRoutesAnswer(t *testing.T) {
	h := newHarness(t)
	cookie := h.signedIn(t, fixtures.StaffEnrolledEmail)

	rec := get(t, h.env.Server, "/ui-staff/me", cookie)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestWithoutAStaffSecretTheWholeSurfaceIs404(t *testing.T) {
	for _, path := range []string{"/ui-staff/me", "/ui-staff/session/second-factor", "/ui-staff/instance", "/ui-staff/workspaces"} {
		t.Run(path, func(t *testing.T) {
			h := newHarness(t, testhelper.WithoutStaffSecret())

			rec := get(t, h.env.Server, path)

			assert.Equal(t, http.StatusNotFound, rec.Code)
			assert.NotContains(t, rec.Header().Get("Content-Type"), "text/html", "must not fall through to the SPA shell")
		})
	}
}

func TestWithoutAStaffSecretNoStaffMemberCanSignIn(t *testing.T) {
	h := newHarness(t, testhelper.WithoutStaffSecret())
	form := &staffapi.StaffLoginInput{Email: fixtures.StaffEnrolledEmail, Password: fixtures.StaffEnrolledPassword}

	rec := post(t, h.env.Server, "/ui-staff/session", testhelper.JSONOf(t, form))

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestAnAnonymousRequestToTheSurfaceIs401(t *testing.T) {
	h := newHarness(t)
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffMeGet(t.Context())

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestAWrongPasswordAndAnUnknownEmailAnswerTheSame401(t *testing.T) {
	tests := map[string]staffapi.StaffLoginInput{
		"a wrong password": {Email: fixtures.StaffEnrolledEmail, Password: "not-the-password"},
		"an unknown email": {Email: "nobody@sphericon.test", Password: fixtures.StaffEnrolledPassword},
	}
	for name, form := range tests {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			anonymous := h.env.StaffAnonymous(t)

			_, err := anonymous.StaffSessionCreate(t.Context(), &form)

			problem := requireProblem(t, err, http.StatusUnauthorized)
			assert.Equal(t, staffapi.ProblemCodeUnauthorized, problem.Code)
			assert.Equal(t, "invalid email or password", problem.Detail.Value)
			assert.Empty(t, problem.Errors)
		})
	}
}

func TestThePasswordAloneGivesAChallengeAndNoSession(t *testing.T) {
	h := newHarness(t)
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffLoginInput{Email: fixtures.StaffEnrolledEmail, Password: fixtures.StaffEnrolledPassword}

	result, err := anonymous.StaffSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffLoginOutcomeChallenge, result.Outcome)
	assert.NotEmpty(t, result.Challenge)
	assert.Equal(t, int32(300), result.ChallengeLifetimeSeconds)
	assert.False(t, result.Enrolment.Set, "an enrolled StaffMember is not shown a secret")
}

// The session lives four hours, shorter than a customer's, with no "remember me".
func TestTheSecondStepWithATOTPCodeStartsASession(t *testing.T) {
	h := newHarness(t)
	h.clock.Set(h.clock.Now().Truncate(time.Second))
	form := &staffapi.StaffSecondFactorInput{
		Challenge: h.loginChallenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword),
		Code:      h.code(t, fixtures.StaffEnrolledTotpSecret),
	}
	anonymous := h.env.StaffAnonymous(t)

	result, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, staffapi.EmailAddress(fixtures.StaffEnrolledEmail), result.Response.Email)
	cookie := parseCookie(t, result.SetCookie)
	assert.Equal(t, "STAFF_JWT", cookie.Name)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, int((4 * time.Hour).Seconds()), cookie.MaxAge)
	session := h.session(t, cookie)
	assert.Equal(t, int64(fixtures.StaffEnrolledID), session.Member.ID, "the cookie authorizes the StaffMember")
}

func TestASessionEndsWithItsLifetime(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	h.clock.Advance(4*time.Hour + time.Second)

	_, err := staff.StaffMeGet(t.Context())

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestTheSecondStepRejectsAWrongCodeWithoutASession(t *testing.T) {
	h := newHarness(t)
	form := &staffapi.StaffSecondFactorInput{
		Challenge: h.loginChallenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword), Code: "000000",
	}
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
	member := h.member(t, fixtures.StaffEnrolledID)
	assert.Equal(t, int64(0), member.TotpLastStep)
}

func TestAReplayedCodeIsRejected(t *testing.T) {
	h := newHarness(t)
	code := h.code(t, fixtures.StaffEnrolledTotpSecret)
	h.spendCode(t, h.loginChallenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword), code)
	form := &staffapi.StaffSecondFactorInput{
		Challenge: h.loginChallenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword), Code: code,
	}
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestASpentChallengeIsRejected(t *testing.T) {
	h := newHarness(t)
	challenge := h.loginChallenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword)
	h.spendCode(t, challenge, h.code(t, fixtures.StaffEnrolledTotpSecret))
	h.clock.Advance(time.Minute)
	form := &staffapi.StaffSecondFactorInput{Challenge: challenge, Code: h.code(t, fixtures.StaffEnrolledTotpSecret)}
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestAnExpiredChallengeIsRejected(t *testing.T) {
	h := newHarness(t)
	challenge := h.loginChallenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword)
	h.clock.Advance(301 * time.Second)
	form := &staffapi.StaffSecondFactorInput{Challenge: challenge, Code: h.code(t, fixtures.StaffEnrolledTotpSecret)}
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestAFirstLoginIsAskedToEnrolATOTP(t *testing.T) {
	h := newHarness(t)
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffLoginInput{Email: fixtures.StaffFreshEmail, Password: fixtures.StaffFreshPassword}

	result, err := anonymous.StaffSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffLoginOutcomeEnrolment, result.Outcome)
	require.True(t, result.Enrolment.Set)
	assert.NotEmpty(t, result.Enrolment.Value.Secret)
	assert.True(t, strings.HasPrefix(result.Enrolment.Value.URI, "otpauth://totp/"))
	row := h.member(t, fixtures.StaffFreshID)
	assert.NotEmpty(t, row.TotpSecretEncrypted)
	assert.Nil(t, row.TotpConfirmedAt)
}

func TestAWrongCodeEnrolsNothing(t *testing.T) {
	h := newHarness(t)
	form := &staffapi.StaffSecondFactorInput{
		Challenge: h.loginChallenge(t, fixtures.StaffPendingEnrolmentEmail, fixtures.StaffPendingEnrolmentPassword), Code: "000000",
	}
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
	member := h.member(t, fixtures.StaffPendingEnrolmentID)
	assert.Nil(t, member.TotpConfirmedAt)
}

func TestTheConfirmingCodeEnrolsTheTOTPAndStartsASession(t *testing.T) {
	h := newHarness(t)
	form := &staffapi.StaffSecondFactorInput{
		Challenge: h.loginChallenge(t, fixtures.StaffPendingEnrolmentEmail, fixtures.StaffPendingEnrolmentPassword),
		Code:      h.code(t, fixtures.StaffPendingEnrolmentTotpSecret),
	}
	anonymous := h.env.StaffAnonymous(t)

	result, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	require.NoError(t, err)
	session := h.session(t, parseCookie(t, result.SetCookie))
	assert.Equal(t, int64(fixtures.StaffPendingEnrolmentID), session.Member.ID)
	assert.NotNil(t, session.Member.TotpConfirmedAt, "enrolled once, challenged from then on")
}

func TestLogoutClearsTheCookieAndEndsTheSessionServerSide(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	out, err := staff.StaffSessionDelete(t.Context())

	require.NoError(t, err)
	cleared := parseCookie(t, out.SetCookie)
	assert.Equal(t, "STAFF_JWT", cleared.Name)
	assert.Empty(t, cleared.Value)
	assert.Negative(t, cleared.MaxAge)
	member := h.member(t, fixtures.StaffEnrolledID)
	assert.Equal(t, int64(1), member.SessionEpoch, "a token copied elsewhere stops verifying")
}

func TestLogoutNeedsASession(t *testing.T) {
	h := newHarness(t)
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffSessionDelete(t.Context())

	requireProblem(t, err, http.StatusUnauthorized)
}

// A second password login cannot swap the secret the Staff member may already have enrolled.
func TestARepeatedPasswordStepKeepsTheSamePendingSecret(t *testing.T) {
	h := newHarness(t)
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffLoginInput{Email: fixtures.StaffPendingEnrolmentEmail, Password: fixtures.StaffPendingEnrolmentPassword}
	before := h.member(t, fixtures.StaffPendingEnrolmentID)

	result, err := anonymous.StaffSessionCreate(t.Context(), form)

	require.NoError(t, err)
	require.True(t, result.Enrolment.Set)
	assert.Equal(t, fixtures.StaffPendingEnrolmentTotpSecret, result.Enrolment.Value.Secret)
	assert.Contains(t, result.Enrolment.Value.URI, fixtures.StaffPendingEnrolmentTotpSecret)
	member := h.member(t, fixtures.StaffPendingEnrolmentID)
	assert.Equal(t, before.TotpSecretEncrypted, member.TotpSecretEncrypted)
}

func TestTheFirstChallengeStillConfirmsAfterARepeatedPasswordStep(t *testing.T) {
	h := newHarness(t)
	first := h.loginChallenge(t, fixtures.StaffFreshEmail, fixtures.StaffFreshPassword)
	h.loginChallenge(t, fixtures.StaffFreshEmail, fixtures.StaffFreshPassword)
	secret, err := testhelper.Cipher(t).Decrypt(h.member(t, fixtures.StaffFreshID).TotpSecretEncrypted)
	require.NoError(t, err)
	form := &staffapi.StaffSecondFactorInput{Challenge: first, Code: h.code(t, string(secret))}
	anonymous := h.env.StaffAnonymous(t)

	result, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, staffapi.EmailAddress(fixtures.StaffFreshEmail), result.Response.Email)
}

func TestARepeatedPasswordStepLeavesAConfirmedStaffUntouched(t *testing.T) {
	h := newHarness(t)
	before := h.member(t, fixtures.StaffEnrolledID)
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffLoginInput{Email: fixtures.StaffEnrolledEmail, Password: fixtures.StaffEnrolledPassword}

	result, err := anonymous.StaffSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.False(t, result.Enrolment.Set)
	after := h.member(t, fixtures.StaffEnrolledID)
	assert.Equal(t, before.TotpSecretEncrypted, after.TotpSecretEncrypted)
	assert.Equal(t, before.TotpConfirmedAt, after.TotpConfirmedAt)
	assert.Equal(t, before.SessionEpoch, after.SessionEpoch)
}

func TestAUserSessionNeverOpensTheStaffSurface(t *testing.T) {
	for _, name := range []string{"JWT", "STAFF_JWT"} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			userToken := h.env.SiteToken(t, fixtures.OwnerJohnEmail, nil)

			rec := get(t, h.env.Server, "/ui-staff/me", testhelper.RequestCookie(name, userToken))

			assert.Equal(t, http.StatusUnauthorized, rec.Code)
		})
	}
}

func TestAStaffSessionNeverOpensSite(t *testing.T) {
	for _, name := range []string{"JWT", "STAFF_JWT"} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			token := h.signedIn(t, fixtures.StaffEnrolledEmail).Value

			rec := get(t, h.env.Server, "/ui/workspaces", testhelper.RequestCookie(name, token))

			assert.Equal(t, http.StatusUnauthorized, rec.Code)
		})
	}
}

func TestAStaffMemberWhoIsAlsoACustomerKeepsTwoIdentities(t *testing.T) {
	h := newHarness(t)
	require.Equal(t, fixtures.OwnerJohnEmail, fixtures.StaffAlsoCustomerEmail, "the fixture shares an address with a User")
	staff := h.actor(t, fixtures.StaffAlsoCustomerEmail)

	me, err := staff.StaffMeGet(t.Context())

	require.NoError(t, err)
	assert.Equal(t, staffapi.EmailAddress(fixtures.StaffAlsoCustomerEmail), me.Email)
}

func TestEndingAStaffMembersSessionsRejectsTheOldToken(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	// test writes: ending the sessions is what the test checks, the token that worked before it is refused after it
	require.NoError(t, h.staff().EndSessions(t.Context(), fixtures.StaffEnrolledID))

	_, err := staff.StaffMeGet(t.Context())

	requireProblem(t, err, http.StatusUnauthorized)
}
