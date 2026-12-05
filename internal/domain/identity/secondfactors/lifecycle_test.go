package secondfactors_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/secondfactor"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A pending enrollment is not a Second factor: its secret verifies no second step, and the steps
// that need an active factor (regenerating the Recovery codes, disabling) have nothing to act on.
func TestAPendingEnrollmentCannotVerifyRegenerateOrDisable(t *testing.T) {
	env, c := setup(t)
	john := env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID)
	proof := users.IdentityProof{Password: fixtures.OwnerJohnPassword}
	enrollment, err := testhelper.Module[*secondfactors.Module](env).StartEnrollment(t.Context(), john, proof)
	require.NoError(t, err)
	code := enrollmentCode(t, enrollment.Secret, c.Now())

	_, verified := verify(t, env, fixtures.OwnerJohnID, code)
	_, regenerated := testhelper.Module[*secondfactors.Module](env).RegenerateRecoveryCodes(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), proof)
	_, disabled := testhelper.Module[*secondfactors.Module](env).Disable(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), secondfactors.DisableInput{Proof: proof, Code: code})

	require.ErrorIs(t, verified, secondfactors.ErrNotActive)
	require.ErrorIs(t, regenerated, secondfactors.ErrNotActive)
	require.ErrorIs(t, disabled, secondfactors.ErrNotActive)
	status, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.Equal(t, secondfactors.Status{Pending: true}, status)
}

// factorRace is the Second factors of a committed env, whose transactions wait side by side, on a
// clock that stands still, built over the env's Users.
type factorRace struct {
	client  *ent.Client
	bus     *events.Bus
	factors *secondfactors.Module
	now     time.Time
}

func newFactorRace(t *testing.T) factorRace {
	t.Helper()
	now := time.Now()
	clock := func() time.Time { return now }
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock))
	return factorRace{client: env.DB, bus: env.Bus, now: now,
		factors: secondfactors.New(env.DB, env.Bus, env.Cipher, testhelper.Module[*users.Module](env), testhelper.Module[*passkeys.Module](env), memberships.New(env.DB, env.Bus, testhelper.Module[*workspaces.Module](env), clock), clock)}
}

// pause holds the first write matches selects, after its operation loaded and checked the User
// and the factor and before the write takes any lock, until unblock.
func (r factorRace) pause(t *testing.T, matches func(ent.Mutation) bool) (paused <-chan struct{}, unblock func()) {
	t.Helper()
	ready, resume := make(chan struct{}, 1), make(chan struct{})
	release := sync.OnceFunc(func() { close(resume) })
	t.Cleanup(release)
	// Only the first match pauses; a later one (the competing operation) runs on: sync.Once would
	// make it wait for the paused one.
	var fired atomic.Bool
	hook := func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, mutation ent.Mutation) (ent.Value, error) {
			if matches(mutation) {
				if fired.CompareAndSwap(false, true) {
					ready <- struct{}{}
					select {
					case <-resume:
					case <-ctx.Done():
					}
				}
			}
			return next.Mutate(ctx, mutation)
		})
	}
	r.client.Use(hook)
	r.bus.Use(hook)
	return ready, release
}

// startsEnrollment is the write of a Start: the factor's new secret.
func startsEnrollment(m ent.Mutation) bool {
	f, ok := m.(*ent.SecondFactorMutation)
	if !ok {
		return false
	}
	_, set := f.SecretEncrypted()
	return set
}

// acceptsStep is the factor's write of a matched TOTP step (a confirmation or a second step).
func acceptsStep(m ent.Mutation) bool {
	f, ok := m.(*ent.SecondFactorMutation)
	if !ok {
		return false
	}
	step, set := f.LastStep()
	return set && step > 0
}

// endsSessions is the first write of a change that ends the User's sessions: the bump of the
// User's session epoch, before the factor row.
func endsSessions(m ent.Mutation) bool {
	u, ok := m.(*ent.UserMutation)
	if !ok {
		return false
	}
	epoch, adds := u.AddedSessionEpoch()
	return adds && epoch > 0
}

