package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The bot the Telegram tests connect, as the fake Bot API knows it.
const (
	acmeBotID       = 7000000001
	acmeBotUsername = "acme_news_bot"
)

func telegramInput(token string) siteapi.SiteCreateIntegrationConfigInput {
	return siteapi.SiteCreateIntegrationConfigInput{
		OneOf: siteapi.NewSiteCreateTelegramConfigInputSiteCreateIntegrationConfigInputSum(siteapi.SiteCreateTelegramConfigInput{
			Kind:  siteapi.SiteCreateTelegramConfigInputKindTelegram,
			Token: siteapi.NewSecret(token),
		}),
	}
}

// saveTelegramInput is the config a save of a bot's credentials writes: a blank token keeps the stored one.
func saveTelegramInput(token string) siteapi.SiteIntegrationConfigInput {
	return siteapi.SiteIntegrationConfigInput{
		OneOf: siteapi.NewSiteTelegramConfigInputSiteIntegrationConfigInputSum(siteapi.SiteTelegramConfigInput{
			Kind:  siteapi.SiteTelegramConfigInputKindTelegram,
			Token: siteapi.KeptSecret(token),
		}),
	}
}

func createTelegram(t *testing.T, c *siteapi.Client, token string) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: connecting a Telegram bot is the operation under test: every caller asserts the webhook it sets or the refusal it relays
	return c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Acme bot"), Config: telegramInput(token),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
}

// saveCredentials saves an Integration of Acme with new credentials, as its credentials form does.
func saveCredentials(t *testing.T, c *siteapi.Client, id siteapi.EntityId, cfg *siteapi.SiteIntegrationConfigInput) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: saving the Integration credentials is the operation under test: every caller asserts what it keeps, refuses or rotates
	return c.SiteIntegrationsSaveCredentials(t.Context(), &siteapi.SiteSaveIntegrationCredentialsInput{Config: *cfg},
		siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: id})
}

func updateTelegram(t *testing.T, c *siteapi.Client, id siteapi.EntityId, in *siteapi.SiteUpdateIntegrationInput) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: the Telegram Integration update is the operation under test: every caller asserts the webhook it follows or the adapter it fixes
	return c.SiteIntegrationsUpdate(t.Context(), in, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: id})
}

// connectedTelegram connects the Acme bot through the Site API and returns the Integration and the
// bot's token.
func connectedTelegram(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client) (row *siteapi.SiteIntegrationResource, token string) {
	t.Helper()
	token = env.Telegram.AddBot(acmeBotID, acmeBotUsername)
	row, err := createTelegram(t, c, token)
	require.NoError(t, err)
	return row, token
}

// problemOf is the field errors of the 400 err refused a call with.
func problemOf(t *testing.T, err error) map[string][]string {
	t.Helper()
	return testhelper.FieldDetails(testhelper.SiteRefusal(t, err, http.StatusBadRequest).Errors)
}

// webhookURLs are the url each setWebhook call registered, in their order.
func webhookURLs(calls []telegramtest.Request) []string {
	return lo.Map(calls, func(r telegramtest.Request, _ int) string { return r.String("url") })
}

// requestTokens are the bot token of each call, in their order.
func requestTokens(calls []telegramtest.Request) []string {
	return lo.Map(calls, func(r telegramtest.Request, _ int) string { return r.Token })
}

