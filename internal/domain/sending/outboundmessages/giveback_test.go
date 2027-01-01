package outboundmessages_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/dailylimit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// A message that certainly did not go out counts under no maximum per 24 hours (ADR 0406), observed as
// what a Broadcast's queue reads of the counts.

// countedUnder is how many messages the two maximums of a send count.
type countedUnder struct{ ProviderLimit, SendCap int }

// countedVia reads the counts a send of the Workspace ws through the Integration id is held to.
func countedVia(t *testing.T, env *testhelper.TestEnv, m *outboundmessages.Module, ch channels.Channel, ws, id int64) countedUnder {
	t.Helper()
	s := scoped.New(env.DB, ws)
	route, err := m.Route(t.Context(), s, ch, &id)
	require.NoError(t, err)
	workspace := env.Unscoped.Workspace.GetX(t.Context(), ws)
	queue, err := m.BroadcastQueue(t.Context(), s, outboundmessages.BroadcastQueueInput{Route: route, SendCap: m.SendCapOf(workspace)})
	require.NoError(t, err)
	under := lo.SliceToMap(queue.Ceilings, func(c dailylimit.Ceiling) (deferralcause.Cause, int) { return c.Cause, c.Sent.Counted(time.Now()) })
	return countedUnder{ProviderLimit: under[deferralcause.ProviderLimit], SendCap: under[deferralcause.SendCap]}
}

// relayRun sends the email of DomCap1Day2, a Workspace of one message a day through a Connection of two,
// through a provider the test scripts.
type relayRun struct {
	env      *testhelper.TestEnv
	provider *answeringSender
	m        *outboundmessages.Module
}

func newRelayRun(t *testing.T) *relayRun {
	t.Helper()
	env := testhelper.Setup(t)
	provider := &answeringSender{EmailSender: env.CustomerMail}
	return &relayRun{env: env, provider: provider, m: moduleHanding(env, provider, outboundmessages.Config{SendCaps: true})}
}

func (r *relayRun) scope() *scoped.Scoped { return scoped.New(r.env.DB, fixtures.DomCap1Day2ID) }

func (r *relayRun) request(t *testing.T, key string) outboundmessages.Request {
	t.Helper()
	return marketing(t, r.env, key, fixtures.ContactDomCap1Day2ID)
}

func (r *relayRun) counted(t *testing.T) countedUnder {
	t.Helper()
	return countedVia(t, r.env, r.m, channels.Email, fixtures.DomCap1Day2ID, fixtures.IntegrationDomCap1Day2ID)
}

func TestAMessageRefusedThreeTimesAndThenAcceptedCountsOnce(t *testing.T) {
	r := newRelayRun(t)
	r.provider.err = messaging.ErrBusy
	for range 3 {
		// test writes: the refused attempts are the operation under test.
		refused, err := r.m.Send(t.Context(), r.scope(), r.request(t, "bc:1"))
		require.NoError(t, err)
		require.Equal(t, deferralcause.SlowDown, refused.Cause, "the provider defers it, not a limit of ours")
	}
	r.provider.err = nil

	// test writes: the accepted attempt is the operation under test.
	accepted, err := r.m.Send(t.Context(), r.scope(), r.request(t, "bc:1"))

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, accepted.Outcome)
	counted := r.counted(t)
	assert.Equal(t, countedUnder{ProviderLimit: 1, SendCap: 1}, counted)
}

// What the provider answered decides what the message counts for, whatever the send comes to.
func TestWhatAnAnswerCountsFor(t *testing.T) {
	refused, taken := countedUnder{}, countedUnder{ProviderLimit: 1, SendCap: 1}
	tryAgain := errors.New("451 try again")
	for name, c := range map[string]struct {
		answer  error
		outcome outboundmessages.Outcome
		err     error // what the caller retries
		want    countedUnder
	}{
		"accepted":                      {nil, outboundmessages.Sent, nil, taken},
		"no answer":                     {ambiguous(), outboundmessages.Unconfirmed, nil, taken},
		"asked to slow down":            {messaging.ErrBusy, outboundmessages.Deferral, nil, refused},
		"the provider's quota is spent": {messaging.ErrQuotaExceeded, outboundmessages.Deferral, nil, refused},
		"no free call in the executor":  {messaging.ErrExecutorBusy, outboundmessages.Deferral, nil, refused},
		"the sending domain is refused": {messaging.ErrUnverifiedSendingDomain, outboundmessages.Held, nil, refused},
		"the message is refused":        {messaging.ErrMessageRefused, outboundmessages.Failed, nil, refused},
		"an error to retry":             {tryAgain, "", tryAgain, refused},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRelayRun(t)
			r.provider.err = c.answer

			// test writes: Send is the operation under test.
			res, err := r.m.Send(t.Context(), r.scope(), r.request(t, "bc:1"))

			require.ErrorIs(t, err, c.err)
			assert.Equal(t, c.outcome, res.Outcome)
			counted := r.counted(t)
			assert.Equal(t, c.want, counted)
		})
	}
}

