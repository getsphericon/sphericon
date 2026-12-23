package outboundmessages_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// The count of the Frequency cap (ADR 0178), observed at the Outbound send seam: every Broadcast's
// and Automation's message takes a place at each Destination it is claimed for, under the lock of
// each Destination a cap holds. What the cap does to a send over it is frequencycap_test.go's.

// Tia's two chats on Lacuna's bot (fixtures/bindings.yml).
const (
	tiaChat      = "77401"
	tiaOtherChat = "77402"
)

// counted is how many places the count of dest on ch holds in the Workspace, over the longest period.
func counted(t *testing.T, env *testhelper.TestEnv, ws int64, ch channels.Channel, dest string) int {
	t.Helper()
	n, err := testhelper.Module[*frequencycap.Module](env).Counted(t.Context(), env.DB.Scoped(ws),
		frequencycap.CountedInput{Channel: ch, Destination: dest, Since: time.Now().Add(-frequencycap.Retention)})
	require.NoError(t, err)
	return n
}

// telegramToTia is the Telegram Broadcast message of key to Tia, who has two chats on Lacuna's bot.
func telegramToTia(t *testing.T, env *testhelper.TestEnv, bot testhelper.TelegramBot, key string) outboundmessages.Request {
	t.Helper()
	return telegramToIn(t, env, bot, fixtures.ContactLacunaTwoChatsID, fixtures.BroadcastLacunaTelegramHelloID, key)
}

// telegramToIn is the marketing Telegram Request of key to the Contact, through the bot, for the
// Telegram Broadcast of the Contact's Workspace.
func telegramToIn(t *testing.T, env *testhelper.TestEnv, bot testhelper.TelegramBot, contactID, broadcastID int64, key string) outboundmessages.Request {
	t.Helper()
	tia := env.Unscoped.Contact.GetX(t.Context(), contactID)
	integrationID := testhelper.Key(bot.Integration.ID)
	return outboundmessages.Request{
		Ref:           outboundmessages.BroadcastRef{BroadcastID: broadcastID},
		Key:           key,
		Contact:       tia,
		Content:       outboundmessages.TelegramContent{Text: "Hello"},
		IntegrationID: &integrationID,
	}
}

func sendToTia(t *testing.T, env *testhelper.TestEnv, req outboundmessages.Request) outboundmessages.Result {
	t.Helper()
	// test writes: Send is the operation under test: every caller asserts its result and the count it leaves
	res, err := testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), env.DB.Scoped(fixtures.LacunaID), req)
	require.NoError(t, err)
	return res
}

// Acme has no cap on email: the send counts all the same, and takes no lock of the address.
func TestAMarketingEmailWithNoCapIsCountedWithoutItsDestinationLock(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	alice := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)
	key := postgres.DestinationKey(frequencycap.LockKind, fixtures.AcmeID, string(channels.Email), alice.Email.String())
	var res outboundmessages.Result

	err := env.RunBesideKey(t, key, func() error {
		var err error
		res, err = testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), acme(env), marketing(t, env, "count:email", alice.ID))
		return err
	})

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	places := counted(t, env, fixtures.AcmeID, channels.Email, alice.Email.String())
	assert.Equal(t, 1, places)
}

// DmTexter's SMS cap holds every number: a marketing text waits for its number's lock, and counts once it
// is claimed.
func TestAMarketingTextToACappedNumberWaitsForItsDestinationLock(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	account := connectConfirmedTexter(t, env)
	key := postgres.DestinationKey(frequencycap.LockKind, fixtures.DmTexterID, string(channels.SMS), fixtures.ContactDomTexterPhone)
	var res outboundmessages.Result

	errs := env.QueueBehindKey(t, key, testhelper.Writer{Name: "text", Run: func() error {
		var err error
		res, err = testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), dmTexter(env), textTo(t, env, account, "count:sms"))
		return err
	}})

	require.NoError(t, errs["text"])
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	places := counted(t, env, fixtures.DmTexterID, channels.SMS, fixtures.ContactDomTexterPhone)
	assert.Equal(t, 1, places)
}

func TestATelegramMessageCountsAtEachBindingAndADroppedBindingLosesItsPlace(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.LacunaTelegram(t)

	first := sendToTia(t, env, telegramToTia(t, env, bot, "count:telegram:1"))
	env.Telegram.FailChat(telegramtest.SendMessage, 77402, telegramtest.ChatNotFound)
	second := sendToTia(t, env, telegramToTia(t, env, bot, "count:telegram:2"))

	require.Equal(t, outboundmessages.Sent, first.Outcome)
	require.Equal(t, outboundmessages.Sent, second.Outcome, "the other chat took it")
	firstChatPlaces := counted(t, env, fixtures.LacunaID, channels.Telegram, tiaChat)
	assert.Equal(t, 2, firstChatPlaces, "both messages reached the first chat")
	goneChatPlaces := counted(t, env, fixtures.LacunaID, channels.Telegram, tiaOtherChat)
	assert.Equal(t, 1, goneChatPlaces, "only the first reached the chat that is gone")
}

