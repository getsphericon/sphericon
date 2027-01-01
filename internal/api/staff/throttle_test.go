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

func (h *harness) failPasswords(t *testing.T, email string, times int) {
	t.Helper()
	for i := range times {
		rec := h.rawPasswordStep(t, email, "wrong-password")
		require.Equal(t, http.StatusUnauthorized, rec.Code, "failure %d", i+1)
	}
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

func TestRepeatedWrongPasswordsAreRefusedEvenForTheRightPassword(t *testing.T) {
	h := throttledHarness(t, 0)
	h.failPasswords(t, fixtures.StaffEnrolledEmail, loginFailures)

	requireThrottled(t, h.rawPasswordStep(t, fixtures.StaffEnrolledEmail, "wrong-password"))
	requireThrottled(t, h.rawPasswordStep(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword))
}

func TestWrongTOTPCodesAreRefusedEvenForTheRightCode(t *testing.T) {
	h := throttledHarness(t, 0)
	challenge := h.challenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword).Challenge
	for i := range loginFailures {
		rec := h.rawSecondStep(t, challenge, "000000")
		require.Equal(t, http.StatusUnauthorized, rec.Code, "failure %d", i+1)
	}

	requireThrottled(t, h.rawSecondStep(t, challenge, h.code(t, fixtures.StaffEnrolledTotpSecret)))
	requireThrottled(t, h.rawPasswordStep(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword))
}

// A Staff member who is also a customer has two identities: the Staff member's failures
// count under their own kind and never throttle the User of the same address.
func TestStaffFailuresNeverCountAgainstTheUserOfTheSameAddress(t *testing.T) {
	h := throttledHarness(t, 0)
	h.failPasswords(t, fixtures.StaffAlsoCustomerEmail, loginFailures)

	attempt, err := h.env.DB.AuthAttempt.Query().Where(authattempt.Email(fixtures.StaffAlsoCustomerEmail)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, attemptkind.StaffLogin, attempt.Kind)

	rec := post(t, h.env.Server, "/ui/session",
		testhelper.JSONOf(t, &siteapi.SiteLoginInput{Email: fixtures.OwnerJohnEmail, Password: fixtures.OwnerJohnPassword}))
	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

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

	res := h.challenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword)
	assert.Equal(t, staffapi.StaffLoginOutcomeChallenge, res.Outcome)
}

// A User's failures count under the User's kind and never throttle the Staff member of
// the same address.
func TestUserFailuresNeverCountAgainstTheStaffMemberOfTheSameAddress(t *testing.T) {
	h := throttledHarness(t, 0)
	for range loginFailures {
		rec := post(t, h.env.Server, "/ui/session",
			testhelper.JSONOf(t, &siteapi.SiteLoginInput{Email: fixtures.OwnerJohnEmail, Password: "wrong-password"}))
		require.Equal(t, http.StatusUnauthorized, rec.Code)
	}

	res := h.challenge(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword)

	assert.Equal(t, staffapi.StaffLoginOutcomeChallenge, res.Outcome)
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
