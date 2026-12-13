package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/providerlimiter"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Provider limit (ADR 0023), observed at the Outbound send seam on an injected clock that stands
// still until the test moves it. The default Acme Integration (fixture) carries the limits.

// limited sets the Provider limit of the Acme default Integration (nil = none).
func limited(t *testing.T, env *testhelper.TestEnv, perSecond, perDay *int) {
	t.Helper()
	upd := env.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID)
	if perSecond != nil {
		upd.SetMaxPerSecond(*perSecond)
	}
	if perDay != nil {
		upd.SetMaxPerDay(*perDay)
	}
	upd.ExecX(t.Context())
}

func send(t *testing.T, m *outboundmessages.Module, env *testhelper.TestEnv, key string) outboundmessages.Result {
	t.Helper()
	res, err := m.Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), marketing(t, env, key, fixtures.ContactAliceID))
	require.NoError(t, err)
	return res
}

func acme(env *testhelper.TestEnv) *ent.Scoped { return env.DB.Scoped(fixtures.AcmeID) }

func TestSpentPerSecondLimitIsADeferralWithTheWaitUntilCapacityReturns(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	limited(t, env, new(2), nil)

	first := send(t, m, env, "bc:1")
	assert.Equal(t, outboundmessages.Sent, first.Outcome)
	second := send(t, m, env, "bc:2")
	assert.Equal(t, outboundmessages.Sent, second.Outcome)

	res := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Empty(t, res.SkippedReason, "a Deferral carries no hold reason")
	assert.Empty(t, res.Failure)
	assert.Equal(t, 500*time.Millisecond, res.Wait, "one token at 2 per second takes half a second")
	assert.Zero(t, res.MessageID)
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []int64{first.MessageID, second.MessageID}, outboundIDs(sent), "the provider is not called")
}

func TestDeferredSendLeavesNoClaimAndSendsExactlyOnceAfterTheWait(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	limited(t, env, new(1), nil)

	first := send(t, m, env, "bc:a")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	res := send(t, m, env, "bc:b")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, time.Second, res.Wait)

	// The deferred key left no row: no claim, so nothing for a retry to trip on.
	deferredRows, err := acme(env).OutboundMessage().Query().Where(outboundmessage.IdempotencyKey("bc:b")).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, deferredRows)
	c.Advance(res.Wait)
	retry := send(t, m, env, "bc:b")
	assert.Equal(t, outboundmessages.Sent, retry.Outcome)
	assert.False(t, retry.Replayed)

	retriedRows, err := acme(env).OutboundMessage().Query().Where(outboundmessage.IdempotencyKey("bc:b")).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{retry.MessageID}, retriedRows, "exactly one message row for the deferred key")
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []int64{first.MessageID, retry.MessageID}, outboundIDs(sent))
}

func TestDailyLimitIsRollingAndReportsItsOwnWait(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	limited(t, env, nil, new(2))

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	second := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Sent, second.Outcome)

	res := send(t, m, env, "bc:3")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, 12*time.Hour, res.Wait, "2 per 24h refills one token every 12 hours")

	c.Advance(12 * time.Hour)
	retry := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Sent, retry.Outcome, "capacity returns gradually, not at a window edge")
	fourth := send(t, m, env, "bc:4")
	assert.Equal(t, outboundmessages.Deferral, fourth.Outcome)
}

func TestReservationTakesFromBothBucketsOrNone(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	limited(t, env, new(1), new(2))

	first := send(t, m, env, "bc:1") // second 0, day 1
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	denied := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Deferral, denied.Outcome)
	deniedAgain := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Deferral, deniedAgain.Outcome)

	// Had the denials taken a daily token, the daily bucket would now be empty.
	c.Advance(time.Second)
	second := send(t, m, env, "bc:2")
	assert.Equal(t, outboundmessages.Sent, second.Outcome, "the denied attempts spent no daily capacity")
	c.Advance(time.Second)
	third := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Deferral, third.Outcome, "the daily bucket is now spent")
}

func TestSkippedAndHeldMessagesSpendNoCapacity(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	limited(t, env, new(1), nil)
	ctx := t.Context()

	// Skipped: the destination is suppressed.
	sup := marketing(t, env, "bc:sup", fixtures.ContactAliceID)
	sup.Destination = suppressd
	res, err := m.Send(ctx, acme(env), sup)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Skipped, res.Outcome)

	// Held: an unverified Sending domain.
	held := marketing(t, env, "bc:held", fixtures.ContactAliceID)
	held = sentFrom(held, "noreply@news.acme.com")
	res, err = m.Send(ctx, acme(env), held)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Held, res.Outcome)

	ok := send(t, m, env, "bc:ok")
	assert.Equal(t, outboundmessages.Sent, ok.Outcome, "the one token was still there")
}

func TestNoLimitMeansNoLimiterStateAndNoDeferral(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)

	for _, key := range []string{"bc:1", "bc:2", "bc:3", "bc:4", "bc:5"} {
		res := send(t, m, env, key)
		assert.Equal(t, outboundmessages.Sent, res.Outcome)
	}
	limiters, err := env.Unscoped.ProviderLimiter.Query().Where(providerlimiter.IntegrationID(fixtures.IntegrationAcmeDefaultID)).All(t.Context())
	require.NoError(t, err)
	assert.Empty(t, limiters)
}

