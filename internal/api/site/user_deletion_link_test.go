package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A User with no password (Pia, and Pax with a Second factor) proves their identity with a mailed link
// (ADR 0050).

// deletionLinkOf is the token of the deletion link holder would be mailed.
func deletionLinkOf(t *testing.T, env *testhelper.TestEnv, holder *ent.User) string {
	t.Helper()
	token, err := testhelper.Module[*users.Links](env).DeletionLink(holder)
	require.NoError(t, err)
	return token
}

func paxCode(t *testing.T) string {
	t.Helper()
	code, err := totp.GenerateCode(fixtures.PaxSecondFactorTotpSecret, time.Now())
	require.NoError(t, err)
	return code
}

func TestSiteUserDeletionLinksCreateMailsTheLink(t *testing.T) {
	env := testhelper.Setup(t)
	pia := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)

	err := pia.SiteUserDeletionLinksCreate(t.Context())

	require.NoError(t, err)
	mail := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.ProviderOnlyPiaEmail}, recipients)
	assert.Contains(t, mail[0].Subject, "Confirm")
	token := tokenFromEmail(t, mail[0].Text)
	holder := env.DB.User.GetX(t.Context(), fixtures.ProviderOnlyPiaID)
	err = testhelper.Module[*users.Links](env).CheckDeletionLink(token, holder)
	assert.NoError(t, err)
}

func TestSiteUserDeletionLinksCreateOfAUserWithAPasswordIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	err := mary.SiteUserDeletionLinksCreate(t.Context())

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
}

func TestSiteUserDeletionLinkProofsCreateReissuesTheSessionWithAFreshProof(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email  string
		userID int64
		code   siteapi.OptString
	}{
		"for the link":                 {fixtures.ProviderOnlyPiaEmail, fixtures.ProviderOnlyPiaID, siteapi.OptString{}},
		"for the link and a good code": {fixtures.ProviderOnlyPaxEmail, fixtures.ProviderOnlyPaxID, siteapi.NewOptString(paxCode(t))},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			holder := env.DB.User.GetX(t.Context(), tc.userID)
			form := &siteapi.SiteDeletionLinkProofInput{Token: deletionLinkOf(t, env, holder), Code: tc.code}

			res, err := actor.SiteUserDeletionLinkProofsCreate(t.Context(), form)

			require.NoError(t, err)
			proven := proofOf(t, res.SetCookie)
			assert.WithinDuration(t, time.Now(), proven, time.Minute)
		})
	}
}

// Pax has a Second factor: the link alone does not prove him, and a wrong code counts like a wrong password.
func TestSiteUserDeletionLinkProofsCreateNeedsTheCodeToo(t *testing.T) {
	for name, tc := range map[string]struct {
		code    siteapi.OptString
		status  int
		fields  []string
		counted []int
	}{
		"which is missing": {siteapi.OptString{}, http.StatusBadRequest, []string{"code"}, []int{}},
		"which is wrong":   {siteapi.NewOptString("000000"), http.StatusForbidden, []string{}, []int{1}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, loginBudget)
			pax := env.SiteActor(t, fixtures.ProviderOnlyPaxEmail)
			holder := env.DB.User.GetX(t.Context(), fixtures.ProviderOnlyPaxID)
			form := &siteapi.SiteDeletionLinkProofInput{Token: deletionLinkOf(t, env, holder), Code: tc.code}

			_, err := pax.SiteUserDeletionLinkProofsCreate(t.Context(), form)

			refused := testhelper.SiteRefusal(t, err, tc.status)
			fields := lo.Keys(refused.Fields)
			assert.Equal(t, tc.fields, fields)
			counted := failuresOf(t, env, fixtures.ProviderOnlyPaxEmail)
			assert.Equal(t, tc.counted, counted)
		})
	}
}

// Zoe's failures are past the budget: while the delay runs even a good link is refused.
func TestSiteUserDeletionLinkProofsCreateWaitsForTheLoginThrottle(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t, loginBudget)
	zoe := env.SiteActor(t, fixtures.ThrottledProviderOnlyZoeEmail)
	holder := env.DB.User.GetX(t.Context(), fixtures.ThrottledProviderOnlyZoeID)
	form := &siteapi.SiteDeletionLinkProofInput{Token: deletionLinkOf(t, env, holder)}

	_, err := zoe.SiteUserDeletionLinkProofsCreate(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusTooManyRequests)
}

// The link is bound to the User and their session epoch, never to the address: another User's, which a later
// User on the same address is too, and one mailed before they signed out everywhere prove nothing.
func TestSiteUserDeletionLinkProofsCreateTakesOnlyALinkOfTheUserAsTheyAre(t *testing.T) {
	env := testhelper.Setup(t)
	pax := env.DB.User.GetX(t.Context(), fixtures.ProviderOnlyPaxID)
	beforeSignOut := env.DB.User.GetX(t.Context(), fixtures.ProviderOnlyPiaID)
	beforeSignOut.SessionEpoch--

	for name, token := range map[string]string{
		"not another User's":                             deletionLinkOf(t, env, pax),
		"not one from before they signed out everywhere": deletionLinkOf(t, env, beforeSignOut),
		"not none": "",
	} {
		t.Run(name, func(t *testing.T) {
			pia := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)
			form := &siteapi.SiteDeletionLinkProofInput{Token: token}

			_, err := pia.SiteUserDeletionLinkProofsCreate(t.Context(), form)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		})
	}
}

func TestSiteUserDeletionLinkProofsCreateOfAnExpiredLinkIsRefused(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	pia := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)
	holder := env.DB.User.GetX(t.Context(), fixtures.ProviderOnlyPiaID)
	form := &siteapi.SiteDeletionLinkProofInput{Token: deletionLinkOf(t, env, holder)}
	clock.Advance(time.Hour + time.Second)

	_, err := pia.SiteUserDeletionLinkProofsCreate(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}
