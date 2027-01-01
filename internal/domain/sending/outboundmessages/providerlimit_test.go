package outboundmessages_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionlimiter"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// Provider limit (ADR 0023, ADR 0327), observed at the Outbound send seam on an injected clock that
// stands still until the test moves it. The fixture Connections of the limited Acme relays carry the
// limits.

// connectionOf is the Connection the Integration id sends through: its Provider limit is shared
// by every Integration through it (ADR 0327).
func connectionOf(t *testing.T, env *testhelper.TestEnv, workspaceID, integrationID int64) *ent.Connection {
	t.Helper()
	s := scoped.New(env.DB, workspaceID)
	row, err := s.Integration().Query().Where(integration.ID(integrationID)).Only(t.Context())
	require.NoError(t, err)
	require.NotNil(t, row.ConnectionID)
	conn, err := s.Connection().Get(t.Context(), *row.ConnectionID)
	require.NoError(t, err)
	return conn
}

// changeLimit sets the Provider limit of the Connection the Integration id sends through (nil =
// unchanged), as its page would. It is for a test whose scenario changes the limit mid-way and
// checks that change; a limit the test starts from is the fixture Connection it names.
func changeLimit(t *testing.T, env *testhelper.TestEnv, workspaceID, integrationID int64, perSecond, perDay *int) {
	t.Helper()
	conn := connectionOf(t, env, workspaceID, integrationID)
	in := connections.UpdateInput{Name: conn.Name, MaxPerSecond: patch.FromPtr(perSecond), MaxPerDay: patch.FromPtr(perDay)}
	// test writes: the limit change is the operation under test of the callers: the sends must meet the new limit
	_, err := testhelper.Module[*integrations.Module](env).UpdateConnection(t.Context(), scoped.New(env.DB, workspaceID), conn.ID, in)
	require.NoError(t, err)
}

func send(t *testing.T, m *outboundmessages.Module, env *testhelper.TestEnv, key string) outboundmessages.Result {
	t.Helper()
	// test writes: Send is the operation under test: every caller asserts whether the provider limit lets it through
	res, err := m.Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), marketing(t, env, key, fixtures.ContactAliceID))
	require.NoError(t, err)
	return res
}

// sendVia is send through the Acme Integration id, named.
func sendVia(id int64) func(*testing.T, *outboundmessages.Module, *testhelper.TestEnv, string) outboundmessages.Result {
	return func(t *testing.T, m *outboundmessages.Module, env *testhelper.TestEnv, key string) outboundmessages.Result {
		t.Helper()
		// test writes: Send is the operation under test: every caller asserts whether the provider limit lets it through
		res, err := m.Send(t.Context(), acme(env), named(marketing(t, env, key, fixtures.ContactAliceID), id))
		require.NoError(t, err)
		return res
	}
}

// named is req sent through the Integration id.
func named(req outboundmessages.Request, id int64) outboundmessages.Request {
	req.IntegrationID = &id
	return req
}

// automated is the marketing message to Alice under key, of an Automation's step.
func automated(t *testing.T, env *testhelper.TestEnv, key string) outboundmessages.Request {
	t.Helper()
	req := marketing(t, env, key, fixtures.ContactAliceID)
	req.Ref = outboundmessages.AutomationRef{AutomationID: fixtures.AutomationHoldDemoID, Step: automationstep.Sent{VersionStep: automationstep.VersionStep{VersionID: fixtures.AutomationHoldDemoVersionID, StepID: automationstep.MustParseID("1c7f087b-436d-5b5a-b11e-da4433bba846")}, Version: 1}}
	return req
}

func acme(env *testhelper.TestEnv) *scoped.Scoped { return scoped.New(env.DB, fixtures.AcmeID) }

func TestSpentPerSecondLimitIsADeferralWithTheWaitUntilCapacityReturns(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	id := int64(fixtures.IntegrationAcmeLimitS2ID)
	send := sendVia(id)

	// Four go: one at once, three in the slots a send waits for.
	accepted := make([]int64, 0, 4)
	for _, key := range []string{"bc:1", "bc:2", "bc:3", "bc:4"} {
		res := send(t, m, env, key)
		require.Equal(t, outboundmessages.Sent, res.Outcome)
		accepted = append(accepted, res.MessageID)
	}

	res := send(t, m, env, "bc:5")
	assert.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Empty(t, res.SkippedReason, "a Deferral carries no hold reason")
	assert.Empty(t, res.Failure)
	assert.Equal(t, 2*time.Second, res.Wait, "four tokens short at 2 per second")
	assert.Zero(t, res.MessageID)
	sent := env.CustomerMail.Messages()
	assert.Equal(t, accepted, outboundIDs(sent), "the provider is not called")
}