func enrollmentCode(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, at)
	require.NoError(t, err)
	return code
}

func TestLifecycleAnOlderStartCannotReplaceAConfirmedFactor(t *testing.T) {
	r := newFactorRace(t)
	first, err := r.factors.StartEnrollment(t.Context(), r.client.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err)
	ready, release := r.pause(t, startsEnrollment)
	result := make(chan error, 1)
	go func() {
		_, err := r.factors.StartEnrollment(t.Context(), r.client.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
		result <- err
	}()
	testhelper.Receive(t, ready, "replacement enrollment reached its conditional write")
	code := enrollmentCode(t, first.Secret, r.now)
	_, err = r.factors.ConfirmEnrollment(t.Context(), r.client.User.GetX(t.Context(), fixtures.OwnerJohnID), secondfactors.ConfirmInput{EnrollmentID: first.ID, Code: code, Proof: users.IdentityProof{Password: fixtures.OwnerJohnPassword}})
	require.NoError(t, err)
	release()

	stale := testhelper.Receive(t, result, "older Start finished")

	require.ErrorIs(t, stale, lifecycle.ErrInvalidTransition)
	status, err := r.factors.Status(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.True(t, status.Enabled)
	assert.False(t, status.Pending)
}

func TestLifecycleConfirmationCannotActivateAReplacementSecret(t *testing.T) {
	r := newFactorRace(t)
	first, err := r.factors.StartEnrollment(t.Context(), r.client.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err)
	ready, release := r.pause(t, endsSessions)
	code := enrollmentCode(t, first.Secret, r.now)
	result := make(chan error, 1)
	go func() {
		_, err := r.factors.ConfirmEnrollment(t.Context(), r.client.User.GetX(t.Context(), fixtures.OwnerJohnID), secondfactors.ConfirmInput{EnrollmentID: first.ID, Code: code, Proof: users.IdentityProof{Password: fixtures.OwnerJohnPassword}})
		result <- err
	}()
	testhelper.Receive(t, ready, "confirmation checked the original secret")
	_, err = r.factors.StartEnrollment(t.Context(), r.client.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err)
	release()

	stale := testhelper.Receive(t, result, "old confirmation finished")

	require.ErrorIs(t, stale, lifecycle.ErrInvalidTransition)
	status, err := r.factors.Status(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.False(t, status.Enabled)
	assert.True(t, status.Pending)
	assert.Zero(t, status.RecoveryCodesRemaining)
}

func TestLifecycleConfirmationNamesTheEnrollmentNotJustAValidCode(t *testing.T) {
	env, c := setup(t)
	before, err := env.DB.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	first, err := testhelper.Module[*secondfactors.Module](env).StartEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err)
	second, err := testhelper.Module[*secondfactors.Module](env).StartEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	require.NoError(t, err)
	assert.Greater(t, second.ID, first.ID)
	pendingUser, err := env.DB.User.Get(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.Equal(t, before.SessionEpoch, pendingUser.SessionEpoch, "opening a QR does not end sessions")
	code := enrollmentCode(t, second.Secret, c.Now())

	_, err = testhelper.Module[*secondfactors.Module](env).ConfirmEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), secondfactors.ConfirmInput{EnrollmentID: first.ID, Code: code, Proof: users.IdentityProof{Password: fixtures.OwnerJohnPassword}})

	require.ErrorIs(t, err, secondfactors.ErrEnrollmentChanged)
	status, err := testhelper.Module[*secondfactors.Module](env).Status(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	assert.True(t, status.Pending)
	assert.Zero(t, status.RecoveryCodesRemaining)
	issued, err := testhelper.Module[*secondfactors.Module](env).ConfirmEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), secondfactors.ConfirmInput{EnrollmentID: second.ID, Code: code, Proof: users.IdentityProof{Password: fixtures.OwnerJohnPassword}})
	require.NoError(t, err)
	assert.Equal(t, before.SessionEpoch+1, issued.User.SessionEpoch)
	assert.NotEmpty(t, issued.RecoveryCodes)
}

