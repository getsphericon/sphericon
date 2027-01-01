package outboundmessages_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

// The Send cap (ADR 0067), observed at the Outbound send seam: the most messages a Workspace may
// send per rolling 24 hours, across its Integrations, on an Instance whose send path has Send caps.
// The clock stands still until the test moves it.

// limitBound is the longest a Deferral caused by the Send cap or the Provider limit sleeps before
// asking again (ADR 0067, ADR 0406), so a raised limit is noticed within it.
const limitBound = 10 * time.Minute

// untilBack is how long after now the messages sent at now come back: when all of their hour is a day
// old.
func untilBack(now time.Time) time.Duration {
	return now.Truncate(time.Hour).Add(25 * time.Hour).Sub(now)
}

// capped sets the Workspace's Send cap, as a Staff member would (nil clears it). It is for a test
// whose scenario changes the cap mid-way and checks that change; a cap the test starts from is the
// fixture Workspace it names.
func capped(t *testing.T, env *testhelper.TestEnv, workspaceID int64, perDay *int) {
	t.Helper()
	// test writes: the Send cap change is the operation under test of the callers: the sends must meet the new cap
	_, err := testhelper.Module[*suspension.Suspender](env).SetSendCap(t.Context(), workspaceID, suspension.SetSendCapInput{By: suspension.System, SendCap: perDay})
	require.NoError(t, err)
}

// sendCapModule is the send path of an Instance with Send caps, on the test's clock.
func sendCapModule(env *testhelper.TestEnv) *outboundmessages.Module {
	return configured(env, outboundmessages.Config{SendCaps: true})
}

func TestSpentSendCapIsADeferralWithTheWaitUntilTheMessagesComeBack(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	send := sendIn(fixtures.DomCap2ID, fixtures.ContactDomCap2ID)

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	second := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Sent, second.Outcome)

	res := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, deferralcause.SendCap, res.Cause)
	assert.Empty(t, res.SkippedReason, "a Deferral carries no hold reason")
	assert.Empty(t, res.Failure)
	assert.Equal(t, untilBack(c.Now()).Round(time.Second), res.Wait.Round(time.Second), "until all of the hour is a day old")
	assert.Zero(t, res.MessageID)
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []int64{first.MessageID, second.MessageID}, outboundIDs(sent), "the provider is not called")

	c.Advance(res.Wait)
	retry := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Sent, retry.Outcome, "the wait reported was enough")
}

// However long the messages take to come back and however many sends wait behind this one,
// a Send cap Deferral asks again within the bound, jitter included, so a raised Send cap takes
// effect within minutes.
func TestASendCapDeferralRetriesWithinTheBound(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	send := sendIn(fixtures.DomCap1ID, fixtures.ContactDomCap1ID)

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	res := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	require.Greater(t, res.Wait, 24*time.Hour)

	for _, backlog := range []int{0, 1, 10_000} {
		retry := res.Retry(backlog, time.Now())
		assert.True(t, retry.Wanted)
		assert.LessOrEqual(t, retry.After, limitBound, "backlog %d", backlog)
	}
}

// A Provider limit Deferral asks again within the same bound, so a maximum raised at the provider or by
// hand is noticed as soon: Acme has no Send cap, and its Integration is limited to 2 a day.
func TestAProviderLimitDeferralRetriesWithinTheBound(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	id := int64(fixtures.IntegrationAcmeLimitD2ID)
	send := sendVia(id)

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	second := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Sent, second.Outcome)
	byProvider := send(t, m, env, "bc:3")

	require.Equal(t, outboundmessages.Deferral, byProvider.Outcome)
	assert.Equal(t, deferralcause.ProviderLimit, byProvider.Cause)
	retry := byProvider.Retry(0, c.Now())
	assert.LessOrEqual(t, retry.After, limitBound)

	// The transition under test: the maximum is raised while the send waits.
	changeLimit(t, env, fixtures.AcmeID, id, nil, new(3))
	c.Advance(retry.After)
	raised := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Sent, raised.Outcome)
}

