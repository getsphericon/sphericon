package outboundmessages_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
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
	return emailModule(env, senders{sender: sender}, messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), cfg, time.Now)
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
	assert.Equal(t, deliverystate.Unconfirmed, row.DeliveryState)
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
	assert.Equal(t, deliverystate.Pending, row.DeliveryState)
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
	assert.Equal(t, deliverystate.Unconfirmed, row.DeliveryState)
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

// scriptedBot is a Telegram bot that answers each chat as the test scripts: a chat it has no answer
// for takes the message. before runs inside the call of a chat.
type scriptedBot struct {
	messaging.TelegramBot

	answers map[string]error
	before  map[string]func()
	chats   []string
}

func (b *scriptedBot) SendMessage(_ context.Context, msg messaging.TelegramMessage) (messaging.TelegramSent, error) {
	b.chats = append(b.chats, msg.ChatID)
	if hook := b.before[msg.ChatID]; hook != nil {
		hook()
	}
	if err := b.answers[msg.ChatID]; err != nil {
		return messaging.TelegramSent{}, err
	}
	return messaging.TelegramSent{MessageID: 1}, nil
}

type scriptedBots struct{ bot messaging.TelegramBot }

func (b scriptedBots) TelegramBot(context.Context, *ent.Scoped, *ent.Integration) (messaging.TelegramBot, error) {
	return b.bot, nil
}

// toTiaThrough is the Telegram message to Tia, who has two chats on Lacuna's bot, sent through the
// scripted bot.
func toTiaThrough(t *testing.T, env *testhelper.TestEnv, bot *scriptedBot, key string) (outboundmessages.Result, error) {
	t.Helper()
	req := telegramToTia(t, env, env.LacunaTelegram(t), key)
	m := outboundmessages.New(
		outboundmessages.NewRouting(senders{sender: env.CustomerMail}, scriptedBots{bot: bot}, nil, testhelper.Module[*integrations.Module](env), testhelper.Module[*sendingdomains.Module](env), testhelper.Module[*integrations.Standing](env)),
		outboundmessages.NewLinks(messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](env), testhelper.Module[*integrations.StartLinks](env)),
		outboundmessages.NewClaims(env.Bus, testhelper.Module[*frequencycap.Module](env), testhelper.Module[*providerlimit.Module](env), outboundmessages.Config{}, time.Now),
		testhelper.Module[*outboundmessages.Recipients](env),
		outboundmessages.NewTestDelivery(nil, nil, nil, testhelper.Module[*users.Module](env), time.Now),
		testhelper.Module[*outboundmessages.WorkspacePolicy](env),
	)
	// test writes: Send is the operation under test: every caller asserts the outcome of the Telegram send
	return m.Send(t.Context(), env.DB.Scoped(fixtures.LacunaID), req)
}

func TestAMessageOneTargetAcceptedStaysSentWhateverTheOtherAnswered(t *testing.T) {
	env := testhelper.Setup(t)
	bot := &scriptedBot{answers: map[string]error{tiaOtherChat: ambiguous()}}

	res, err := toTiaThrough(t, env, bot, "tx:several:sent")

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	assert.Equal(t, []string{tiaChat, tiaOtherChat}, bot.chats)
	row := byKeyIn(t, env, fixtures.LacunaID, "tx:several:sent")
	assert.Equal(t, deliverystate.Sent, row.DeliveryState)
}

func TestAMessageNoTargetAcceptedAndOneUnansweredIsUnconfirmed(t *testing.T) {
	env := testhelper.Setup(t)
	bot := &scriptedBot{answers: map[string]error{
		tiaChat:      ambiguous(),
		tiaOtherChat: &messaging.TelegramError{Code: http.StatusForbidden, Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_PROVIDER_REFUSED},
	}}

	res, err := toTiaThrough(t, env, bot, "tx:several:unconfirmed")

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Unconfirmed, res.Outcome)
	row := byKeyIn(t, env, fixtures.LacunaID, "tx:several:unconfirmed")
	assert.Equal(t, deliverystate.Unconfirmed, row.DeliveryState)
}

