package secondfactors_test

import (
	"testing"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The session and the proof of identity are checked against the User as the request loaded them.
// A change of their Second factor is refused once their sessions were ended since: nothing changes.
func TestAFactorChangeOnAnEndedSessionIsRefused(t *testing.T) {
	env, c := setup(t)
	self := testhelper.Module[*secondfactors.SelfService](env)
	accounts := testhelper.Module[*users.Module](env)
	sam, err := env.DB.User.Get(t.Context(), fixtures.SecondFactorSamID)
	require.NoError(t, err)
	john, err := env.DB.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	enrollment, err := self.StartEnrollment(t.Context(), john, users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err)
	code, err := totp.GenerateCode(enrollment.Secret, c.Now())
	require.NoError(t, err)
	// test writes: the sessions end between the read of the User and the change
	require.NoError(t, accounts.EndSessions(t.Context(), sam.ID))
	// test writes: the same for John
	require.NoError(t, accounts.EndSessions(t.Context(), john.ID))
	johnProof := users.IdentityProof{Password: fixtures.OwnerJohnPassword}
	samStep := secondfactors.CodeInput{Code: samCode(t, c), Proof: users.IdentityProof{Password: fixtures.SecondFactorSamPassword}}

	_, started := self.StartEnrollment(t.Context(), john, johnProof)
	_, confirmed := self.ConfirmEnrollment(t.Context(), john, secondfactors.ConfirmInput{EnrollmentID: enrollment.ID, Code: code, Proof: johnProof})
	_, regenerated := self.RegenerateRecoveryCodes(t.Context(), sam, samStep)
	_, disabled := self.Disable(t.Context(), sam, samStep)

	require.ErrorIs(t, started, users.ErrIdentityProofRequired)
	require.ErrorIs(t, confirmed, users.ErrIdentityProofRequired)
	require.ErrorIs(t, regenerated, users.ErrIdentityProofRequired)
	require.ErrorIs(t, disabled, users.ErrIdentityProofRequired)
	factors := testhelper.Module[*secondfactors.Module](env)
	samStatus, err := factors.Status(t.Context(), sam.ID)
	require.NoError(t, err)
	assert.True(t, samStatus.Enabled)
	johnStatus, err := factors.Status(t.Context(), john.ID)
	require.NoError(t, err)
	assert.False(t, johnStatus.Enabled)
}