// The Provider limit is the Connection's, not the Integration's (ADR 0327): two Integrations through
// one Connection limited to 2 a second send 2 a second together, not 2 each.
func TestTwoIntegrationsThroughOneConnectionShareItsLimit(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	first, twin := sendVia(fixtures.IntegrationAcmeLimitS2ID), sendVia(fixtures.IntegrationAcmeLimitS2TwinID)

	for i, send := range []func(*testing.T, *outboundmessages.Module, *testhelper.TestEnv, string) outboundmessages.Result{first, twin, first, twin} {
		res := send(t, m, env, fmt.Sprintf("bc:%d", i))
		assert.Equal(t, outboundmessages.Sent, res.Outcome)
	}

	for _, send := range []func(*testing.T, *outboundmessages.Module, *testhelper.TestEnv, string) outboundmessages.Result{first, twin} {
		res := send(t, m, env, "bc:next")
		assert.Equal(t, outboundmessages.Deferral, res.Outcome, "the Connection's two a second are spent whichever Integration asks")
		assert.Equal(t, 2*time.Second, res.Wait)
	}
}

// A Transactional send through either Integration spends the shared 24-hour total without waiting.
func TestTransactionalSendThroughAnIntegrationSpendsTheConnectionsTotalForItsSiblings(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	twin := sendVia(fixtures.IntegrationAcmeLimitS2TwinID)

	for _, key := range []string{"tx:1", "tx:2", "tx:3", "tx:4"} {
		res, err := m.Send(t.Context(), acme(env), named(transactional(key, "a@example.com"), fixtures.IntegrationAcmeLimitS2ID))
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, res.Outcome)
		assert.Zero(t, res.Wait, "a Transactional send is never deferred")
	}
	res := twin(t, m, env, "bc:1")
	assert.Equal(t, outboundmessages.Deferral, res.Outcome, "the sibling's Broadcast send meets the debt")
}

func TestDeferredSendLeavesNoClaimAndSendsExactlyOnceAfterTheWait(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	id := int64(fixtures.IntegrationAcmeLimitS1ID)
	send := sendVia(id)

	first := send(t, m, env, "bc:a")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	waited := send(t, m, env, "bc:waited")
	require.Equal(t, outboundmessages.Sent, waited.Outcome)
	res := send(t, m, env, "bc:b")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, 2*time.Second, res.Wait)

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
	assert.Equal(t, []int64{first.MessageID, waited.MessageID, retry.MessageID}, outboundIDs(sent))
}

func TestDailyLimitIsRollingAndReportsItsOwnWait(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	id := int64(fixtures.IntegrationAcmeLimitD2ID)
	send := sendVia(id)

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	c.Advance(5 * time.Hour)
	second := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Sent, second.Outcome)

	res := send(t, m, env, "bc:3")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	c.Advance(res.Wait - time.Second)
	early := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Deferral, early.Outcome)
	c.Advance(time.Second)
	retry := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Sent, retry.Outcome, "the first message came back")
	fourth := send(t, m, env, "bc:4")
	assert.Equal(t, outboundmessages.Deferral, fourth.Outcome, "the second, sent five hours later, still counts")
}

func TestReservationSpendsFromBothLimitsOrNone(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	id := int64(fixtures.IntegrationAcmeLimitS1D2ID)
	send := sendVia(id)
	// The day has room for one message more than the second lets through.
	changeLimit(t, env, fixtures.AcmeID, id, new(1), new(3))

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	waited := send(t, m, env, "bc:waited")
	require.Equal(t, outboundmessages.Sent, waited.Outcome)
	denied := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Deferral, denied.Outcome)
	deniedAgain := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Deferral, deniedAgain.Outcome)

	// Had the denials counted, the day would now be spent.
	c.Advance(2 * time.Second)
	second := send(t, m, env, "bc:2")
	assert.Equal(t, outboundmessages.Sent, second.Outcome, "the denied attempts spent no daily capacity")
	c.Advance(2 * time.Second)
	third := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Deferral, third.Outcome, "the day is now spent")
}

func TestSkippedAndHeldMessagesSpendNoCapacity(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	id := int64(fixtures.IntegrationAcmeLimitS1ID)
	send := sendVia(id)
	ctx := t.Context()

	// Skipped: the destination is suppressed.
	sup := named(marketing(t, env, "bc:sup", fixtures.ContactAliceID), id)
	sup.Destination = suppressd
	res, err := m.Send(ctx, acme(env), sup)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Skipped, res.Outcome)

	// Held: an unverified Sending domain.
	held := named(marketing(t, env, "bc:held", fixtures.ContactAliceID), id)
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
	res, err := m.Send(t.Context(), acme(env), transactional("tx:1", "a@example.com"))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	limiters, err := env.Unscoped.ConnectionLimiter.Query().Where(connectionlimiter.ConnectionID(connectionOf(t, env, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID).ID)).All(t.Context())
	require.NoError(t, err)
	assert.Empty(t, limiters)
}