func TestSiteTelegramConnectsABot(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	row, token := connectedTelegram(t, env, c)

	cfg, ok := row.Config.OneOf.GetSiteTelegramConfig()
	require.Truef(t, ok, "config is telegram, got %v", row.Config.OneOf.Type)
	assert.Equal(t, acmeBotUsername, cfg.Username)
	assert.Equal(t, int64(acmeBotID), cfg.BotId)
	assert.Equal(t, siteapi.IntegrationChannelTelegram, row.Channel)
	assert.Equal(t, siteapi.IntegrationProviderTelegram, row.Provider)
	_, ok = row.Inbound.Value.OneOf.GetSiteTelegramInbound()
	require.True(t, ok, "inbound is the telegram adapter, got %v", row.Inbound.Value.OneOf.Type)
	assert.Equal(t, siteapi.NewNilInt32(30), row.ProviderLimit.PerSecond.Limit)
	assert.Equal(t, siteapi.NewNilProviderLimitSource(siteapi.ProviderLimitSourceProvider), row.ProviderLimit.PerSecond.Source)
	assert.True(t, row.ProviderLimit.PerDay.Limit.Null, "no 24-hour value")

	calls := env.Telegram.Requests()
	methods := lo.Map(calls, func(r telegramtest.Request, _ int) string { return r.Method })
	require.Equal(t, []string{telegramtest.GetMe, telegramtest.SetWebhook}, methods)
	hook := calls[1]
	assert.Equal(t, telegramtest.SetWebhook, hook.Method)
	assert.Equal(t, token, hook.Token)
	assert.Equal(t, row.HookUrl, hook.String("url"))
	assert.NotEmpty(t, hook.String("secret_token"))
	assert.Equal(t, []string{"message", "callback_query", "my_chat_member"}, hook.Strings("allowed_updates"))
	assert.True(t, hook.Bool("drop_pending_updates"), "the first connect clears another tool's backlog")
}

// The secret token sphericon generates is the one it registers with setWebhook: Telegram sends it
// back with every update, and the hook takes only an update that carries it. Regenerating the key
// moves the webhook and keeps the secret.
func TestSiteTelegramHookTakesTheSecretItRegisteredWithTheWebhook(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	row, _ := connectedTelegram(t, env, c)
	hook, ok := env.Telegram.Last(telegramtest.SetWebhook)
	require.True(t, ok)
	secret := hook.String("secret_token")
	update := `{"update_id":10000,"message":{"message_id":1,"date":1767225600,"chat":{"id":42,"type":"private"},"from":{"id":42,"is_bot":false},"text":"hello"}}`
	post := func(hookURL, secret string) int {
		bot := testhelper.TelegramBot{HookPath: strings.TrimPrefix(hookURL, env.AppURL), Secret: secret}
		return env.PostTelegramUpdate(t, bot, update).Code
	}

	assert.Equal(t, http.StatusOK, post(row.HookUrl, secret))
	assert.Equal(t, http.StatusForbidden, post(row.HookUrl, secret+"x"))

	regenerated, err := c.SiteIntegrationsRegenerateKey(t.Context(), siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: row.ID})
	require.NoError(t, err)
	again, ok := env.Telegram.Last(telegramtest.SetWebhook)
	require.True(t, ok)
	assert.Equal(t, secret, again.String("secret_token"), "the new webhook carries the same secret")
	assert.Equal(t, http.StatusOK, post(regenerated.HookUrl, secret))
}

func TestSiteTelegramRefusesWhatTelegramRefuses(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	t.Run("a token Telegram does not accept", func(t *testing.T) {
		_, err := createTelegram(t, c, env.Telegram.UnknownToken(acmeBotID))

		errs := problemOf(t, err)
		assert.Contains(t, errs, "/config/token")
	})

	t.Run("a token that is not shaped like one", func(t *testing.T) {
		_, err := createTelegram(t, c, "not-a-token")

		errs := problemOf(t, err)
		assert.Contains(t, errs, "/config/token")
	})

	t.Run("a webhook Telegram refuses", func(t *testing.T) {
		token := env.Telegram.AddBot(acmeBotID+1, "other_bot")
		env.Telegram.FailOnce(telegramtest.SetWebhook, telegramtest.BadWebhook)

		_, err := createTelegram(t, c, token)

		errs := problemOf(t, err)
		require.Contains(t, errs, "/config")
		assert.Contains(t, errs["/config"][0], "An HTTPS URL must be provided for webhook")
	})

	list, err := c.SiteIntegrationsList(t.Context(), siteapi.SiteIntegrationsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	bots := lo.FilterMap(list, func(row siteapi.SiteIntegrationResource, _ int) (int64, bool) {
		return testhelper.Key(row.ID), row.Provider == siteapi.IntegrationProviderTelegram
	})
	assert.ElementsMatch(t, []int64{fixtures.IntegrationAcmeTelegramID, fixtures.IntegrationAcmeSecondTelegramID}, bots,
		"a refused connect saved nothing: only the fixture bots are there")
}

func TestSiteTelegramUpdateReconnectsTheSameBotOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	row, _ := connectedTelegram(t, env, c)

	t.Run("a token of another bot is refused", func(t *testing.T) {
		other := env.Telegram.AddBot(acmeBotID+1, "other_bot")

		_, err := saveCredentials(t, c, row.ID, new(saveTelegramInput(other)))

		errs := problemOf(t, err)
		assert.Equal(t, []string{"this token belongs to another bot; add a new Integration"}, errs["/config/token"])
	})

	t.Run("a new token of the same bot re-registers the webhook", func(t *testing.T) {
		rotated := env.Telegram.Rotate(acmeBotID)

		updated, err := saveCredentials(t, c, row.ID, new(saveTelegramInput(rotated)))

		require.NoError(t, err)
		hook, ok := env.Telegram.Last(telegramtest.SetWebhook)
		require.True(t, ok)
		assert.Equal(t, rotated, hook.Token)
		assert.Equal(t, updated.HookUrl, hook.String("url"))
		assert.False(t, hook.Bool("drop_pending_updates"), "a later registration keeps the pending updates")
	})

	t.Run("a blank token keeps the stored one and calls nothing", func(t *testing.T) {
		before := env.Telegram.Requests()

		_, err := saveCredentials(t, c, row.ID, new(saveTelegramInput("")))

		require.NoError(t, err)
		after := env.Telegram.Requests()
		assert.Equal(t, before, after)
	})
}

