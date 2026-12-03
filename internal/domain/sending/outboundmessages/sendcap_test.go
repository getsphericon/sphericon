package outboundmessages_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/deferralcause"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Send cap (ADR 0067), observed at the Outbound send seam: the most messages a Workspace may
// send per rolling 24 hours, across its Integrations, on an Instance whose send path has Send caps.
// The clock stands still until the test moves it.

// sendCapBound is the longest a Deferral caused by the Send cap sleeps before asking again
// (spec #803: "on the order of 10 minutes"), so a raised Send cap is noticed within it.
const sendCapBound = 10 * time.Minute

// capped sets the Workspace's Send cap, as a Staff member would (nil clears it).
func capped(t *testing.T, env *testhelper.TestEnv, workspaceID int64, perDay *int) {
	t.Helper()
	upd := env.DB.Workspace.UpdateOneID(workspaceID)
	if perDay == nil {
		upd.ClearSendCap()
	} else {
		upd.SetSendCap(*perDay)
	}
	upd.ExecX(t.Context())
}

// sendCapModule is the send path of an Instance with Send caps, on the test's clock.
func sendCapModule(env *testhelper.TestEnv) *outboundmessages.Module {
	return configured(env, outboundmessages.Config{SendCaps: true})
}

func TestSpentSendCapIsADeferralWithTheWaitUntilTheWorkspaceBucketRefills(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	capped(t, env, fixtures.AcmeID, new(2))

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	second := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Sent, second.Outcome)

	res := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, deferralcause.SendCap, res.Cause)
	assert.Empty(t, res.SkippedReason, "a Deferral carries no hold reason")
	assert.Empty(t, res.Failure)
	assert.Equal(t, 12*time.Hour, res.Wait, "2 per 24 hours refills one token every 12 hours")
	assert.Zero(t, res.MessageID)
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []int64{first.MessageID, second.MessageID}, outboundIDs(sent), "the provider is not called")

	c.Advance(res.Wait)
	retry := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Sent, retry.Outcome, "the window frees up gradually")
}

// However long the Workspace bucket takes to refill and however many sends wait behind this one,
// a Send cap Deferral asks again within the bound, jitter included, so a raised Send cap takes
// effect within minutes. A Provider limit Deferral keeps its own, longer ceiling.
func TestASendCapDeferralRetriesWithinTheBound(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	capped(t, env, fixtures.AcmeID, new(1))

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	res := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	require.Equal(t, 24*time.Hour, res.Wait)

	for _, backlog := range []int{0, 1, 10_000} {
		retry := res.Retry(backlog, time.Now())
		assert.True(t, retry.Wanted)
		assert.LessOrEqual(t, retry.After, sendCapBound, "backlog %d", backlog)
	}

	capped(t, env, fixtures.AcmeID, nil)
	limited(t, env, nil, new(1))
	uncapped := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Sent, uncapped.Outcome)
	byProvider := send(t, m, env, "bc:3")
	require.Equal(t, outboundmessages.Deferral, byProvider.Outcome)
	assert.Equal(t, deferralcause.ProviderLimit, byProvider.Cause)
	assert.Greater(t, byProvider.Retry(0, time.Now()).After, sendCapBound, "the Provider limit keeps its hour")
}

// A Staff member raising a spent Send cap speeds the Workspace up at once: the bucket refills at
// the new rate, so the next token comes in minutes instead of a day.
func TestARaisedSendCapRefillsAtTheNewRate(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	capped(t, env, fixtures.AcmeID, new(1))

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	spent := send(t, m, env, "bc:2")
	require.Equal(t, 24*time.Hour, spent.Wait)

	capped(t, env, fixtures.AcmeID, new(1000))
	res := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, 86400*time.Millisecond, res.Wait, "1000 per 24 hours refills one token every 86.4 seconds")

	c.Advance(res.Wait)
	retry := send(t, m, env, "bc:2")
	assert.Equal(t, outboundmessages.Sent, retry.Outcome)
}

// Transactional mail is never delayed by the Send cap, yet it spends from it: the bucket goes into
// debt and later marketing sends wait longer.
func TestTransactionalSendsIgnoreTheSendCapButSpendIt(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	capped(t, env, fixtures.AcmeID, new(2))
	ctx := t.Context()

	for i := range 3 {
		res, err := m.Send(ctx, acme(env), transactional(fmt.Sprintf("tx:%d", i), "buyer@example.com"))
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, res.Outcome, "Transactional is never deferred")
	}

	res := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, deferralcause.SendCap, res.Cause)
	assert.Equal(t, 24*time.Hour, res.Wait, "three sends against a cap of two leave half a day of debt before the next token")
}

