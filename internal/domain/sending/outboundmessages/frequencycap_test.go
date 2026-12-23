package outboundmessages_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// The Frequency cap (ADR 0137, ADR 0178) at the Outbound send seam: a target over its Destination's
// cap is dropped from the message, and a send none of whose targets has a place is Skipped with
// frequency_cap. Every Workspace caps SMS at three a day (fixtures/frequency_caps.yml).

// textTexter sends n marketing texts to ContactDomTexter's number, each under its own key, and requires
// each Sent: the number's count then holds n places.
func textTexter(t *testing.T, env *testhelper.TestEnv, account testhelper.TwilioAccount, n int) {
	t.Helper()
	for i := range n {
		res := sendText(t, env, textTo(t, env, account, fmt.Sprintf("cap:seed:%d", i)))
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}
}

func TestAMarketingTextToANumberWithThreeTextsInADayIsSkippedForTheFrequencyCap(t *testing.T) {
	env := testhelper.Setup(t)
	account := connectConfirmedTexter(t, env)
	textTexter(t, env, account, 3)

	res := sendText(t, env, textTo(t, env, account, "cap:fourth"))

	assert.Equal(t, outboundmessages.Skipped, res.Outcome)
	assert.Equal(t, skipreason.FrequencyCap, res.SkippedReason)
	msg := byKeyIn(t, env, fixtures.DmTexterID, "cap:fourth")
	assert.Equal(t, skipreason.FrequencyCap, lo.FromPtr(msg.SkippedReason), "the Skipped is recorded under the key")
	seeds := []string{
		lo.FromPtr(byKeyIn(t, env, fixtures.DmTexterID, "cap:seed:0").ProviderMessageID),
		lo.FromPtr(byKeyIn(t, env, fixtures.DmTexterID, "cap:seed:1").ProviderMessageID),
		lo.FromPtr(byKeyIn(t, env, fixtures.DmTexterID, "cap:seed:2").ProviderMessageID),
	}
	texts := env.Twilio.Messages()
	assert.Equal(t, seeds, textSIDs(texts), "the fourth text is not sent")
	n := counted(t, env, fixtures.DmTexterID, channels.SMS, fixtures.ContactDomTexterPhone)
	assert.Equal(t, 3, n, "a Skipped send takes no place")
}

// A Skipped over the cap is recorded under the Request's key: the same Request replays it.
func TestASendSkippedForTheFrequencyCapReplaysItsOutcome(t *testing.T) {
	env := testhelper.Setup(t)
	account := connectConfirmedTexter(t, env)
	textTexter(t, env, account, 3)
	first := sendText(t, env, textTo(t, env, account, "cap:replay"))

	again := sendText(t, env, textTo(t, env, account, "cap:replay"))

	assert.Equal(t, outboundmessages.Skipped, again.Outcome)
	assert.Equal(t, skipreason.FrequencyCap, again.SkippedReason)
	assert.True(t, again.Replayed)
	assert.Equal(t, first.MessageID, again.MessageID)
}

// DomTelegram caps Telegram at one message a day, and Tia's first chat has taken today's place: the
// message goes to the other chat alone.
func TestATelegramMessageGoesOnlyToTheBindingsUnderTheirCap(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.DomTelegram(t)
	tia := func(key string) outboundmessages.Request {
		return telegramToIn(t, env, bot, fixtures.ContactDomTelegramTiaID, fixtures.BroadcastDomTelegramHelloID, key)
	}

	res := sendTextIn(t, env, fixtures.DomTelegramID, tia("cap:telegram"))

	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	chats := lo.Map(env.Telegram.RequestsOf(telegramtest.SendMessage), func(r telegramtest.Request, _ int) string { return r.String("chat_id") })
	assert.Equal(t, []string{tiaOtherChat}, chats, "the message went to the chat under its cap only")
	dropped := counted(t, env, fixtures.DomTelegramID, channels.Telegram, tiaChat)
	other := counted(t, env, fixtures.DomTelegramID, channels.Telegram, tiaOtherChat)
	assert.Equal(t, 1, dropped, "the dropped chat's count does not grow")
	assert.Equal(t, 1, other)
}

