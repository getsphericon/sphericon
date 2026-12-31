package site_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// tokenFromEmail extracts the token query param from an account email's link.
func tokenFromEmail(t *testing.T, body string) string {
	t.Helper()
	idx := strings.Index(body, "token=")
	require.GreaterOrEqualf(t, idx, 0, "email should carry a token link: %q", body)
	rest := body[idx+len("token="):]
	if end := strings.IndexAny(rest, " \n\r\t"); end >= 0 {
		rest = rest[:end]
	}
	tok, err := url.QueryUnescape(rest)
	require.NoError(t, err)
	return tok
}

// lastSystemEmail returns the most recent captured platform email.
func lastSystemEmail(t *testing.T, env *testhelper.TestEnv) (subject, body string) {
	t.Helper()
	msgs := env.SystemMail.Messages()
	require.NotEmpty(t, msgs, "expected a system email to be sent")
	last := msgs[len(msgs)-1]
	return last.Subject, last.Text
}

func TestForgotPasswordFullResetFlow(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)
	ctx := t.Context()

	err := c.SiteAuthPasswordResetsCreate(ctx, &siteapi.SiteForgotPasswordInput{Email: fixtures.OwnerJohnEmail})
	require.NoError(t, err)

	_, body := lastSystemEmail(t, env)
	token := tokenFromEmail(t, body)

	err = c.SiteAuthPasswordUpdate(ctx, &siteapi.SiteResetPasswordInput{Token: token, Password: "brandnewpass1"}, siteapi.SiteAuthPasswordUpdateParams{})
	require.NoError(t, err)

	// The new password logs in; the old one no longer does.
	newPassword := loginStatus(t, env, fixtures.OwnerJohnEmail, "brandnewpass1")
	assert.Equal(t, http.StatusOK, newPassword)
	oldPassword := loginStatus(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, http.StatusUnauthorized, oldPassword)

	// The token is single-use: replaying it after the reset fails (the binding —
	// the password hash — has changed).
	err = c.SiteAuthPasswordUpdate(ctx, &siteapi.SiteResetPasswordInput{Token: token, Password: "another123"}, siteapi.SiteAuthPasswordUpdateParams{})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest, "reset token must not be reusable")
}

func TestForgotPasswordUnknownEmailIsSilent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	err := c.SiteAuthPasswordResetsCreate(t.Context(),
		&siteapi.SiteForgotPasswordInput{Email: "nobody@example.com"})
	require.NoError(t, err)
	assert.Empty(t, env.SystemMail.Messages(), "no email for an unknown address (no enumeration)")
}

// An address with a typo is told so, instead of a mail that never comes.
func TestForgotPasswordRefusesAnAddressNoAccountCanBeMailedAt(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.SiteAnonymous(t).SiteAuthPasswordResetsCreate(t.Context(),
		&siteapi.SiteForgotPasswordInput{Email: "john@example"})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string]string{
		"email": "enter an email address you can receive mail at, like name@example.com",
	}, map[string]string(problem.Fields))
}

func TestResetPasswordRejectsInvalidToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	err := c.SiteAuthPasswordUpdate(t.Context(),
		&siteapi.SiteResetPasswordInput{Token: "not-a-token", Password: "whatever123"}, siteapi.SiteAuthPasswordUpdateParams{})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestResetPasswordRejectsWrongPurposeToken(t *testing.T) {
	env := testhelper.Setup(t)
	pub := env.SiteAnonymous(t)
	ctx := t.Context()

	// Take a verify token from a Sign-up mail, then try to use it as a reset token.
	verifyToken := signUpLink(t, env, "Grace Hopper", "grace@example.com")

	err := pub.SiteAuthPasswordUpdate(ctx, &siteapi.SiteResetPasswordInput{Token: verifyToken, Password: "whatever123"}, siteapi.SiteAuthPasswordUpdateParams{})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest, "a verify token must not reset a password")
}

func TestEmailChangeRequiresCurrentPassword(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	err := c.SiteUserEmailChangesCreate(t.Context(), &siteapi.SiteEmailChangeInput{
		NewEmail:        "new@example.com",
		CurrentPassword: "wrong",
	})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.Empty(t, env.SystemMail.Messages())
}

// The frontend sends the new address as it was typed: the spaces after it are not part of it.
func TestEmailChangeMailsTheTypedAddressWithoutTheSpacesAfterIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	err := c.SiteUserEmailChangesCreate(t.Context(), &siteapi.SiteEmailChangeInput{
		NewEmail:        "new@example.com  ",
		CurrentPassword: fixtures.OwnerJohnPassword,
	})
	require.NoError(t, err)

	recipients := testhelper.MailRecipients(env.SystemMail.Messages())
	assert.Equal(t, []string{"new@example.com"}, recipients)
}

