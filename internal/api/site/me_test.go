package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// loginStatus drives the real login endpoint and returns the status code,
// used to prove a password change took effect end to end.
func loginStatus(t *testing.T, env *testhelper.TestEnv, email, password string) int {
	t.Helper()
	rec := postLogin(t, env, email, password)
	require.NotContains(t, rec.Body.String(), siteapi.SiteLoginOutcomeUnverified, "the address is not verified")
	return rec.Code
}

func TestSiteUserGetMe(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	me, err := c.SiteUserGetMe(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "John", me.Name)
	assert.Equal(t, siteapi.EmailAddress(fixtures.OwnerJohnEmail), me.Email)
}

func TestSiteUserUpdateMeName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	res, err := c.SiteUserUpdateMe(ctx, &siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName("Renamed")})
	require.NoError(t, err)
	updated := res
	assert.Equal(t, "Renamed", updated.Response.Name)

	// The change persists.
	me, err := c.SiteUserGetMe(ctx)
	require.NoError(t, err)
	assert.Equal(t, "Renamed", me.Name)
}

func TestSiteUserUpdateMeRejectsBlankName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteUserUpdateMe(t.Context(),
		&siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName("   ")})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// The User time zone (ADR 0068) is set and cleared through the profile, and a change of the name
// alone keeps it.
func TestSiteUserUpdateMeTimezone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	me, err := c.SiteUserGetMe(ctx)
	require.NoError(t, err)
	assert.True(t, me.Timezone.IsNull(), "no zone until the User chooses one")

	_, err = c.SiteUserUpdateMe(ctx, &siteapi.SiteUpdateMeInput{Timezone: siteapi.NewOptNilTimeZoneName("Europe/Berlin")})
	require.NoError(t, err)
	_, err = c.SiteUserUpdateMe(ctx, &siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName("Renamed")})
	require.NoError(t, err)
	me, err = c.SiteUserGetMe(ctx)
	require.NoError(t, err)
	zone, ok := me.Timezone.Get()
	require.True(t, ok)
	assert.Equal(t, siteapi.TimeZoneName("Europe/Berlin"), zone)

	_, err = c.SiteUserUpdateMe(ctx, &siteapi.SiteUpdateMeInput{Timezone: siteapi.OptNilTimeZoneName{Set: true, Null: true}})
	require.NoError(t, err)
	me, err = c.SiteUserGetMe(ctx)
	require.NoError(t, err)
	assert.True(t, me.Timezone.IsNull(), "null clears the zone")
}

func TestSiteUserUpdateMeRejectsUnknownTimezone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteUserUpdateMe(t.Context(),
		&siteapi.SiteUpdateMeInput{Timezone: siteapi.NewOptNilTimeZoneName("Mars/Olympus")})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// The Regional format is set, stored in its canonical spelling and cleared through the profile, and
// a change of the name alone keeps it.
func TestSiteUserUpdateMeRegionalFormat(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	me, err := c.SiteUserGetMe(ctx)
	require.NoError(t, err)
	assert.True(t, me.RegionalFormat.IsNull(), "no format until the User chooses one")

	_, err = c.SiteUserUpdateMe(ctx, &siteapi.SiteUpdateMeInput{RegionalFormat: siteapi.NewOptNilRegionalFormat("de-de")})
	require.NoError(t, err)
	_, err = c.SiteUserUpdateMe(ctx, &siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName("Renamed")})
	require.NoError(t, err)
	me, err = c.SiteUserGetMe(ctx)
	require.NoError(t, err)
	format, ok := me.RegionalFormat.Get()
	require.True(t, ok)
	assert.Equal(t, siteapi.RegionalFormat("de-DE"), format, "stored in the canonical spelling, kept by an unrelated change")

	_, err = c.SiteUserUpdateMe(ctx, &siteapi.SiteUpdateMeInput{RegionalFormat: siteapi.OptNilRegionalFormat{Set: true, Null: true}})
	require.NoError(t, err)
	me, err = c.SiteUserGetMe(ctx)
	require.NoError(t, err)
	assert.True(t, me.RegionalFormat.IsNull(), "null clears the format")
}

func TestSiteUserUpdateMeRejectsMalformedRegionalFormat(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	for _, tag := range []string{"xx-??", "not a tag", "   "} {
		t.Run(tag, func(t *testing.T) {
			_, err := c.SiteUserUpdateMe(ctx, &siteapi.SiteUpdateMeInput{RegionalFormat: siteapi.NewOptNilRegionalFormat(siteapi.RegionalFormat(tag))})
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}
	me, err := c.SiteUserGetMe(ctx)
	require.NoError(t, err)
	assert.True(t, me.RegionalFormat.IsNull(), "a refused tag stores nothing")
}

func TestSiteUserUpdateMePasswordWrongCurrent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{
		CurrentPassword: siteapi.NewOptString("wrong"),
		NewPassword:     siteapi.NewOptString("newsecret123"),
	})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	// Original password still works.
	status := loginStatus(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, http.StatusOK, status)
}

func TestSiteUserUpdateMePasswordChange(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{
		CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword),
		NewPassword:     siteapi.NewOptString("newsecret123"),
	})
	require.NoError(t, err)

	// The new password works; the old one no longer does.
	newStatus := loginStatus(t, env, fixtures.OwnerJohnEmail, "newsecret123")
	assert.Equal(t, http.StatusOK, newStatus)
	oldStatus := loginStatus(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, http.StatusUnauthorized, oldStatus)
}

func TestSiteUserUpdateMeWrongCurrentPasswordsAreThrottled(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 3}))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for range 3 {
		_, err := c.SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{
			CurrentPassword: siteapi.NewOptString("wrong"),
			NewPassword:     siteapi.NewOptString("newsecret123"),
		})
		testhelper.SiteRefusal(t, err, http.StatusForbidden)
	}

	_, err := c.SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{
		CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword),
		NewPassword:     siteapi.NewOptString("newsecret123"),
	})

	testhelper.SiteRefusal(t, err, http.StatusTooManyRequests, "while the delay runs even the right password is refused")
}

func TestSiteUserEmailChangesCreateWrongCurrentPasswordsAreThrottled(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 3}))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for range 3 {
		err := c.SiteUserEmailChangesCreate(t.Context(), &siteapi.SiteEmailChangeInput{
			NewEmail: "new-john@gmail.com", CurrentPassword: "wrong",
		})
		testhelper.SiteRefusal(t, err, http.StatusForbidden)
	}

	err := c.SiteUserEmailChangesCreate(t.Context(), &siteapi.SiteEmailChangeInput{
		NewEmail: "new-john@gmail.com", CurrentPassword: fixtures.OwnerJohnPassword,
	})

	testhelper.SiteRefusal(t, err, http.StatusTooManyRequests)
}

func TestAWrongCurrentPasswordOnTheProfileCountsAgainstTheLoginBudget(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 3}))
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	for range 3 {
		_, err := c.SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{
			CurrentPassword: siteapi.NewOptString("wrong"),
			NewPassword:     siteapi.NewOptString("newsecret123"),
		})
		testhelper.SiteRefusal(t, err, http.StatusForbidden)
	}

	status := loginStatus(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, http.StatusTooManyRequests, status)
}
