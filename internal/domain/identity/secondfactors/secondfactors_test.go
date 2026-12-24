package secondfactors_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func setup(t *testing.T) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	c := testhelper.NewClock(time.Now())
	return testhelper.Setup(t, testhelper.WithClock(c.Now)), c
}

func samCode(t *testing.T, c *testhelper.Clock) string {
	t.Helper()
	code, err := totp.GenerateCode(fixtures.SamSecondFactorTotpSecret, c.Now())
	require.NoError(t, err)
	return code
}

// verify is a second step under the User's current challenge binding.
func verify(t *testing.T, env *testhelper.TestEnv, userID int64, code string) (secondfactors.Method, error) {
	t.Helper()
	// test writes: Verify is the operation under test: every caller asserts its answer and the recovery code or step it spends
	return testhelper.Module[*secondfactors.Module](env).Verify(t.Context(), pending(userID, binding(t, env, userID)), code)
}

// pending is the sign-in of the User waiting for its second step under binding.
func pending(userID int64, binding string) login.Pending[*ent.User] {
	return login.Pending[*ent.User]{Principal: &ent.User{ID: userID}, Binding: binding}
}

// binding is the User's current challenge binding ("" without a Second factor).
func binding(t *testing.T, env *testhelper.TestEnv, userID int64) string {
	t.Helper()
	u, err := env.DB.User.Get(t.Context(), userID)
	require.NoError(t, err)
	b, err := testhelper.Module[*secondfactors.Module](env).ChallengeBinding(t.Context(), u)
	if errors.Is(err, secondfactors.ErrNotActive) {
		return ""
	}
	require.NoError(t, err)
	return b
}

func TestVerifyAcceptsEachTOTPCodeOnce(t *testing.T) {
	env, c := setup(t)

	m, err := verify(t, env, fixtures.SecondFactorSamID, samCode(t, c))
	require.NoError(t, err)
	assert.Equal(t, secondfactors.MethodTOTP, m)

	_, err = verify(t, env, fixtures.SecondFactorSamID, samCode(t, c))
	require.ErrorIs(t, err, secondfactors.ErrInvalidCode, "a replay")

	c.Advance(30 * time.Second)
	_, err = verify(t, env, fixtures.SecondFactorSamID, samCode(t, c))
	require.NoError(t, err, "the next step")

	c.Advance(10 * time.Minute)
	old, err := totp.GenerateCode(fixtures.SamSecondFactorTotpSecret, c.Now().Add(-5*time.Minute))
	require.NoError(t, err)
	_, err = verify(t, env, fixtures.SecondFactorSamID, old)
	require.ErrorIs(t, err, secondfactors.ErrInvalidCode, "a stale code")
}

func TestVerifyAcceptsEachRecoveryCodeOnceAndRecordsItsUse(t *testing.T) {
	env, _ := setup(t)
	ctx := t.Context()

	_, err := verify(t, env, fixtures.SecondFactorSamID, fixtures.SecondFactorSamSpentRecoveryCode)
	require.ErrorIs(t, err, secondfactors.ErrInvalidCode, "an already spent code")

	m, err := verify(t, env, fixtures.SecondFactorSamID, " SAM01-UNUSD ")
	require.NoError(t, err, "case and spacing do not matter")
	assert.Equal(t, secondfactors.MethodRecoveryCode, m)

	_, err = verify(t, env, fixtures.SecondFactorSamID, fixtures.SecondFactorSamRecoveryCode)
	require.ErrorIs(t, err, secondfactors.ErrInvalidCode, "a code works once")

	st, err := testhelper.Module[*secondfactors.Module](env).Status(ctx, fixtures.SecondFactorSamID)
	require.NoError(t, err)
	assert.Equal(t, 0, st.RecoveryCodesRemaining)

	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	entry, err := env.Unscoped.AuditEntry.Query().Where(
		auditentry.WorkspaceID(fixtures.GlobexID),
		auditentry.Action(events.ActionUserRecoveryCodeUse),
	).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, testhelper.ID(fixtures.SecondFactorSamID), lo.FromPtr(entry.TargetID))
}

// Two second steps racing on one challenge, one with a TOTP code and one with a
// Recovery code, must not both start a session. Verify re-checks the binding under a
// lock of the User row, so the one that commits second sees the binding moved. (A
// truly concurrent test cannot run on the per-test transaction; this is the
// sequential form of the same race.)
func TestVerifyRefusesABindingAnotherSecondStepMoved(t *testing.T) {
	env, c := setup(t)
	ctx := t.Context()
	challenged := binding(t, env, fixtures.SecondFactorSamID)

	_, err := testhelper.Module[*secondfactors.Module](env).Verify(ctx, pending(fixtures.SecondFactorSamID, challenged), fixtures.SecondFactorSamRecoveryCode)
	require.NoError(t, err)
	_, err = testhelper.Module[*secondfactors.Module](env).Verify(ctx, pending(fixtures.SecondFactorSamID, challenged), samCode(t, c))
	require.ErrorIs(t, err, secondfactors.ErrBindingMoved)

	_, err = verify(t, env, fixtures.SecondFactorSamID, samCode(t, c))
	require.NoError(t, err, "the refused step spent nothing: the code still works")
}