// ADR 0031: asking for a Taken address answers 202 like a free one; the owner gets a
// tokenless notice and the requester no confirm link.
func TestEmailChangeToATakenAddressAnswersLikeAFreeOneAndNoticesItsOwner(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for _, target := range []string{"free@example.com", fixtures.MemberMaryEmail} {
		err := c.SiteUserEmailChangesCreate(ctx, &siteapi.SiteEmailChangeInput{
			NewEmail:        siteapi.EmailAddress(target),
			CurrentPassword: fixtures.OwnerJohnPassword,
		})
		require.NoError(t, err, target)
	}

	msgs := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{"free@example.com", fixtures.MemberMaryEmail}, recipients, "one mail job per request")
	assert.Contains(t, msgs[0].Text, "token=")
	assert.NotContains(t, msgs[1].Text, "token=", "a notice must never carry a token")
}

func TestEmailChangeStopsMailingAnAddressOnceItsBudgetIsSpent(t *testing.T) {
	const limit = 3
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{ForgotAddress: limit}))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for range limit + 2 {
		err := c.SiteUserEmailChangesCreate(t.Context(), &siteapi.SiteEmailChangeInput{
			NewEmail:        fixtures.MemberMaryEmail,
			CurrentPassword: fixtures.OwnerJohnPassword,
		})
		require.NoError(t, err)
	}

	msgs := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(msgs)
	assert.Equal(t, slices.Repeat([]string{fixtures.MemberMaryEmail}, limit), recipients)
}

// A password change or signing out everywhere ends what the sessions before it asked for: an email
// change link mailed before it no longer confirms, and the address stays.
func TestEmailChangeLinkDiesWithTheSessionsThatAskedForIt(t *testing.T) {
	cases := map[string]func(t *testing.T, c *siteapi.Client){
		"signing out everywhere": func(t *testing.T, c *siteapi.Client) {
			t.Helper()
			_, err := c.SiteUserSessionsDelete(t.Context())
			require.NoError(t, err)
		},
		"a password change": func(t *testing.T, c *siteapi.Client) {
			t.Helper()
			_, err := c.SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{
				CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword), NewPassword: siteapi.NewOptString("a-brand-new-password-1"),
			})
			require.NoError(t, err)
		},
	}
	for name, revoke := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			authed := env.SiteActor(t, fixtures.OwnerJohnEmail)
			err := authed.SiteUserEmailChangesCreate(t.Context(), &siteapi.SiteEmailChangeInput{
				NewEmail: "moved@example.com", CurrentPassword: fixtures.OwnerJohnPassword,
			})
			require.NoError(t, err)
			_, body := lastSystemEmail(t, env)
			revoke(t, authed)

			_, err = env.SiteAnonymous(t).SiteAuthEmailChangeConfirmationsCreate(t.Context(),
				&siteapi.SiteConfirmEmailChangeInput{Token: tokenFromEmail(t, body)}, siteapi.SiteAuthEmailChangeConfirmationsCreateParams{})

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, "invalid or expired confirmation link", testhelper.SiteMessage(refused))
			john := userByEmail(t, env, fixtures.OwnerJohnEmail)
			assert.Equal(t, fixtures.OwnerJohnEmail, john.Email.String())
		})
	}
}

func TestEmailChangeConfirmSwapsEmail(t *testing.T) {
	env := testhelper.Setup(t)
	authed := env.SiteActor(t, fixtures.OwnerJohnEmail)
	pub := env.SiteAnonymous(t)
	ctx := t.Context()

	err := authed.SiteUserEmailChangesCreate(ctx, &siteapi.SiteEmailChangeInput{
		NewEmail:        "moved@example.com",
		CurrentPassword: fixtures.OwnerJohnPassword,
	})
	require.NoError(t, err)

	// The confirmation link is sent to the NEW address.
	subject, body := lastSystemEmail(t, env)
	assert.Contains(t, subject, "new")
	token := tokenFromEmail(t, body)

	_, err = pub.SiteAuthEmailChangeConfirmationsCreate(ctx, &siteapi.SiteConfirmEmailChangeInput{Token: token}, siteapi.SiteAuthEmailChangeConfirmationsCreateParams{})
	require.NoError(t, err)

	// Login now works with the new email, not the old one.
	newEmail := loginStatus(t, env, "moved@example.com", fixtures.OwnerJohnPassword)
	assert.Equal(t, http.StatusOK, newEmail)
	oldEmail := loginStatus(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, http.StatusUnauthorized, oldEmail)
}
