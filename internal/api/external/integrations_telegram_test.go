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
		Name: "Acme bot", ProviderId: externalapi.NewOptString("telegram"),
		Authorization: externalapi.ConnectionSettings{"token": token},
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)
	return row.Response.ID
}

func externalTelegramConfig(id externalapi.EntityId) externalapi.CreateIntegrationConfigInput {
	return externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewConnectedTelegramConfigInputCreateIntegrationConfigInputSum(
		externalapi.ConnectedTelegramConfigInput{ConnectionId: id},
	)}
}

func TestExternalTelegramConnectsABot(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	token := env.Telegram.AddBot(7000000002, "acme_api_bot")

	id := externalTelegramAccount(t, c, token)
	// test writes: verify the connected bot exposes the provider identity and callback registration.
	res, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
		Name: "Bot", Config: externalTelegramConfig(id),
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)

	created := res
	cfg, ok := created.Response.Config.OneOf.GetConnectedTelegramConfig()
	require.True(t, ok)
	assert.Equal(t, "acme_api_bot", cfg.Username)
	assert.Equal(t, id, cfg.ConnectionId)
	assert.Equal(t, externalapi.IntegrationChannelTelegram, created.Response.Channel)
	hook, ok := env.Telegram.Last(telegramtest.SetWebhook)
	require.True(t, ok)
	assert.Equal(t, created.Response.HookUrl, hook.String("url"))
}