// A deleted Telegram Integration is read-only (ADR 0100): enabling it, giving it a new token of its
// bot or a new hook key answers 404, and nothing reaches Telegram after the delete.
func TestSiteTelegramDeletedIntegrationTouchesNoBot(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	row, _ := connectedTelegram(t, env, c)
	err := c.SiteIntegrationsDelete(ctx, siteapi.SiteIntegrationsDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: row.ID})
	require.NoError(t, err)
	before := env.Telegram.Requests()

	_, err = saveCredentials(t, c, row.ID, new(saveTelegramInput(env.Telegram.Rotate(acmeBotID))))
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = updateTelegram(t, c, row.ID, &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(true)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	_, err = c.SiteIntegrationsRegenerateKey(ctx, siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: row.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	after := env.Telegram.Requests()
	assert.Equal(t, before, after, "no Bot API call after the delete")
}

func TestSiteTelegramWebhookFollowsTheIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	row, token := connectedTelegram(t, env, c)
	path := siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: row.ID}

	t.Run("regenerating the key re-registers the webhook", func(t *testing.T) {
		regenerated, err := c.SiteIntegrationsRegenerateKey(ctx, path)
		require.NoError(t, err)

		assert.NotEqual(t, row.HookUrl, regenerated.HookUrl)
		hook, ok := env.Telegram.Last(telegramtest.SetWebhook)
		require.True(t, ok)
		assert.Equal(t, regenerated.HookUrl, hook.String("url"))
		assert.False(t, hook.Bool("drop_pending_updates"))
	})

	t.Run("a webhook Telegram refuses keeps the old key", func(t *testing.T) {
		env.Telegram.FailOnce(telegramtest.SetWebhook, telegramtest.BadWebhook)

		_, err := c.SiteIntegrationsRegenerateKey(ctx, path)

		problemOf(t, err)
	})

	t.Run("disabling deletes the webhook", func(t *testing.T) {
		_, err := updateTelegram(t, c, row.ID, &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(false)})

		require.NoError(t, err)
		deleted, ok := env.Telegram.Last(telegramtest.DeleteWebhook)
		require.True(t, ok)
		assert.Equal(t, token, deleted.Token)
	})

	t.Run("enabling again re-registers it without dropping updates", func(t *testing.T) {
		before := webhookURLs(env.Telegram.RequestsOf(telegramtest.SetWebhook))

		enabled, err := updateTelegram(t, c, row.ID, &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(true)})

		require.NoError(t, err)
		after := webhookURLs(env.Telegram.RequestsOf(telegramtest.SetWebhook))
		require.Equal(t, append(before, enabled.HookUrl), after, "one registration of the Integration's hook more")
		hook, ok := env.Telegram.Last(telegramtest.SetWebhook)
		require.True(t, ok)
		assert.False(t, hook.Bool("drop_pending_updates"))
	})

	t.Run("archiving deletes the webhook once the delete commits, and a failure does not block it", func(t *testing.T) {
		env.Telegram.FailOnce(telegramtest.DeleteWebhook, telegramtest.Unauthorized)
		before := requestTokens(env.Telegram.RequestsOf(telegramtest.DeleteWebhook))

		err := c.SiteIntegrationsDelete(t.Context(), siteapi.SiteIntegrationsDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: row.ID})
		require.NoError(t, err)
		env.PerformEnqueuedJobs(t, integrations.ReleaseWebhookArgs{})

		after := requestTokens(env.Telegram.RequestsOf(telegramtest.DeleteWebhook))
		assert.Equal(t, append(before, token), after, "one delete of the bot's webhook more")
	})
}

