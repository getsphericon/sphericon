package jobs_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegramtest"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// release is the job a deletion of Gone's Telegram Integration queues, which its fixture holds already deleted.
var release = integrations.ReleaseWebhookArgs{WorkspaceID: fixtures.GoneID, IntegrationID: fixtures.IntegrationGoneTelegramID}

// goneBot makes the bot of Gone's Telegram Integration known to the fake Bot API, as its fixture stores it.
func goneBot(env *testhelper.TestEnv) string {
	const token = "910403:AAfixturetokengonebot00000000000000"
	env.Telegram.AddBotToken(fixtures.IntegrationGoneTelegramID, "gone_fixture_bot", token)
	env.Telegram.SetWebhookURL(fixtures.IntegrationGoneTelegramID, paths.HookEndpoint.Link(fixtures.IntegrationGoneTelegramIngestKey).On(origin.Origin(env.AppURL)))
	return token
}

func TestReleaseWebhookLetsTheBotOfADeletedTelegramIntegrationGoOfItsWebhook(t *testing.T) {
	env := testhelper.Setup(t)
	token := goneBot(env)

	env.EnqueueJob(t, release)

	env.PerformEnqueuedJobs(t, release)

	deleted, ok := env.Telegram.Last(telegramtest.DeleteWebhook)
	require.True(t, ok, "the bot's webhook is deleted")
	assert.Equal(t, token, deleted.Token)
}

// The release is best effort: a refusal of Telegram is logged and the job ends, as the release on
// disabling a bot does.
func TestReleaseWebhookRefusedByTelegramEndsTheJob(t *testing.T) {
	env := testhelper.Setup(t)
	token := goneBot(env)
	env.Telegram.FailOnce(telegramtest.DeleteWebhook, telegramtest.Unauthorized)

	env.EnqueueJob(t, release)

	env.PerformEnqueuedJobs(t, release)

	tried := env.Telegram.RequestsOf(telegramtest.DeleteWebhook)
	triedTokens := lo.Map(tried, func(r telegramtest.Request, _ int) string { return r.Token })
	assert.Equal(t, []string{token}, triedTokens)
}

// Only a deleted Integration's bot is released: called on a kept one, or on one gone with its
// Workspace, the job touches no bot.
func TestReleaseWebhookOfAnIntegrationNotDeletedTouchesNoBot(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTelegram(t)
	env.EnqueueJob(t, integrations.ReleaseWebhookArgs{WorkspaceID: fixtures.AcmeID, IntegrationID: fixtures.IntegrationAcmeTelegramID})
	env.EnqueueJob(t, integrations.ReleaseWebhookArgs{WorkspaceID: fixtures.AcmeID, IntegrationID: 999999})

	env.PerformEnqueuedJobs(t, release)

	assert.Empty(t, env.Telegram.RequestsOf(telegramtest.DeleteWebhook))
}

// A release over the Provider's share has not been refused, so the job waits and releases later.
func TestReleaseWebhookOverTheShareWaits(t *testing.T) {
	env := testhelper.Setup(t)
	token := goneBot(env)
	free := env.OccupyProvider(t, "telegram", release)
	env.EnqueueJob(t, release)

	env.PerformEnqueuedJobs(t, release)
	early := env.Telegram.RequestsOf(telegramtest.DeleteWebhook)
	assert.Empty(t, early)

	free()
	env.RunScheduledJobs(t, release)
	env.PerformEnqueuedJobs(t, release)
	deleted, ok := env.Telegram.Last(telegramtest.DeleteWebhook)
	require.True(t, ok, "the bot's webhook is deleted")
	assert.Equal(t, token, deleted.Token)
}
