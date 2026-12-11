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
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)
	token := env.Telegram.AddBot(7000000002, "acme_api_bot")

	res, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
		Name: "Bot", Config: externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateTelegramConfigInputCreateIntegrationConfigInputSum(
			externalapi.CreateTelegramConfigInput{Kind: externalapi.CreateTelegramConfigInputKindTelegram, Token: externalapi.NewSecret(token)})},
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)

	created := res
	cfg, ok := created.Response.Config.OneOf.GetTelegramConfig()
	require.True(t, ok)
	assert.Equal(t, "acme_api_bot", cfg.Username)
	assert.Equal(t, externalapi.IntegrationChannelTelegram, created.Response.Channel)
	hook, ok := env.Telegram.Last(telegramtest.SetWebhook)
	require.True(t, ok)
	assert.Equal(t, created.Response.HookUrl, hook.String("url"))
}

func TestExternalPresetsLeaveOutTheFixedTelegramPreset(t *testing.T) {
	env := testhelper.Setup(t)

	res, err := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead).PresetsList(t.Context())
	require.NoError(t, err)

	page := res
	names := make([]string, 0, len(page.Response.Items))
	for _, p := range page.Response.Items {
		names = append(names, p.Name)
	}
	assert.NotContains(t, names, "telegram")
	assert.Contains(t, names, "ses")
}
