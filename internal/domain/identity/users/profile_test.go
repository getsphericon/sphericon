package users_test

import (
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type profileRig struct {
	env     *testhelper.TestEnv
	acc     *users.Module
	profile *users.Profile
	john    *ent.User
	// now is the Instance's clock.
	now func() time.Time
}

// newProfileRig is the env's Users, whose current password is proven through the login module, as
// a login proves it.
func newProfileRig(t *testing.T) profileRig {
	t.Helper()
	return profileRigOver(t, testhelper.Setup(t), time.Now)
}

// newThrottledProfileRig is the env's Users while the Login throttle's delay runs for John and
// for Pia: a proof of a password is refused whatever the password. Five failures over a budget of
// one start the delay, and the Instance's clock stands still, so it never runs out.
func newThrottledProfileRig(t *testing.T) profileRig {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 1}), testhelper.WithClock(clock.Now))
	attempts := testhelper.Module[*throttle.Attempts](env)
	for _, address := range []string{fixtures.OwnerJohnEmail, fixtures.ProviderOnlyPiaEmail} {
		for range 5 {
			require.NoError(t, attempts.RecordFailure(t.Context(), throttle.KindLogin, address))
		}
	}
	return profileRigOver(t, env, clock.Now)
}

func profileRigOver(t *testing.T, env *testhelper.TestEnv, now func() time.Time) profileRig {
	t.Helper()
	acc := testhelper.Module[*users.Module](env)
	john, err := acc.User(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	return profileRig{env: env, acc: acc, profile: testhelper.Module[*users.Profile](env), john: john, now: now}
}

// throttled asserts that err is the refusal of a proof while the Login throttle's delay runs.
func throttled(t *testing.T, err error) {
	t.Helper()
	_, ok := errors.AsType[*ratelimit.WaitError](err)
	assert.True(t, ok, "got %v", err)
}

func (r profileRig) stored(t *testing.T) *ent.User {
	t.Helper()
	u, err := r.acc.User(t.Context(), fixtures.OwnerJohnID)
	require.NoError(t, err)
	return u
}

// refusedFields is the field errors of a refused change.
func refusedFields(t *testing.T, err error) map[string][]string {
	t.Helper()
	fields, ok := errors.AsType[*validation.FieldsError](err)
	require.True(t, ok, "got %v", err)
	return fields.Messages()
}

func TestAProfileNameIsStoredTrimmed(t *testing.T) {
	r := newProfileRig(t)

	changed, err := r.profile.ChangeProfile(t.Context(), r.john, users.ProfileChange{Name: patch.Set("  Johnny  ")})

	require.NoError(t, err)
	stored := r.stored(t)
	assert.Equal(t, "Johnny", stored.Name)
	assert.False(t, changed.PasswordChanged, "a name change keeps every session")
}

func TestABlankProfileNameIsRefused(t *testing.T) {
	r := newProfileRig(t)

	_, err := r.profile.ChangeProfile(t.Context(), r.john, users.ProfileChange{Name: patch.Set("   ")})

	fields := refusedFields(t, err)
	assert.Equal(t, map[string][]string{"name": {i18n.T(i18n.ErrorsNameRequired, nil)}}, fields)
	stored := r.stored(t)
	assert.Equal(t, r.john.Name, stored.Name)
}

// The password rule is checked before the current password is proven: a refused one costs no
// proof, so it neither hashes nor counts against the Login budget.
func TestANewPasswordOutsideTheRuleIsRefusedBeforeAnyProof(t *testing.T) {
	r := newThrottledProfileRig(t)

	_, err := r.profile.ChangeProfile(t.Context(), r.john,
		users.ProfileChange{NewPassword: patch.Set("short"), CurrentPassword: fixtures.OwnerJohnPassword})

	refused := slices.Sorted(maps.Keys(refusedFields(t, err)))
	assert.Equal(t, []string{"newPassword"}, refused)
	stored := r.stored(t)
	assert.Equal(t, r.john.PasswordHash, stored.PasswordHash)
}

func TestANewPasswordNeedsTheCurrentOne(t *testing.T) {
	r := newProfileRig(t)

	_, err := r.profile.ChangeProfile(t.Context(), r.john, users.ProfileChange{NewPassword: patch.Set("newsecret123")})

	fields := refusedFields(t, err)
	assert.Equal(t, map[string][]string{"currentPassword": {i18n.T(i18n.ErrorsCurrentPasswordRequired, nil)}}, fields)
	stored := r.stored(t)
	assert.Equal(t, r.john.PasswordHash, stored.PasswordHash)
}

func TestAWrongCurrentPasswordRefusesTheChangeAndKeepsTheName(t *testing.T) {
	r := newProfileRig(t)

	_, err := r.profile.ChangeProfile(t.Context(), r.john,
		users.ProfileChange{Name: patch.Set("Mallory"), NewPassword: patch.Set("newsecret123"), CurrentPassword: "wrong"})

	require.ErrorIs(t, err, login.ErrPasswordIncorrect)
	stored := r.stored(t)
	assert.Equal(t, r.john.PasswordHash, stored.PasswordHash)
	assert.Equal(t, r.john.Name, stored.Name, "nothing is written unless every rule holds")
}

// While the Login throttle's delay runs the proof's own refusal comes back, even for the
// right password, and nothing changes.
func TestAThrottledProofRefusesEvenTheRightPassword(t *testing.T) {
	r := newThrottledProfileRig(t)

	_, err := r.profile.ChangeProfile(t.Context(), r.john,
		users.ProfileChange{NewPassword: patch.Set("newsecret123"), CurrentPassword: fixtures.OwnerJohnPassword})

	throttled(t, err)
	stored := r.stored(t)
	assert.Equal(t, r.john.PasswordHash, stored.PasswordHash)
}

// ADR 0020: a new password ends every session, so the acting one must be issued again.
func TestAProvenPasswordChangeEndsEverySession(t *testing.T) {
	r := newProfileRig(t)

	changed, err := r.profile.ChangeProfile(t.Context(), r.john,
		users.ProfileChange{NewPassword: patch.Set("newsecret123"), CurrentPassword: fixtures.OwnerJohnPassword})

	require.NoError(t, err)
	assert.True(t, changed.PasswordChanged)
	stored := r.stored(t)
	assert.True(t, credentials.VerifyPassword(stored.PasswordHash, "newsecret123"))
	assert.Equal(t, r.john.SessionEpoch+1, stored.SessionEpoch)
	assert.Equal(t, stored.SessionEpoch, changed.User.SessionEpoch, "the re-issued session is stamped with the new epoch")
}

func TestAProfileChangeAskingForNothingWritesNothing(t *testing.T) {
	r := newThrottledProfileRig(t)

	changed, err := r.profile.ChangeProfile(t.Context(), r.john, users.ProfileChange{CurrentPassword: "ignored"})

	require.NoError(t, err)
	assert.False(t, changed.PasswordChanged)
	stored := r.stored(t)
	assert.Equal(t, r.john.UpdatedAt, stored.UpdatedAt)
}

// A password change lands only while the proof of the current one holds.
func TestAPasswordIsNotChangedForASessionEndedSinceTheUserWasRead(t *testing.T) {
	r := newProfileRig(t)
	// test writes: the sessions end between the read of the User and the change
	require.NoError(t, r.acc.EndSessions(t.Context(), r.john.ID))

	_, err := r.profile.ChangeProfile(t.Context(), r.john,
		users.ProfileChange{NewPassword: patch.Set("newsecret123"), CurrentPassword: fixtures.OwnerJohnPassword})

	require.ErrorIs(t, err, users.ErrSessionEnded)
	stored := r.stored(t)
	assert.Equal(t, r.john.PasswordHash, stored.PasswordHash)
}

// step runs a step of u under proof (WithinProvenTx) that ends in result, and reports whether it ran.
func (r profileRig) step(t *testing.T, u *ent.User, proof users.IdentityProof, result error) (ran bool, err error) {
	t.Helper()
	err = r.profile.WithinProvenTx(t.Context(), u, users.ProvenStep{Proof: proof, Run: func(*ent.Client, *ent.User) error {
		ran = true
		return result
	}})
	return ran, err
}

func TestAUserWithAPasswordProvesTheirIdentityWithIt(t *testing.T) {
	r := newProfileRig(t)

	right, rightErr := r.step(t, r.john, users.IdentityProof{Password: fixtures.OwnerJohnPassword}, nil)
	wrong, wrongErr := r.step(t, r.john, users.IdentityProof{Password: "wrong", ProviderLoginAt: time.Now()}, nil)

	require.NoError(t, rightErr)
	assert.True(t, right)
	require.ErrorIs(t, wrongErr, login.ErrPasswordIncorrect, "a fresh session proof never stands in for a password the User has")
	assert.False(t, wrong)
}

// ADR 0048: a User with no password proves their identity with a fresh session proof, which
// nothing proves by a password, so the Login budget is not consulted.
func TestAUserWithNoPasswordProvesTheirIdentityWithAFreshSessionProof(t *testing.T) {
	r := newThrottledProfileRig(t)
	pia, err := r.acc.User(t.Context(), fixtures.ProviderOnlyPiaID)
	require.NoError(t, err)

	fresh, freshErr := r.step(t, pia, users.IdentityProof{PasskeyCheckAt: r.now()}, nil)
	stale, staleErr := r.step(t, pia, users.IdentityProof{Password: "anything"}, nil)

	require.NoError(t, freshErr)
	assert.True(t, fresh)
	require.ErrorIs(t, staleErr, users.ErrIdentityProofRequired)
	assert.False(t, stale)
}

// The proof is of the User as the request read them: a step does not run once their sessions ended
// or their password changed since, though the proof itself was right.
func TestAStepIsRefusedOnceTheUserMovedSinceTheProof(t *testing.T) {
	for name, move := range map[string]func(r profileRig) error{
		"the sessions ended": func(r profileRig) error {
			return r.acc.EndSessions(t.Context(), r.john.ID)
		},
		"the password changed": func(r profileRig) error {
			_, err := r.profile.ChangeProfile(t.Context(), r.john, users.ProfileChange{NewPassword: patch.Set("newsecret123"), CurrentPassword: fixtures.OwnerJohnPassword})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := newProfileRig(t)
			moved := move(r)
			require.NoError(t, moved)

			ran, err := r.step(t, r.john, users.IdentityProof{Password: fixtures.OwnerJohnPassword}, nil)

			require.ErrorIs(t, err, users.ErrSessionEnded)
			assert.False(t, ran)
		})
	}
}

func TestAStepOfAUserWhoIsGoneIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	r := profileRigOver(t, env, time.Now)
	paz := env.DB.User.GetX(t.Context(), fixtures.PendingPazID)
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		// test writes: the User goes between the read of them and the step
		return tx.User.DeleteOneID(paz.ID).Exec(t.Context())
	}))

	ran, err := r.step(t, paz, users.IdentityProof{Password: fixtures.PendingPazPassword}, nil)

	require.ErrorIs(t, err, users.ErrSessionEnded)
	assert.False(t, ran)
}

// countingRig is the env's Users on a clock that stands still, whose Login throttle's delay runs
// from the failures-th failure on.
func countingRig(t *testing.T, failures int) profileRig {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: failures}), testhelper.WithClock(clock.Now))
	return profileRigOver(t, env, clock.Now)
}

// A refused proof counts on the Login throttle though its step never ran: once the delay runs, the
// right password is refused too.
func TestARefusedProofCountsThoughTheStepNeverRan(t *testing.T) {
	refusals := make([]error, 5)
	r := countingRig(t, len(refusals))

	for i := range refusals {
		_, refusals[i] = r.step(t, r.john, users.IdentityProof{Password: "wrong"}, nil)
	}
	ran, err := r.step(t, r.john, users.IdentityProof{Password: fixtures.OwnerJohnPassword}, nil)

	require.Equal(t, slices.Repeat([]error{login.ErrPasswordIncorrect}, len(refusals)), refusals)
	throttled(t, err)
	assert.False(t, ran)
}

