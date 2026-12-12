package staff_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/staffpermission"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestStaffCoreReadPermissionsDoNotGrantWritesOrAuditAccess(t *testing.T) {
	h := newHarness(t)
	token := h.session(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword, fixtures.StaffAlsoCustomerTotpSecret)
	c := h.env.StaffWithToken(t, token.Value)

	_, err := c.StaffInstanceGetState(t.Context())
	require.NoError(t, err)
	_, err = c.StaffSignupItemsList(t.Context())
	require.NoError(t, err)
	requireProblem(t, testhelper.ErrOf(c.StaffInstanceListAuditEntries(t.Context(), staffapi.StaffInstanceListAuditEntriesParams{})), http.StatusForbidden)
	requireProblem(t, setTelemetry(t, c, false), http.StatusForbidden)
	requireProblem(t, testhelper.ErrOf(c.StaffSignupItemsCreate(t.Context(), &staffapi.StaffSignupItemInput{
		Key: "example", Title: "Example", Kind: staffapi.SignupItemKindNotice,
	})), http.StatusForbidden)
}

func TestStaffCanWriteInstanceSettingsWithoutTheReadGrant(t *testing.T) {
	h := newHarness(t)
	h.env.DB.StaffMember.UpdateOneID(fixtures.StaffAlsoCustomerID).
		SetPermissions([]staffpermission.Permission{staffpermission.InstanceSettingsWrite}).
		ExecX(t.Context())
	session := h.session(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword, fixtures.StaffAlsoCustomerTotpSecret)
	writer := h.env.StaffWithToken(t, session.Value)

	requireProblem(t, testhelper.ErrOf(writer.StaffInstanceGetState(t.Context())), http.StatusForbidden)
	requireProblem(t, testhelper.ErrOf(writer.StaffInstancePreviewTelemetryReport(t.Context())), http.StatusForbidden)
	policy := get(t, h.env.Server, "/staff/instance/write-options", session)
	require.Equal(t, http.StatusOK, policy.Code, policy.Body.String())
	require.JSONEq(t, `{"telemetryEditable":true,"noticeAvailable":true,"defaultSendCapAvailable":false}`, policy.Body.String())
	require.NoError(t, writer.StaffInstanceSetTelemetry(t.Context(), &staffapi.StaffInstanceTelemetryInput{Enabled: false}))
	require.NoError(t, writer.StaffInstanceAcknowledgeNotice(t.Context()))
	state := instanceState(t, h.console(t))
	require.False(t, state.Telemetry.Enabled)
	require.True(t, state.NoticeAcknowledged)
}

func TestStaffCanReadTheInstanceAuditLogWithoutReadingItsSettings(t *testing.T) {
	h := newHarness(t)
	login := h.challenge(t, fixtures.StaffFreshEmail, fixtures.StaffFreshPassword)
	require.True(t, login.Enrolment.Set)
	done, err := h.secondStep(t, login.Challenge, h.code(t, login.Enrolment.Value.Secret))
	require.NoError(t, err)
	c := h.env.StaffWithToken(t, parseCookie(t, done.SetCookie).Value)

	_, err = c.StaffInstanceListAuditEntries(t.Context(), staffapi.StaffInstanceListAuditEntriesParams{})
	require.NoError(t, err)
	requireProblem(t, testhelper.ErrOf(c.StaffInstanceGetState(t.Context())), http.StatusForbidden)
	requireProblem(t, testhelper.ErrOf(c.StaffSignupItemsList(t.Context())), http.StatusForbidden)
}

func TestStaffReconfirmationRefreshesOnlyTheCallingSessionAndRejectsReplay(t *testing.T) {
	h := newHarness(t)
	login := func() *http.Cookie {
		return h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	}
	first := login()
	h.clock.Advance(time.Minute)
	second := login()
	h.clock.Advance(6 * time.Minute)

	confirmedAt := func(cookie *http.Cookie) time.Time {
		me, err := h.me(t, cookie.Value)
		require.NoError(t, err)
		require.True(t, me.TotpConfirmedAt.Set)
		return time.Time(me.TotpConfirmedAt.Value)
	}
	confirm := func(cookie *http.Cookie, code string) *httptest.ResponseRecorder {
		body := strings.NewReader(fmt.Sprintf(`{"code":%q}`, code))
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/staff/auth/reconfirm-totp", body)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(cookie)
		return h.env.Serve(req)
	}

	invalid := confirm(first, "invalid")
	require.Equal(t, http.StatusUnauthorized, invalid.Code)
	require.Empty(t, invalid.Header().Get("Set-Cookie"))
	code := h.code(t, fixtures.StaffEnrolledTotpSecret)
	res := confirm(first, code)
	require.Equal(t, http.StatusNoContent, res.Code)
	refreshed := parseCookie(t, res.Header().Get("Set-Cookie"))
	require.Less(t, refreshed.MaxAge, first.MaxAge)
	require.WithinDuration(t, h.clock.Now(), confirmedAt(refreshed), time.Second)
	require.True(t, confirmedAt(second).Before(h.clock.Now().Add(-5*time.Minute)))
	replay := confirm(second, code)
	require.Equal(t, http.StatusUnauthorized, replay.Code)
	require.Empty(t, replay.Header().Get("Set-Cookie"))
}