func TestLifecycleAnAuditFailureRollsBackConfirmationAndCodes(t *testing.T) {
	r := newFactorRace(t)
	enrollment, err := r.factors.StartEnrollment(t.Context(), r.client.User.GetX(t.Context(), fixtures.OwnerJohnID), users.IdentityProof{Password: fixtures.OwnerJohnPassword})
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

	_, err = r.factors.ConfirmEnrollment(t.Context(), r.client.User.GetX(t.Context(), fixtures.OwnerJohnID), secondfactors.ConfirmInput{EnrollmentID: enrollment.ID, Code: code, Proof: users.IdentityProof{Password: fixtures.OwnerJohnPassword}})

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

func TestLifecycleTOTPAndRecoveryCodeCannotBothSpendOneChallenge(t *testing.T) {
	r := newFactorRace(t)
	u, err := r.client.User.Get(t.Context(), fixtures.SecondFactorSamID)
	require.NoError(t, err)
	challenged, err := r.factors.ChallengeBinding(t.Context(), u)
	require.NoError(t, err)
	ready, release := r.pause(t, acceptsStep)
	totpResult, recoveryResult := make(chan error, 1), make(chan error, 1)
	code := enrollmentCode(t, fixtures.SamSecondFactorTotpSecret, r.now)
	go func() {
		_, err := r.factors.Verify(t.Context(), pending(fixtures.SecondFactorSamID, challenged), code)
		totpResult <- err
	}()
	testhelper.Receive(t, ready, "TOTP verification holds the User lock")
	go func() {
		_, err := r.factors.Verify(t.Context(), pending(fixtures.SecondFactorSamID, challenged), fixtures.SecondFactorSamRecoveryCode)
		recoveryResult <- err
	}()
	release()

	first := testhelper.Receive(t, totpResult, "TOTP verification finished")
	second := testhelper.Receive(t, recoveryResult, "recovery verification finished")

	require.NoError(t, first)
	require.ErrorIs(t, second, secondfactors.ErrBindingMoved)
	status, err := r.factors.Status(t.Context(), fixtures.SecondFactorSamID)
	require.NoError(t, err)
	assert.Equal(t, 1, status.RecoveryCodesRemaining, "the losing challenge does not spend a recovery code")
}

// A confirmation is refused for the factor's state before its enrollment, and for a stale
// enrollment before its code is matched: the table names each refusal in that order.
func TestLifecycleAConfirmationIsRefusedByStateThenEnrollmentThenCode(t *testing.T) {
	env, _ := setup(t)
	factors := testhelper.Module[*secondfactors.Module](env)
	proof := users.IdentityProof{Password: fixtures.OwnerJohnPassword}
	confirm := func(userID, enrollment int64, password string) error {
		_, err := factors.ConfirmEnrollment(t.Context(), env.DB.User.GetX(t.Context(), userID), secondfactors.ConfirmInput{EnrollmentID: enrollment, Code: "000000", Proof: users.IdentityProof{Password: password}})
		return err
	}

	none := confirm(fixtures.OwnerJohnID, 1, fixtures.OwnerJohnPassword)
	active := confirm(fixtures.SecondFactorSamID, 0, fixtures.SecondFactorSamPassword)
	enrollment, err := factors.StartEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.OwnerJohnID), proof)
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

	_, err := testhelper.Module[*secondfactors.Module](env).StartEnrollment(t.Context(), env.DB.User.GetX(t.Context(), fixtures.SecondFactorSamID), users.IdentityProof{Password: fixtures.SecondFactorSamPassword})

	require.ErrorIs(t, err, secondfactors.ErrAlreadyActive)
}
