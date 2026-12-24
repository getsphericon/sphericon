package throttle_test

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/authattempt"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/attemptkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

const unknownAddress = "nobody@attempts.test" // no account has it

// clock is the injected `now` of the attempts module.
type clock struct{ t time.Time }

// now truncates to microseconds: Postgres stores no finer, so a nanosecond
// clock makes a stored blocked_until read a few hundred nanoseconds short.
func (c *clock) now() time.Time          { return c.t.Truncate(time.Microsecond) }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newAttempts(t *testing.T) (*throttle.Attempts, *clock, *testhelper.TestEnv) {
	t.Helper()
	env := testhelper.Setup(t)
	c := &clock{t: time.Now()}
	a := throttle.NewAttempts(env.DB,
		c.now,
		throttle.WithRule(throttle.KindLogin, throttle.LoginRule(5)),
	)
	return a, c, env
}

func fail(t *testing.T, a *throttle.Attempts, email string, times int) {
	t.Helper()
	for range times {
		require.NoError(t, a.RecordFailure(t.Context(), throttle.KindLogin, email))
	}
}

func delay(t *testing.T, a *throttle.Attempts, email string) time.Duration {
	t.Helper()
	d, err := a.Delay(t.Context(), throttle.KindLogin, email)
	require.NoError(t, err)
	return d
}

func TestNoDelayBeforeTheThreshold(t *testing.T) {
	a, _, _ := newAttempts(t)
	fail(t, a, "x@attempts.test", 4)
	wait := delay(t, a, "x@attempts.test")
	assert.Zero(t, wait)
}

func TestDelayDoublesPerFailureAndIsCapped(t *testing.T) {
	a, _, _ := newAttempts(t)
	fail(t, a, "x@attempts.test", 5)
	wait := delay(t, a, "x@attempts.test")
	assert.Equal(t, 1*time.Second, wait)
	want := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second}
	for _, w := range want {
		fail(t, a, "x@attempts.test", 1)
		wait = delay(t, a, "x@attempts.test")
		assert.Equal(t, w, wait)
	}
	fail(t, a, "x@attempts.test", 40)
	wait = delay(t, a, "x@attempts.test")
	assert.Equal(t, 15*time.Minute, wait, "capped at 15 minutes")
}

func TestDelayShrinksAsTheClockAdvancesAndEnds(t *testing.T) {
	a, c, _ := newAttempts(t)
	fail(t, a, "x@attempts.test", 7) // 4 s
	c.advance(3 * time.Second)
	wait := delay(t, a, "x@attempts.test")
	assert.Equal(t, 1*time.Second, wait)
	c.advance(1 * time.Second)
	wait = delay(t, a, "x@attempts.test")
	assert.Zero(t, wait)
}

// A clock that reads earlier than the last failure (another replica's, or one stepped back)
// does not make an address below the threshold wait.
func TestNoDelayBeforeTheThresholdWhenTheClockReadsEarlier(t *testing.T) {
	a, c, _ := newAttempts(t)
	fail(t, a, "x@attempts.test", 1)
	c.advance(-time.Second)
	wait := delay(t, a, "x@attempts.test")
	assert.Zero(t, wait)
}

func TestSuccessResetsTheCounter(t *testing.T) {
	a, _, _ := newAttempts(t)
	fail(t, a, "x@attempts.test", 4)
	require.NoError(t, a.RecordSuccess(t.Context(), throttle.KindLogin, "x@attempts.test"))
	fail(t, a, "x@attempts.test", 4)
	wait := delay(t, a, "x@attempts.test")
	assert.Zero(t, wait, "the earlier failures no longer count")
}

func TestFailuresOutsideTheWindowStartOver(t *testing.T) {
	a, c, _ := newAttempts(t)
	fail(t, a, "x@attempts.test", 4)
	c.advance(16 * time.Minute)
	fail(t, a, "x@attempts.test", 1)
	wait := delay(t, a, "x@attempts.test")
	assert.Zero(t, wait, "4 old failures plus 1 new one is not 5")
}

