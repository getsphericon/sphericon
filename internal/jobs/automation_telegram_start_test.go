package jobs_test

import (
	"net/url"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/starttoken"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

var telegramStartLinkIn = regexp.MustCompile(`https://t\.me/[A-Za-z0-9_]+\?start=[A-Za-z0-9_-]+`)

// A chat the Visitor started is not the Contact's after a claimed Identify of the Visitor
// (ADR 0171): an Automation step finds no Destination. Vera's Visitor was identified by her email,
// and the chat it started (BindingJlTgVisitorClaimed) belongs to the Visitor alone.
func TestATelegramStepDoesNotReachAContactThroughAClaimedVisitorsChat(t *testing.T) {
	env := testhelper.Setup(t)
	env.JlTelegram(t, fixtures.JlTgVisitorID, fixtures.IntegrationJlTgVisitorBotID)
	runID := int64(fixtures.AutomationRunJlTgVisitorVeraWelcomeBackID)
	queueStep(t, env, runID)

	runSteps(t, env)

	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage))
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	assert.Equal(t, deliverystate.Skipped, msg.DeliveryState)
}

// A Visitor's chat with no Contact is nobody's to send to.
func TestAVisitorBindingWithNoContactReachesNobody(t *testing.T) {
	env := testhelper.Setup(t)
	env.JlTelegram(t, fixtures.JlTgVisitorID, fixtures.IntegrationJlTgVisitorBotID)
	require.Nil(t, env.Unscoped.Binding.Query().Where(binding.Destination("555032")).OnlyX(t.Context()).ContactID)
	runID := int64(fixtures.AutomationRunJlTgVisitorNoahHelloID)
	queueStep(t, env, runID)

	runSteps(t, env)

	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage))
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	assert.Equal(t, deliverystate.Skipped, msg.DeliveryState)
	assert.Equal(t, skipreason.NoDestination, *msg.SkippedReason)
}

// The merge tag works in Telegram text: a fresh personal link on the default bot, which binds
// the chat that starts the bot with it to the recipient.
func TestTheStartTagInATelegramTextIsAPersonalLinkOfTheDefaultBot(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.JtTelegram(t)
	queueStep(t, env, fixtures.AutomationRunJtTelegramJobsStartTagBobID)

	runSteps(t, env)

	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	chats := chatsSentTo(env)
	require.Equal(t, []string{"555011"}, chats)
	link := telegramStartLinkIn.FindString(sends[0].String("text"))
	require.NotEmpty(t, link, sends[0].String("text"))
	u, err := url.Parse(link)
	require.NoError(t, err)
	assert.Equal(t, "/"+testhelper.JtTelegramBotAUsername, u.Path)
	issued, err := env.Unscoped.StartToken.Query().
		Where(starttoken.ContactID(fixtures.ContactJtTelegramBobID), starttoken.IntegrationID(testhelper.Key(bot.Integration.ID)), starttoken.UsedAtIsNil()).
		Only(t.Context())
	require.NoError(t, err, "one token is issued to the recipient on the default bot")
	assert.Equal(t, credentials.HashSecret(u.Query().Get("start")), issued.TokenHash, "the link carries it")
	env.StartTelegram(t, bot, 90, 555034, link)
	bound := env.Unscoped.Binding.Query().Where(binding.Destination("555034")).OnlyX(t.Context())
	require.NotNil(t, bound.ContactID)
	assert.Equal(t, int64(fixtures.ContactJtTelegramBobID), *bound.ContactID)
}

// Without a default bot the tag renders empty: Nobot has a bot and no default one, and its Contact
// is in a chat of it.
func TestTheStartTagInATelegramTextIsEmptyWithoutADefaultBot(t *testing.T) {
	env := testhelper.Setup(t)
	env.NobotTelegram(t)
	queueStep(t, env, fixtures.AutomationRunNobotTelegramJoinID)
	before := env.Unscoped.StartToken.Query().Order(starttoken.ByID()).IDsX(t.Context())

	runSteps(t, env)

	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	chats := chatsSentTo(env)
	require.Equal(t, []string{fixtures.BindingNobotDestination}, chats)
	assert.Equal(t, "Join: []", sends[0].String("text"))
	afterEmpty := env.Unscoped.StartToken.Query().Order(starttoken.ByID()).IDsX(t.Context())
	assert.Equal(t, before, afterEmpty, "an empty tag issues no token")
}

// A text with no tag issues no token on the default bot either.
func TestUntaggedTelegramTextIssuesNoToken(t *testing.T) {
	env := testhelper.Setup(t)
	env.JtTelegram(t)
	queueStep(t, env, fixtures.AutomationRunJtTelegramJobsNoTagBobID)
	before := env.Unscoped.StartToken.Query().Order(starttoken.ByID()).IDsX(t.Context())

	runSteps(t, env)

	afterUntagged := env.Unscoped.StartToken.Query().Order(starttoken.ByID()).IDsX(t.Context())
	assert.Equal(t, before, afterUntagged, "an untagged text issues no token")
}