// Two Broadcast texts to one number at its last place, queued behind its lock: the first takes the
// place, the second reads it taken and is Skipped.
func TestTwoTextsAtANumbersLastPlaceTakeItOnce(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	account := connectConfirmedTexter(t, env)
	textTexter(t, env, account, 2)
	key := postgres.DestinationKey(frequencycap.LockKind, fixtures.DmTexterID, string(channels.SMS), fixtures.ContactDomTexterPhone)
	var first, second outboundmessages.Result
	writer := func(name string, res *outboundmessages.Result) testhelper.Writer {
		return testhelper.Writer{Name: name, Run: func() error {
			var err error
			*res, err = testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), dmTexter(env), textTo(t, env, account, "cap:race:"+name))
			return err
		}}
	}

	errs := env.QueueBehindKey(t, key, writer("first", &first), writer("second", &second))

	require.NoError(t, errs["first"])
	require.NoError(t, errs["second"])
	assert.Equal(t, outboundmessages.Sent, first.Outcome)
	assert.Equal(t, outboundmessages.Skipped, second.Outcome)
	assert.Equal(t, skipreason.FrequencyCap, second.SkippedReason)
	n := counted(t, env, fixtures.DmTexterID, channels.SMS, fixtures.ContactDomTexterPhone)
	assert.Equal(t, 3, n)
}

// A Test send is no Outbound message: a number at its cap still gets it, and its count does not grow.
func TestATestSendToANumberAtItsCapGoesOut(t *testing.T) {
	env := testhelper.Setup(t)
	account := connectConfirmedTexter(t, env)
	textTexter(t, env, account, 3)
	b := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDmTexterSmsID)

	err := testhelper.Module[*outboundmessages.Module](env).SendSMSBroadcastTest(t.Context(), dmTexter(env), outboundmessages.BroadcastTest{Content: outboundmessages.SMSContent{Text: lo.FromPtr(b.Text), NoLinkTracking: !b.LinkTracking}, IntegrationID: b.IntegrationID}, outboundmessages.SMSTestAddress{Phone: fixtures.ContactDomTexterPhone})

	require.NoError(t, err)
	texted := lo.Map(env.Twilio.Messages(), func(m twiliotest.Message, _ int) string { return m.To })
	assert.Equal(t, []string{fixtures.ContactDomTexterPhone, fixtures.ContactDomTexterPhone, fixtures.ContactDomTexterPhone, fixtures.ContactDomTexterPhone}, texted)
	n := counted(t, env, fixtures.DmTexterID, channels.SMS, fixtures.ContactDomTexterPhone)
	assert.Equal(t, 3, n)
}

// stopTia opts Tia's chat out of everything between a failed send and its retry.
func stopTia(t *testing.T, env *testhelper.TestEnv, chat string) {
	t.Helper()
	// test writes: the opt-out between the failed send and its retry is the subject: the retry is Skipped only because the chat the claim counted has left.
	_, err := testhelper.Module[*unsubscribes.Module](env).Add(t.Context(), env.DB.Scoped(fixtures.DomTelegramID), unsubscribes.OptOut{
		Channel: channels.Telegram, Destination: chat, Source: sendingsource.Everything(),
		ContactID: fixtures.ContactDomTelegramTiaID, Via: unsubscribevia.Block, At: consentorder.At(time.Now()),
	})
	require.NoError(t, err)
}

// capScenario is a fixture Workspace that caps email at a few a day: its sendable email stack, the
// Contact the cap counts and the Automation whose email goes out under it.
type capScenario struct {
	ws, reader, automation, run int64
	readerEmail                 string
}