func TestTransactionalSendsAreNeverDeferredEvenWithTheLimitSpent(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	limited(t, env, new(1), nil)

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	deferred := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Deferral, deferred.Outcome)
	for _, key := range []string{"tx:1", "tx:2", "tx:3"} {
		res, err := m.Send(t.Context(), acme(env), transactional(key, "a@example.com"))
		require.NoError(t, err)
		assert.Equal(t, outboundmessages.Sent, res.Outcome)
		assert.Zero(t, res.Wait)
	}
}

func TestTransactionalSendsSpendCapacityAndDelayLaterMarketingSends(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	limited(t, env, new(1), nil)
	ctx := t.Context()

	// Three Transactional sends drive the per-second bucket to minus two tokens.
	for _, key := range []string{"tx:1", "tx:2", "tx:3"} {
		res, err := m.Send(ctx, acme(env), transactional(key, "a@example.com"))
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}

	res := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, 3*time.Second, res.Wait, "debt of two tokens plus the one the Broadcast needs")

	c.Advance(2 * time.Second)
	early := send(t, m, env, "bc:1")
	assert.Equal(t, outboundmessages.Deferral, early.Outcome)
	c.Advance(time.Second)
	retry := send(t, m, env, "bc:1")
	assert.Equal(t, outboundmessages.Sent, retry.Outcome)
}

func TestTransactionalSendsCountTowardTheDailyBucketToo(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	limited(t, env, nil, new(2))

	for _, key := range []string{"tx:1", "tx:2", "tx:3"} {
		res, err := m.Send(t.Context(), acme(env), transactional(key, "a@example.com"))
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}
	res := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, 24*time.Hour, res.Wait, "2 per 24h: two tokens of debt plus one more, 12 hours each")
}

func TestTransactionalThatIsSkippedSpendsNoCapacity(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	limited(t, env, new(1), nil)

	res, err := m.Send(t.Context(), acme(env), transactional("tx:sup", suppressd))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Skipped, res.Outcome)

	marketingRes := send(t, m, env, "bc:1")
	assert.Equal(t, outboundmessages.Sent, marketingRes.Outcome, "the suppressed Transactional took no token")
}

func TestUnlimitedIntegrationKeepsNoStateForTransactional(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)

	res, err := m.Send(t.Context(), acme(env), transactional("tx:1", "a@example.com"))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	limiters, err := env.Unscoped.ProviderLimiter.Query().Where(providerlimiter.IntegrationID(fixtures.IntegrationAcmeDefaultID)).All(t.Context())
	require.NoError(t, err)
	assert.Empty(t, limiters)
}

func TestAutomationAndBroadcastSendsShareOneLimit(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	limited(t, env, new(1), nil)

	auto := marketing(t, env, "auto:1", fixtures.ContactAliceID)
	auto.Ref = outboundmessages.AutomationRef{AutomationID: fixtures.AutomationHoldDemoID, Step: automationstep.Sent{VersionStep: automationstep.VersionStep{VersionID: fixtures.AutomationHoldDemoVersionID, StepID: automationstep.MustParseID("1c7f087b-436d-5b5a-b11e-da4433bba846")}, Version: 1}}
	res, err := m.Send(t.Context(), acme(env), auto)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)

	broadcast := send(t, m, env, "bc:1")
	assert.Equal(t, outboundmessages.Deferral, broadcast.Outcome, "the Automation send spent the Broadcast's token")
}

// A changed limit takes effect at once and keeps the bucket's messages (#1808): a lowered one caps
// them at the new ceiling.
func TestALoweredLimitTakesEffectAtOnceAndCapsTheBucket(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	limited(t, env, new(10), nil)

	first := send(t, m, env, "bc:1") // 9 of 10 left
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	limited(t, env, new(1), nil)

	capped := send(t, m, env, "bc:2")
	assert.Equal(t, outboundmessages.Sent, capped.Outcome, "the 9 are capped at the new 1")
	res := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, time.Second, res.Wait, "then one a second")
}

func TestSentMessageIsStampedWithItsIntegrationAndCountsAsUsage(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)

	before, err := providerlimit.New(nil, time.Now).Usage(t.Context(), acme(env))
	require.NoError(t, err)

	res := send(t, m, env, "bc:usage")
	require.Equal(t, outboundmessages.Sent, res.Outcome)

	msg, err := acme(env).OutboundMessage().Get(t.Context(), res.MessageID)
	require.NoError(t, err)
	require.NotNil(t, msg.IntegrationID, "the message records the Integration it went through")
	assert.Equal(t, int64(fixtures.IntegrationAcmeDefaultID), *msg.IntegrationID)

	after, err := providerlimit.New(nil, time.Now).Usage(t.Context(), acme(env))
	require.NoError(t, err)
	assert.Equal(t, before[fixtures.IntegrationAcmeDefaultID]+1, after[fixtures.IntegrationAcmeDefaultID])
}
