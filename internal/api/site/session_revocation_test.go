package site_test

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// sendWithSession sends a JSON site request carrying the session cookie (none
// when empty) and returns the recorded response.
func sendWithSession(t *testing.T, env *testhelper.TestEnv, method, path, session, body string) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequestWithContext(t.Context(), method, path, rd)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if session != "" {
		req.AddCookie(testhelper.RequestCookie("JWT", session))
	}
	rec := env.Serve(req)
	return rec
}

// Every token carries the session epoch it was issued under, and only the stored one opens the frontend
// (TestSiteSessionRefusesATokenOfAnEarlierEpoch): a change that moves it ends every earlier session,
// and a cookie of the new epoch is the one session that goes on.

func TestSessionRevocationAPasswordChangeEndsTheOtherSessionsAndReissuesTheActingOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakePasswordChangeForm(gofakeit.New(1), fixtures.OwnerJohnPassword)
	form.NewPassword = siteapi.NewOptString("brandnewpass1")

	changed, err := john.SiteUserUpdateMe(t.Context(), form)

	require.NoError(t, err)
	reissuedSession := signinSessionOf(t, env, changed.SetCookie.Value)
	assert.Equal(t, signinSession{UserID: fixtures.OwnerJohnID, Epoch: 1, Method: sessions.MethodPassword}, reissuedSession)
	stored := env.User(t, fixtures.OwnerJohnID)
	assert.Equal(t, int64(1), stored.SessionEpoch)
	assertSigninPassword(t, env, fixtures.OwnerJohnID, "brandnewpass1")
	messages := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(messages)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, recipients)
	assert.Contains(t, messages[0].Text, "reset your password")
}

func TestSessionRevocationRenamingKeepsEverySession(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := &siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName("Johnny")}

	renamed, err := john.SiteUserUpdateMe(t.Context(), form)

	require.NoError(t, err)
	assert.False(t, renamed.SetCookie.Set, "no reissue when nothing was revoked")
	stored := env.User(t, fixtures.OwnerJohnID)
	assert.Equal(t, int64(0), stored.SessionEpoch)
}

func TestSessionRevocationAPasswordResetEndsEverySession(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakePasswordResetForm(gofakeit.New(1), signinResetToken(t, env, fixtures.OwnerJohnID))
	form.Password = "brandnewpass1"

	err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

	require.NoError(t, err)
	stored := env.User(t, fixtures.OwnerJohnID)
	assert.Equal(t, int64(1), stored.SessionEpoch)
	assertSigninPassword(t, env, fixtures.OwnerJohnID, "brandnewpass1")
}

func TestSessionRevocationAnEmailChangeEndsTheOtherSessionsAndReissuesTheConfirmingOne(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteAuthEmailChangeConfirmationsCreateParams{
		JWT: siteapi.NewOptString(env.SiteToken(t, fixtures.OwnerJohnEmail, nil)),
	}
	form := &siteapi.SiteConfirmEmailChangeInput{Token: signinEmailChangeToken(t, env, fixtures.OwnerJohnID, "moved@example.com")}

	confirmed, err := env.SiteAnonymous(t).SiteAuthEmailChangeConfirmationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	reissuedSession := signinSessionOf(t, env, confirmed.SetCookie.Value)
	assert.Equal(t, signinSession{UserID: fixtures.OwnerJohnID, Epoch: 1, Method: sessions.MethodPassword}, reissuedSession)
	stored := env.User(t, fixtures.OwnerJohnID)
	assert.Equal(t, int64(1), stored.SessionEpoch)
	assert.Equal(t, "moved@example.com", stored.Email.String())
	assert.NotNil(t, stored.EmailProvenAt, "the link proves the address it was mailed to")
	messages := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(messages)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, recipients, "the notice goes to the old address")
	assert.Contains(t, messages[0].Text, "m***@e***.com")
	assert.NotContains(t, messages[0].Text, "moved@example.com")
	assert.NotContains(t, messages[0].Text, "token=", "old address was never proven")
}

// The link alone is not a login: it continues only a session of the User whose address it changes.
func TestSessionRevocationAnEmailChangeSignsNobodyElseIn(t *testing.T) {
	for name, session := range map[string]func(*testing.T, *testhelper.TestEnv) siteapi.OptString{
		"without a session": func(*testing.T, *testhelper.TestEnv) siteapi.OptString { return siteapi.OptString{} },
		"under another User's session": func(t *testing.T, env *testhelper.TestEnv) siteapi.OptString {
			t.Helper()
			return siteapi.NewOptString(env.SiteToken(t, fixtures.MemberMaryEmail, nil))
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			params := siteapi.SiteAuthEmailChangeConfirmationsCreateParams{JWT: session(t, env)}
			form := &siteapi.SiteConfirmEmailChangeInput{Token: signinEmailChangeToken(t, env, fixtures.OwnerJohnID, "moved@example.com")}

			confirmed, err := env.SiteAnonymous(t).SiteAuthEmailChangeConfirmationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.False(t, confirmed.SetCookie.Set)
			john := env.User(t, fixtures.OwnerJohnID)
			assert.Equal(t, int64(1), john.SessionEpoch, "John's sessions ended")
			assert.Equal(t, "moved@example.com", john.Email.String())
			mary := env.User(t, fixtures.MemberMaryID)
			assert.Equal(t, int64(0), mary.SessionEpoch, "Mary's go on")
		})
	}
}

func TestSessionRevocationSigningOutEverywhereEndsEverySessionIncludingTheActingOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	signedOut, err := john.SiteUserSessionsDelete(t.Context())

	require.NoError(t, err)
	cleared := signinCookieOf(t, signedOut.SetCookie)
	assert.Equal(t, "JWT", cleared.Name)
	assert.Empty(t, cleared.Value)
	assert.Negative(t, cleared.MaxAge)
	stored := env.User(t, fixtures.OwnerJohnID)
	assert.Equal(t, int64(1), stored.SessionEpoch)
	assert.Empty(t, env.SystemMail.Messages())
	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.UserSignOutEverywhere)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{testhelper.ID(fixtures.OwnerJohnID)}, targets)
	assert.Equal(t, "John", entries[0].Actor.Name)
	assert.Equal(t, "user", entries[0].TargetType)
}