// capEmail1 caps email at one a day, capEmail3 at three.
var (
	capEmail1 = capScenario{
		ws: fixtures.CapEmail1ID, reader: fixtures.ContactCapEmail1ReaderID, readerEmail: fixtures.ContactCapEmail1ReaderEmail,
		automation: fixtures.AutomationCapEmail1WelcomeID, run: fixtures.AutomationCapEmail1WelcomeRunID,
	}
	capEmail3 = capScenario{
		ws: fixtures.CapEmail3ID, reader: fixtures.ContactCapEmail3ReaderID, readerEmail: fixtures.ContactCapEmail3ReaderEmail,
		automation: fixtures.AutomationCapEmail3WelcomeID, run: fixtures.AutomationCapEmail3WelcomeRunID,
	}
)

func (s capScenario) scope(env *testhelper.TestEnv) *ent.Scoped { return env.DB.Scoped(s.ws) }

// marketing is the Broadcast email of key to the Workspace's reader.
func (s capScenario) marketing(t *testing.T, env *testhelper.TestEnv, key string) outboundmessages.Request {
	t.Helper()
	return marketing(t, env, key, s.reader)
}

// send sends the Broadcast email of key to the reader through m and requires no error.
func (s capScenario) send(t *testing.T, m *outboundmessages.Module, env *testhelper.TestEnv, key string) outboundmessages.Result {
	t.Helper()
	// test writes: Send is the operation under test: every caller asserts what each send does to the cap across clocks
	res, err := m.Send(t.Context(), s.scope(env), s.marketing(t, env, key))
	require.NoError(t, err)
	return res
}

// counted is the places the reader's address holds.
func (s capScenario) counted(t *testing.T, env *testhelper.TestEnv) int {
	t.Helper()
	return counted(t, env, s.ws, channels.Email, s.readerEmail)
}

// CapEmail1 caps email at one a day, and its Capped reader's address holds that place already. A
// Transactional email still goes and takes no place; another Broadcast message is Skipped.
func TestATransactionalEmailIsNeitherCountedNorCapped(t *testing.T) {
	env := testhelper.Setup(t)
	s := capEmail1
	m := testhelper.Module[*outboundmessages.Module](env)

	// test writes: the Transactional send is the operation under test: it goes out at the cap and takes no place
	receipt, err := m.Send(t.Context(), s.scope(env), transactional("cap:email:receipt", fixtures.ContactCapEmail1CappedEmail))
	require.NoError(t, err)
	// test writes: the Broadcast send is the operation under test: the cap skips it
	next, err := m.Send(t.Context(), s.scope(env), marketing(t, env, "cap:email:2", fixtures.ContactCapEmail1CappedID))
	require.NoError(t, err)

	assert.Equal(t, outboundmessages.Sent, receipt.Outcome)
	assert.Equal(t, outboundmessages.Skipped, next.Outcome)
	assert.Equal(t, skipreason.FrequencyCap, next.SkippedReason)
	n := counted(t, env, s.ws, channels.Email, fixtures.ContactCapEmail1CappedEmail)
	assert.Equal(t, 1, n)
}

