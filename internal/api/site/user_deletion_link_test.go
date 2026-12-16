package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// requestLink asks for the deletion link and returns the token of the mail it sent.
func requestLink(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client, email string) string {
	t.Helper()
	// test writes: the request of the deletion link is the operation under test: every caller asserts the link it mails, its use or its refusal
	err := c.SiteUserDeleteUserLink(t.Context(), &siteapi.SiteDeleteUserLinkInput{Email: siteapi.EmailAddress(email)})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	return tokenFromEmail(t, body)
}

func TestAProviderOnlyUserDeletesThemselfThroughTheMailedLink(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.ProviderOnlyPiaEmail, nil)
	pia := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)

	token := requestLink(t, env, pia, fixtures.ProviderOnlyPiaEmail)
	subject, _ := lastSystemEmail(t, env)
	assert.Contains(t, subject, "Confirm")
	assert.Equal(t, fixtures.ProviderOnlyPiaEmail, env.SystemMail.Messages()[0].To)

	err := deleteUser(t, pia, &siteapi.SiteDeleteUserInput{Email: fixtures.ProviderOnlyPiaEmail, Token: siteapi.NewOptString(token)})
	require.NoError(t, err)

	exists := userExists(t, env, fixtures.ProviderOnlyPiaEmail)
	assert.False(t, exists)
	rec := sendWithSession(t, env, http.MethodGet, "/site/me", session, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Contains(t, env.SystemMail.Messages()[1].Subject, "deleted", "the notice follows the link mail")
}

func TestAProviderOnlyUserWithoutTheTokenIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	pia := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)

	err := deleteUser(t, pia, &siteapi.SiteDeleteUserInput{Email: fixtures.ProviderOnlyPiaEmail})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	exists := userExists(t, env, fixtures.ProviderOnlyPiaEmail)
	assert.True(t, exists)
}

func TestAProviderOnlyUserWithASecondFactorNeedsTheCodeToo(t *testing.T) {
	env := testhelper.Setup(t)
	pax := env.SiteActor(t, fixtures.ProviderOnlyPaxEmail)
	token := requestLink(t, env, pax, fixtures.ProviderOnlyPaxEmail)

	missing := deleteUser(t, pax, &siteapi.SiteDeleteUserInput{Email: fixtures.ProviderOnlyPaxEmail, Token: siteapi.NewOptString(token)})
	testhelper.SiteRefusal(t, missing, http.StatusBadRequest)
	exists := userExists(t, env, fixtures.ProviderOnlyPaxEmail)
	assert.True(t, exists, "the link alone does not delete")

	code, err := totp.GenerateCode(fixtures.SamSecondFactorTotpSecret, time.Now())
	require.NoError(t, err)
	done := deleteUser(t, pax, &siteapi.SiteDeleteUserInput{
		Email: fixtures.ProviderOnlyPaxEmail, Token: siteapi.NewOptString(token), Code: siteapi.NewOptString(code),
	})
	require.NoError(t, done, "a refused code leaves the link usable")
	exists = userExists(t, env, fixtures.ProviderOnlyPaxEmail)
	assert.False(t, exists)
}

func TestAUsedLinkIsRefused(t *testing.T) {
	env, fake := signinEnv(t)
	pia := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)
	token := requestLink(t, env, pia, fixtures.ProviderOnlyPiaEmail)
	first := deleteUser(t, pia, &siteapi.SiteDeleteUserInput{Email: fixtures.ProviderOnlyPiaEmail, Token: siteapi.NewOptString(token)})
	require.NoError(t, first)
	// The same address signs up again as a new User; the old link is bound to the old id.
	// The same address comes back through a Sign-in provider, which gives it no password, as the first Pia had none.
	browser := env.NewRedirectBrowser(t)
	pending := pendingToken(t, signInHolding(t, fake, browser, testhelper.SigninIdentity{Subject: "pia-again-subject", Email: fixtures.ProviderOnlyPiaEmail, EmailVerified: true, HostedDomain: "hooli.test", Name: "Pia Again"}, ""))
	answered := submitPending(t, browser, pending, termsTicked)
	require.Equal(t, http.StatusNoContent, answered.StatusCode, answered.Body)
	again := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)

	err := deleteUser(t, again, &siteapi.SiteDeleteUserInput{Email: fixtures.ProviderOnlyPiaEmail, Token: siteapi.NewOptString(token)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest, "a link issued to a deleted User cannot act on its successor")
	exists := userExists(t, env, fixtures.ProviderOnlyPiaEmail)
	assert.True(t, exists)
}