func TestEmailsAreNormalizedAndKindsAreSeparate(t *testing.T) {
	a, _, env := newAttempts(t)
	require.NoError(t, a.RecordFailure(t.Context(), throttle.KindLogin, " X@Attempts.Test "))
	fail(t, a, "x@attempts.test", 4)
	wait := delay(t, a, "X@ATTEMPTS.TEST")
	assert.Equal(t, 1*time.Second, wait)

	d, err := a.Delay(t.Context(), throttle.KindPasswordReset, "x@attempts.test")
	require.NoError(t, err)
	assert.Zero(t, d, "another kind has its own counter")

	rows, err := env.DB.AuthAttempt.Query().Where(authattempt.Email("x@attempts.test")).All(t.Context())
	require.NoError(t, err)
	kinds := lo.Map(rows, func(row *ent.AuthAttempt, _ int) attemptkind.Kind { return row.Kind })
	require.Equal(t, []attemptkind.Kind{attemptkind.Login}, kinds, "one login counter for every spelling of the address")
	assert.Equal(t, 5, rows[0].Failures)
}

func TestUnknownEmailsGetRowsLikeKnownOnes(t *testing.T) {
	a, _, env := newAttempts(t)
	fail(t, a, unknownAddress, 5)
	wait := delay(t, a, unknownAddress)
	assert.Equal(t, 1*time.Second, wait)
	row, err := env.DB.AuthAttempt.Query().
		Where(authattempt.Email(unknownAddress), authattempt.KindEQ(attemptkind.Login)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 5, row.Failures)
}

func TestDisabledRuleNeverDelaysOrWrites(t *testing.T) {
	env := testhelper.Setup(t)
	a := throttle.NewAttempts(env.DB, time.Now, throttle.WithRule(throttle.KindLogin, throttle.LoginRule(0)))
	fail(t, a, "x@attempts.test", 20)
	wait := delay(t, a, "x@attempts.test")
	assert.Zero(t, wait)
	rows, err := env.DB.AuthAttempt.Query().Where(authattempt.Email("x@attempts.test")).All(t.Context())
	require.NoError(t, err)
	assert.Empty(t, rows)
}

func TestPurgeRemovesStaleRowsOnly(t *testing.T) {
	env := testhelper.Setup(t)
	a := throttle.NewAttempts(env.DB, env.FixturesNow)
	removed, err := a.Purge(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, removed)

	_, err = env.DB.AuthAttempt.Get(t.Context(), fixtures.StaleLoginAttemptID)
	require.ErrorContains(t, err, "auth_attempt not found", "the stale row is gone")
	_, err = env.DB.AuthAttempt.Get(t.Context(), fixtures.FreshLoginAttemptID)
	assert.NoError(t, err, "the current row stays")
}

func TestResetBudgetGrantsThresholdSlotsAndReopensAfterTheWindow(t *testing.T) {
	env := testhelper.Setup(t)
	c := &clock{t: time.Now()}
	a := throttle.NewAttempts(env.DB,
		c.now,
		throttle.WithRule(throttle.KindPasswordReset, throttle.ResetRule(3)))
	const email = "Reset@Attempts.test"
	take := func() bool {
		ok, err := a.Take(t.Context(), throttle.KindPasswordReset, email)
		require.NoError(t, err)
		return ok
	}

	for i := range 3 {
		assert.True(t, take(), "slot %d is granted", i+1)
	}
	assert.False(t, take(), "the budget is spent")
	c.advance(time.Minute)
	assert.False(t, take(), "a refused request does not extend the window")
	c.advance(time.Hour)
	assert.True(t, take(), "the budget reopens an hour after the last granted slot")
	assert.True(t, take())
	assert.True(t, take())
	assert.False(t, take(), "and counts from one again")
}

