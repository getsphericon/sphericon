package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/authtoken"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// signer is the production token signer keyed with the test instance's secret, for reading what a mailed
// token carries.
func signer(t *testing.T) *authtoken.Signer {
	t.Helper()
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	return authtoken.New(cfg.JWTSecret, time.Now)
}

// A reset link stands for one User, one mailbox and the password it replaces: once either changes, or
// the token was mailed for another flow, it resets nothing.
func TestSiteAuthRecoveryRefusesAResetLinkThatDoesNotStand(t *testing.T) {
	for name, token := range map[string]func(*testing.T, *testhelper.TestEnv) string{
		"garbage": func(*testing.T, *testhelper.TestEnv) string { return "not-a-token" },
		"mailed to verify an address": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return signinVerifyToken(t, env, fixtures.OwnerJohnID)
		},
		"mailed before the password was replaced": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			john := env.User(t, fixtures.OwnerJohnID)
			john.PasswordHash = "an-earlier-hash"
			token, err := signinLinks(env).PasswordResetLink(john)
			require.NoError(t, err)
			return token
		},
		"mailed to an earlier address": func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			john := env.User(t, fixtures.OwnerJohnID)
			john.Email = "earlier@example.com"
			token, err := signinLinks(env).PasswordResetLink(john)
			require.NoError(t, err)
			return token
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := fakePasswordResetForm(gofakeit.New(1), token(t, env))

			err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, siteapi.SiteErrorCodeInvalidReference, refused.Code.Value)
			assert.Equal(t, "invalid or expired reset link", testhelper.SiteMessage(refused))
			assertSigninPassword(t, env, fixtures.OwnerJohnID, fixtures.OwnerJohnPassword)
		})
	}
}

func TestSiteAuthRecoveryAnswersAnExpiredVerificationLinkAsGone(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	form := fakeVerifyEmailForm(gofakeit.New(1), signinVerifyToken(t, env, fixtures.OwnerJohnID))
	clock.Advance(24*time.Hour + time.Second)

	_, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	refused := testhelper.SiteRefusal(t, err, http.StatusGone)
	assert.False(t, refused.Code.Set)
	assert.Equal(t, "this verification link has expired, request a new one", testhelper.SiteMessage(refused))
}

func TestSiteAuthRecoveryRefusesABrokenVerificationLink(t *testing.T) {
	env := testhelper.Setup(t)
	goneUser, err := signinLinks(env).VerificationLink(&ent.User{ID: 987654, Email: "ghost@example.com"})
	require.NoError(t, err)
	for name, token := range map[string]string{"garbage": "garbage", "of a User that no longer exists": goneUser} {
		t.Run(name, func(t *testing.T) {
			form := fakeVerifyEmailForm(gofakeit.New(1), token)

			_, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, siteapi.SiteErrorCodeInvalidReference, refused.Code.Value)
		})
	}
}

// To the confirmer a Taken address is an invalid link (ADR 0031): the answer never says it is in use.
// A link asked for before a password change or signing out everywhere died with that session epoch.
// then makes the User the one the link was asked for by.
func TestSiteAuthRecoveryRefusesAnEmailChangeLinkThatDoesNotStand(t *testing.T) {
	const invalid = "invalid or expired confirmation link"
	for name, link := range map[string]struct {
		then     func(john *ent.User)
		newEmail string
		message  string
	}{
		"asked for from an earlier address":       {func(john *ent.User) { john.Email = "earlier@example.com" }, "moved@example.com", invalid},
		"asked for by a session that ended since": {func(john *ent.User) { john.SessionEpoch = -1 }, "moved@example.com", invalid},
		"to an address taken meanwhile":           {func(*ent.User) {}, fixtures.MemberMaryEmail, invalid},
		"that names no address":                   {func(*ent.User) {}, "", "invalid confirmation link"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			asking := env.User(t, fixtures.OwnerJohnID)
			link.then(asking)
			token, err := signinLinks(env).EmailChangeLink(asking, link.newEmail)
			require.NoError(t, err)
			form := &siteapi.SiteConfirmEmailChangeInput{Token: token}

			_, err = env.SiteAnonymous(t).SiteAuthEmailChangeConfirmationsCreate(t.Context(), form, siteapi.SiteAuthEmailChangeConfirmationsCreateParams{})

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, link.message, testhelper.SiteMessage(refused))
			john := env.User(t, fixtures.OwnerJohnID)
			assert.Equal(t, fixtures.OwnerJohnEmail, john.Email.String())
			assert.Equal(t, int64(0), john.SessionEpoch)
		})
	}
}
