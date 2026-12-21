package site_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	entuser "github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/authtoken"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// signer is the production token signer keyed with the test instance's secret,
// for minting tokens in states the public flows never emit (unknown user, stale
// address, taken address).
func signer(t *testing.T) *authtoken.Signer {
	t.Helper()
	return authtoken.New(signerSecret(t), time.Now)
}

func signerSecret(t *testing.T) string {
	t.Helper()
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	return cfg.JWTSecret
}

// Verifying an address creates a Workspace named "Personal" for each User: the name is not
// unique, so two Users both get "Personal", each under an id of its own.
func TestSiteAuthVerifyNamesEveryFirstWorkspacePersonal(t *testing.T) {
	env := testhelper.Setup(t)

	wsOf := func(email string) (*ent.Workspace, memberrole.Role) {
		signUpAndVerify(t, env, "Someone", email, "password123")
		u, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(email))).Only(t.Context())
		require.NoError(t, err)
		ws, err := env.DB.Workspace.Query().Where(workspace.HasMembershipsWith(membership.UserID(u.ID))).Only(t.Context())
		require.NoError(t, err)
		m, err := env.Unscoped.Membership.Query().Where(membership.UserID(u.ID), membership.WorkspaceID(ws.ID)).Only(t.Context())
		require.NoError(t, err)
		return ws, m.Role
	}

	first, role := wsOf("one@example.com")
	assert.Equal(t, "Personal", first.Name)
	assert.Equal(t, memberrole.Owner, role)

	second, _ := wsOf("two@example.com")
	assert.Equal(t, "Personal", second.Name)
	assert.NotEqual(t, first.ID, second.ID)
}

func TestSiteAuthRecoveryRejectsBadTokens(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)
	ctx := t.Context()
	s := signer(t)
	john, err := env.DB.User.Get(ctx, fixtures.OwnerJohnID)
	require.NoError(t, err)

	t.Run("reset requires a password", func(t *testing.T) {
		err := c.SiteAuthPasswordUpdate(ctx, &siteapi.SiteResetPasswordInput{Token: "whatever", Password: ""})
		problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, map[string]string(problem.Fields), "password")
	})

	t.Run("verify rejects garbage", func(t *testing.T) {
		_, err := c.SiteAuthEmailVerificationsCreate(ctx, &siteapi.SiteVerifyEmailInput{Token: "garbage", Password: siteapi.NewOptString("password123")}, siteapi.SiteAuthEmailVerificationsCreateParams{})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	})

	t.Run("verify answers an expired link as gone, and a broken one as invalid", func(t *testing.T) {
		past := authtoken.New(signerSecret(t), func() time.Time { return time.Now().Add(-2 * time.Hour) })
		tok, err := past.Mint(authtoken.PurposeEmailVerify, john.ID, john.PasswordHash, time.Hour, map[string]string{"email": john.Email.String()})
		require.NoError(t, err)
		_, err = c.SiteAuthEmailVerificationsCreate(ctx, &siteapi.SiteVerifyEmailInput{Token: tok, Password: siteapi.NewOptString("password123")}, siteapi.SiteAuthEmailVerificationsCreateParams{})
		problem := testhelper.SiteRefusal(t, err, http.StatusGone, "an expired link is a 410")
		assert.False(t, problem.Code.Set)
		assert.NotEmpty(t, testhelper.SiteMessage(problem))

		_, err = c.SiteAuthEmailVerificationsCreate(ctx, &siteapi.SiteVerifyEmailInput{Token: "garbage", Password: siteapi.NewOptString("password123")}, siteapi.SiteAuthEmailVerificationsCreateParams{})
		problem = testhelper.SiteRefusal(t, err, http.StatusBadRequest, "a broken link stays a 400")
		assert.Equal(t, siteapi.SiteErrorCodeInvalidReference, problem.Code.Value)
	})

	t.Run("verify rejects a token for a user that no longer exists", func(t *testing.T) {
		tok, err := s.Mint(authtoken.PurposeEmailVerify, 987654, "", time.Hour, map[string]string{"email": "ghost@example.com"})
		require.NoError(t, err)
		_, err = c.SiteAuthEmailVerificationsCreate(ctx, &siteapi.SiteVerifyEmailInput{Token: tok, Password: siteapi.NewOptString("password123")}, siteapi.SiteAuthEmailVerificationsCreateParams{})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	})

	t.Run("confirm email change rejects garbage", func(t *testing.T) {
		_, err := c.SiteAuthEmailChangeConfirmationsCreate(ctx, &siteapi.SiteConfirmEmailChangeInput{Token: "garbage"}, siteapi.SiteAuthEmailChangeConfirmationsCreateParams{})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	})

	t.Run("confirm email change rejects a token without a new address", func(t *testing.T) {
		tok, err := s.Mint(authtoken.PurposeEmailChange, john.ID, fmt.Sprintf("%s %d", john.Email, john.SessionEpoch), time.Hour, nil)
		require.NoError(t, err)
		_, err = c.SiteAuthEmailChangeConfirmationsCreate(ctx, &siteapi.SiteConfirmEmailChangeInput{Token: tok}, siteapi.SiteAuthEmailChangeConfirmationsCreateParams{})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	})

	t.Run("confirm email change never says the address is in use", func(t *testing.T) {
		tok, err := s.Mint(authtoken.PurposeEmailChange, john.ID, john.Email.String(), time.Hour, map[string]string{"new": fixtures.MemberMaryEmail})
		require.NoError(t, err)
		_, err = c.SiteAuthEmailChangeConfirmationsCreate(ctx, &siteapi.SiteConfirmEmailChangeInput{Token: tok}, siteapi.SiteAuthEmailChangeConfirmationsCreateParams{})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest, "to the confirmer a Taken address is an invalid link (ADR 0031)")
		after, err := env.DB.User.Get(ctx, john.ID)
		require.NoError(t, err)
		assert.Equal(t, fixtures.OwnerJohnEmail, after.Email.String())
	})
}

func TestSiteUserEmailChangesCreateEdgeCases(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	err := c.SiteUserEmailChangesCreate(ctx, &siteapi.SiteEmailChangeInput{
		NewEmail: siteapi.EmailAddress(fixtures.OwnerJohnEmail), CurrentPassword: fixtures.OwnerJohnPassword,
	})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest, "the new address must differ")
	assert.Empty(t, env.SystemMail.Messages())

	anon := env.SiteAnonymous(t)
	err = anon.SiteUserEmailChangesCreate(ctx, &siteapi.SiteEmailChangeInput{NewEmail: "x@example.com", CurrentPassword: "x"})
	require.Error(t, err)
}
