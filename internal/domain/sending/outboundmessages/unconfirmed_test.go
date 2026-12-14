package outboundmessages_test

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/deferralcause"
	"github.com/getsphericon/sphericon/internal/kernel/emailaddress"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A send handed to its provider is never resent (ADR 0245): the attempt records that it hands the
// message over right before the provider call, and an answer that never came, or a lease that ran
// out on a marked claim, ends the message Unconfirmed.

// answeringSender is the provider the test scripts: it counts its calls, takes each message into the
// test's mail sink, and answers with err when set.
type answeringSender struct {
	messaging.EmailSender

	calls atomic.Int32
	err   error
	// during runs inside the first call, while the attempt is between the hand-over and the answer.
	during func()
}

func (s *answeringSender) DefaultFrom() (address emailaddress.Address, name string) {
	return "hello@codebasics.dev", "CodeBasics"
}

var _ messaging.DefaultFromer = (*answeringSender)(nil)

func (s *answeringSender) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	s.calls.Add(1)
	if hook := s.during; hook != nil {
		s.during = nil
		hook()
	}
	if s.err != nil {
		return messaging.Receipt{}, s.err
	}
	return s.EmailSender.Send(ctx, msg)
}

// moduleHanding is the Outbound send module sending through sender, with cfg.
func moduleHanding(env *testhelper.TestEnv, sender messaging.EmailSender, cfg outboundmessages.Config) *outboundmessages.Module {
	return outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), senders{sender: sender},
		messagetoken.New("test-secret", "http://local", time.Now), testhelper.Module[outboundmessages.Modules](env),
		outboundmessages.Deps{}, cfg, time.Now)
}

func ambiguous() error { return fmt.Errorf("%w: read tcp: i/o timeout", messaging.ErrAmbiguous) }

func TestAnAmbiguousAnswerEndsTheMessageUnconfirmedAndItIsNeverResent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	provider := &answeringSender{EmailSender: env.CustomerMail, err: ambiguous()}
	m := moduleHanding(env, provider, outboundmessages.Config{})

	res, err := m.Send(ctx, acme(env), transactional("tx:unconfirmed", "a@example.com"))

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Unconfirmed, res.Outcome)
	row := byKey(t, env, "tx:unconfirmed")
	assert.Equal(t, outboundmessage.DeliveryStateUnconfirmed, row.DeliveryState)
	assert.Equal(t, outboundmessages.DeliveryUnconfirmed, outboundmessages.DeliveryStateOf(row))
	assert.NotNil(t, row.SentAt, "the caps count the message by when it was handed over")

	provider.err = nil
	again, err := m.Send(ctx, acme(env), transactional("tx:unconfirmed", "a@example.com"))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Unconfirmed, again.Outcome)
	assert.True(t, again.Replayed)
	assert.EqualValues(t, 1, provider.calls.Load(), "one provider call, however often the send is retried")
	assert.Empty(t, env.CustomerMail.Messages())
}

func TestADefiniteRefusalClearsTheHandOverMarkWithTheRelease(t *testing.T) {
	env := testhelper.Setup(t)
	provider := &answeringSender{EmailSender: env.CustomerMail, err: errors.New("smtp unavailable")}
	m := moduleHanding(env, provider, outboundmessages.Config{})

	_, err := m.Send(t.Context(), acme(env), transactional("tx:refused", "a@example.com"))

	require.Error(t, err)
	row := byKey(t, env, "tx:refused")
	assert.Equal(t, outboundmessage.DeliveryStatePending, row.DeliveryState)
	assert.Nil(t, row.HandedOverAt, "the claim may be retried: nothing was handed over")
	assert.Nil(t, row.LeaseEndsAt)

	provider.err = nil
	res, err := m.Send(t.Context(), acme(env), transactional("tx:refused", "a@example.com"))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
}

// The attempt that outlives its lease while it calls the provider leaves a marked claim: the
// takeover records Unconfirmed and makes no provider call of its own.
func TestATakeoverOfALapsedClaimWithTheHandOverMarkRecordsUnconfirmedAndMakesNoCall(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	provider := &answeringSender{EmailSender: env.CustomerMail}
	m := moduleHanding(env, provider, outboundmessages.Config{})
	var taken outboundmessages.Result
	var takenErr error
	var callsInTakeover int32
	provider.during = func() {
		// test writes: the first attempt's lease lapsing while it calls the provider is the case under test
		env.Unscoped.OutboundMessage.Update().Where(outboundmessage.IdempotencyKey("tx:marked")).
			SetLeaseEndsAt(time.Now().Add(-time.Hour)).ExecX(ctx)
		before := provider.calls.Load()
		taken, takenErr = m.Send(ctx, acme(env), transactional("tx:marked", "a@example.com"))
		callsInTakeover = provider.calls.Load() - before
	}

	_, err := m.Send(ctx, acme(env), transactional("tx:marked", "a@example.com"))

	require.ErrorIs(t, err, outboundmessages.ErrInProgress, "the first attempt lost its claim")
	require.NoError(t, takenErr)
	assert.Equal(t, outboundmessages.Unconfirmed, taken.Outcome)
	assert.Zero(t, callsInTakeover, "the takeover sent nothing")
	row := byKey(t, env, "tx:marked")
	assert.Equal(t, outboundmessage.DeliveryStateUnconfirmed, row.DeliveryState)
}

// A claim that lapsed before the hand-over (the worker died before the provider call) has no mark
// and is taken over and sent.
func TestATakeoverOfALapsedClaimWithoutTheMarkSends(t *testing.T) {
	env, clock := setupAtStaleClaim(t)
	const key = "transactional:fixture-stale-claim"
	clock.Advance(time.Hour)
	lapsed := byKey(t, env, key)
	require.Nil(t, lapsed.HandedOverAt)

	res, err := newModule(env).Send(t.Context(), acme(env), transactional(key, "lease.demo@codebasics.dev"))

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
}

// Unconfirmed counts as sent against every cap, so an unanswered message never makes room.
func TestAnUnconfirmedMessageCountsAgainstTheSendCap(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	provider := &answeringSender{EmailSender: env.CustomerMail, err: ambiguous()}
	m := moduleHanding(env, provider, outboundmessages.Config{SendCaps: true})
	send := sendIn(fixtures.DomCap2ID, fixtures.ContactDomCap2ID)

	first := send(t, m, env, "bc:1")
	second := send(t, m, env, "bc:2")
	require.Equal(t, outboundmessages.Unconfirmed, first.Outcome)
	require.Equal(t, outboundmessages.Unconfirmed, second.Outcome)
	res := send(t, m, env, "bc:3")

	assert.Equal(t, outboundmessages.Deferral, res.Outcome, "2 per 24 hours, both spent on unanswered sends")
	assert.Equal(t, deferralcause.SendCap, res.Cause)
	assert.EqualValues(t, 2, provider.calls.Load())
}

func TestAnUnconfirmedMessageCountsAgainstTheFrequencyCap(t *testing.T) {
	env := testhelper.Setup(t)
	provider := &answeringSender{EmailSender: env.CustomerMail, err: ambiguous()}
	m := moduleHanding(env, provider, outboundmessages.Config{})
	s := capEmail1

	first, err := m.Send(t.Context(), s.scope(env), s.marketing(t, env, "fc:1"))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Unconfirmed, first.Outcome)
	res, err := m.Send(t.Context(), s.scope(env), s.marketing(t, env, "fc:2"))
	require.NoError(t, err)

	assert.Equal(t, outboundmessages.Skipped, res.Outcome)
	assert.Equal(t, skipreason.FrequencyCap, res.SkippedReason)
}
