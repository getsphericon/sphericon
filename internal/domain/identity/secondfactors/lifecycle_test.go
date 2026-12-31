package secondfactors_test

import (
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/secondfactor"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A pending enrollment is not a Second factor: its secret verifies no second step, and the steps
// that need an active factor (regenerating the Recovery codes, disabling) have nothing to act on.
func TestAPendingEnrollmentCannotVerifyRegenerateOrDisable(t *testing.T) {
	env, c := setup(t)
	john := env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID)
	proof := users.IdentityProof{Password: fixtures.OwnerJohnPassword}
	enrollment, err := testhelper.Module[*secondfactors.SelfService](env).StartEnrollment(t.Context(), john, proof)
	require.NoError(t, err)
	code := enrollmentCode(t, enrollment.Secret, c.Now())

	_, verified := verify(t, env, fixtures.OwnerJohnID, code)
	_, regenerated := testhelper.Module[*secondfactors.SelfService](env).RegenerateRecoveryCodes(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), secondfactors.CodeInput{Proof: proof, Code: code})
	_, disabled := testhelper.Module[*secondfactors.SelfService](env).Disable(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), secondfactors.CodeInput{Proof: proof, Code: code})

	require.ErrorIs(t, verified, secondfactors.ErrNotActive)
	require.ErrorIs(t, regenerated, secondfactors.ErrNotActive)
	require.ErrorIs(t, disabled, secondfactors.ErrNotActive)
	status, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.Equal(t, secondfactors.Status{Pending: true}, status)
}

// factorEnv is the Second factors of a committed env, on a
// clock that stands still, built over the env's Users.
type factorEnv struct {
	env     *testhelper.TestEnv
	client  *ent.Client
	bus     *events.Bus
	factors *secondfactors.Module
	self    *secondfactors.SelfService
	now     time.Time
}

func newFactorEnv(t *testing.T) factorEnv {
	t.Helper()
	now := time.Now()
	clock := func() time.Time { return now }
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock))
	factors := secondfactors.New(env.DB, env.Bus, env.Cipher, testhelper.Module[*users.Module](env), testhelper.Module[*passkeys.Module](env), clock)
	return factorEnv{env: env, client: env.DB, bus: env.Bus, now: now, factors: factors, self: secondfactors.NewSelfService(factors, testhelper.Module[*users.Profile](env))}
}

func enrollmentCode(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, at)
	require.NoError(t, err)
	return code
}

func TestLifecycleConfirmationNamesTheEnrollmentNotJustAValidCode(t *testing.T) {
	env, c := setup(t)
	before, err := env.DB.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	first, err := testhelper.Module[*secondfactors.SelfService](env).StartEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err)
	second, err := testhelper.Module[*secondfactors.SelfService](env).StartEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err)
	assert.Greater(t, second.ID, first.ID)
	pendingUser, err := env.DB.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.Equal(t, before.SessionEpoch, pendingUser.SessionEpoch, "opening a QR does not end sessions")
	code := enrollmentCode(t, second.Secret, c.Now())

	_, err = testhelper.Module[*secondfactors.SelfService](env).ConfirmEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), secondfactors.ConfirmInput{EnrollmentID: first.ID, Code: code, Proof: users.IdentityProof{Password: fixtures.OwnerJohnPassword}})

	require.ErrorIs(t, err, secondfactors.ErrEnrollmentChanged)
	status, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.True(t, status.Pending)
	assert.Zero(t, status.RecoveryCodesRemaining)
	issued, err := testhelper.Module[*secondfactors.SelfService](env).ConfirmEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), secondfactors.ConfirmInput{EnrollmentID: second.ID, Code: code, Proof: users.IdentityProof{Password: fixtures.OwnerJohnPassword}})
	require.NoError(t, err)
	assert.Equal(t, before.SessionEpoch+1, issued.User.SessionEpoch)
	assert.NotEmpty(t, issued.RecoveryCodes)
}

