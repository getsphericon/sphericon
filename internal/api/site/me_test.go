package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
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

// A User has no time zone and no Regional format until they choose one.
func TestSiteUserGetMeAnswersTheProfile(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	me, err := john.SiteUserGetMe(t.Context())

	require.NoError(t, err)
	assert.Equal(t, fixtures.OwnerJohnName, me.Name)
	assert.Equal(t, siteapi.EmailAddress(fixtures.OwnerJohnEmail), me.Email)
	assert.True(t, me.Timezone.IsNull())
	assert.True(t, me.RegionalFormat.IsNull())
}

// The User time zone (ADR 0068) and the Regional format, stored in its canonical spelling, are set
// through the profile.
func TestSiteUserUpdateMeSetsTheZoneAndTheFormat(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeProfileForm(gofakeit.New(1))
	form.Name = siteapi.NewOptUserName("Renamed")
	form.Timezone = siteapi.NewOptNilTimeZoneName("Europe/Berlin")
	form.RegionalFormat = siteapi.NewOptNilRegionalFormat("de-de")

	me, err := john.SiteUserUpdateMe(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, "Renamed", me.Response.Name)
	assert.Equal(t, siteapi.NewNilTimeZoneName("Europe/Berlin"), me.Response.Timezone)
	assert.Equal(t, siteapi.NewNilRegionalFormat("de-DE"), me.Response.RegionalFormat)
	stored := env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID)
	assert.Equal(t, "Renamed", stored.Name)
	assert.Equal(t, new("Europe/Berlin"), stored.Timezone)
	assert.Equal(t, new("de-DE"), stored.RegionalFormat)
}

func TestSiteUserUpdateMeOfTheNameAloneKeepsTheZoneAndTheFormat(t *testing.T) {
	env := testhelper.Setup(t)
	neil := env.SiteActor(t, fixtures.LarchMemberNeilEmail)
	form := fakeProfileForm(gofakeit.New(1))
	form.Name = siteapi.NewOptUserName("Renamed")

	me, err := neil.SiteUserUpdateMe(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, "Renamed", me.Response.Name)
	assert.Equal(t, siteapi.NewNilTimeZoneName("Europe/Berlin"), me.Response.Timezone)
	assert.Equal(t, siteapi.NewNilRegionalFormat("de-DE"), me.Response.RegionalFormat)
	stored := env.DB.User.GetX(t.Context(), fixtures.LarchMemberNeilID)
	assert.Equal(t, new("Europe/Berlin"), stored.Timezone)
	assert.Equal(t, new("de-DE"), stored.RegionalFormat)
}

func TestSiteUserUpdateMeClearsTheZoneAndTheFormatWithNull(t *testing.T) {
	env := testhelper.Setup(t)
	neil := env.SiteActor(t, fixtures.LarchMemberNeilEmail)
	form := &siteapi.SiteUpdateMeInput{
		Timezone:       siteapi.OptNilTimeZoneName{Set: true, Null: true},
		RegionalFormat: siteapi.OptNilRegionalFormat{Set: true, Null: true},
	}

	me, err := neil.SiteUserUpdateMe(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, fixtures.LarchMemberNeilName, me.Response.Name)
	assert.True(t, me.Response.Timezone.IsNull())
	assert.True(t, me.Response.RegionalFormat.IsNull())
	stored := env.DB.User.GetX(t.Context(), fixtures.LarchMemberNeilID)
	assert.Nil(t, stored.Timezone)
	assert.Nil(t, stored.RegionalFormat)
}

