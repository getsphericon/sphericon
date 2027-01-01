package staff_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/authattempt"
	"github.com/getsphericon/sphericon/ent/hook"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/attemptkind"
)

const loginFailures = 5

func throttledHarness(t *testing.T, ipLimit int) *harness {
	t.Helper()
	return newHarness(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: loginFailures, LoginIP: ipLimit}))
}

func (h *harness) rawPasswordStep(t *testing.T, email, password string) *httptest.ResponseRecorder {
	t.Helper()
	return post(t, h.env.Server, "/ui-staff/session", testhelper.JSONOf(t, &staffapi.StaffLoginInput{Email: email, Password: password}))
}

func (h *harness) rawSecondStep(t *testing.T, challenge, code string) *httptest.ResponseRecorder {
	t.Helper()
	return post(t, h.env.Server, "/ui-staff/session/second-factor", testhelper.JSONOf(t, &staffapi.StaffSecondFactorInput{Challenge: challenge, Code: code}))
}

// failPasswords fails the password step of the address times.
func (h *harness) failPasswords(t *testing.T, email string, times int) {
	t.Helper()
	for range times {
		// test writes: the counted failures are part of the rule under test
		_, err := h.staff().CheckPassword(t.Context(), email, "wrong-password")
		// weak assert: the refusal is not under test here, only that the attempt failed and counts
		require.Error(t, err)
	}
}

// failCodes fails the second step of the member times.
func (h *harness) failCodes(t *testing.T, challenge string, times int) {
	t.Helper()
	for range times {
		// test writes: the counted failures are part of the rule under test
		_, err := h.staff().Complete(t.Context(), challenge, "000000")
		// weak assert: the refusal is not under test here, only that the attempt failed and counts
		require.Error(t, err)
	}
}

// failures is the count of failed attempts of the address under kind.
func (h *harness) failures(t *testing.T, email string, kind attemptkind.Kind) int {
	t.Helper()
	row, err := h.env.DB.AuthAttempt.Query().Where(authattempt.Email(email), authattempt.KindEQ(kind)).Only(t.Context())
	require.NoError(t, err)
	return row.Failures
}

func requireThrottled(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	require.Equal(t, http.StatusTooManyRequests, rec.Code, rec.Body.String())
	assert.Equal(t, "1", rec.Header().Get("Retry-After"))
	limits := testhelper.RateLimitItems(t, rec.Header(), "RateLimit")
	assert.Equal(t, map[string]map[string]int{"login-account": {"a": 0, "w": 1}}, limits)
	assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
	assert.Empty(t, rec.Header().Get("Set-Cookie"))
}

func TestAWrongPasswordIsCounted(t *testing.T) {
	h := throttledHarness(t, 0)

	rec := h.rawPasswordStep(t, fixtures.StaffEnrolledEmail, "wrong-password")

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	failures := h.failures(t, fixtures.StaffEnrolledEmail, attemptkind.StaffLogin)
	assert.Equal(t, 1, failures)
}

func TestRepeatedWrongPasswordsAreRefused(t *testing.T) {
	for name, password := range map[string]string{"another wrong password": "wrong-password", "the right password": fixtures.StaffEnrolledPassword} {
		t.Run(name, func(t *testing.T) {
			h := throttledHarness(t, 0)
			h.failPasswords(t, fixtures.StaffEnrolledEmail, loginFailures)

			rec := h.rawPasswordStep(t, fixtures.StaffEnrolledEmail, password)

			requireThrottled(t, rec)
		})
	}
}

func TestAWrongCodeIsCounted(t *testing.T) {
	h := throttledHarness(t, 0)
	challenge := h.loginChallenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword)

	rec := h.rawSecondStep(t, challenge, "000000")

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	failures := h.failures(t, fixtures.StaffEnrolledEmail, attemptkind.StaffLogin)
	assert.Equal(t, 1, failures)
}

func TestWrongTOTPCodesAreRefusedEvenForTheRightCode(t *testing.T) {
	h := throttledHarness(t, 0)
	challenge := h.loginChallenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword)
	h.failCodes(t, challenge, loginFailures)

	rec := h.rawSecondStep(t, challenge, h.code(t, fixtures.StaffEnrolledTotpSecret))

	requireThrottled(t, rec)
}

func TestWrongTOTPCodesThrottleThePasswordStep(t *testing.T) {
	h := throttledHarness(t, 0)
	h.failCodes(t, h.loginChallenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword), loginFailures)

	rec := h.rawPasswordStep(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword)

	requireThrottled(t, rec)
}

// A Staff member who is also a customer has two identities: the Staff member's failures
// count under their own kind and never throttle the User of the same address.
func TestStaffFailuresNeverCountAgainstTheUserOfTheSameAddress(t *testing.T) {
	h := throttledHarness(t, 0)
	h.failPasswords(t, fixtures.StaffAlsoCustomerEmail, loginFailures)
	form := &siteapi.SiteLoginInput{Email: fixtures.OwnerJohnEmail, Password: fixtures.OwnerJohnPassword}

	rec := post(t, h.env.Server, "/ui/session", testhelper.JSONOf(t, form))

	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	failures := h.failures(t, fixtures.StaffAlsoCustomerEmail, attemptkind.StaffLogin)
	assert.Equal(t, loginFailures, failures)
}

// A User's failures count under the User's kind and never throttle the Staff member of
// the same address.
func TestUserFailuresNeverCountAgainstTheStaffMemberOfTheSameAddress(t *testing.T) {
	h := throttledHarness(t, 0)
	attempts := testhelper.Module[*throttle.Attempts](h.env)
	for range loginFailures {
		// test writes: the User's counted failures are part of the rule under test
		require.NoError(t, attempts.RecordFailure(t.Context(), throttle.KindLogin, fixtures.OwnerJohnEmail))
	}
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffLoginInput{Email: fixtures.StaffAlsoCustomerEmail, Password: fixtures.StaffAlsoCustomerPassword}

	result, err := anonymous.StaffSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffLoginOutcomeChallenge, result.Outcome)
}

// request sequence: the cap counts the requests of one client address, which only requests spend.
func TestTheStaffLoginSharesThePerIPLoginCap(t *testing.T) {
	h := throttledHarness(t, 2)
	for range 2 {
		refused := h.rawPasswordStep(t, "nobody@sphericon.test", "x")
		require.Equal(t, http.StatusUnauthorized, refused.Code)
	}

	rec := h.rawPasswordStep(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword)

	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.NotEmpty(t, rec.Header().Get("Retry-After"))
}

func TestWithoutLimitsNothingIsThrottled(t *testing.T) {
	h := newHarness(t)
	h.failPasswords(t, fixtures.StaffEnrolledEmail, loginFailures*2)
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffLoginInput{Email: fixtures.StaffEnrolledEmail, Password: fixtures.StaffEnrolledPassword}

	result, err := anonymous.StaffSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffLoginOutcomeChallenge, result.Outcome)
}

// A counter that cannot record a failure refuses the attempt, never answers a plain 401
// that would let guessing go on uncounted.
func TestABrokenFailureCounterRefusesTheStaffLoginAttempt(t *testing.T) {
	h := throttledHarness(t, 0)
	h.env.DB.AuthAttempt.Use(hook.FixedError(errors.New("counter down")))

	rec := h.rawPasswordStep(t, fixtures.StaffEnrolledEmail, "wrong-password")

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Empty(t, rec.Header().Get("Set-Cookie"))
}