// A target whose record fails after another one's answer never came must not release the claim:
// the message may have gone out, and a retry would send it again.
func TestAFailureRecordingATargetAfterAnUnansweredOneKeepsTheHandOverMark(t *testing.T) {
	env := testhelper.Setup(t)
	bot := &scriptedBot{
		answers: map[string]error{
			tiaChat:      ambiguous(),
			tiaOtherChat: &messaging.TelegramError{Code: http.StatusForbidden, Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_BOT_BLOCKED},
		},
		// A database refusing to free the place is what makes the opt-out's record fail.
		before: map[string]func(){tiaOtherChat: func() { env.RefuseFreeingFrequencyPlaces(t) }},
	}

	_, err := toTiaThrough(t, env, bot, "tx:several:kept")

	require.Error(t, err)
	row := byKeyIn(t, env, fixtures.LacunaID, "tx:several:kept")
	assert.Equal(t, deliverystate.Pending, row.DeliveryState)
	assert.NotNil(t, row.HandedOverAt, "a claim whose message may have gone out stays marked")
	assert.NotNil(t, row.LeaseEndsAt)
}

// The attempt that holds the claim writes its hand-over after another attempt read the lapsed,
// unmarked claim: the taker's update must lose to it, so the message is sent once.
func TestATakeoverThatReadAnUnmarkedClaimLosesToAHandOverWrittenMeanwhile(t *testing.T) {
	env, clock := setupAtStaleClaim(t)
	ctx := t.Context()
	const key = "transactional:fixture-stale-claim"
	clock.Advance(time.Hour)
	req := transactional(key, "lease.demo@codebasics.dev")
	req.Stopped = func(ctx context.Context, _ *ent.Scoped) (*time.Time, error) {
		// test writes: the slow holder's hand-over landing after the taker read the claim is the race under test
		env.Unscoped.OutboundMessage.Update().Where(outboundmessage.IdempotencyKey(key)).SetHandedOverAt(clock.Now()).ExecX(ctx)
		return nil, nil
	}

	_, err := newModule(env).Send(ctx, acme(env), req)

	require.ErrorIs(t, err, outboundmessages.ErrInProgress)
	assert.Empty(t, env.CustomerMail.Messages(), "the claim was handed over: the taker sends nothing")
	row := byKey(t, env, key)
	assert.Equal(t, deliverystate.Pending, row.DeliveryState)
	assert.Equal(t, 1, row.Attempt)
}

// The Provider limit's usage of a Connection counts an Unconfirmed message, which records the
// Integration at the hand-over, whether the answer never came or the lease ran out.
func TestAnUnconfirmedMessageCountsAgainstTheProviderLimitUsage(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.IntegrationAcmeLimitD2ID)
	provider := &answeringSender{EmailSender: env.CustomerMail, err: ambiguous()}
	m := moduleHanding(env, provider, outboundmessages.Config{})
	connectionID := connectionOf(t, env, fixtures.AcmeID, id).ID
	usage := func() int {
		got, err := testhelper.Module[*providerlimit.Module](env).Usage(ctx, acme(env))
		require.NoError(t, err)
		return got[connectionID]
	}

	res, err := m.Send(ctx, acme(env), named(marketing(t, env, "bc:usage:ambiguous", fixtures.ContactAliceID), id))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Unconfirmed, res.Outcome)
	assert.Equal(t, 1, usage(), "an unanswered answer counts")

	provider.err = nil
	lapsed := named(marketing(t, env, "bc:usage:lapsed", fixtures.ContactAliceID), id)
	provider.during = func() {
		// test writes: the first attempt's lease lapsing while it calls the provider is the case under test
		env.Unscoped.OutboundMessage.Update().Where(outboundmessage.IdempotencyKey("bc:usage:lapsed")).
			SetLeaseEndsAt(time.Now().Add(-time.Hour)).ExecX(ctx)
		_, takeErr := m.Send(ctx, acme(env), lapsed)
		require.NoError(t, takeErr)
	}
	_, err = m.Send(ctx, acme(env), lapsed)
	require.ErrorIs(t, err, outboundmessages.ErrInProgress)
	assert.Equal(t, 2, usage(), "a lapsed marked claim counts too")
}
