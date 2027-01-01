package site_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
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

// lastSystemEmail returns the text of the most recent captured platform email.
func lastSystemEmail(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	msgs := env.SystemMail.Messages()
	require.NotEmpty(t, msgs, "expected a system email to be sent")
	last := msgs[len(msgs)-1]
	return last.Text
}

// The mailed link is John's: it resets his password and nobody else's (what following it does is
// TestSessionRevocationAPasswordResetEndsEverySession).
func TestForgotPasswordMailsAResetLink(t *testing.T) {
	env := testhelper.Setup(t)
	form := &siteapi.SiteForgotPasswordInput{Email: fixtures.OwnerJohnEmail}

	err := env.SiteAnonymous(t).SiteAuthPasswordResetsCreate(t.Context(), form)

	require.NoError(t, err)
	messages := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(messages)
	require.Equal(t, []string{fixtures.OwnerJohnEmail}, recipients)
	link, err := signinLinks(env).PasswordReset(t.Context(), users.PasswordResetInput{Token: tokenFromEmail(t, messages[0].Text), Password: "brandnewpass1"})
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.OwnerJohnID), link.UserID)
}

// Pia has no password, as the undo of an email change leaves an account (ADR 0198): the link is how she gets one.
func TestForgotPasswordMailsAResetLinkToAUserWithoutAPassword(t *testing.T) {
	env := testhelper.Setup(t)
	form := &siteapi.SiteForgotPasswordInput{Email: fixtures.ProviderOnlyPiaEmail}

	err := env.SiteAnonymous(t).SiteAuthPasswordResetsCreate(t.Context(), form)

	require.NoError(t, err)
	messages := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(messages)
	require.Equal(t, []string{fixtures.ProviderOnlyPiaEmail}, recipients)
	link, err := signinLinks(env).PasswordReset(t.Context(), users.PasswordResetInput{Token: tokenFromEmail(t, messages[0].Text), Password: "brandnewpass1"})
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.ProviderOnlyPiaID), link.UserID)
}

func TestForgotPasswordUnknownEmailIsSilent(t *testing.T) {
	env := testhelper.Setup(t)
	form := &siteapi.SiteForgotPasswordInput{Email: "nobody@example.com"}

	err := env.SiteAnonymous(t).SiteAuthPasswordResetsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Empty(t, env.SystemMail.Messages(), "no email for an unknown address (no enumeration)")
}

// An address with a typo is told so, instead of a mail that never comes.
func TestForgotPasswordRefusesAnAddressNoAccountCanBeMailedAt(t *testing.T) {
	env := testhelper.Setup(t)
	form := &siteapi.SiteForgotPasswordInput{Email: "john@example"}

	err := env.SiteAnonymous(t).SiteAuthPasswordResetsCreate(t.Context(), form)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.SiteErrorFields{
		"email": "enter an email address you can receive mail at, like name@example.com",
	}, refused.Fields)
}

// Steve's two failed sign-ins of just now (fixtures/auth_attempts.yml) still count after his reset.
func TestAPasswordResetLeavesTheLoginDelayRunning(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 2}))
	form := fakePasswordResetForm(gofakeit.New(1), signinResetToken(t, env, fixtures.SignetSpentSteveID))

	err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

	require.NoError(t, err)
	failures := signinFailures(t, env, fixtures.SignetSpentSteveEmail)
	assert.Equal(t, 2, failures[fixtures.SignetSpentSteveEmail])
}

// The confirmation link goes to the new address. The frontend sends that address as it was typed: the
// spaces after it are not part of it.
func TestEmailChangeMailsTheLinkToTheTypedAddressWithoutTheSpacesAfterIt(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeEmailChangeForm(gofakeit.New(1), fixtures.OwnerJohnPassword)
	form.NewEmail = "new@example.com  "

	err := john.SiteUserEmailChangesCreate(t.Context(), form)

	require.NoError(t, err)
	messages := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(messages)
	require.Equal(t, []string{"new@example.com"}, recipients)
	assert.Contains(t, messages[0].Subject, "new")
	assert.Contains(t, messages[0].Text, "token=")
	stored := env.User(t, fixtures.OwnerJohnID)
	assert.Equal(t, fixtures.OwnerJohnEmail, stored.Email.String(), "the address stays until the link is followed")
}

// ADR 0031: asking for a Taken address answers 202 like a free one; the owner gets a
// tokenless notice and the requester no confirm link.
func TestEmailChangeToATakenAddressNoticesItsOwner(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeEmailChangeForm(gofakeit.New(1), fixtures.OwnerJohnPassword)
	form.NewEmail = fixtures.MemberMaryEmail

	err := john.SiteUserEmailChangesCreate(t.Context(), form)

	require.NoError(t, err)
	messages := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(messages)
	require.Equal(t, []string{fixtures.MemberMaryEmail}, recipients)
	assert.NotContains(t, messages[0].Text, "token=", "a notice must never carry a token")
}

// The answer is the one of an address with budget left, and no mail goes out. Spent Steve's address has
// had its three mails of the hour (fixtures/auth_attempts.yml).
func TestEmailChangeStopsMailingAnAddressOnceItsBudgetIsSpent(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t, testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 3}))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeEmailChangeForm(gofakeit.New(1), fixtures.OwnerJohnPassword)
	form.NewEmail = fixtures.SignetSpentSteveEmail

	err := john.SiteUserEmailChangesCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestEmailChangeRefusals(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for name, refusal := range map[string]struct {
		email, password string
		status          int
	}{
		"with a wrong password":     {"new@example.com", "wrong", http.StatusForbidden},
		"to the address it has now": {fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			form := &siteapi.SiteEmailChangeInput{NewEmail: siteapi.EmailAddress(refusal.email), CurrentPassword: refusal.password}

			err := john.SiteUserEmailChangesCreate(t.Context(), form)

			testhelper.SiteRefusal(t, err, refusal.status)
			assert.Empty(t, env.SystemMail.Messages())
		})
	}
}