// A wrong Second factor code counts too, though the step's transaction rolled back, and the throttle
// is consulted before a code of a User with no password either.
func TestAWrongCodeCountsAndIsNotTakenWhileTheDelayRuns(t *testing.T) {
	errWrong := errors.New("wrong code")
	refusals := make([]error, 5)
	r := countingRig(t, len(refusals))
	pia, err := r.acc.User(t.Context(), fixtures.ProviderOnlyPiaID)
	require.NoError(t, err)
	ran := false
	step := func(result error) error {
		ran = false
		return r.profile.WithinCodeProvenTx(t.Context(), pia, users.CodeStep{
			Proof: users.IdentityProof{PasskeyCheckAt: r.now()}, Wrong: errWrong,
			Run: func(*ent.Client, *ent.User) error {
				ran = true
				return result
			},
		})
	}

	for i := range refusals {
		refusals[i] = step(errWrong)
	}
	right := step(nil)

	require.Equal(t, slices.Repeat([]error{errWrong}, len(refusals)), refusals)
	throttled(t, right)
	assert.False(t, ran)
}

func TestAStepThatFailsLeavesNothing(t *testing.T) {
	r := newProfileRig(t)
	errStep := errors.New("the step failed")

	err := r.profile.WithinProvenTx(t.Context(), r.john, users.ProvenStep{
		Proof: users.IdentityProof{Password: fixtures.OwnerJohnPassword},
		Run: func(tx *ent.Client, held *ent.User) error {
			// test writes: the write the failed step must not leave behind
			if _, err := r.acc.BumpSessionEpochIn(t.Context(), tx, held.ID); err != nil {
				return err
			}
			return errStep
		},
	})

	require.ErrorIs(t, err, errStep)
	stored := r.stored(t)
	assert.Equal(t, r.john.SessionEpoch, stored.SessionEpoch)
}

// A step waits for a change of the User in flight: a sign-out everywhere that is not committed yet
// when the step starts ends the proof all the same.
func TestAStepQueuedBehindTheEndOfTheSessionsIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	r := profileRigOver(t, env, time.Now)
	release := env.HoldOpen(t, env.Unscoped.Scoped(fixtures.AcmeID), func(ts *ent.Scoped) error {
		unscoped, err := env.Bus.UnscopedIn(ts)
		if err != nil {
			return err
		}
		// test writes: the end of the sessions is the write racing the step
		return unscoped.User.UpdateOneID(r.john.ID).AddSessionEpoch(1).Exec(t.Context())
	})
	ran := false

	errs := env.QueueBehind(t, release, testhelper.Writer{Name: "a step", Run: func() error {
		var err error
		ran, err = r.step(t, r.john, users.IdentityProof{Password: fixtures.OwnerJohnPassword}, nil)
		return err
	}})

	require.ErrorIs(t, errs["a step"], users.ErrSessionEnded)
	assert.False(t, ran)
}