// A Staff member raising a spent Send cap lets the Workspace go on at once.
func TestARaisedSendCapLetsTheNextMessageGo(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	send := sendIn(fixtures.DomCap1ID, fixtures.ContactDomCap1ID)

	first := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	spent := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Deferral, spent.Outcome)

	// The transition under test: a Staff member raises the spent cap.
	capped(t, env, fixtures.DomCap1ID, new(2))
	res := send(t, m, env, "bc:2")
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	third := send(t, m, env, "bc:3")
	assert.Equal(t, outboundmessages.Deferral, third.Outcome, "the message sent before the raise still counts")
}

// Transactional mail is never delayed by the Send cap, yet it counts under it, also past it, and later
// marketing sends wait until it comes back.
func TestTransactionalSendsIgnoreTheSendCapButSpendIt(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	send := sendIn(fixtures.DomCap2ID, fixtures.ContactDomCap2ID)
	ctx := t.Context()

	for i := range 3 {
		res, err := m.Send(ctx, scoped.New(env.DB, fixtures.DomCap2ID), transactional(fmt.Sprintf("tx:%d", i), "buyer@example.com"))
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, res.Outcome, "Transactional is never deferred")
	}

	res := send(t, m, env, "bc:1")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, deferralcause.SendCap, res.Cause)
	assert.Greater(t, res.Wait, 24*time.Hour, "until the hour of the three comes back")
}

// A raised Send cap still counts the Transactional messages past the old one (#1808): three sends
// against a cap of two leave no room at three, and one place at four.
func TestARaisedSendCapStillCountsTheTransactionalSendsPastTheOldOne(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	send := sendIn(fixtures.DomCap2ID, fixtures.ContactDomCap2ID)
	for i := range 3 {
		res, err := m.Send(t.Context(), scoped.New(env.DB, fixtures.DomCap2ID), transactional(fmt.Sprintf("tx:%d", i), "buyer@example.com"))
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}

	// The transition under test: the cap is raised over what was sent past it.
	capped(t, env, fixtures.DomCap2ID, new(3))
	atThree := send(t, m, env, "bc:1")
	capped(t, env, fixtures.DomCap2ID, new(4))
	atFour := send(t, m, env, "bc:1")

	assert.Equal(t, outboundmessages.Deferral, atThree.Outcome)
	assert.Equal(t, deferralcause.SendCap, atThree.Cause)
	assert.Equal(t, outboundmessages.Sent, atFour.Outcome)
}

// A Broadcast leaves the last tenth of a maximum per 24 hours free (ADR 0406): under one of 10 it goes to 9,
// with the Transactional sends counted, an Automation send then has the tenth, and a Transactional one
// goes past the maximum.
func TestABroadcastLeavesTheDailyHeadroomToTheOtherSends(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	id := int64(fixtures.IntegrationAcmeLimitD10ID)
	send := sendVia(id)
	for i := range 8 {
		res, err := m.Send(t.Context(), acme(env), named(transactional(fmt.Sprintf("tx:%d", i), "buyer@example.com"), id))
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}

	ninth := send(t, m, env, "bc:1")
	tenth := send(t, m, env, "bc:2")
	automation, err := m.Send(t.Context(), acme(env), named(automated(t, env, "auto:1"), id))
	require.NoError(t, err)
	beyond, err := m.Send(t.Context(), acme(env), named(automated(t, env, "auto:2"), id))
	require.NoError(t, err)
	past, err := m.Send(t.Context(), acme(env), named(transactional("tx:past", "buyer@example.com"), id))
	require.NoError(t, err)

	assert.Equal(t, outboundmessages.Sent, ninth.Outcome)
	assert.Equal(t, outboundmessages.Deferral, tenth.Outcome, "the last of the ten is not a Broadcast's")
	assert.Equal(t, outboundmessages.Sent, automation.Outcome, "an Automation may use it")
	assert.Equal(t, outboundmessages.Deferral, beyond.Outcome, "and no more than it")
	assert.Equal(t, outboundmessages.Sent, past.Outcome, "a Transactional message is never delayed")
}

