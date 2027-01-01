package outboundmessages_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// A provider reply meaning "sending too fast" or "daily quota exceeded" is a
// Deferral with a backoff (ADR 0023), observed at the Outbound send seam with a
// fake provider.

func TestProviderTooFastIsADeferralThenSentExactlyOnce(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)

	env.CustomerMail.SetErr(messaging.ErrBusy)
	res := send(t, m, env, "bc:fast")
	assert.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, outboundmessages.DeferralBackoff, res.Wait)
	assert.Empty(t, res.SkippedReason)
	assert.Empty(t, res.Failure)

	claims, err := acme(env).OutboundMessage().Query().Where(outboundmessage.IdempotencyKey("bc:fast")).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, claims, "no claim is left behind: nothing failed, no attempt is spent")

	env.CustomerMail.SetErr(nil)
	retry := send(t, m, env, "bc:fast")
	assert.Equal(t, outboundmessages.Sent, retry.Outcome)
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []int64{retry.MessageID}, outboundIDs(sent), "the logical send reached the provider once")

	again := send(t, m, env, "bc:fast")
	assert.Equal(t, outboundmessages.Sent, again.Outcome)
	assert.True(t, again.Replayed)
	sent = env.CustomerMail.Messages()
	assert.Equal(t, []int64{retry.MessageID}, outboundIDs(sent), "idempotency still holds after deferral and retry")
}

// A send that found no place among the calls made at once is put off for a part of a second, whatever is
// ahead of it: a place frees each time a call ends.
func TestExecutorCapacityDefersForLessThanASecond(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	env.CustomerMail.SetErr(messaging.ErrExecutorBusy)
	res := send(t, m, env, "bc:capacity")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.True(t, res.NoPlace)
	retry := res.Retry(500, time.Now())
	assert.Less(t, retry.After, time.Second, "neither a whole second nor the sends ahead are waited for")
	env.CustomerMail.SetErr(nil)
	sent := send(t, m, env, "bc:capacity")
	require.Equal(t, outboundmessages.Sent, sent.Outcome)
	assert.Equal(t, []int64{sent.MessageID}, outboundIDs(env.CustomerMail.Messages()))
}

// The pause of a provider that does not answer ends for every send at once.
func TestAProviderThatDoesNotAnswerIsADeferralOfItsOwnCause(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	env.CustomerMail.SetErr(messaging.CallError(&providerexecutor.PausedError{Wait: 4 * time.Minute}))

	res := send(t, m, env, "bc:silent")

	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, deferralcause.NotAnswering, res.Cause)
	assert.Equal(t, 4*time.Minute, res.Wait)
	assert.Less(t, res.Retry(500, time.Now()).After, 5*time.Minute, "the sends ahead are not waited for")
}

// A Telegram message the Bot API never saw waits or is held as on any other Channel, and fails nobody.
func TestATelegramMessageThatNeverReachedTheBotAPIIsNotAFailure(t *testing.T) {
	for name, c := range map[string]struct {
		answer  error
		outcome outboundmessages.Outcome
		cause   deferralcause.Cause
		hold    holdreason.Reason
	}{
		"no connection":           {answer: messaging.ErrNotAnswering, outcome: outboundmessages.Deferral, cause: deferralcause.NotAnswering},
		"the account is unusable": {answer: messaging.ErrSenderConfiguration, outcome: outboundmessages.Held, hold: holdreason.ProviderRefused},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bot := &scriptedBot{answers: map[string]error{"95310": c.answer}}
			m := telegramModule(env, bot, outboundmessages.Config{})
			req := outboundmessages.Request{
				Ref: outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastDomCapChatsHelloID}, Key: "bc:unreached",
				Contact: env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactDomCapChatsThreeID),
				Content: outboundmessages.TelegramContent{Text: "Hello"},
			}

			// test writes: Send is the operation under test.
			res, err := m.Send(t.Context(), scoped.New(env.DB, fixtures.DomCapChatsID), req)

			require.NoError(t, err)
			assert.Equal(t, c.outcome, res.Outcome)
			assert.Equal(t, c.cause, res.Cause)
			assert.Equal(t, c.hold, res.Hold)
			assert.Equal(t, []string{"95310"}, bot.chats, "the other chats are not called")
		})
	}
}

