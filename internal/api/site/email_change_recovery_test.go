package site_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// changeLoginEmail follows the confirmation mailed to the new mailbox and returns
// the Notice delivered to the old one.
func changeLoginEmail(t *testing.T, env *testhelper.TestEnv, old, password, next string) string {
	t.Helper()
	previous := noticeHeaders(env.SystemMail.Messages())
	confirmLoginEmail(t, env, old, password, next)
	msgs := env.SystemMail.Messages()
	headers := noticeHeaders(msgs)
	expected := slices.Concat(previous, []noticeHeader{{next, "Confirm your new Sphericon email"}, {old, "Your Sphericon login email changed"}})
	require.Equal(t, expected, headers)
	return msgs[len(expected)-1].Text
}

// confirmLoginEmail leaves the Notice queued after following the new mailbox's link.
func confirmLoginEmail(t *testing.T, env *testhelper.TestEnv, old, password, next string) {
	t.Helper()
	previous := noticeHeaders(env.SystemMail.Messages())
	// test writes: the confirmation of the new login email is the operation under test: both callers assert the recovery notice and its lifetime
	err := env.SiteActor(t, old).SiteUserEmailChangesCreate(t.Context(), &siteapi.SiteEmailChangeInput{NewEmail: siteapi.EmailAddress(next), CurrentPassword: password})
	require.NoError(t, err)
	msgs := env.SystemMail.Messages()
	headers := noticeHeaders(msgs)
	expected := slices.Concat(previous, []noticeHeader{{next, "Confirm your new Sphericon email"}})
	require.Equal(t, expected, headers)
	// test writes: the confirmation of the new login email is the operation under test: both callers assert the recovery notice and its lifetime
	_, err = env.SiteAnonymous(t).SiteAuthEmailChangeConfirmationsCreate(t.Context(), &siteapi.SiteConfirmEmailChangeInput{Token: tokenFromEmail(t, msgs[len(expected)-1].Text)}, siteapi.SiteAuthEmailChangeConfirmationsCreateParams{})
	require.NoError(t, err)
}

func TestEarlierMailboxCanRecoverAfterASecondChange(t *testing.T) {
	env := testhelper.Setup(t)
	const old = fixtures.HalcyonOwnerHalEmail
	const password = fixtures.HalcyonOwnerHalPassword
	const first = "first@middle.example.com"
	const second = "next@example.net"
	notice := changeLoginEmail(t, env, old, password, first)
	require.Contains(t, notice, "f***@m***.com")
	require.NotContains(t, notice, first)
	require.Contains(t, notice, "/undo-email-change?token=")
	undo := &siteapi.SiteUndoEmailChangeInput{Token: tokenFromEmail(t, notice)}
	later := changeLoginEmail(t, env, first, password, second)
	delivered := env.SystemMail.Messages()
	session := env.SiteToken(t, second, nil)
	pub := env.SiteAnonymous(t)
	// These requests are still in the mail queue when the old mailbox recovers.
	require.NoError(t, pub.SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: second}))
	secondActor := env.SiteActor(t, second)
	require.NoError(t, secondActor.SiteUserEmailChangesCreate(t.Context(), &siteapi.SiteEmailChangeInput{NewEmail: "pending@example.com", CurrentPassword: password}))
	require.NoError(t, pub.SiteAuthEmailChangeReversalsCreate(t.Context(), undo))
	afterRecovery := env.SystemMail.Messages()
	assert.Equal(t, delivered, afterRecovery, "pending requests from before recovery issue no new links")
	sessionStatus := workspacesStatus(t, env, session)
	assert.Equal(t, http.StatusUnauthorized, sessionStatus)
	oldLogin := loginStatus(t, env, old, password)
	assert.Equal(t, http.StatusUnauthorized, oldLogin)
	testhelper.SiteRefusal(t, pub.SiteAuthEmailChangeReversalsCreate(t.Context(), undo), http.StatusBadRequest)
	testhelper.SiteRefusal(t, pub.SiteAuthEmailChangeReversalsCreate(t.Context(), &siteapi.SiteUndoEmailChangeInput{Token: tokenFromEmail(t, later)}), http.StatusBadRequest)
	require.NoError(t, pub.SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: old}))
	msgs := env.SystemMail.Messages()
	headers := noticeHeaders(msgs)
	expected := append(noticeHeaders(delivered), noticeHeader{old, "Reset your Sphericon password"})
	require.Equal(t, expected, headers)
	resetToken := tokenFromEmail(t, msgs[len(expected)-1].Text)
	require.NoError(t, pub.SiteAuthPasswordUpdate(t.Context(), &siteapi.SiteResetPasswordInput{Token: resetToken, Password: "recovered-password"}, siteapi.SiteAuthPasswordUpdateParams{}))
	recoveredLogin := loginStatus(t, env, old, "recovered-password")
	assert.Equal(t, http.StatusOK, recoveredLogin)
	afterReset := env.SystemMail.Messages()
	assert.Equal(t, append(headers, noticeHeader{old, "Your Sphericon password changed"}), noticeHeaders(afterReset))
}

func TestRecoveryRefusesAReassignedMailbox(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	notice := changeLoginEmail(t, env, fixtures.HalcyonOwnerHalEmail, fixtures.HalcyonOwnerHalPassword, "moved@example.com")
	changeLoginEmail(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword, fixtures.HalcyonOwnerHalEmail)
	err := env.SiteAnonymous(t).SiteAuthEmailChangeReversalsCreate(t.Context(), &siteapi.SiteUndoEmailChangeInput{Token: tokenFromEmail(t, notice)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	status := loginStatus(t, env, "moved@example.com", fixtures.HalcyonOwnerHalPassword)
	assert.Equal(t, http.StatusOK, status)
}

func TestExpiredEmailRecoveryIsRefused(t *testing.T) {
	c := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	notice := changeLoginEmail(t, env, fixtures.HalcyonOwnerHalEmail, fixtures.HalcyonOwnerHalPassword, "moved@example.com")
	c.Advance(14 * 24 * time.Hour)
	err := env.SiteAnonymous(t).SiteAuthEmailChangeReversalsCreate(t.Context(), &siteapi.SiteUndoEmailChangeInput{Token: tokenFromEmail(t, notice)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestRecoveryLifetimeStartsWhenTheNoticeIsIssued(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	confirmLoginEmail(t, env, fixtures.HalcyonOwnerHalEmail, fixtures.HalcyonOwnerHalPassword, "moved@example.com")
	clock.Advance(3 * 24 * time.Hour)
	_, body := lastSystemEmail(t, env)
	clock.Advance(13 * 24 * time.Hour)
	err := env.SiteAnonymous(t).SiteAuthEmailChangeReversalsCreate(t.Context(), &siteapi.SiteUndoEmailChangeInput{Token: tokenFromEmail(t, body)})
	require.NoError(t, err)
}
