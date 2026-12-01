package users_test

import (
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type profileRig struct {
	env  *testhelper.TestEnv
	acc  *users.Module
	john *ent.User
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
	return profileRig{env: env, acc: acc, john: john, now: now}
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

	changed, err := r.acc.ChangeProfile(t.Context(), r.john, users.ProfileChange{Name: new("  Johnny  ")})

	require.NoError(t, err)
	stored := r.stored(t)
	assert.Equal(t, "Johnny", stored.Name)
	assert.False(t, changed.PasswordChanged, "a name change keeps every session")
}

func TestABlankProfileNameIsRefused(t *testing.T) {
	r := newProfileRig(t)

	_, err := r.acc.ChangeProfile(t.Context(), r.john, users.ProfileChange{Name: new("   ")})

	fields := refusedFields(t, err)
	assert.Equal(t, map[string][]string{"name": {i18n.T(i18n.ErrorsNameRequired, nil)}}, fields)
	stored := r.stored(t)
	assert.Equal(t, r.john.Name, stored.Name)
}

// The password rule is checked before the current password is proven: a refused one costs no
// proof, so it neither hashes nor counts against the Login budget.
func TestANewPasswordOutsideTheRuleIsRefusedBeforeAnyProof(t *testing.T) {
	r := newThrottledProfileRig(t)

	_, err := r.acc.ChangeProfile(t.Context(), r.john,
		users.ProfileChange{NewPassword: "short", CurrentPassword: fixtures.OwnerJohnPassword})

	refused := slices.Sorted(maps.Keys(refusedFields(t, err)))
	assert.Equal(t, []string{"newPassword"}, refused)
	stored := r.stored(t)
	assert.Equal(t, r.john.PasswordHash, stored.PasswordHash)
}

func TestANewPasswordNeedsTheCurrentOne(t *testing.T) {
	r := newProfileRig(t)

	_, err := r.acc.ChangeProfile(t.Context(), r.john, users.ProfileChange{NewPassword: "newsecret123"})

	fields := refusedFields(t, err)
	assert.Equal(t, map[string][]string{"currentPassword": {i18n.T(i18n.ErrorsCurrentPasswordRequired, nil)}}, fields)
	stored := r.stored(t)
	assert.Equal(t, r.john.PasswordHash, stored.PasswordHash)
}

func TestAWrongCurrentPasswordRefusesTheChangeAndKeepsTheName(t *testing.T) {
	r := newProfileRig(t)

	_, err := r.acc.ChangeProfile(t.Context(), r.john,
		users.ProfileChange{Name: new("Mallory"), NewPassword: "newsecret123", CurrentPassword: "wrong"})

	require.ErrorIs(t, err, login.ErrPasswordIncorrect)
	stored := r.stored(t)
	assert.Equal(t, r.john.PasswordHash, stored.PasswordHash)
	assert.Equal(t, r.john.Name, stored.Name, "nothing is written unless every rule holds")
}

// While the Login throttle's delay runs the proof's own refusal comes back, even for the
// right password, and nothing changes.
func TestAThrottledProofRefusesEvenTheRightPassword(t *testing.T) {
	r := newThrottledProfileRig(t)

	_, err := r.acc.ChangeProfile(t.Context(), r.john,
		users.ProfileChange{NewPassword: "newsecret123", CurrentPassword: fixtures.OwnerJohnPassword})

	throttled(t, err)
	stored := r.stored(t)
	assert.Equal(t, r.john.PasswordHash, stored.PasswordHash)
}

// ADR 0020: a new password ends every session, so the acting one must be issued again.
func TestAProvenPasswordChangeEndsEverySession(t *testing.T) {
	r := newProfileRig(t)

	changed, err := r.acc.ChangeProfile(t.Context(), r.john,
		users.ProfileChange{NewPassword: "newsecret123", CurrentPassword: fixtures.OwnerJohnPassword})

	require.NoError(t, err)
	assert.True(t, changed.PasswordChanged)
	stored := r.stored(t)
	assert.True(t, credentials.VerifyPassword(stored.PasswordHash, "newsecret123"))
	assert.Equal(t, r.john.SessionEpoch+1, stored.SessionEpoch)
	assert.Equal(t, stored.SessionEpoch, changed.User.SessionEpoch, "the re-issued session is stamped with the new epoch")
}

func TestAProfileChangeAskingForNothingWritesNothing(t *testing.T) {
	r := newThrottledProfileRig(t)

	changed, err := r.acc.ChangeProfile(t.Context(), r.john, users.ProfileChange{CurrentPassword: "ignored"})

	require.NoError(t, err)
	assert.False(t, changed.PasswordChanged)
	stored := r.stored(t)
	assert.Equal(t, r.john.UpdatedAt, stored.UpdatedAt)
}

// A profile change answers with the required acceptances pending for the User (ADR 0062), which
// their profile shows.
func TestAProfileChangeAnswersWithTheAcceptancesPending(t *testing.T) {
	r := newProfileRig(t)
	r.env.PutSignupItemsInEffect(t.Context(), fixtures.ServiceTermsID)

	changed, err := r.acc.ChangeProfile(t.Context(), r.john, users.ProfileChange{Name: new("Johnny")})

	require.NoError(t, err)
	keys := lo.Map(changed.Pending, func(d signupitems.Document, _ int) string { return d.Key })
	assert.Equal(t, []string{fixtures.ServiceTermsKey}, keys)
}

func TestAUserWithAPasswordProvesTheirIdentityWithIt(t *testing.T) {
	r := newProfileRig(t)

	right := r.acc.ProveIdentity(t.Context(), r.john, users.IdentityProof{Password: fixtures.OwnerJohnPassword})
	wrong := r.acc.ProveIdentity(t.Context(), r.john, users.IdentityProof{Password: "wrong", ProviderLoginAt: time.Now()})

	require.NoError(t, right)
	require.ErrorIs(t, wrong, login.ErrPasswordIncorrect, "a fresh session proof never stands in for a password the User has")
}

// ADR 0048: a User with no password proves their identity with a fresh session proof, which
// nothing proves by a password, so the Login budget is not consulted.
func TestAUserWithNoPasswordProvesTheirIdentityWithAFreshSessionProof(t *testing.T) {
	r := newThrottledProfileRig(t)
	pia, err := r.acc.User(t.Context(), fixtures.ProviderOnlyPiaID)
	require.NoError(t, err)

	fresh := r.acc.ProveIdentity(t.Context(), pia, users.IdentityProof{PasskeyCheckAt: r.now()})
	stale := r.acc.ProveIdentity(t.Context(), pia, users.IdentityProof{Password: "anything"})

	require.NoError(t, fresh)
	require.ErrorIs(t, stale, users.ErrIdentityProofRequired)
}