func TestResetBudgetNeverRefusesWhenDisabled(t *testing.T) {
	env := testhelper.Setup(t)
	a := throttle.NewAttempts(env.DB, time.Now)
	for range 5 {
		ok, err := a.Take(t.Context(), throttle.KindPasswordReset, "x@attempts.test")
		require.NoError(t, err)
		assert.True(t, ok)
	}
}

// Check and count are one statement, so concurrent requests for one address cannot
// each see a free slot and all take it. The other tests ride one go-txdb transaction,
// which serializes statements, so this one runs on a committed env, with a pool of real
// connections.
func TestResetBudgetGrantsExactlyThresholdSlotsUnderConcurrency(t *testing.T) {
	client := testhelper.Setup(t, testhelper.Committed()).DB
	const email = "race@attempts.test"

	a := throttle.NewAttempts(client, time.Now, throttle.WithRule(throttle.KindPasswordReset, throttle.ResetRule(3)))
	const workers = 24
	var granted atomic.Int32
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			ok, err := a.Take(t.Context(), throttle.KindPasswordReset, email)
			require.NoError(t, err)
			if ok {
				granted.Add(1)
			}
		})
	}
	wg.Wait()
	assert.EqualValues(t, 3, granted.Load())
}

func TestTestSendIsCappedPerWorkspacePerDayAcrossUsers(t *testing.T) {
	a, c, _ := newAttempts(t)
	ctx := t.Context()

	// Five Users, four sends each: no User passes its hourly cap, the Workspace passes its daily one.
	for i := range throttle.TestSendPerWorkspaceDay {
		got, err := a.TakeTestSend(ctx, int64(i/4+1), fixtures.GlobexID)
		require.NoError(t, err)
		require.Zero(t, got, "send %d is within both caps", i+1)
	}

	got, err := a.TakeTestSend(ctx, 99, fixtures.GlobexID)
	require.NoError(t, err)
	assert.Equal(t, throttle.TestSendPerWorkspaceDay, got.Limit, "the 21st in a day is refused by the Workspace cap")
	assert.Positive(t, got.Wait)

	other, err := a.TakeTestSend(ctx, 99, fixtures.AcmeID)
	require.NoError(t, err)
	assert.Zero(t, other, "another Workspace has its own budget")

	c.advance(24*time.Hour + time.Minute)
	again, err := a.TakeTestSend(ctx, 98, fixtures.GlobexID)
	require.NoError(t, err)
	assert.Zero(t, again, "the window ends a day after the last granted send")
}

func TestTestSendRefusedByTheWorkspaceCapKeepsTheUsersSlot(t *testing.T) {
	a, _, _ := newAttempts(t)
	ctx := t.Context()
	for i := range throttle.TestSendPerWorkspaceDay {
		got, err := a.TakeTestSend(ctx, int64(i/4+1), fixtures.GlobexID)
		require.NoError(t, err)
		require.Zero(t, got)
	}

	// User 99 is turned away by Globex's cap more often than its own hourly cap allows.
	for range 2 * throttle.TestSendPerUserHour {
		got, err := a.TakeTestSend(ctx, 99, fixtures.GlobexID)
		require.NoError(t, err)
		require.Equal(t, throttle.TestSendPerWorkspaceDay, got.Limit)
	}

	for i := range throttle.TestSendPerUserHour {
		got, err := a.TakeTestSend(ctx, 99, fixtures.AcmeID)
		require.NoError(t, err)
		require.Zero(t, got, "send %d: the refusals spent none of the User's slots", i+1)
	}
}