// The reader of CapProbe got three emails an hour apart, counted 3, 2 and 1 hours before the fixtures'
// moment, under a cap of two a day: the count holds three places, and a place frees when the second
// oldest is a day old. The probe reads it at any moment and writes nothing.
func TestTheProbeReadsTheCountAndTheReleaseMomentOfADestination(t *testing.T) {
	env := testhelper.Setup(t)
	const reader = "reader@capprobe.test"
	scope := env.DB.Scoped(fixtures.CapProbeID)
	// The fixtures store their moments to the second.
	start := env.FixturesNow().Truncate(time.Second).Add(-3 * time.Hour)
	probe := func(at time.Time) frequencycap.Standing {
		sts, err := testhelper.Module[*frequencycap.Module](env).Probe(t.Context(), scope,
			frequencycap.ProbeInput{Channel: channels.Email, Destinations: []string{reader}, At: at})
		require.NoError(t, err)
		return sts[reader]
	}

	now := probe(start.Add(3 * time.Hour))
	released := probe(start.Add(25 * time.Hour))
	before := probe(start.Add(-time.Minute))

	assert.Equal(t, 3, now.Count)
	assert.True(t, now.Over())
	assert.WithinDuration(t, start.Add(25*time.Hour), now.Release, time.Millisecond, "the second oldest leaves the period")
	assert.Equal(t, 1, released.Count, "the two oldest left the period")
	assert.False(t, released.Over())
	assert.True(t, released.Release.IsZero())
	assert.Zero(t, before.Count, "nothing was counted before the first")
	n := counted(t, env, fixtures.CapProbeID, channels.Email, reader)
	assert.Equal(t, 3, n, "the probe wrote nothing")
}

// A place counted by a worker whose clock runs ahead still holds for a worker whose clock is behind:
// under the lock every place in the period counts, whatever moment its row carries.
func TestAPlaceCountedByAWorkerAheadHoldsForOneBehind(t *testing.T) {
	env := testhelper.Setup(t)
	behind := startClock()
	s := capEmail1
	ahead := testhelper.NewClock(behind.Now().Add(time.Second))
	first := s.send(t, moduleOn(env, ahead.Now), env, "cap:ahead")

	second := s.send(t, moduleOn(env, behind.Now), env, "cap:behind")

	require.Equal(t, outboundmessages.Sent, first.Outcome)
	assert.Equal(t, outboundmessages.Skipped, second.Outcome)
	assert.Equal(t, skipreason.FrequencyCap, second.SkippedReason)
}

// The claim of the second message counted Tia's other chat only, her first being at its cap. The
// provider refuses the send once, then the retry takes the claim over and sends to the single
// chat counted by that claim.
func TestARetryGoesOnlyToTheDestinationsItsClaimCounted(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.DomTelegram(t)
	tia := func(key string) outboundmessages.Request {
		return telegramToIn(t, env, bot, fixtures.ContactDomTelegramTiaID, fixtures.BroadcastDomTelegramHelloID, key)
	}
	env.Telegram.FailOnce(telegramtest.SendMessage, telegramtest.Failure{Code: http.StatusConflict, Description: "Conflict"})
	_, err := testhelper.Module[*outboundmessages.Module](env).Send(ctx, env.DB.Scoped(fixtures.DomTelegramID), tia("cap:retry"))
	require.ErrorContains(t, err, "409 provider_refused")

	retry := sendTextIn(t, env, fixtures.DomTelegramID, tia("cap:retry"))

	assert.Equal(t, outboundmessages.Sent, retry.Outcome)
	chats := lo.Map(env.Telegram.RequestsOf(telegramtest.SendMessage), func(r telegramtest.Request, _ int) string { return r.String("chat_id") })
	assert.Equal(t, []string{tiaOtherChat, tiaOtherChat}, chats, "neither the failed send nor the retry reaches the chat at its cap")
	n := counted(t, env, fixtures.DomTelegramID, channels.Telegram, tiaChat)
	assert.Equal(t, 1, n)
}