func TestASendCapDeferralLeavesNoPlaceCounted(t *testing.T) {
	c := startClock()
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	m := sendCapModule(env)
	send := sendIn(fixtures.DomCap1ID, fixtures.ContactDomCap1ID)

	first := send(t, m, env, "count:cap:1")
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	res := send(t, m, env, "count:cap:2")

	require.Equal(t, outboundmessages.Deferral, res.Outcome)
	places := counted(t, env, fixtures.DomCap1ID, channels.Email, fixtures.ContactDomCap1Email)
	assert.Equal(t, 1, places, "the deferred message holds no place")
}

func TestAFailedMessageFreesItsPlace(t *testing.T) {
	env := testhelper.Setup(t)

	req := withSubject(marketing(t, env, "count:failed", fixtures.ContactAliceID), "{% if %}broken")
	res, err := newModule(env).Send(t.Context(), acme(env), req)

	require.NoError(t, err)
	require.Equal(t, outboundmessages.Failed, res.Outcome)
	places := counted(t, env, fixtures.AcmeID, channels.Email, fixtures.ContactAliceEmail)
	assert.Zero(t, places)
}

func TestASkippedMessageFreesItsPlaces(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.LacunaTelegram(t)
	env.Telegram.FailChat(telegramtest.SendMessage, 77401, telegramtest.ChatNotFound)
	env.Telegram.FailChat(telegramtest.SendMessage, 77402, telegramtest.ChatNotFound)

	res := sendToTia(t, env, telegramToTia(t, env, bot, "count:skipped"))

	require.Equal(t, outboundmessages.Skipped, res.Outcome)
	firstChatPlaces := counted(t, env, fixtures.LacunaID, channels.Telegram, tiaChat)
	assert.Zero(t, firstChatPlaces)
	otherChatPlaces := counted(t, env, fixtures.LacunaID, channels.Telegram, tiaOtherChat)
	assert.Zero(t, otherChatPlaces)
}

// A claim handed back after a provider failure keeps its place; when its Contact opts out before the
// retry, the retry Skips the message, and its place no longer counts.
func TestAMessageSkippedAfterItsClaimFreesItsPlace(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)

	env.CustomerMail.SetErr(errors.New("smtp unavailable"))
	_, err := m.Send(t.Context(), acme(env), marketing(t, env, "count:skipped-claim", fixtures.ContactAliceID))
	require.ErrorContains(t, err, "smtp unavailable")
	held := counted(t, env, fixtures.AcmeID, channels.Email, fixtures.ContactAliceEmail)
	// The transition under test: the Contact opts out between the failed attempt and its retry.
	// test writes: the opt-out is the step under test: a message skipped after its claim must free its place
	_, err = testhelper.Module[*unsubscribes.Module](env).Add(t.Context(), acme(env), unsubscribes.OptOut{
		Channel: channels.Email, Destination: fixtures.ContactAliceEmail, Source: sendingsource.Broadcasts(),
		ContactID: fixtures.ContactAliceID, Via: unsubscribevia.Manual, At: consentorder.At(time.Now()),
	})
	require.NoError(t, err)
	res, err := m.Send(t.Context(), acme(env), marketing(t, env, "count:skipped-claim", fixtures.ContactAliceID))

	require.NoError(t, err)
	require.Equal(t, outboundmessages.Skipped, res.Outcome)
	assert.Equal(t, 1, held, "the handed-back claim held its place")
	places := counted(t, env, fixtures.AcmeID, channels.Email, fixtures.ContactAliceEmail)
	assert.Zero(t, places)
}

// A provider failure hands the claim back, and the retry takes it over: the claim held its place all
// along, so the retry counts nothing new.
func TestAClaimTakenOverDoesNotCountTwice(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)

	env.CustomerMail.SetErr(errors.New("smtp unavailable"))
	_, err := m.Send(t.Context(), acme(env), marketing(t, env, "count:retry", fixtures.ContactAliceID))
	require.ErrorContains(t, err, "smtp unavailable")
	env.CustomerMail.SetErr(nil)
	res, err := m.Send(t.Context(), acme(env), marketing(t, env, "count:retry", fixtures.ContactAliceID))

	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	places := counted(t, env, fixtures.AcmeID, channels.Email, fixtures.ContactAliceEmail)
	assert.Equal(t, 1, places)
}

func TestATransactionalEmailIsNotCounted(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := newModule(env).Send(t.Context(), acme(env), transactional("count:transactional", fixtures.ContactAliceEmail))

	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	places := counted(t, env, fixtures.AcmeID, channels.Email, fixtures.ContactAliceEmail)
	assert.Zero(t, places)
}
