package login_test

import (
	"context"
	"errors"
	"go/build"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/secondfactor"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// store is the adapter's side of the seam over the fixtures' Users: like the owner of an account,
// it puts the address in Email case.
type store struct{ db *ent.Client }

func (s store) Lookup(ctx context.Context, address string) (login.Account[*ent.User], bool, error) {
	parsed, _ := emailaddress.Parse(address) //nolint:errcheck // no address is no account: the lookup finds none
	u, err := s.db.User.Query().Where(user.Email(parsed)).Only(ctx)
	if ent.IsNotFound(err) {
		return login.Account[*ent.User]{}, false, nil
	}
	if err != nil {
		return login.Account[*ent.User]{}, false, err
	}
	active, err := s.db.SecondFactor.Query().
		Where(secondfactor.UserID(u.ID), secondfactor.ConfirmedAtNotNil(), secondfactor.SecretEncryptedNEQ("")).
		Exist(ctx)
	if err != nil {
		return login.Account[*ent.User]{}, false, err
	}
	return login.Account[*ent.User]{Principal: u, PasswordHash: u.PasswordHash, SecondFactor: active}, true, nil
}

// resetFailing is a throttle whose success reset is broken.
type resetFailing struct{ login.Throttle }

func (resetFailing) RecordSuccess(context.Context, string) error { return errCounter }

// factor is the adapter's second-step side: challenges are "challenge-<user id>", the
// code "123456" is right any number of times and "recovery" is spent on first use.
type factor struct {
	db        *ent.Client
	spent     bool
	moved     bool
	verifyHit int
}

func (f *factor) Parse(ctx context.Context, token string) (login.Pending[*ent.User], error) {
	id, ok := strings.CutPrefix(token, "challenge-")
	n, err := strconv.ParseInt(id, 10, 64)
	if !ok || err != nil {
		return login.Pending[*ent.User]{}, login.ErrNoChallenge
	}
	u, err := f.db.User.Get(ctx, n)
	if err != nil {
		return login.Pending[*ent.User]{}, login.ErrNoChallenge
	}
	return login.Pending[*ent.User]{Principal: u, Address: u.Email.String(), Method: "password"}, nil
}

func (f *factor) Verify(_ context.Context, _ login.Pending[*ent.User], code string) (login.Verdict, error) {
	f.verifyHit++
	switch {
	case f.moved:
		return login.ChallengeGone, nil
	case code == "123456":
		return login.CodeAccepted, nil
	case code == "recovery" && !f.spent:
		f.spent = true
		return login.CodeAccepted, nil
	}
	return login.CodeWrong, nil
}

// failingCounter is a throttle whose failure counter is broken.
type failingCounter struct{ login.Throttle }

var errCounter = errors.New("counter down")

func (failingCounter) RecordFailure(context.Context, string) error { return errCounter }

type rig struct {
	db     *ent.Client
	clock  *testhelper.Clock
	factor *factor
	module *login.Module[*ent.User]
	login  login.Throttle
	staff  login.Throttle
}

// newRig builds the module over a real counter that throttles at two failures.
func newRig(t *testing.T, opts ...func(*login.Config[*ent.User])) rig {
	t.Helper()
	env := testhelper.Setup(t)
	clk := testhelper.NewClock(time.Now())
	counters := throttle.NewAttempts(env.DB,
		clk.Now,
		throttle.WithRule(throttle.KindLogin, throttle.LoginRule(2)),
		throttle.WithRule(throttle.KindStaffLogin, throttle.LoginRule(2)))
	r := rig{db: env.DB, clock: clk, login: counters.For(throttle.KindLogin), staff: counters.For(throttle.KindStaffLogin)}
	cfg := login.Config[*ent.User]{
		Throttle:  r.login,
		Store:     store{env.DB},
		Passwords: testhelper.Passwords(),
		Challenge: func(_ context.Context, u *ent.User) (string, error) {
			return "challenge-" + strconv.FormatInt(u.ID, 10), nil
		},
	}
	for _, o := range opts {
		o(&cfg)
	}
	r.factor = &factor{db: env.DB}
	cfg.Parse, cfg.Verify = r.factor.Parse, r.factor.Verify
	r.module = login.New(cfg)
	return r
}

func (r rig) second(t *testing.T, challenge, code string) login.SecondResult[*ent.User] {
	t.Helper()
	res, err := r.module.SecondFactor(t.Context(), challenge, code)
	require.NoError(t, err)
	return res
}

func (r rig) password(t *testing.T, address, password string) login.Result[*ent.User] {
	t.Helper()
	res, err := r.module.Password(t.Context(), address, password)
	require.NoError(t, err)
	return res
}

// passwordErr is the refusal of a password step that does not go on.
func (r rig) passwordErr(t *testing.T, address, password string) error {
	t.Helper()
	_, err := r.module.Password(t.Context(), address, password)
	require.Error(t, err)
	return err
}

// waitOf is the running delay err refuses with: the *ratelimit.WaitError of the per-account
// login policy, which every surface answers 429.
func waitOf(t *testing.T, err error) ratelimit.WaitError {
	t.Helper()
	wait, ok := errors.AsType[*ratelimit.WaitError](err)
	require.True(t, ok, "the delay runs, got %v", err)
	assert.Equal(t, ratelimit.PolicyLoginAccount, wait.Policy)
	return *wait
}

// secondErr is the refusal of a second step that does not authenticate.
func (r rig) secondErr(t *testing.T, challenge, code string) error {
	t.Helper()
	_, err := r.module.SecondFactor(t.Context(), challenge, code)
	require.Error(t, err)
	return err
}

func TestAKnownAddressWithItsPasswordIsAuthenticated(t *testing.T) {
	r := newRig(t)
	res := r.password(t, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, login.Authenticated, res.Outcome)
	assert.Equal(t, int64(fixtures.OwnerJohnID), res.Principal.ID)
}

func TestEverySpellingOfAnAddressFindsTheAccountAndFeedsOneCounter(t *testing.T) {
	r := newRig(t)
	res := r.password(t, "  INFO@GetSphericon.com ", fixtures.OwnerJohnPassword)
	assert.Equal(t, login.Authenticated, res.Outcome)

	// Two spellings of one address feed one counter.
	err := r.passwordErr(t, fixtures.OwnerJohnEmail, "wrong")
	require.ErrorIs(t, err, login.ErrInvalidCredentials)
	err = r.passwordErr(t, " INFO@getsphericon.COM", "wrong")
	require.ErrorIs(t, err, login.ErrInvalidCredentials)
	waitOf(t, r.passwordErr(t, fixtures.OwnerJohnEmail, "wrong"))
}

func TestThrottlePrecedesThePasswordCheckEvenForACorrectPassword(t *testing.T) {
	r := newRig(t)
	for range 2 {
		err := r.passwordErr(t, fixtures.OwnerJohnEmail, "wrong")
		require.ErrorIs(t, err, login.ErrInvalidCredentials)
	}
	wait := waitOf(t, r.passwordErr(t, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword))
	assert.Positive(t, wait.Wait)
	assert.Equal(t, 2, wait.Limit)
	assert.Equal(t, r.clock.Now(), wait.At)
}

func TestThePasswordStepWorksAgainOnceTheDelayHasPassed(t *testing.T) {
	r := newRig(t)
	for range 2 {
		err := r.passwordErr(t, fixtures.OwnerJohnEmail, "wrong")
		require.ErrorIs(t, err, login.ErrInvalidCredentials)
	}
	waitOf(t, r.passwordErr(t, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword))

	r.clock.Advance(2 * time.Second)

	res := r.password(t, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, login.Authenticated, res.Outcome)
}

func TestAnUnknownAddressFollowsTheSamePathAsAKnownOne(t *testing.T) {
	r := newRig(t)
	const unknown = "nobody@login.test"
	err := r.passwordErr(t, unknown, "anything")
	require.ErrorIs(t, err, login.ErrInvalidCredentials)
	err = r.passwordErr(t, unknown, "anything")
	require.ErrorIs(t, err, login.ErrInvalidCredentials)
	// Counted like a known address, so it is throttled like one.
	waitOf(t, r.passwordErr(t, unknown, "anything"))
}

func TestThePasswordStepDoesNotResetTheCounterWhenASecondFactorFollows(t *testing.T) {
	r := newRig(t)
	err := r.passwordErr(t, fixtures.SecondFactorSamEmail, "wrong")
	require.ErrorIs(t, err, login.ErrInvalidCredentials)

	res := r.password(t, fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword)
	require.Equal(t, login.SecondFactor, res.Outcome)
	assert.Equal(t, "challenge-"+strconv.Itoa(fixtures.SecondFactorSamID), res.Challenge)

	// The earlier failure still counts: one more reaches the threshold of two.
	err = r.passwordErr(t, fixtures.SecondFactorSamEmail, "wrong")
	require.ErrorIs(t, err, login.ErrInvalidCredentials)
	waitOf(t, r.passwordErr(t, fixtures.SecondFactorSamEmail, "wrong"))
}

func TestASuccessWithoutASecondFactorResetsTheCounter(t *testing.T) {
	r := newRig(t)
	err := r.passwordErr(t, fixtures.OwnerJohnEmail, "wrong")
	require.ErrorIs(t, err, login.ErrInvalidCredentials)
	res := r.password(t, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	require.Equal(t, login.Authenticated, res.Outcome)
	err = r.passwordErr(t, fixtures.OwnerJohnEmail, "wrong")
	require.ErrorIs(t, err, login.ErrInvalidCredentials)
	err = r.passwordErr(t, fixtures.OwnerJohnEmail, "wrong")
	require.ErrorIs(t, err, login.ErrInvalidCredentials, "the count restarted at the success")
}

func TestTheVerificationGatePrecedesTheChallengeAndCountsNothing(t *testing.T) {
	gate := func(c *login.Config[*ent.User]) {
		c.Gate = func(u *ent.User) error {
			if u.Email == fixtures.SecondFactorSamEmail {
				return users.ErrEmailNotVerified
			}
			return nil
		}
	}
	r := newRig(t, gate)
	// A correct password on a gated account gets neither a challenge nor a failure.
	for range 3 {
		err := r.passwordErr(t, fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword)
		require.ErrorIs(t, err, users.ErrEmailNotVerified)
	}
	delay := delayOf(t, r.login, fixtures.SecondFactorSamEmail)
	assert.Zero(t, delay)

	for range 2 {
		err := r.passwordErr(t, fixtures.SecondFactorSamEmail, "wrong")
		require.ErrorIs(t, err, login.ErrInvalidCredentials)
	}
	waitOf(t, r.passwordErr(t, fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword))
}

func TestAnErrorFromRecordingAFailureRefusesTheAttempt(t *testing.T) {
	r := newRig(t, func(c *login.Config[*ent.User]) { c.Throttle = failingCounter{c.Throttle} })
	res, err := r.module.Password(t.Context(), fixtures.OwnerJohnEmail, "wrong")
	require.ErrorIs(t, err, errCounter)
	assert.NotEqual(t, login.Authenticated, res.Outcome)
}

func TestUserAndStaffCountersAreSeparate(t *testing.T) {
	r := newRig(t)
	for range 2 {
		require.NoError(t, r.staff.RecordFailure(t.Context(), fixtures.OwnerJohnEmail))
	}
	res := r.password(t, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	assert.Equal(t, login.Authenticated, res.Outcome)
}

var samChallenge = "challenge-" + strconv.Itoa(fixtures.SecondFactorSamID)

func TestABadChallengeIsRefusedWithoutCountingAFailure(t *testing.T) {
	r := newRig(t)
	for range 3 {
		err := r.secondErr(t, "forged", "123456")
		require.ErrorIs(t, err, login.ErrChallengeInvalid)
	}
	delay := delayOf(t, r.login, fixtures.SecondFactorSamEmail)
	assert.Zero(t, delay)
	assert.Zero(t, r.factor.verifyHit, "a bad challenge never reaches the code check")
}

func TestAChallengeThatMovedIsRefusedWithoutCountingAFailure(t *testing.T) {
	r := newRig(t)
	r.factor.moved = true
	for range 3 {
		err := r.secondErr(t, samChallenge, "123456")
		require.ErrorIs(t, err, login.ErrChallengeInvalid)
	}
	delay := delayOf(t, r.login, fixtures.SecondFactorSamEmail)
	assert.Zero(t, delay)
}

func TestAWrongCodeCountsAgainstTheBudgetOfAWrongPassword(t *testing.T) {
	r := newRig(t)
	err := r.passwordErr(t, fixtures.SecondFactorSamEmail, "wrong")
	require.ErrorIs(t, err, login.ErrInvalidCredentials)
	err = r.secondErr(t, samChallenge, "000000")
	require.ErrorIs(t, err, login.ErrInvalidCode)
	// One password failure and one code failure reach the threshold of two.
	waitOf(t, r.secondErr(t, samChallenge, "123456")) // a correct code does not skip the delay
	waitOf(t, r.passwordErr(t, fixtures.SecondFactorSamEmail, fixtures.SecondFactorSamPassword))
}

func TestARecoveryCodeIsSpentOnce(t *testing.T) {
	r := newRig(t)
	r.second(t, samChallenge, "recovery")
	err := r.secondErr(t, samChallenge, "recovery")
	require.ErrorIs(t, err, login.ErrInvalidCode)
}

func TestAGoodCodeAuthenticatesAndResetsTheCounter(t *testing.T) {
	r := newRig(t)
	err := r.secondErr(t, samChallenge, "000000")
	require.ErrorIs(t, err, login.ErrInvalidCode)
	res := r.second(t, samChallenge, "123456")
	assert.Equal(t, int64(fixtures.SecondFactorSamID), res.Principal.ID)
	assert.Equal(t, "password", res.Method)

	err = r.secondErr(t, samChallenge, "000000")
	require.ErrorIs(t, err, login.ErrInvalidCode)
	err = r.secondErr(t, samChallenge, "000000")
	require.ErrorIs(t, err, login.ErrInvalidCode, "the count restarted at the success")
}

func TestAFailingCounterResetAfterACommittedSecondFactorStillAuthenticates(t *testing.T) {
	r := newRig(t, func(c *login.Config[*ent.User]) { c.Throttle = resetFailing{c.Throttle} })
	res := r.second(t, samChallenge, "123456")
	assert.Equal(t, int64(fixtures.SecondFactorSamID), res.Principal.ID)
}

func TestAnErrorFromRecordingACodeFailureRefusesTheAttempt(t *testing.T) {
	r := newRig(t, func(c *login.Config[*ent.User]) { c.Throttle = failingCounter{c.Throttle} })
	_, err := r.module.SecondFactor(t.Context(), samChallenge, "000000")
	require.ErrorIs(t, err, errCounter)
}

func TestTheModuleImportsNoDatabaseClient(t *testing.T) {
	pkg, err := build.ImportDir(".", 0) // the package's own imports, tests excluded
	require.NoError(t, err)
	for _, path := range pkg.Imports {
		assert.False(t, strings.HasSuffix(path, "/sphericon/ent") || strings.Contains(path, "/ent/"), "imports %s", path)
		assert.NotEqual(t, "database/sql", path)
	}
}

func delayOf(t *testing.T, th login.Throttle, address string) time.Duration {
	t.Helper()
	err := th.Check(t.Context(), address)
	if err == nil {
		return 0
	}
	var wait *ratelimit.WaitError
	require.ErrorAs(t, err, &wait)
	return wait.Wait
}
