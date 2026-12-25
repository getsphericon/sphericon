package outboundmessages_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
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

func TestExecutorCapacityDefersUntilTheNextQueueInterval(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	env.CustomerMail.SetErr(messaging.ErrExecutorBusy)
	res := send(t, m, env, "bc:capacity")
	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.Equal(t, time.Second, res.Wait)
	assert.Less(t, res.Retry(500, time.Now()).After, 2*time.Second, "the sends ahead are not waited for")
	env.CustomerMail.SetErr(nil)
	sent := send(t, m, env, "bc:capacity")
	require.Equal(t, outboundmessages.Sent, sent.Outcome)
	assert.Equal(t, []int64{sent.MessageID}, outboundIDs(env.CustomerMail.Messages()))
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
