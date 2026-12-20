package external_test

import (
	"testing"

	"github.com/samber/lo"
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
		Name: "Acme bot", ProviderId: "telegram",
		Authorization: externalapi.ConnectionSettings{"token": token},
		Sender:        firstSenderOf("telegram", externalapi.IntegrationChannelTelegram, externalapi.SenderValues{}),
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)
	id := account.Response.ID

	list, err := c.IntegrationsList(t.Context(), externalapi.IntegrationsListParams{})
	require.NoError(t, err)
	bots := lo.Filter(list.Items, func(row externalapi.IntegrationResource, _ int) bool {
		cfg, ok := row.Config.OneOf.GetGenericConfig()
		return ok && cfg.ConnectionId.Or("") == id
	})
	require.Equal(t, []string{"First sender"}, lo.Map(bots, func(row externalapi.IntegrationResource, _ int) string { return string(row.Name) }), "the account's first sender is saved with it")
	created := externalapi.IntegrationResourceHeaders{Response: bots[0]}
	cfg, ok := created.Response.Config.OneOf.GetGenericConfig()
	require.True(t, ok)
	assert.Equal(t, externalapi.NewOptEntityId(id), cfg.ConnectionId)
	assert.Equal(t, "acme_api_bot", cfg.Values["username"])
	assert.Equal(t, externalapi.IntegrationChannelTelegram, created.Response.Channel)
	hook, ok := env.Telegram.Last(telegramtest.SetWebhook)
	require.True(t, ok)
	assert.Equal(t, created.Response.HookUrl, hook.String("url"))
}