func TestInputThatIsNoAddressBelongsToNoAccountAndGetsNoCounter(t *testing.T) {
	env := testhelper.Setup(t)
	c := &clock{t: time.Now()}
	a := throttle.NewAttempts(env.DB, c.now,
		throttle.WithRule(throttle.KindLogin, throttle.LoginRule(1)),
		throttle.WithRule(throttle.KindPasswordReset, throttle.ResetRule(3)),
		throttle.WithRule(throttle.KindSignUp, throttle.ResetRule(3)))
	for _, typed := range []string{"user:7", "not an address", "a@b@c", " "} {
		for range 3 {
			require.NoError(t, a.RecordFailure(t.Context(), throttle.KindLogin, typed))
		}
		wait := delay(t, a, typed)
		assert.Zero(t, wait, "%q owes no wait", typed)
		require.NoError(t, a.RecordSuccess(t.Context(), throttle.KindLogin, typed))
		granted, err := a.Take(t.Context(), throttle.KindPasswordReset, typed)
		require.NoError(t, err)
		assert.False(t, granted, "%q is granted no mail slot", typed)
		schedule, err := a.TakeVerification(t.Context(), typed)
		require.NoError(t, err)
		assert.Equal(t, c.now().UTC().Add(throttle.VerificationInterval), schedule.NextRequestAt)
	}
	exists, err := env.DB.AuthAttempt.Query().Where(authattempt.EmailIn("user:7", "not an address", "a@b@c", " ", "")).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists, "nothing was written")
}

func TestOneAddressTypedInUnicodeAndAsciiSharesACounter(t *testing.T) {
	a, _, env := newAttempts(t)
	require.NoError(t, a.RecordFailure(t.Context(), throttle.KindLogin, "x@bücher.example"))
	require.NoError(t, a.RecordFailure(t.Context(), throttle.KindLogin, "X@XN--BCHER-KVA.example"))
	rows, err := env.DB.AuthAttempt.Query().Where(authattempt.EmailHasSuffix("@xn--bcher-kva.example")).All(t.Context())
	require.NoError(t, err)
	got := lo.Map(rows, func(row *ent.AuthAttempt, _ int) string { return fmt.Sprintf("%s:%d", row.Email, row.Failures) })
	assert.Equal(t, []string{"x@xn--bcher-kva.example:2"}, got)
}

// spendInstanceCap asks for confirmation emails to address from four Workspaces, three from each of
// the first three and one from the fourth: the ten the Instance allows a Destination in a day.
func spendInstanceCap(t *testing.T, take func(workspaceID int64) (ratelimit.Refusal, error)) {
	t.Helper()
	for _, workspaceID := range []int64{1, 1, 1, 2, 2, 2, 3, 3, 3, 4} {
		refusal, err := take(workspaceID)
		require.NoError(t, err)
		require.Zero(t, refusal, "workspace %d", workspaceID)
	}
}

func TestOneDestinationGetsTenConfirmationsADayFromAllWorkspacesTogether(t *testing.T) {
	a, c, _ := newAttempts(t)
	const address = emailaddress.Address("popular@attempts.test")
	take := func(workspaceID int64) (ratelimit.Refusal, error) {
		return a.TakeConfirmation(t.Context(), workspaceID, address)
	}

	spendInstanceCap(t, take)

	refusal, err := take(4)
	require.NoError(t, err)
	assert.Equal(t, ratelimit.Refusal{Wait: 24 * time.Hour, Limit: 10}, refusal)
	other, err := a.TakeConfirmation(t.Context(), 4, "quiet@attempts.test")
	require.NoError(t, err)
	assert.Zero(t, other, "the cap is one Destination's")
	c.advance(24*time.Hour + time.Second)
	reopened, err := take(4)
	require.NoError(t, err)
	assert.Zero(t, reopened)
}