func TestTransactionalSendsSpendCapacityAndDelayLaterMarketingSends(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	id := int64(fixtures.IntegrationAcmeLimitS1ID)
	send := sendVia(id)
	ctx := t.Context()

	// Three Transactional sends drive the per-second bucket to minus two tokens.
	for _, key := range []string{"tx:1", "tx:2", "tx:3"} {
		res, err := m.Send(ctx, acme(env), named(transactional(key, "a@example.com"), id))
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}

	res := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, 3*time.Second, res.Wait, "debt of two tokens plus the one the Broadcast needs")

	c.Advance(time.Second)
	early := send(t, m, env, "bc:1")
	assert.Equal(t, outboundmessages.Deferral, early.Outcome)
	c.Advance(500 * time.Millisecond)
	retry := send(t, m, env, "bc:1")
	assert.Equal(t, outboundmessages.Sent, retry.Outcome, "a slot that near is waited for")
}

// A provider counts each address of an email, so a copy spends capacity as another email does.
func TestACopySpendsCapacity(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	id := int64(fixtures.IntegrationAcmeLimitS1ID)
	req := named(transactional("tx:copies", "a@example.com"), id)
	req.Extras = outboundmessages.EmailExtras{Cc: []string{"books@example.com"}, Bcc: []string{"audit@example.com"}}

	sent, err := m.Send(t.Context(), acme(env), req)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, sent.Outcome)

	res := sendVia(id)(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, 3*time.Second, res.Wait, "debt of the two copies plus the one the Broadcast needs")
}

func TestTransactionalThatIsSkippedSpendsNoCapacity(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	id := int64(fixtures.IntegrationAcmeLimitS1ID)
	send := sendVia(id)

	res, err := m.Send(t.Context(), acme(env), named(transactional("tx:sup", suppressd), id))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Skipped, res.Outcome)

	marketingRes := send(t, m, env, "bc:1")
	assert.Equal(t, outboundmessages.Sent, marketingRes.Outcome, "the suppressed Transactional took no token")
}

func TestAutomationAndBroadcastSendsShareOneLimit(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	id := int64(fixtures.IntegrationAcmeLimitS1ID)
	send := sendVia(id)

	res, err := m.Send(t.Context(), acme(env), named(automated(t, env, "auto:1"), id))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	broadcast := send(t, m, env, "bc:2")
	assert.Equal(t, outboundmessages.Deferral, broadcast.Outcome)
	assert.Equal(t, 2*time.Second, broadcast.Wait, "the Automation send spent a token the Broadcast's sends then wait for")
}

// A changed limit takes effect at once and keeps the bucket's messages (#1808): a lowered one caps
// them at the new ceiling.
func TestALoweredLimitTakesEffectAtOnceAndCapsTheBucket(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := newModule(env)
	id := int64(fixtures.IntegrationAcmeLimitS10ID)
	send := sendVia(id)
	changeLimit(t, env, fixtures.AcmeID, id, new(40), nil) // the bucket holds four

	first := send(t, m, env, "bc:1") // 3 of 4 left
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	// The transition under test: the limit is lowered while the bucket holds 3 messages.
	changeLimit(t, env, fixtures.AcmeID, id, new(1), nil)

	capped := send(t, m, env, "bc:2")
	assert.Equal(t, outboundmessages.Sent, capped.Outcome, "the 3 are capped at the new 1")
	waited := send(t, m, env, "bc:waited")
	require.Equal(t, outboundmessages.Sent, waited.Outcome)
	res := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, 2*time.Second, res.Wait, "then one a second")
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
	connectionID := connectionOf(t, env, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID).ID
	assert.Equal(t, before[connectionID]+1, after[connectionID], "the Connection's 24-hour usage counts it")
}

// sendIn is send of a Contact of the fixture Workspace ws, a stack that is sendable by its own
// default Integration.
func sendIn(ws, contactID int64) func(*testing.T, *outboundmessages.Module, *testhelper.TestEnv, string) outboundmessages.Result {
	return func(t *testing.T, m *outboundmessages.Module, env *testhelper.TestEnv, key string) outboundmessages.Result {
		t.Helper()
		// test writes: Send is the operation under test: every caller asserts whether the provider limit lets it through
		res, err := m.Send(t.Context(), scoped.New(env.DB, ws), marketing(t, env, key, contactID))
		require.NoError(t, err)
		return res
	}
}