func TestAnExpiredLinkIsRefused(t *testing.T) {
	now := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	pia := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)
	token := requestLink(t, env, pia, fixtures.ProviderOnlyPiaEmail)
	now = now.Add(time.Hour + time.Second)

	err := deleteUser(t, pia, &siteapi.SiteDeleteUserInput{Email: fixtures.ProviderOnlyPiaEmail, Token: siteapi.NewOptString(token)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	exists := userExists(t, env, fixtures.ProviderOnlyPiaEmail)
	assert.True(t, exists)
}

func TestAnotherUsersLinkIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	token := requestLink(t, env, env.SiteActor(t, fixtures.ProviderOnlyPaxEmail), fixtures.ProviderOnlyPaxEmail)
	pia := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)

	err := deleteUser(t, pia, &siteapi.SiteDeleteUserInput{Email: fixtures.ProviderOnlyPiaEmail, Token: siteapi.NewOptString(token)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	exists := userExists(t, env, fixtures.ProviderOnlyPiaEmail)
	assert.True(t, exists)
}

func TestALinkDiesWhenTheUserSignsOutEverywhere(t *testing.T) {
	env := testhelper.Setup(t)
	pia := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)
	token := requestLink(t, env, pia, fixtures.ProviderOnlyPiaEmail)
	_, err := pia.SiteUserSignOutEverywhere(t.Context())
	require.NoError(t, err)
	fresh := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)

	err = deleteUser(t, fresh, &siteapi.SiteDeleteUserInput{Email: fixtures.ProviderOnlyPiaEmail, Token: siteapi.NewOptString(token)})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestAWrongTypedEmailIsRefusedAtTheLinkAndAtTheDeletion(t *testing.T) {
	env := testhelper.Setup(t)
	pia := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)
	token := requestLink(t, env, pia, fixtures.ProviderOnlyPiaEmail)
	linkMail := noticeHeaders(env.SystemMail.Messages())

	err := pia.SiteUserDeleteUserLink(t.Context(), &siteapi.SiteDeleteUserLinkInput{Email: fixtures.OwnerJohnEmail})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	sent := noticeHeaders(env.SystemMail.Messages())
	assert.Equal(t, linkMail, sent, "no second mail")

	err = deleteUser(t, pia, &siteapi.SiteDeleteUserInput{Email: fixtures.OwnerJohnEmail, Token: siteapi.NewOptString(token)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	exists := userExists(t, env, fixtures.ProviderOnlyPiaEmail)
	assert.True(t, exists)
}

func TestAUserWithAPasswordGetsNoLink(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	err := mary.SiteUserDeleteUserLink(t.Context(), &siteapi.SiteDeleteUserLinkInput{Email: fixtures.MemberMaryEmail})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestWrongCodesOfAProviderOnlyUserAreThrottledOnTheLoginBudget(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 3}))
	pax := env.SiteActor(t, fixtures.ProviderOnlyPaxEmail)
	token := requestLink(t, env, pax, fixtures.ProviderOnlyPaxEmail)
	input := func(code string) *siteapi.SiteDeleteUserInput {
		return &siteapi.SiteDeleteUserInput{
			Email: fixtures.ProviderOnlyPaxEmail, Token: siteapi.NewOptString(token), Code: siteapi.NewOptString(code),
		}
	}

	for range 3 {
		wrong := deleteUser(t, pax, input("000000"))
		testhelper.SiteRefusal(t, wrong, http.StatusForbidden)
	}
	right, err := totp.GenerateCode(fixtures.PaxSecondFactorTotpSecret, time.Now())
	require.NoError(t, err)

	err = deleteUser(t, pax, input(right))

	testhelper.SiteRefusal(t, err, http.StatusTooManyRequests, "three wrong codes took the delay, even the right code waits")
	exists := userExists(t, env, fixtures.ProviderOnlyPaxEmail)
	assert.True(t, exists)
}

func TestAProviderOnlySoleOwnerOfALiveWorkspaceIsRefusedEvenWithTheLink(t *testing.T) {
	env := testhelper.Setup(t)
	pru := env.SiteActor(t, fixtures.ProviderOnlyOwnerPruEmail)
	token := requestLink(t, env, pru, fixtures.ProviderOnlyOwnerPruEmail)

	err := deleteUser(t, pru, &siteapi.SiteDeleteUserInput{Email: fixtures.ProviderOnlyOwnerPruEmail, Token: siteapi.NewOptString(token)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	listed := lo.Map(refused.Workspaces, func(w siteapi.SoleOwnedWorkspace, _ int) string { return w.Name })
	assert.Equal(t, []string{fixtures.CyberdyneName}, listed)
	exists := userExists(t, env, fixtures.ProviderOnlyOwnerPruEmail)
	assert.True(t, exists)
	remaining := workspaceIDs(t, pru)
	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.CyberdyneID)}, remaining)
}