// A request made with a signed link is held to the Workspace's cap (ADR 0315).
func TestALinkRequestIsHeldToTheWorkspaceCap(t *testing.T) {
	for name, take := range map[string]func(a *throttle.Attempts) (ratelimit.Refusal, error){
		"email": func(a *throttle.Attempts) (ratelimit.Refusal, error) {
			return a.TakeLinkConfirmation(t.Context(), 5, "popular@attempts.test")
		},
		"telegram": func(a *throttle.Attempts) (ratelimit.Refusal, error) {
			return a.TakeTelegramPreference(t.Context(), 5, "7001")
		},
	} {
		t.Run(name, func(t *testing.T) {
			a, _, _ := newAttempts(t)
			for range 3 {
				refusal, err := take(a)
				require.NoError(t, err)
				require.Zero(t, refusal)
			}
			refusal, err := take(a)
			require.NoError(t, err)
			assert.Equal(t, ratelimit.Refusal{Wait: 24 * time.Hour, Limit: 3}, refusal)
		})
	}
}

// Such a request neither takes from the Instance's cap nor is refused by it (ADR 0315).
func TestALinkRequestLeavesTheInstanceCapAlone(t *testing.T) {
	a, _, _ := newAttempts(t)
	const address = emailaddress.Address("popular@attempts.test")
	for range 3 {
		refusal, err := a.TakeLinkConfirmation(t.Context(), 5, address)
		require.NoError(t, err)
		require.Zero(t, refusal)
	}

	spendInstanceCap(t, func(workspaceID int64) (ratelimit.Refusal, error) {
		return a.TakeConfirmation(t.Context(), workspaceID, address)
	})

	refusal, err := a.TakeLinkConfirmation(t.Context(), 6, address)
	require.NoError(t, err)
	assert.Zero(t, refusal)
}

func TestARefusalByTheWorkspaceCapTakesNothingFromTheInstanceCap(t *testing.T) {
	a, _, _ := newAttempts(t)
	take := func(workspaceID int64) (ratelimit.Refusal, error) {
		return a.TakeConfirmation(t.Context(), workspaceID, "popular@attempts.test")
	}
	for range 3 {
		refusal, err := take(1)
		require.NoError(t, err)
		require.Zero(t, refusal)
	}

	for range 7 {
		refusal, err := take(1)
		require.NoError(t, err)
		require.Equal(t, 3, refusal.Limit)
	}

	for _, workspaceID := range []int64{2, 2, 2, 3, 3, 3, 4} {
		refusal, err := take(workspaceID)
		require.NoError(t, err)
		assert.Zero(t, refusal, "workspace %d", workspaceID)
	}
}

func TestARefusalByTheInstanceCapTakesNothingFromTheWorkspaceCap(t *testing.T) {
	a, c, _ := newAttempts(t)
	take := func(workspaceID int64) (ratelimit.Refusal, error) {
		return a.TakeConfirmation(t.Context(), workspaceID, "popular@attempts.test")
	}
	spendInstanceCap(t, take)
	c.advance(time.Hour)
	for range 3 {
		refusal, err := take(5)
		require.NoError(t, err)
		require.Equal(t, 10, refusal.Limit)
	}

	// The Instance's day is over, an hour before one would be that began at the refused requests.
	c.advance(23*time.Hour + time.Second)

	for range 3 {
		refusal, err := take(5)
		require.NoError(t, err)
		assert.Zero(t, refusal)
	}
}

// Concurrent reservations of one Destination from several Workspaces take both counters, so this
// runs on a committed env: none may deadlock, and exactly the Instance's ten are granted.
func TestConcurrentConfirmationsStayWithinTheInstanceCap(t *testing.T) {
	a := throttle.NewAttempts(testhelper.Setup(t, testhelper.Committed()).DB, time.Now)
	var granted atomic.Int32
	var wg sync.WaitGroup
	for worker := range 24 {
		wg.Go(func() {
			refusal, err := a.TakeConfirmation(t.Context(), int64(worker%8), "race@attempts.test")
			require.NoError(t, err)
			if refusal == (ratelimit.Refusal{}) {
				granted.Add(1)
			}
		})
	}
	wg.Wait()
	assert.EqualValues(t, 10, granted.Load())
}
