package signup_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// readVerification is u's mailed verification link, followed from a browser that sends password.
func readVerification(t *testing.T, env *testhelper.TestEnv, u *ent.User, password string) users.VerificationLinkRead {
	t.Helper()
	links := testhelper.Module[*users.Links](env)
	token, err := links.VerificationLink(u)
	require.NoError(t, err)
	read, err := links.Verification(t.Context(), users.VerificationInput{Token: token, Password: password})
	require.NoError(t, err)
	return read
}

// The verification link is single use even when two submissions race past the
// handler's own check: the write itself only lands on a still-Unverified User.
func TestVerifyEmailLandsOnlyOnAnUnverifiedUser(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)
	creation := testhelper.Module[*signup.Verification](env)
	unverified, err := acc.User(t.Context(), fixtures.FreshUnverifiedUserID)
	require.NoError(t, err)
	first := readVerification(t, env, unverified, "password-one")
	second := readVerification(t, env, unverified, "password-two")

	_, err = creation.VerifyEmail(t.Context(), first)
	require.NoError(t, err)
	_, err = creation.VerifyEmail(t.Context(), second)
	require.ErrorIs(t, err, users.ErrAlreadyVerified)

	stored, err := acc.User(t.Context(), fixtures.FreshUnverifiedUserID)
	require.NoError(t, err)
	assert.Equal(t, first.PasswordHash, stored.PasswordHash, "the second submission overwrote nothing")
	assert.EqualValues(t, 1, stored.SessionEpoch, "verification ends earlier sessions once")
}

// The completion lands only while the stored password is the one the link was checked against.
func TestVerifyEmailIsRefusedWhenThePasswordWasReplacedSinceTheLinkWasRead(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)
	unverified, err := acc.User(t.Context(), fixtures.FreshUnverifiedUserID)
	require.NoError(t, err)
	read := readVerification(t, env, unverified, "password-one")
	// test writes: the repeated Sign-up is what the completion below must notice
	_, err = acc.ReplaceUnverifiedPassword(t.Context(), users.ReplaceUnverifiedPasswordInput{UserID: unverified.ID, PasswordHash: "another-hash"})
	require.NoError(t, err)

	_, err = testhelper.Module[*signup.Verification](env).VerifyEmail(t.Context(), read)

	require.ErrorIs(t, err, users.ErrVerifyLinkInvalid)
	stored, err := acc.User(t.Context(), unverified.ID)
	require.NoError(t, err)
	assert.Nil(t, stored.EmailVerifiedAt)
}
