package external_test

import (
	"encoding/json"
	"testing"

	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"

	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegramtest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The bot is the account's one sender, and its username is read from Telegram, so none is sent.
func TestExternalTelegramConnectsABot(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	form := &externalapi.CreateConnectionInput{
		Name: "Acme bot", ProviderID: "telegram",
		Authorization: testhelper.ExternalAccess(nil, map[string]string{"token": env.Telegram.AddBot(7000000002, "acme_api_bot")}),
		Sender:        firstSenderOf("telegram", externalapi.IntegrationChannelTelegram, externalapi.SenderValues{}),
	}

	account, err := manager.ConnectionsCreate(t.Context(), form, externalapi.ConnectionsCreateParams{})

	require.NoError(t, err)
	bot := env.Unscoped.Integration.Query().Where(integration.ConnectionID(testhelper.Key(account.Response.ID))).OnlyX(t.Context())
	assert.Equal(t, string(form.Sender.Value.Name), bot.Name, "the account's first sender is saved with it")
	assert.Equal(t, channels.Telegram, bot.Channel)
	config, err := env.Cipher.Decrypt(bot.ConfigEncrypted)
	require.NoError(t, err)
	var stored struct {
		Values map[string]string `json:"values"`
	}
	require.NoError(t, json.Unmarshal(config, &stored))
	assert.Equal(t, "acme_api_bot", stored.Values["username"])
	hook, ok := env.Telegram.Last(telegramtest.SetWebhook)
	require.True(t, ok)
	registered := hook.String("url")
	assert.Equal(t, paths.HookEndpoint.Link(bot.IngestKey).On(origin.Origin(env.AppURL)), registered)
}