// A send its source stops after the reservation and before the provider is called went nowhere.
func TestASendStoppedBeforeTheCallCountsForNothing(t *testing.T) {
	broken := errors.New("the source cannot be read")
	for name, c := range map[string]struct {
		stop *outboundmessages.Result
		err  error
	}{
		"held":      {stop: &outboundmessages.Result{Outcome: outboundmessages.Held, Hold: holdreason.HighBounces}},
		"cancelled": {stop: &outboundmessages.Result{Outcome: outboundmessages.Withdrawn}},
		"failed":    {err: broken},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRelayRun(t)
			req := r.request(t, "bc:1")
			req.BeforePendingOutcome = func(context.Context, *scoped.Scoped) (*outboundmessages.Result, error) { return c.stop, c.err }

			// test writes: Send is the operation under test.
			res, err := r.m.Send(t.Context(), r.scope(), req)

			require.ErrorIs(t, err, c.err)
			assert.Equal(t, lo.FromPtr(c.stop).Outcome, res.Outcome)
			assert.Empty(t, r.provider.asked)
			counted := r.counted(t)
			assert.Equal(t, countedUnder{}, counted)
		})
	}
}

// A provider counts each address of an email, and gets each back when it refuses the email.
func TestARefusedEmailWithCopiesGivesEveryAddressBack(t *testing.T) {
	for name, c := range map[string]struct {
		answer error
		want   countedUnder
	}{
		"accepted": {nil, countedUnder{ProviderLimit: 3, SendCap: 1}},
		"refused":  {messaging.ErrBusy, countedUnder{}},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRelayRun(t)
			r.provider.err = c.answer
			req := transactional("tx:copies", "a@example.com")
			req.Extras = outboundmessages.EmailExtras{Cc: []string{"books@example.com"}, Bcc: []string{"audit@example.com"}}

			// test writes: Send is the operation under test.
			_, err := r.m.Send(t.Context(), r.scope(), req)

			require.ErrorIs(t, err, c.answer)
			counted := r.counted(t)
			assert.Equal(t, c.want, counted)
		})
	}
}

// A refused call was a call: it stays spent under the rate per second.
func TestARefusedCallStaysSpentUnderTheRatePerSecond(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	var slots []time.Duration
	m := waits(env, &slots, func(context.Context) error { return nil })
	send := sendVia(fixtures.IntegrationAcmeLimitS1ID)
	env.CustomerMail.SetErr(messaging.ErrBusy)
	refused := send(t, m, env, "bc:1")
	require.Equal(t, deferralcause.SlowDown, refused.Cause)
	env.CustomerMail.SetErr(nil)

	next := send(t, m, env, "bc:2")

	assert.Equal(t, outboundmessages.Sent, next.Outcome)
	assert.Equal(t, []time.Duration{time.Second}, slots, "it waits for the token the refused call spent")
}

// A call that never left used no slot, so the next send does not wait for one.
func TestACallThatNeverLeftGivesItsSlotBack(t *testing.T) {
	for name, answer := range map[string]error{
		"no free call":     messaging.ErrExecutorBusy,
		"calls are paused": messaging.CallError(&providerexecutor.PausedError{Wait: time.Minute}),
	} {
		t.Run(name, func(t *testing.T) {
			c := startClock()
			env := testhelper.Setup(t, testhelper.WithClock(c.Now))
			var slots []time.Duration
			m := waits(env, &slots, nil)
			send := sendVia(fixtures.IntegrationAcmeLimitS1ID)
			env.CustomerMail.SetErr(answer)
			held := send(t, m, env, "bc:1")
			require.Equal(t, outboundmessages.Deferral, held.Outcome)
			env.CustomerMail.SetErr(nil)

			next := send(t, m, env, "bc:2")

			assert.Equal(t, outboundmessages.Sent, next.Outcome)
			assert.Empty(t, slots)
		})
	}
}

// isLimiter is the condition of a hook that touches only what the maximums per 24 hours count.
func isLimiter(_ context.Context, m ent.Mutation) bool {
	return m.Type() == ent.TypeConnectionLimiter || m.Type() == ent.TypeSendCapLimiter
}

