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
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

var telegramStartLinkIn = regexp.MustCompile(`https://t\.me/[A-Za-z0-9_]+\?start=[A-Za-z0-9_-]+`)

// visitorChat starts the default bot from the tracker's link of the Visitor, as person `from`.
func visitorChat(t *testing.T, env *testhelper.TestEnv, bot testhelper.TelegramBot, visitorID string, from int64) {
	t.Helper()
	res, err := env.CollectAcme(t).CollectTelegramStartLinksCreate(t.Context(), &collectapi.CollectTelegramStartLinkInput{VisitorId: visitorID})
	require.NoError(t, err)
	link := res
	env.StartTelegram(t, bot, from, from, link.URL)
}

// A chat the Visitor started is not the Contact's after a claimed Identify of the Visitor
// (ADR 0171): an Automation step finds no Destination.
func TestATelegramStepDoesNotReachAContactThroughAClaimedVisitorsChat(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.MakeDefaultTelegram(t, bot)
	visitorChat(t, env, bot, "dev-step", 555031)
	env.IdentifyVisitor(t, "dev-step", fixtures.ContactBobEmail)
	runID := int64(fixtures.AutomationRunJobsTelegramWelcomeBackBobID)
	queueStep(t, env, runID)

	runSteps(t, env)

	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage))
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	assert.Equal(t, outboundmessage.DeliveryStateSkipped, msg.DeliveryState)
}

// A Visitor's chat with no Contact is nobody's to send to.
func TestAVisitorBindingWithNoContactReachesNobody(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.MakeDefaultTelegram(t, bot)
	visitorChat(t, env, bot, "dev-nobody", 555032)
	require.Nil(t, env.Unscoped.Binding.Query().Where(binding.Destination("555032")).OnlyX(t.Context()).ContactID)
	runID := int64(fixtures.AutomationRunJobsTelegramHelloBobID)
	queueStep(t, env, runID)

	runSteps(t, env)

	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.SendMessage))
	msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).OnlyX(t.Context())
	assert.Equal(t, outboundmessage.DeliveryStateSkipped, msg.DeliveryState)
	assert.Equal(t, skipreason.NoDestination, *msg.SkippedReason)
}

// The merge tag works in Telegram text: a fresh personal link on the default bot, which binds
// the chat that starts the bot with it to the recipient.
func TestTheStartTagInATelegramTextIsAPersonalLinkOfTheDefaultBot(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.MakeDefaultTelegram(t, bot)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 555033, 555033)
	queueStep(t, env, fixtures.AutomationRunJobsTelegramStartTagBobID)

	runSteps(t, env)

	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	chats := chatsSentTo(env)
	require.Equal(t, []string{"555033"}, chats)
	link := telegramStartLinkIn.FindString(sends[0].String("text"))
	require.NotEmpty(t, link, sends[0].String("text"))
	u, err := url.Parse(link)
	require.NoError(t, err)
	assert.Equal(t, "/"+testhelper.AcmeTelegramUsername, u.Path)
	issued, err := env.Unscoped.StartToken.Query().
		Where(starttoken.ContactID(fixtures.ContactBobID), starttoken.IntegrationID(testhelper.Key(bot.Integration.ID)), starttoken.UsedAtIsNil()).
		Only(t.Context())
	require.NoError(t, err, "one token is issued to the recipient on the default bot")
	assert.Equal(t, credentials.HashSecret(u.Query().Get("start")), issued.TokenHash, "the link carries it")
	env.StartTelegram(t, bot, 90, 555034, link)
	bound := env.Unscoped.Binding.Query().Where(binding.Destination("555034")).OnlyX(t.Context())
	require.NotNil(t, bound.ContactID)
	assert.Equal(t, int64(fixtures.ContactBobID), *bound.ContactID)
}

// Without a default bot the tag renders empty, and a text with no tag issues no token.
func TestTheStartTagInATelegramTextIsEmptyWithoutADefaultBotAndUntaggedTextIssuesNoToken(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.BindTelegram(t, bot, fixtures.ContactBobID, 555035, 555035)
	queueStep(t, env, fixtures.AutomationRunJobsTelegramStartTagJoinBobID)
	before := env.Unscoped.StartToken.Query().Order(starttoken.ByID()).IDsX(t.Context())

	runSteps(t, env)

	sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
	chats := chatsSentTo(env)
	require.Equal(t, []string{"555035"}, chats)
	assert.Equal(t, "Join: []", sends[0].String("text"))
	afterEmpty := env.Unscoped.StartToken.Query().Order(starttoken.ByID()).IDsX(t.Context())
	assert.Equal(t, before, afterEmpty, "an empty tag issues no token")

	env.MakeDefaultTelegram(t, bot)
	queueStep(t, env, fixtures.AutomationRunJobsTelegramNoTagBobID)

	runSteps(t, env)

	afterUntagged := env.Unscoped.StartToken.Query().Order(starttoken.ByID()).IDsX(t.Context())
	assert.Equal(t, before, afterUntagged, "an untagged text issues no token")
}