// The Send cap and the Provider limit are spent together or not at all: a send the Provider limit
// defers does not count under the Send cap, and one the Send cap defers not under the Provider limit.
func TestTheSendCapAndTheProviderLimitAreSpentTogetherOrNotAtAll(t *testing.T) {
	t.Run("deferred by the Provider limit", func(t *testing.T) {
		c := startClock()
		env := testhelper.Setup(t, testhelper.WithClock(c.Now))
		m := sendCapModule(env)
		send := sendIn(fixtures.DomCap2Sec1ID, fixtures.ContactDomCap2Sec1ID)
		capped(t, env, fixtures.DomCap2Sec1ID, new(3))

		first := send(t, m, env, "bc:1")
		require.Equal(t, outboundmessages.Sent, first.Outcome)
		// A Transactional message takes a token, so the next send is two short.
		tx, err := m.Send(t.Context(), scoped.New(env.DB, fixtures.DomCap2Sec1ID), transactional("tx:1", "a@example.com"))
		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, tx.Outcome)
		for range 3 {
			res := send(t, m, env, "bc:2")
			require.Equal(t, outboundmessages.Deferral, res.Outcome)
			require.Equal(t, deferralcause.ProviderLimit, res.Cause)
		}

		c.Advance(time.Second)
		second := send(t, m, env, "bc:2")
		assert.Equal(t, outboundmessages.Sent, second.Outcome, "the denied attempts left the Send cap's third message")
		c.Advance(time.Second)
		third := send(t, m, env, "bc:3")
		assert.Equal(t, outboundmessages.Deferral, third.Outcome)
		assert.Equal(t, deferralcause.SendCap, third.Cause, "now the Send cap is spent")
	})

	t.Run("deferred by the Send cap", func(t *testing.T) {
		c := startClock()
		env := testhelper.Setup(t, testhelper.WithClock(c.Now))
		m := sendCapModule(env)
		send := sendIn(fixtures.DomCap1Day2ID, fixtures.ContactDomCap1Day2ID)

		first := send(t, m, env, "bc:1")
		require.Equal(t, outboundmessages.Sent, first.Outcome)
		for range 3 {
			res := send(t, m, env, "bc:2")
			require.Equal(t, outboundmessages.Deferral, res.Outcome)
			require.Equal(t, deferralcause.SendCap, res.Cause)
		}

		// The transition under test: the spent cap is lifted.
		capped(t, env, fixtures.DomCap1Day2ID, nil)
		second := send(t, m, env, "bc:2")
		assert.Equal(t, outboundmessages.Sent, second.Outcome, "the denied attempts left the Provider limit's second message")
		third := send(t, m, env, "bc:3")
		assert.Equal(t, outboundmessages.Deferral, third.Outcome)
		assert.Equal(t, deferralcause.ProviderLimit, third.Cause)
	})
}

// A Workspace without a Send cap counts nothing under one: when a cap is set later, all of it is there
// whatever was sent before.
func TestSendsWithoutASendCapSpendNothingFromIt(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	send := sendIn(fixtures.DomNoCapID, fixtures.ContactDomNoCapID)

	for i := range 3 {
		res := send(t, m, env, fmt.Sprintf("bc:free-%d", i))
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}

	// The transition under test: a cap is set after sends that spent nothing from it.
	capped(t, env, fixtures.DomNoCapID, new(3))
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
	m := inboxModule(t, env, fixtures.DomInboxCapID, fixtures.IntegrationDomInboxCapID, outboundmessages.Config{SendCaps: true})
	sendToReader := func(t *testing.T, env *testhelper.TestEnv, m *outboundmessages.Module, key string) outboundmessages.Result {
		t.Helper()
		return sendToReaderIn(t, env, m, fixtures.DomInboxCapID, fixtures.ContactDomInboxCapID, key)
	}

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
	send := sendIn(fixtures.DomCap1ID, fixtures.ContactDomCap1ID)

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
	send := sendIn(fixtures.DomCap1ID, fixtures.ContactDomCap1ID)

	for i := range 3 {
		res := send(t, m, env, fmt.Sprintf("bc:%d", i))
		assert.Equal(t, outboundmessages.Sent, res.Outcome)
	}
}