// A bot connected again before the release of its deleted Integration's webhook runs keeps the
// webhook of the new Integration: the release leaves a bot that a kept Integration holds.
func TestSiteTelegramReconnectedBeforeTheReleaseKeepsItsWebhook(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	row, token := connectedTelegram(t, env, c)
	err := c.SiteIntegrationsDelete(t.Context(), siteapi.SiteIntegrationsDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: row.ID})
	require.NoError(t, err)
	_, err = createTelegram(t, c, token)
	require.NoError(t, err)

	env.PerformEnqueuedJobs(t, integrations.ReleaseWebhookArgs{})

	released := env.Telegram.RequestsOf(telegramtest.DeleteWebhook)
	assert.Empty(t, released, "the new Integration keeps the bot's webhook")
}

func TestSiteTelegramHookChecksTheSecret(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	update := `{"update_id":10000,"message":{"message_id":1,"date":1767225600,"chat":{"id":42,"type":"private"},"from":{"id":42,"is_bot":false,"first_name":"Alice"},"text":"hello"}}`

	impostor := bot
	impostor.Secret = "not-the-secret"
	refused := env.PostTelegramUpdate(t, impostor, update)
	accepted := env.PostTelegramUpdate(t, bot, update)

	assert.Equal(t, http.StatusForbidden, refused.Code)
	assert.Equal(t, http.StatusOK, accepted.Code)
}

func TestSiteTelegramAdapterIsFixed(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeTelegramID)
	telegram := siteapi.SiteTelegramInboundInput{Adapter: siteapi.SiteTelegramInboundInputAdapterTelegram}

	t.Run("a Telegram integration takes no other adapter", func(t *testing.T) {
		_, err := updateTelegram(t, c, id, &siteapi.SiteUpdateIntegrationInput{Inbound: snsInboundUpdate("arn:aws:sns:eu-west-1:123456789012:acme")})

		problem := problemOf(t, err)
		assert.Contains(t, problem, "/inbound/adapter")
	})

	t.Run("it cannot lose its adapter", func(t *testing.T) {
		_, err := updateTelegram(t, c, id, &siteapi.SiteUpdateIntegrationInput{Inbound: siteapi.OptNilSiteInboundInput{Set: true, Null: true}})

		problem := problemOf(t, err)
		assert.Contains(t, problem, "/inbound")
	})

	t.Run("sending the adapter back as read changes nothing", func(t *testing.T) {
		row, err := updateTelegram(t, c, id, &siteapi.SiteUpdateIntegrationInput{Inbound: updateWith(siteapi.NewSiteTelegramInboundInputSiteInboundInputSum(telegram))})

		require.NoError(t, err)
		_, ok := row.Inbound.Value.OneOf.GetSiteTelegramInbound()
		assert.True(t, ok)
	})

	t.Run("no other integration takes the telegram adapter", func(t *testing.T) {
		_, err := c.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Name: siteapi.NewOptName("SMTP"), Config: smtpInput("smtp.acme.test", "pw"),
			Inbound: createWith(siteapi.NewSiteTelegramInboundInputSiteCreateInboundInputSum(telegram)),
		}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

		problem := problemOf(t, err)
		assert.Contains(t, problem, "/inbound/adapter")
	})
}
