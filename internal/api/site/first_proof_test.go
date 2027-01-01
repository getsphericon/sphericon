package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/membership"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The first proof of an address drops the ways into the account that were set up before it:
// whoever proves the address is the one who controls the account (ADR 0170). Sid's address is Verified but was
// never proven, and a squatter who knew his password linked their Google account to it, enrolled their Second
// factor and minted a Personal token and an Agent connection.

// sidWithGoogle is Sid's own Google account, whose address Google vouches for.
var sidWithGoogle = testhelper.SigninIdentity{
	Subject: "google-subject-of-sid", Email: fixtures.AlderOwnerSidEmail, EmailVerified: true, HostedDomain: "alder.test", Name: "Sid",
}

// provenWaysIn is what opens the User's account besides the password: the provider accounts by their subjects, the
// state of the Second factor and the live credentials of the User's Memberships.
type provenWaysIn struct {
	Subjects     []string
	SecondFactor secondfactors.Status
	Credentials  []int64
}

func provenWaysInOf(t *testing.T, env *testhelper.TestEnv, userID int64) provenWaysIn {
	t.Helper()
	factor, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), userID)
	require.NoError(t, err)
	live, err := env.Unscoped.APIToken.Query().Where(apitoken.HasMembershipWith(membership.UserID(userID)), apitoken.RevokedAtIsNil()).
		Order(ent.Asc(apitoken.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return provenWaysIn{Subjects: subjectsOf(t, env, userID), SecondFactor: factor, Credentials: live}
}

// No second step is asked: the factor was not the owner's. The moved epoch ends the squatter's sessions, and their
// Google account opens nothing, since it is linked to nobody.
func TestAProviderProofDropsWhatWasSetUpBeforeIt(t *testing.T) {
	env, fake := signinEnv(t)
	params := peopleProviderReturn(t, env, fake, sidWithGoogle)

	landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "/", landed.Location)
	left := provenWaysInOf(t, env, fixtures.AlderOwnerSidID)
	assert.Equal(t, provenWaysIn{Subjects: []string{sidWithGoogle.Subject}}, left)
	sid := env.User(t, fixtures.AlderOwnerSidID)
	assert.NotNil(t, sid.EmailProvenAt)
	assert.Equal(t, int64(2), sid.SessionEpoch)
}

// A reset link mailed to the address is its first proof too: the owner who follows it gets the
// account without what was set up before.
func TestAResetLinkProofDropsWhatWasSetUpBeforeIt(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeJoinerResetForm(gofakeit.New(1), resetLinkOf(t, env, fixtures.AlderOwnerSidID))
	form.Password = "brandnewpass1"

	err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

	require.NoError(t, err)
	left := provenWaysInOf(t, env, fixtures.AlderOwnerSidID)
	assert.Equal(t, provenWaysIn{}, left)
	sid := env.User(t, fixtures.AlderOwnerSidID)
	assert.NotNil(t, sid.EmailProvenAt)
	assert.Equal(t, int64(2), sid.SessionEpoch)
	opens := credentials.VerifyPassword(sid.PasswordHash, "brandnewpass1")
	assert.True(t, opens)
}

// Only the first proof drops anything: a reset link of an address proven before is a plain password
// change, and Sam keeps his Second factor, his Google account and his Personal token.
func TestAResetLinkOfAProvenAddressKeepsWhatWasSetUp(t *testing.T) {
	env := testhelper.Setup(t)
	before := provenWaysInOf(t, env, fixtures.SecondFactorSamID)
	form := fakeJoinerResetForm(gofakeit.New(1), resetLinkOf(t, env, fixtures.SecondFactorSamID))

	err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

	require.NoError(t, err)
	left := provenWaysInOf(t, env, fixtures.SecondFactorSamID)
	assert.Equal(t, before, left)
	assert.True(t, left.SecondFactor.Enabled)
	assert.Equal(t, []int64{fixtures.UmbrellaSamPersonalTokenID}, left.Credentials)
	assert.Equal(t, []string{fixtures.SamGoogleIdentitySubject}, left.Subjects)
}