func TestProviderDailyQuotaIsADeferralWithALongerBackoff(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)

	env.CustomerMail.SetErr(messaging.ErrQuotaExceeded)
	res := send(t, m, env, "bc:quota")
	assert.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, outboundmessages.QuotaBackoff, res.Wait)
	assert.Greater(t, outboundmessages.QuotaBackoff, outboundmessages.DeferralBackoff)
}

func TestWrappedBusyReplyIsStillADeferral(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)

	env.CustomerMail.SetErr(errors.Join(errors.New("ses: send"), messaging.ErrBusy))
	res := send(t, m, env, "bc:wrapped")
	assert.Equal(t, outboundmessages.Deferral, res.Outcome)
}

// Transactional mail never returns a Deferral (ADR 0023): a provider "too fast" reply is
// a retryable error and the claim is released, so the caller's retry starts clean.
func TestTransactionalBusyReplyIsARetryableErrorNotADeferral(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	ctx := t.Context()

	env.CustomerMail.SetErr(messaging.ErrBusy)
	res, err := m.Send(ctx, acme(env), transactional("tx:fast", "a@example.com"))
	require.ErrorIs(t, err, messaging.ErrBusy)
	assert.NotEqual(t, outboundmessages.Deferral, res.Outcome)

	env.CustomerMail.SetErr(nil)
	retry, err := m.Send(ctx, acme(env), transactional("tx:fast", "a@example.com"))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, retry.Outcome)
	sent := env.CustomerMail.Messages()
	assert.Equal(t, []int64{retry.MessageID}, outboundIDs(sent))
}

func TestGenuineProviderFailureStillFailsTheMessage(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := configured(env, outboundmessages.Config{Lease: time.Nanosecond})
	ctx := t.Context()

	env.CustomerMail.SetErr(errors.New("554 mailbox does not exist"))
	_, err := m.Send(ctx, acme(env), marketing(t, env, "bc:perm", fixtures.ContactAliceID))
	require.ErrorContains(t, err, "mailbox does not exist", "a real failure is still an error, not a Deferral")

	c.Advance(time.Millisecond)
	_, err = m.MarkFailed(ctx, acme(env), "bc:perm", err)
	require.NoError(t, err)
	failed := byKey(t, env, "bc:perm")
	assert.Equal(t, deliverystate.Failed, failed.DeliveryState)
}

// A send whose context ends while it waits for a place in its worker (a shutdown) reached no
// provider: its claim is dropped, so the same Request sends it.
func TestASendCancelledWhileItWaitsForAPlaceCanBeSentAgain(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.DuringCustomerSend(func() { cancel() }))
	m := newModule(env)
	env.CustomerMail.SetErr(messaging.ErrExecutorBusy)
	// test writes: the send cancelled is the operation under test.
	_, err := m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), marketing(t, env, "bc:shutdown", fixtures.ContactAliceID))
	require.NoError(t, err)
	env.CustomerMail.SetErr(nil)

	again := send(t, m, env, "bc:shutdown")

	assert.Equal(t, outboundmessages.Sent, again.Outcome)
	assert.Equal(t, []int64{again.MessageID}, outboundIDs(env.CustomerMail.Messages()))
}

// A Transactional send never defers: cancelled the same way, it hands its claim back for the retry.
func TestATransactionalSendCancelledWhileItWaitsForAPlaceCanBeSentAgain(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.DuringCustomerSend(func() { cancel() }))
	m := newModule(env)
	env.CustomerMail.SetErr(messaging.ErrExecutorBusy)
	// test writes: the send cancelled is the operation under test.
	_, err := m.Send(ctx, scoped.New(env.DB, fixtures.AcmeID), transactional("tx:shutdown", "buyer@example.com"))
	require.ErrorIs(t, err, messaging.ErrExecutorBusy)
	env.CustomerMail.SetErr(nil)

	// test writes: the retry is the operation under test.
	again, err := m.Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), transactional("tx:shutdown", "buyer@example.com"))

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, again.Outcome)
}