func TestSiteUserUpdateMeIsRefusedAndChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		form   siteapi.SiteUpdateMeInput
		fields []string
	}{
		"with a blank name":           {siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName("   ")}, []string{"name"}},
		"with an unknown time zone":   {siteapi.SiteUpdateMeInput{Timezone: siteapi.NewOptNilTimeZoneName("Mars/Olympus")}, []string{"timezone"}},
		"with a malformed format tag": {siteapi.SiteUpdateMeInput{RegionalFormat: siteapi.NewOptNilRegionalFormat("xx-??")}, []string{"regionalFormat"}},
		"with a format of words":      {siteapi.SiteUpdateMeInput{RegionalFormat: siteapi.NewOptNilRegionalFormat("not a tag")}, []string{"regionalFormat"}},
		"with a blank format":         {siteapi.SiteUpdateMeInput{RegionalFormat: siteapi.NewOptNilRegionalFormat("   ")}, []string{"regionalFormat"}},
	} {
		t.Run(name, func(t *testing.T) {
			neil := env.SiteActor(t, fixtures.LarchMemberNeilEmail)

			_, err := neil.SiteUserUpdateMe(t.Context(), &tc.form)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			fields := lo.Keys(refused.Fields)
			assert.Equal(t, tc.fields, fields)
			stored := env.DB.User.GetX(t.Context(), fixtures.LarchMemberNeilID)
			assert.Equal(t, fixtures.LarchMemberNeilName, stored.Name)
			assert.Equal(t, new("Europe/Berlin"), stored.Timezone)
			assert.Equal(t, new("de-DE"), stored.RegionalFormat)
		})
	}
}

func TestSiteUserUpdateMeChangesThePassword(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeProfilePasswordForm(gofakeit.New(1), fixtures.OwnerJohnPassword)
	form.NewPassword = siteapi.NewOptString("newsecret123")

	_, err := john.SiteUserUpdateMe(t.Context(), form)

	require.NoError(t, err)
	stored := env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID)
	opensWithTheNew := credentials.VerifyPassword(stored.PasswordHash, "newsecret123")
	assert.True(t, opensWithTheNew)
	opensWithTheOld := credentials.VerifyPassword(stored.PasswordHash, fixtures.OwnerJohnPassword)
	assert.False(t, opensWithTheOld)
}

// A wrong current password counts against the login budget, as a wrong password at login does.
func TestSiteUserUpdateMeWithAWrongCurrentPasswordIsRefusedAndCounted(t *testing.T) {
	env := testhelper.Setup(t, loginBudget)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeProfilePasswordForm(gofakeit.New(1), "wrong")

	_, err := john.SiteUserUpdateMe(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	stored := env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID)
	opensWithTheOld := credentials.VerifyPassword(stored.PasswordHash, fixtures.OwnerJohnPassword)
	assert.True(t, opensWithTheOld)
	counted := failuresOf(t, env, fixtures.OwnerJohnEmail)
	assert.Equal(t, []int{1}, counted)
}

func TestSiteUserEmailChangesCreateWithAWrongCurrentPasswordIsRefusedAndCounted(t *testing.T) {
	env := testhelper.Setup(t, loginBudget)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := fakeProfileEmailForm(gofakeit.New(1), "wrong")
	form.NewEmail = "new-john@gmail.com"

	err := john.SiteUserEmailChangesCreate(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
	counted := failuresOf(t, env, fixtures.OwnerJohnEmail)
	assert.Equal(t, []int{1}, counted)
}

// Vic's failures are past the budget: while the delay runs even the right password is refused.
func TestSiteUserUpdateMeOfThePasswordWaitsForTheLoginThrottle(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t, loginBudget)
	vic := env.SiteActor(t, fixtures.ThrottledVicEmail)
	form := fakeProfilePasswordForm(gofakeit.New(1), fixtures.ThrottledVicPassword)

	_, err := vic.SiteUserUpdateMe(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusTooManyRequests)
	stored := env.DB.User.GetX(t.Context(), fixtures.ThrottledVicID)
	opensWithTheOld := credentials.VerifyPassword(stored.PasswordHash, fixtures.ThrottledVicPassword)
	assert.True(t, opensWithTheOld)
}

func TestSiteUserEmailChangesCreateWaitsForTheLoginThrottle(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t, loginBudget)
	vic := env.SiteActor(t, fixtures.ThrottledVicEmail)
	form := fakeProfileEmailForm(gofakeit.New(1), fixtures.ThrottledVicPassword)
	form.NewEmail = "new-vic@gmail.com"

	err := vic.SiteUserEmailChangesCreate(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusTooManyRequests)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
}
