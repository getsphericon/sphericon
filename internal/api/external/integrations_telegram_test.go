package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalTelegramConnectsABot(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	token := env.Telegram.AddBot(7000000002, "acme_api_bot")

	// test writes: authorize the bot. The bot is the account's one sender, and its username is read from
	// Telegram, so none is sent.
	account, err := c.ConnectionsCreate(t.Context(), &externalapi.CreateConnectionInput{
		Name: "Acme bot", ProviderID: "telegram",
		Authorization: externalapi.ConnectionSettings{"token": token},
		Sender:        firstSenderOf("telegram", externalapi.IntegrationChannelTelegram, externalapi.SenderValues{}),
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)
	id := account.Response.ID

	bots := sendersOf(t.Context(), t, c, id)
	require.Equal(t, []string{"First sender"}, senderNames(bots), "the account's first sender is saved with it")
	bot := bots[0]
	cfg, ok := bot.Config.OneOf.GetGenericConfig()
	require.True(t, ok)
	assert.Equal(t, externalapi.NewOptEntityID(id), cfg.ConnectionID)
	assert.Equal(t, "acme_api_bot", cfg.Values["username"])
	assert.Equal(t, externalapi.IntegrationChannelTelegram, bot.Channel)
	hook, ok := env.Telegram.Last(telegramtest.SetWebhook)
	require.True(t, ok)
	assert.Equal(t, bot.HookURL, hook.String("url"))
}
