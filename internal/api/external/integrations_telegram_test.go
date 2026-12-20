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

func externalTelegramAccount(t *testing.T, c *externalapi.Client, token string) externalapi.EntityId {
	t.Helper()
	// test writes: authorize the bot whose sender setup is exercised through the API.
	row, err := c.ConnectionsCreate(t.Context(), &externalapi.CreateConnectionInput{
		Name: "Acme bot", ProviderId: "telegram",
		Authorization: externalapi.ConnectionSettings{"token": token},
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)
	return row.Response.ID
}

func externalTelegramConfig(id externalapi.EntityId, username string) externalapi.CreateIntegrationConfigInput {
	return externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(
		externalapi.GenericConfigInput{
			ProviderId: "telegram", ConnectionId: externalapi.NewOptEntityId(id),
			Channel: externalapi.IntegrationChannelTelegram, Values: externalapi.SenderValues{"username": username},
		},
	)}
}

func TestExternalTelegramConnectsABot(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	token := env.Telegram.AddBot(7000000002, "acme_api_bot")

	id := externalTelegramAccount(t, c, token)
	// test writes: verify the connected bot exposes the provider identity and callback registration.
	res, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
		Name: "Bot", Config: externalTelegramConfig(id, "acme_api_bot"),
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)

	created := res
	cfg, ok := created.Response.Config.OneOf.GetGenericConfig()
	require.True(t, ok)
	assert.Equal(t, externalapi.NewOptEntityId(id), cfg.ConnectionId)
	assert.Equal(t, "acme_api_bot", cfg.Values["username"])
	assert.Equal(t, externalapi.IntegrationChannelTelegram, created.Response.Channel)
	hook, ok := env.Telegram.Last(telegramtest.SetWebhook)
	require.True(t, ok)
	assert.Equal(t, created.Response.HookUrl, hook.String("url"))
}