// A raised Send cap keeps a Transactional debt the same number of messages (#1808): three sends
// against a cap of two leave one message of debt, and at 1000 a day the next Broadcast message
// waits for two tokens, 172.8 seconds, not for half a day at the new rate.
func TestARaisedSendCapKeepsATransactionalDebtInMessages(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	capped(t, env, fixtures.AcmeID, new(2))
	for i := range 3 {
		res, err := m.Send(t.Context(), acme(env), transactional(fmt.Sprintf("tx:%d", i), "buyer@example.com"))
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}
	before := send(t, m, env, "bc:1")
	require.Equal(t, 24*time.Hour, before.Wait)

	capped(t, env, fixtures.AcmeID, new(1000))
	res := send(t, m, env, "bc:1")

	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, deferralcause.SendCap, res.Cause)
	assert.Equal(t, 172800*time.Millisecond, res.Wait, "one message of debt and one to send, at 86.4 seconds each")
	c.Advance(res.Wait)
	after := send(t, m, env, "bc:1")
	assert.Equal(t, outboundmessages.Sent, after.Outcome)
}

// The Workspace bucket and the Integration's buckets are spent together or not at all: a send the
// Provider limit defers leaves the Send cap's token, and one the Send cap defers leaves the
// Provider limit's.
func TestWorkspaceAndIntegrationBucketsAreSpentTogetherOrNotAtAll(t *testing.T) {
	t.Run("deferred by the Provider limit", func(t *testing.T) {
		c := startClock()
		env := testhelper.Setup(t, testhelper.WithClock(c.Now))
		m := sendCapModule(env)
		capped(t, env, fixtures.AcmeID, new(2))
		limited(t, env, new(1), nil)

		first := send(t, m, env, "bc:1")
		require.Equal(t, outboundmessages.Sent, first.Outcome)
		for range 3 {
			res := send(t, m, env, "bc:2")
			require.Equal(t, outboundmessages.Deferral, res.Outcome)
			require.Equal(t, deferralcause.ProviderLimit, res.Cause)
		}

		c.Advance(time.Second)
		second := send(t, m, env, "bc:2")
		assert.Equal(t, outboundmessages.Sent, second.Outcome, "the denied attempts left the Send cap's second token")
		c.Advance(time.Second)
		third := send(t, m, env, "bc:3")
		assert.Equal(t, outboundmessages.Deferral, third.Outcome)
		assert.Equal(t, deferralcause.SendCap, third.Cause, "now the Send cap is spent")
	})

	t.Run("deferred by the Send cap", func(t *testing.T) {
		c := startClock()
		env := testhelper.Setup(t, testhelper.WithClock(c.Now))
		m := sendCapModule(env)
		capped(t, env, fixtures.AcmeID, new(1))
		limited(t, env, nil, new(2))

		first := send(t, m, env, "bc:1")
		require.Equal(t, outboundmessages.Sent, first.Outcome)
		for range 3 {
			res := send(t, m, env, "bc:2")
			require.Equal(t, outboundmessages.Deferral, res.Outcome)
			require.Equal(t, deferralcause.SendCap, res.Cause)
		}

		capped(t, env, fixtures.AcmeID, nil)
		second := send(t, m, env, "bc:2")
		assert.Equal(t, outboundmessages.Sent, second.Outcome, "the denied attempts left the Provider limit's second token")
		third := send(t, m, env, "bc:3")
		assert.Equal(t, outboundmessages.Deferral, third.Outcome)
		assert.Equal(t, deferralcause.ProviderLimit, third.Cause)
	})
}

// A Workspace without a Send cap spends nothing from a Workspace bucket: when a cap is set later,
// the bucket is full whatever was sent before.
func TestSendsWithoutASendCapSpendNothingFromIt(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)

	for i := range 3 {
		res := send(t, m, env, fmt.Sprintf("bc:free-%d", i))
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}

	capped(t, env, fixtures.AcmeID, new(3))
	for i := range 3 {
		res := send(t, m, env, fmt.Sprintf("bc:capped-%d", i))
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}
	over := send(t, m, env, "bc:over")
	assert.Equal(t, outboundmessages.Deferral, over.Outcome)
}

// The Test inbox is an Integration like any other: its sends count against the Send cap.
func TestTestInboxSendsCountAgainstTheSendCap(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := pinewoodInboxModule(t, env, outboundmessages.Config{SendCaps: true})
	capped(t, env, fixtures.PinewoodID, new(2))

	first := sendToReader(t, env, m, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	second := sendToReader(t, env, m, "bc:2")
	require.Equal(t, outboundmessages.Sent, second.Outcome)

	res := sendToReader(t, env, m, "bc:3")
	assert.Equal(t, outboundmessages.Deferral, res.Outcome, "the Test inbox's own 200 a day is far from spent")
	assert.Equal(t, deferralcause.SendCap, res.Cause)
}

// The Instance's own send path enforces the Send cap on an Instance that has Send caps.
func TestTheInstanceSendPathEnforcesTheSendCap(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*outboundmessages.Module](env)
	capped(t, env, fixtures.AcmeID, new(1))

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	res := send(t, m, env, "bc:2")
	assert.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, deferralcause.SendCap, res.Cause)
}

// A self-hosted Instance has no Send cap: a value stored on the Workspace (a restored dump, say)
// has no effect on sending.
func TestASelfHostedInstanceIgnoresAStoredSendCap(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	m := testhelper.Module[*outboundmessages.Module](env)
	capped(t, env, fixtures.AcmeID, new(1))

	for i := range 3 {
		res := send(t, m, env, fmt.Sprintf("bc:%d", i))
		assert.Equal(t, outboundmessages.Sent, res.Outcome)
	}
}
