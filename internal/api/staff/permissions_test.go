package staff_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/signupitem"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestStaffReadPermissionsAllowTheReads(t *testing.T) {
	reads := map[string]func(t *testing.T, c *staffapi.Client) error{
		"the Instance state": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInstanceGetState(t.Context()))
		},
		"the sign-up items": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffSignUpItemsList(t.Context()))
		},
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			reader := h.actor(t, fixtures.StaffAlsoCustomerEmail)

			err := read(t, reader)

			require.NoError(t, err)
		})
	}
}

func TestStaffReadPermissionsDoNotGrantAuditAccess(t *testing.T) {
	h := newHarness(t)
	reader := h.actor(t, fixtures.StaffAlsoCustomerEmail)

	_, err := reader.StaffInstanceListAuditEntries(t.Context(), staffapi.StaffInstanceListAuditEntriesParams{})

	requireProblem(t, err, http.StatusForbidden)
}

func TestStaffReadPermissionsDoNotGrantTheTelemetrySwitch(t *testing.T) {
	h := newHarness(t)
	reader := h.actor(t, fixtures.StaffAlsoCustomerEmail)
	form := &staffapi.StaffInstanceTelemetryInput{Enabled: false}

	err := reader.StaffInstanceSetTelemetry(t.Context(), form)

	requireProblem(t, err, http.StatusForbidden)
	state := h.instanceState(t)
	assert.True(t, state.TelemetryEnabled)
}

func TestStaffReadPermissionsDoNotGrantANewSignupItem(t *testing.T) {
	h := newHarness(t)
	reader := h.actor(t, fixtures.StaffAlsoCustomerEmail)
	form := fakeStaffSignupItemForm(gofakeit.New(1))

	_, err := reader.StaffSignUpItemsCreate(t.Context(), form)

	requireProblem(t, err, http.StatusForbidden)
	created, err := h.env.DB.SignupItem.Query().Where(signupitem.Key(string(form.Key))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, created)
}

func TestTheSettingsWriteGrantDoesNotReadTheInstance(t *testing.T) {
	reads := map[string]func(t *testing.T, c *staffapi.Client) error{
		"the state": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInstanceGetState(t.Context()))
		},
		"the Telemetry preview": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInstancePreviewTelemetryReport(t.Context()))
		},
		"the email figures": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInstanceGetEmailFigures(t.Context()))
		},
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			writer := h.actor(t, fixtures.StaffSettingsWriterEmail)

			err := read(t, writer)

			requireProblem(t, err, http.StatusForbidden)
		})
	}
}

func TestTheSettingsWriteGrantReadsWhatItMayChange(t *testing.T) {
	h := newHarness(t)
	writer := h.signedIn(t, fixtures.StaffSettingsWriterEmail)

	rec := get(t, h.env.Server, "/ui-staff/instance/write-options", writer)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.JSONEq(t, `{"telemetryEditable":true,"noticeAvailable":true,"defaultSendCapAvailable":false}`, rec.Body.String())
}

func TestTheSettingsWriteGrantAcknowledgesTheNotice(t *testing.T) {
	h := newHarness(t)
	writer := h.actor(t, fixtures.StaffSettingsWriterEmail)

	err := writer.StaffInstanceAcknowledgeNotice(t.Context())

	require.NoError(t, err)
	state := h.instanceState(t)
	assert.NotNil(t, state.NoticeAcknowledgedAt)
}

func TestTheAuditLogGrantReadsTheInstanceAuditLog(t *testing.T) {
	h := newHarness(t)
	reader := h.actor(t, fixtures.StaffAuditReaderEmail)

	_, err := reader.StaffInstanceListAuditEntries(t.Context(), staffapi.StaffInstanceListAuditEntriesParams{})

	require.NoError(t, err)
}

func TestTheAuditLogGrantReadsNeitherSettingsNorSignupItems(t *testing.T) {
	reads := map[string]func(t *testing.T, c *staffapi.Client) error{
		"the Instance state": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInstanceGetState(t.Context()))
		},
		"the sign-up items": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffSignUpItemsList(t.Context()))
		},
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			reader := h.actor(t, fixtures.StaffAuditReaderEmail)

			err := read(t, reader)

			requireProblem(t, err, http.StatusForbidden)
		})
	}
}

// confirmation is the request that reconfirms the session of cookie with code, as the console sends it.
func confirmation(t *testing.T, cookie *http.Cookie, code string) *http.Request {
	t.Helper()
	body := strings.NewReader(testhelper.JSONOf(t, &staffapi.StaffReconfirmTOTPInput{Code: code}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/ui-staff/session/totp-confirmations", body)
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	return req
}

func TestAWrongCodeDoesNotReconfirmTheSession(t *testing.T) {
	h := newHarness(t)
	cookie := h.signedIn(t, fixtures.StaffEnrolledEmail)

	rec := h.env.Serve(confirmation(t, cookie, "invalid"))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Empty(t, rec.Header().Get("Set-Cookie"))
}

// Only the calling session is refreshed, and its expiry stays where it was.
func TestStaffReconfirmationRefreshesTheCallingSession(t *testing.T) {
	h := newHarness(t)
	h.clock.Set(h.clock.Now().Truncate(time.Second))
	first := h.signedIn(t, fixtures.StaffEnrolledEmail)
	h.clock.Advance(time.Minute)
	second := h.signedIn(t, fixtures.StaffEnrolledEmail)
	signedInAt := h.clock.Now()
	h.clock.Advance(6 * time.Minute)

	rec := h.env.Serve(confirmation(t, first, h.code(t, fixtures.StaffEnrolledTotpSecret)))

	require.Equal(t, http.StatusNoContent, rec.Code)
	refreshed := parseCookie(t, rec.Header().Get("Set-Cookie"))
	assert.Equal(t, first.MaxAge-int((7*time.Minute).Seconds()), refreshed.MaxAge)
	confirmed := h.session(t, refreshed).TOTPConfirmedAt()
	require.NotNil(t, confirmed)
	assert.True(t, confirmed.Equal(h.clock.Now()))
	other := h.session(t, second).TOTPConfirmedAt()
	require.NotNil(t, other)
	assert.True(t, other.Equal(signedInAt))
}

func TestAReconfirmationCodeCannotBeReplayed(t *testing.T) {
	h := newHarness(t)
	first := h.signedIn(t, fixtures.StaffEnrolledEmail)
	h.clock.Advance(time.Minute)
	second := h.signedIn(t, fixtures.StaffEnrolledEmail)
	code := h.code(t, fixtures.StaffEnrolledTotpSecret)
	// test writes: the reconfirmation that spends the code is part of the rule under test
	_, err := h.staff().ReconfirmTOTP(t.Context(), h.session(t, first), code)
	require.NoError(t, err)

	rec := h.env.Serve(confirmation(t, second, code))

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Empty(t, rec.Header().Get("Set-Cookie"))
}
