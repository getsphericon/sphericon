package events_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// liamsChat is the Telegram user whose private chat with Acme's fixture bot is bound to Liam
// (BindingLiam).
var liamsChat = lo.Must(strconv.ParseInt(fixtures.BindingLiamDestination, 10, 64))

func TestAMessageFromABoundContactIsRecordedAsReceived(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)

	posted := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(1, liamsChat, "Where is my order?"))
	redelivered := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(1, liamsChat, "Where is my order?"))

	assert.Equal(t, 200, posted.Code)
	assert.Equal(t, 200, redelivered.Code)
	keys := lo.Map(env.QueuedEnvelopes(t, systemevent.TelegramReceived), func(e events.Envelope, _ int) string { return e.DedupKey })
	assert.Equal(t, []string{fmt.Sprintf("telegram:%s:1", bot.Integration.ID)}, keys,
		"a redelivered update carries the same key, so the Event is stored and published once")
	messages := testhelper.Queued[*contactevents.TelegramReceived](t, env, systemevent.TelegramReceived)
	expected := &contactevents.TelegramReceived{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactLiamID, Email: fixtures.ContactLiamEmail, IntegrationID: testhelper.Key(bot.Integration.ID), Text: "Where is my order?", DedupID: fmt.Sprintf("telegram:%s:1", bot.Integration.ID)}
	assert.Equal(t, []*contactevents.TelegramReceived{expected}, messages)
}

func TestAReceivedTextIsCutAtOneKiB(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	// "é" is two bytes: 600 of them are 1200 bytes, and the cut falls between two characters.
	long := strings.Repeat("é", 600)

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(2, liamsChat, long))

	got := env.QueuedMessages(t, systemevent.TelegramReceived)
	texts := lo.Map(got, func(item testhelper.QueuedMessage, _ int) any { return item.Data["text"] })
	assert.Equal(t, []any{strings.Repeat("é", 512)}, texts)
}

func TestAMessageFromAnUnknownSenderRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	contacts := scoped.New(env.DB, fixtures.AcmeID).Contact().Query().IDsX(t.Context())

	posted := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(3, 9999, "hello?"))

	assert.Equal(t, 200, posted.Code)
	messages := env.QueuedMessages(t, systemevent.TelegramReceived)
	assert.Empty(t, messages)
	after := scoped.New(env.DB, fixtures.AcmeID).Contact().Query().IDsX(t.Context())
	assert.ElementsMatch(t, contacts, after, "no Contact is created")
}

func TestAMessageOnAnotherBotIsNotTheBoundContactsWords(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTelegram(t)
	other := env.AcmeSecondTelegram(t)

	env.PostTelegramUpdate(t, other, testhelper.TelegramMessage(4, liamsChat, "hi"))

	messages := env.QueuedMessages(t, systemevent.TelegramReceived)
	assert.Empty(t, messages)
}

func TestACommandWithItsOwnMeaningIsNotReceived(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(5, liamsChat, "/start"))
	// A bot command with the bot's name, as Telegram writes it: no address.
	// ast-grep-ignore: no-url-joined-in-go-tests
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(6, liamsChat, "/start@"+testhelper.AcmeTelegramUsername+" abc"))
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(7, liamsChat, "/STOP"))

	messages := env.QueuedMessages(t, systemevent.TelegramReceived)
	assert.Empty(t, messages)
}

func TestAnotherCommandIsReceivedLikeAnyText(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(8, liamsChat, "/help me"))

	messages := testhelper.Queued[*contactevents.TelegramReceived](t, env, systemevent.TelegramReceived)
	texts := lo.Map(messages, func(message *contactevents.TelegramReceived, _ int) string { return message.Text })
	assert.Equal(t, []string{"/help me"}, texts)
}

// The received Event reaches the consumers like any Event: it enrolls the Contact in the
// Automations it triggers and is delivered to the endpoints subscribed to it.
func TestAReceivedEventTriggersAutomationsAndReachesWebhooks(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(9, liamsChat, "yes please"))
	envelopes := env.QueuedEnvelopes(t, systemevent.TelegramReceived)
	keys := lo.Map(envelopes, func(e events.Envelope, _ int) string { return e.DedupKey })
	require.Equal(t, []string{fmt.Sprintf("telegram:%s:9", bot.Integration.ID)}, keys)

	env.PerformEventJobOf(t, jobs.WebhookEventArgs{}, envelopes[0])

	contacts := lo.FilterMap(env.EvaluatedEvents(t, jobs.EvaluateTriggerArgs{}.Kind()), func(row *ent.Event, _ int) (int64, bool) {
		return lo.FromPtr(row.ContactID), row.Action == systemevent.TelegramReceived
	})
	assert.Equal(t, []int64{fixtures.ContactLiamID}, contacts)
	delivered, ok := lo.Find(env.QueuedDeliveries(t), func(d testhelper.QueuedDelivery) bool { return d.EndpointID == fixtures.WebhookCodebasicsTelegramID })
	require.True(t, ok, "the subscribed endpoint gets a delivery")
	assert.Equal(t, systemevent.TelegramReceived, delivered.EventName)
}