func TestLifecycleAnAuditFailureRollsBackConfirmationAndCodes(t *testing.T) {
	r := newFactorEnv(t)
	enrollment, err := r.self.StartEnrollment(t.Context(), r.client.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err)
	before, err := r.client.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	factorBefore, err := r.client.SecondFactor.Query().Where(secondfactor.UserID(fixtures.OwnerJohnID)).Only(t.Context())
	require.NoError(t, err)
	r.bus.UseJobs(nil)
	r.bus.UseConsumers(events.Consumer{
		Wants: func(p events.Published) bool {
			return p.Event.EventName() == events.NameAuditEntry
		},
		Job: events.EnvelopeJob[factorAuditArgs],
	})
	code := enrollmentCode(t, enrollment.Secret, r.now)

	_, err = r.self.ConfirmEnrollment(t.Context(), r.client.User.GetX(t.Context(), fixtures.OwnerJohnID), secondfactors.ConfirmInput{EnrollmentID: enrollment.ID, Code: code, Proof: users.IdentityProof{Password: fixtures.OwnerJohnPassword}})

	require.ErrorIs(t, err, events.ErrNoJobQueue)
	after, err := r.client.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	factorAfter, err := r.client.SecondFactor.Query().Where(secondfactor.UserID(fixtures.OwnerJohnID)).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, factorAfter.ConfirmedAt)
	assert.Equal(t, before.SessionEpoch, after.SessionEpoch)
	assert.Equal(t, factorBefore.LastStep, factorAfter.LastStep)
	codes, err := r.client.User.QueryRecoveryCodes(after).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, codes)
}

type factorAuditArgs struct{ events.EventJob }

func (factorAuditArgs) Kind() string { return "test_factor_audit" }

// A confirmation is refused for the factor's state before its enrollment, and for a stale
// enrollment before its code is matched: the table names each refusal in that order.
func TestLifecycleAConfirmationIsRefusedByStateThenEnrollmentThenCode(t *testing.T) {
	env, _ := setup(t)
	self := testhelper.Module[*secondfactors.SelfService](env)
	proof := users.IdentityProof{Password: fixtures.OwnerJohnPassword}
	confirm := func(userID, enrollment int64, password string) error {
		_, err := self.ConfirmEnrollment(t.Context(), env.DB.User.GetX(t.Context(), userID), secondfactors.ConfirmInput{EnrollmentID: enrollment, Code: "000000", Proof: users.IdentityProof{Password: password}})
		return err
	}

	none := confirm(fixtures.OwnerJohnID, 1, fixtures.OwnerJohnPassword)
	active := confirm(fixtures.SecondFactorSamID, 0, fixtures.SecondFactorSamPassword)
	enrollment, err := self.StartEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), proof)
	require.NoError(t, err)
	stale := confirm(fixtures.OwnerJohnID, enrollment.ID+1, fixtures.OwnerJohnPassword)
	wrongCode := confirm(fixtures.OwnerJohnID, enrollment.ID, fixtures.OwnerJohnPassword)

	require.ErrorIs(t, none, secondfactors.ErrNoPending)
	require.ErrorIs(t, active, secondfactors.ErrAlreadyActive)
	require.ErrorIs(t, stale, secondfactors.ErrEnrollmentChanged)
	require.ErrorIs(t, wrongCode, secondfactors.ErrInvalidCode)
}

// Starting an enrollment while a Second factor is active is refused: replacing it takes disabling
// it first.
func TestLifecycleAnActiveFactorRefusesANewEnrollment(t *testing.T) {
	env, _ := setup(t)

	_, err := testhelper.Module[*secondfactors.SelfService](env).StartEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.SecondFactorSamID), users.IdentityProof{Password: fixtures.SecondFactorSamPassword})

	require.ErrorIs(t, err, secondfactors.ErrAlreadyActive)
}