func TestVerifyWithoutASecondFactor(t *testing.T) {
	env, _ := setup(t)
	_, err := verify(t, env, fixtures.OwnerJohnID, "123456")
	require.ErrorIs(t, err, secondfactors.ErrNotActive)
}

// ADR 0020: each of the User's own steps proves their identity before it changes anything, so a
// hijacked session alone neither enrolls, regenerates nor disables a factor.
func TestTheUsersOwnStepsAreRefusedWithoutTheirPassword(t *testing.T) {
	env, c := setup(t)
	john := env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID)
	sam := env.DB.User.GetX(t.Context(), fixtures.SecondFactorSamID)
	wrong := users.IdentityProof{Password: "wrong"}

	_, start := testhelper.Module[*secondfactors.SelfService](env).StartEnrollment(t.Context(), john, wrong)
	_, regenerate := testhelper.Module[*secondfactors.SelfService](env).RegenerateRecoveryCodes(t.Context(), sam, secondfactors.CodeInput{Proof: wrong, Code: samCode(t, c)})
	_, disable := testhelper.Module[*secondfactors.SelfService](env).Disable(t.Context(), sam, secondfactors.CodeInput{Proof: wrong, Code: samCode(t, c)})

	require.ErrorIs(t, start, login.ErrPasswordIncorrect)
	require.ErrorIs(t, regenerate, login.ErrPasswordIncorrect)
	require.ErrorIs(t, disable, login.ErrPasswordIncorrect)
	johns, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.False(t, johns.Pending, "nothing was enrolled")
	sams, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.SecondFactorSamID)
	require.NoError(t, err)
	assert.True(t, sams.Enabled, "nothing was disabled")
	assert.Equal(t, sam.SessionEpoch, env.DB.User.GetX(t.Context(), fixtures.SecondFactorSamID).SessionEpoch)
}

// A wrong code at a step that takes one counts on the Login throttle like a wrong password (ADR 0025):
// once its delay runs, the right password with a right code is not even checked.
func TestWrongCodesOfTheUsersOwnStepsFeedTheLoginThrottle(t *testing.T) {
	for name, step := range map[string]func(*secondfactors.SelfService, *ent.User, secondfactors.CodeInput) error{
		"regenerate": func(self *secondfactors.SelfService, u *ent.User, in secondfactors.CodeInput) error {
			_, err := self.RegenerateRecoveryCodes(t.Context(), u, in)
			return err
		},
		"disable": func(self *secondfactors.SelfService, u *ent.User, in secondfactors.CodeInput) error {
			_, err := self.Disable(t.Context(), u, in)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := testhelper.NewClock(time.Now())
			refusals := make([]error, 5)
			env := testhelper.Setup(t, testhelper.WithClock(c.Now), testhelper.WithRateLimits(config.RateLimits{LoginFailures: len(refusals)}))
			self := testhelper.Module[*secondfactors.SelfService](env)
			sam := env.DB.User.GetX(t.Context(), fixtures.SecondFactorSamID)
			proof := users.IdentityProof{Password: fixtures.SecondFactorSamPassword}

			for i := range refusals {
				refusals[i] = step(self, sam, secondfactors.CodeInput{Proof: proof, Code: "wrong-code"})
			}
			right := step(self, sam, secondfactors.CodeInput{Proof: proof, Code: samCode(t, c)})

			require.Equal(t, slices.Repeat([]error{secondfactors.ErrInvalidCode}, len(refusals)), refusals)
			_, waits := errors.AsType[*ratelimit.WaitError](right)
			assert.True(t, waits, "got %v", right)
		})
	}
}

// ADR 0048: a User with no password proves their identity with a fresh session proof instead.
func TestAUserWithNoPasswordEnrollsOnlyWithAFreshSessionProof(t *testing.T) {
	env, c := setup(t)
	pia := env.DB.User.GetX(t.Context(), fixtures.ProviderOnlyPiaID)

	_, stale := testhelper.Module[*secondfactors.SelfService](env).StartEnrollment(t.Context(), pia, users.IdentityProof{})
	enrollment, err := testhelper.Module[*secondfactors.SelfService](env).StartEnrollment(t.Context(), pia, users.IdentityProof{ProviderLoginAt: c.Now()})

	require.ErrorIs(t, stale, users.ErrIdentityProofRequired)
	require.NoError(t, err)
	assert.NotEmpty(t, enrollment.Secret)
}