// A give-back that fails leaves the send as it came out, and its message counted.
func TestAFailedGiveBackLeavesTheOutcome(t *testing.T) {
	r := newRelayRun(t)
	r.provider.err = messaging.ErrMessageRefused
	r.provider.during = func() { r.env.DB.Use(hook.If(hook.FixedError(errors.New("the limiter is down")), isLimiter)) }

	// test writes: Send is the operation under test.
	res, err := r.m.Send(t.Context(), r.scope(), r.request(t, "bc:1"))

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Failed, res.Outcome)
	row := byKeyIn(t, r.env, fixtures.DomCap1Day2ID, "bc:1")
	assert.Equal(t, deliverystate.Failed, row.DeliveryState)
	counted := r.counted(t)
	assert.Equal(t, countedUnder{ProviderLimit: 1, SendCap: 1}, counted)
}

// The Provider limit counts calls and the Send cap messages: of one message to three chats, each
// refused call comes back alone, and the message only when no chat took it or may have.
func TestAMessageToSeveralChatsCountsItsCallsAndItselfApart(t *testing.T) {
	const first, second, third = "95310", "95311", "95312"
	refused := &messaging.TelegramError{Code: http.StatusForbidden, Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_PROVIDER_REFUSED, Kind: integrationv1.FailureKind_FAILURE_KIND_DESTINATION}
	blocked := &messaging.TelegramError{Code: http.StatusForbidden, Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_BOT_BLOCKED, Kind: integrationv1.FailureKind_FAILURE_KIND_DESTINATION}
	noChat := &messaging.TelegramError{Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_INVALID_CHAT, Kind: integrationv1.FailureKind_FAILURE_KIND_DESTINATION}
	for name, c := range map[string]struct {
		answers map[string]error
		want    countedUnder
	}{
		"one is no chat":                   {map[string]error{first: noChat}, countedUnder{ProviderLimit: 2, SendCap: 1}},
		"one refuses":                      {map[string]error{second: refused}, countedUnder{ProviderLimit: 2, SendCap: 1}},
		"the first refuses":                {map[string]error{first: refused}, countedUnder{ProviderLimit: 2, SendCap: 1}},
		"two refuse, one does not answer":  {map[string]error{first: refused, second: ambiguous(), third: refused}, countedUnder{ProviderLimit: 1, SendCap: 1}},
		"one has blocked the bot":          {map[string]error{second: blocked}, countedUnder{ProviderLimit: 2, SendCap: 1}},
		"all have blocked the bot":         {map[string]error{first: blocked, second: blocked, third: blocked}, countedUnder{}},
		"all refuse":                       {map[string]error{first: refused, second: refused, third: refused}, countedUnder{}},
		"one refuses, the next slows down": {map[string]error{first: refused, second: messaging.ErrBusy}, countedUnder{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			m := telegramModule(env, &scriptedBot{answers: c.answers}, outboundmessages.Config{SendCaps: true})
			req := outboundmessages.Request{
				Ref: outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastDomCapChatsHelloID}, Key: "bc:chats",
				Contact: env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactDomCapChatsThreeID),
				Content: outboundmessages.TelegramContent{Text: "Hello"},
			}

			// test writes: Send is the operation under test.
			_, err := m.Send(t.Context(), scoped.New(env.DB, fixtures.DomCapChatsID), req)

			require.NoError(t, err)
			counted := countedVia(t, env, m, channels.Telegram, fixtures.DomCapChatsID, fixtures.IntegrationDomCapChatsBotID)
			assert.Equal(t, c.want, counted)
		})
	}
}

// A text is reserved inside its hand-over, and comes back as any other message does.
func TestARefusedTextIsGivenBack(t *testing.T) {
	env := testhelper.Setup(t)
	account := env.SMSSender(fixtures.IntegrationDomCap1SmsID, fixtures.IntegrationDomCap1SmsIngestKey)
	text := func() outboundmessages.Request {
		return textToIn(t, env, account, fixtures.ContactDomCap1TexterID, fixtures.BroadcastDomCap1SmsID, "sms:1")
	}
	env.SMS.RefuseNext(integrationv1.FailureKind_FAILURE_KIND_THROTTLED, 20429)
	refused := sendTextIn(t, env, fixtures.DomCap1ID, text())
	require.Equal(t, deferralcause.SlowDown, refused.Cause)

	accepted := sendTextIn(t, env, fixtures.DomCap1ID, text())

	assert.Equal(t, outboundmessages.Sent, accepted.Outcome, "the Send cap of one a day has room again")
}