// As above, but Tia's other chat opts out of Broadcasts before the retry: the one chat the claim
// holds a place at is no longer a target, and the chat at its cap is not one the claim may reach, so
// the retry is Skipped.
func TestARetryWhoseCountedDestinationsAreGoneIsSkipped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.DomTelegram(t)
	tia := func(key string) outboundmessages.Request {
		return telegramToIn(t, env, bot, fixtures.ContactDomTelegramTiaID, fixtures.BroadcastDomTelegramHelloID, key)
	}
	env.Telegram.FailOnce(telegramtest.SendMessage, telegramtest.Failure{Code: http.StatusConflict, Description: "Conflict"})
	_, err := testhelper.Module[*outboundmessages.Module](env).Send(ctx, env.DB.Scoped(fixtures.DomTelegramID), tia("cap:gone"))
	require.ErrorContains(t, err, "409 provider_refused")
	stopTia(t, env, tiaOtherChat)

	retry := sendTextIn(t, env, fixtures.DomTelegramID, tia("cap:gone"))

	assert.Equal(t, outboundmessages.Skipped, retry.Outcome)
	assert.Equal(t, skipreason.NoDestination, retry.SkippedReason)
	chats := lo.Map(env.Telegram.RequestsOf(telegramtest.SendMessage), func(r telegramtest.Request, _ int) string { return r.String("chat_id") })
	assert.Equal(t, []string{tiaOtherChat}, chats, "only the failed send reached a chat: the retry reaches neither")
	n := counted(t, env, fixtures.DomTelegramID, channels.Telegram, tiaChat)
	assert.Equal(t, 1, n)
}

// As above, but the source is put on Hold before the retry decides it: the claim the retry took
// over is released, so the next attempt decides the send and does not wait out the lease.
func TestAHeldRetryWhoseCountedDestinationsAreGoneReleasesTheClaim(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	bot := env.DomTelegram(t)
	tia := func() outboundmessages.Request {
		return telegramToIn(t, env, bot, fixtures.ContactDomTelegramTiaID, fixtures.BroadcastDomTelegramHelloID, "cap:held")
	}
	env.Telegram.FailOnce(telegramtest.SendMessage, telegramtest.Failure{Code: http.StatusConflict, Description: "Conflict"})
	_, err := testhelper.Module[*outboundmessages.Module](env).Send(ctx, env.DB.Scoped(fixtures.DomTelegramID), tia())
	require.ErrorContains(t, err, "409 provider_refused")
	stopTia(t, env, tiaOtherChat)
	held := tia()
	held.BeforePendingOutcome = func(context.Context, *ent.Scoped) (*outboundmessages.Result, error) {
		return &outboundmessages.Result{Outcome: outboundmessages.Held, Hold: holdreason.HighBounces}, nil
	}

	stopped := sendTextIn(t, env, fixtures.DomTelegramID, held)
	next := sendTextIn(t, env, fixtures.DomTelegramID, tia())

	assert.Equal(t, outboundmessages.Held, stopped.Outcome)
	assert.Equal(t, outboundmessages.Skipped, next.Outcome)
	assert.Equal(t, skipreason.NoDestination, next.SkippedReason)
}

func TestTelegramServerFailureLeavesTheSendUnconfirmed(t *testing.T) {
	for _, mode := range []struct {
		name string
		opts []testhelper.Option
	}{
		{name: "embedded"},
		{name: "gRPC", opts: []testhelper.Option{testhelper.RemoteProviderExecution()}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			env := testhelper.Setup(t, mode.opts...)
			bot := env.DomTelegram(t)
			req := telegramToIn(t, env, bot, fixtures.ContactDomTelegramTiaID, fixtures.BroadcastDomTelegramHelloID, "cap:unknown")
			env.Telegram.FailOnce(telegramtest.SendMessage, telegramtest.Failure{Code: http.StatusInternalServerError, Description: "Internal Server Error"})

			first := sendTextIn(t, env, fixtures.DomTelegramID, req)
			require.Equal(t, outboundmessages.Unconfirmed, first.Outcome)
			retry := sendTextIn(t, env, fixtures.DomTelegramID, req)
			assert.Equal(t, outboundmessages.Unconfirmed, retry.Outcome)
			assert.True(t, retry.Replayed)
			chats := lo.Map(env.Telegram.RequestsOf(telegramtest.SendMessage), func(r telegramtest.Request, _ int) string { return r.String("chat_id") })
			assert.Equal(t, []string{tiaOtherChat}, chats)
		})
	}
}
