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

// telegramSender is the generic sender of a Telegram bot: the Provider's Telegram Channel on the
// account, shown by the username its use schema asks for.
func telegramSender(id siteapi.EntityID, username string) siteapi.SiteGenericConfigInput {
	return siteapi.SiteGenericConfigInput{
		ProviderID: "telegram", ConnectionID: siteapi.NewOptEntityID(id),
		Channel: siteapi.IntegrationChannelTelegram, Values: siteapi.SiteSenderValues{"username": username},
	}
}

func telegramInput(id siteapi.EntityID, username string) siteapi.SiteCreateIntegrationConfigInput {
	return siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(telegramSender(id, username))}
}

func telegramAccount(t *testing.T, c *siteapi.Client, workspace siteapi.EntityID, token string) (*siteapi.ConnectionResource, error) {
	t.Helper()
	// test writes: authorize the bot that this test connects, rotates or refuses.
	// The bot is the account's one sender, and its username is read from Telegram, so none is sent.
	return c.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "Acme bot", ProviderID: "telegram",
		Authorization: siteapi.ConnectionSettings{"token": token},
		Sender:        firstSenderOf("telegram", siteapi.IntegrationChannelTelegram, siteapi.SiteSenderValues{}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
}

func createTelegram(t *testing.T, c *siteapi.Client, workspace, connection siteapi.EntityID, username string) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: attach the bot or surface the provider's setup refusal.
	return c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Acme bot"), Config: telegramInput(connection, username),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
}

// saveCredentials saves an Integration of Acme with new credentials, as its credentials form does.
func saveCredentials(t *testing.T, c *siteapi.Client, id siteapi.EntityID, cfg *siteapi.SiteIntegrationConfigInput) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: saving the Integration credentials is the operation under test: every caller asserts what it keeps, refuses or rotates
	return c.SiteIntegrationsSaveCredentials(t.Context(), &siteapi.SiteSaveIntegrationCredentialsInput{Config: *cfg},
		siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: id})
}

func updateTelegram(t *testing.T, c *siteapi.Client, id siteapi.EntityID, in *siteapi.SiteUpdateIntegrationInput) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: the Telegram Integration update is the operation under test: every caller asserts the webhook it follows or the adapter it fixes
	return c.SiteIntegrationsUpdate(t.Context(), in, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: id})
}

// connectedTelegram connects the Acme bot through the Site API and returns the Integration and the
// bot's token.
func connectedTelegram(t *testing.T, env *testhelper.TestEnv, c *siteapi.Client) (row *siteapi.SiteIntegrationResource, token string) {
	t.Helper()
	token = env.Telegram.AddBot(acmeBotID, acmeBotUsername)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	account, err := telegramAccount(t, c, workspace, token)
	require.NoError(t, err)
	sender := senderOfAccount(t.Context(), t, c, workspace, account.ID)
	return &sender, token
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

func TestTelegramRouteUsesTheCurrentConnectionToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	token := env.Telegram.AddBot(acmeBotID, acmeBotUsername)
	// test writes: connect a bot and verify the attached route follows its credential rotation.
	account, err := telegramAccount(t, c, workspace, token)
	require.NoError(t, err)
	// The bot route holds the Connection's webhook and blocks its removal.
	route := senderOfAccount(t.Context(), t, c, workspace, account.ID)
	cfg, ok := route.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, siteapi.NewOptEntityID(account.ID), cfg.ConnectionID)
	assert.Equal(t, acmeBotUsername, cfg.Address)
	rotated := env.Telegram.Rotate(acmeBotID)
	// test writes: rotating the Connection updates its route without rewriting the sender's bot settings.
	_, err = c.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name: account.Name, Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"token": rotated}),
	}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: workspace, ConnectionID: account.ID})
	require.NoError(t, err)
	// test writes: the bot moves to the regenerated hook using the Connection's new token.
	repointed, err := c.SiteIntegrationsRegenerateKey(ctx, siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceID: workspace, IntegrationID: route.ID})
	require.NoError(t, err)
	assert.NotEqual(t, route.HookURL, repointed.HookURL)
	calls := env.Telegram.Requests()
	assert.Equal(t, rotated, calls[len(calls)-1].Token)
	assert.Equal(t, repointed.HookURL, calls[len(calls)-1].String("url"))
}

func TestSiteTelegramChecksTheRegisteredWebhookWithoutReplacingIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	row, _ := connectedTelegram(t, env, c)
	bot, ok := row.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	params := siteapi.SiteConnectionsCheckParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ConnectionID: bot.ConnectionID.Value}

	report, err := c.SiteConnectionsCheck(t.Context(), params)
	require.NoError(t, err)
	assert.Contains(t, report.Features, siteapi.ConnectionFeatureCheck{
		Capability: siteapi.ProviderCapabilityTelegramBot, Availability: siteapi.ConnectionCheckStateAvailable,
		HookState: siteapi.NewOptConnectionHookState(siteapi.ConnectionHookStateVerified),
	})

	env.Telegram.SetWebhookURL(acmeBotID, "https://example.com/another-hook")
	report, err = c.SiteConnectionsCheck(t.Context(), params)
	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	assert.Contains(t, report.Features, siteapi.ConnectionFeatureCheck{
		Capability: siteapi.ProviderCapabilityTelegramBot, Availability: siteapi.ConnectionCheckStateAvailable,
		HookState: siteapi.NewOptConnectionHookState(siteapi.ConnectionHookStateSetupRequired),
	})
	assert.Equal(t, []string{row.HookURL}, webhookURLs(env.Telegram.RequestsOf(telegramtest.SetWebhook)))
}

func TestSiteTelegramConnectsABot(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	row, token := connectedTelegram(t, env, c)

	cfg, ok := row.Config.OneOf.GetSiteGenericConfig()
	require.Truef(t, ok, "config is generic, got %v", row.Config.OneOf.Type)
	assert.Equal(t, acmeBotUsername, cfg.Address)
	assert.Equal(t, "telegram", cfg.ProviderID)
	assert.Equal(t, siteapi.IntegrationChannelTelegram, row.Channel)
	assert.Equal(t, "telegram", row.Inbound.Value.Adapter, "inbound is the telegram adapter")
	account, err := c.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ConnectionID: cfg.ConnectionID.Or("")})
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilInt32(30), account.ProviderLimit.PerSecond.Limit, "Telegram's limit is its Connection's")
	assert.Equal(t, siteapi.NewNilProviderLimitSource(siteapi.ProviderLimitSourceProvider), account.ProviderLimit.PerSecond.Source)
	assert.True(t, account.ProviderLimit.PerDay.Limit.Null, "no 24-hour value")

	calls := env.Telegram.Requests()
	methods := lo.Map(calls, func(r telegramtest.Request, _ int) string { return r.Method })
	// The first getMe is the check made of the account, the second reads the bot's username for the
	// sender, which is written with the account; the sender then registers its hook.
	require.Equal(t, []string{telegramtest.GetMe, telegramtest.GetMe, telegramtest.SetWebhook}, methods)
	hook := calls[2]
	assert.Equal(t, telegramtest.SetWebhook, hook.Method)
	assert.Equal(t, token, hook.Token)
	assert.Equal(t, row.HookURL, hook.String("url"))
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

	assert.Equal(t, http.StatusOK, post(row.HookURL, secret))
	assert.Equal(t, http.StatusForbidden, post(row.HookURL, secret+"x"))

	regenerated, err := c.SiteIntegrationsRegenerateKey(t.Context(), siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: row.ID})
	require.NoError(t, err)
	again, ok := env.Telegram.Last(telegramtest.SetWebhook)
	require.True(t, ok)
	assert.Equal(t, secret, again.String("secret_token"), "the new webhook carries the same secret")
	assert.Equal(t, http.StatusOK, post(regenerated.HookURL, secret))
}

func TestSiteTelegramRefusesWhatTelegramRefuses(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	create := func(t *testing.T, token string) error {
		t.Helper()
		_, err := telegramAccount(t, c, workspace, token)
		return err
	}

	t.Run("a token Telegram does not accept", func(t *testing.T) {
		// Refused when the account is saved, so no Connection is left to connect a sender to.
		_, err := telegramAccount(t, c, workspace, env.Telegram.UnknownToken(acmeBotID))

		errs := problemOf(t, err)
		assert.Contains(t, errs, "/authorization")
	})

	t.Run("a token that is not shaped like one", func(t *testing.T) {
		_, err := telegramAccount(t, c, workspace, "not-a-token")
		errs := problemOf(t, err)
		assert.Contains(t, errs, "/authorization/token")
	})

	t.Run("a webhook Telegram refuses", func(t *testing.T) {
		token := env.Telegram.AddBot(acmeBotID+1, "other_bot")
		env.Telegram.FailOnce(telegramtest.SetWebhook, telegramtest.BadWebhook)

		err := create(t, token)

		errs := problemOf(t, err)
		require.Contains(t, errs, "/sender/config")
		assert.Contains(t, errs["/sender/config"][0], "Telegram")
	})

	list, err := c.SiteIntegrationsList(t.Context(), siteapi.SiteIntegrationsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	bots := lo.FilterMap(list, func(row siteapi.SiteIntegrationResource, _ int) (int64, bool) {
		return testhelper.Key(row.ID), row.Provider == "telegram"
	})
	assert.ElementsMatch(t, []int64{fixtures.IntegrationAcmeTelegramID, fixtures.IntegrationAcmeSecondTelegramID}, bots,
		"a refused connect saved nothing: only the fixture bots are there")
}

// A deleted Telegram Integration is read-only. Repointing the hook and enabling a discarded
// sender both return 404 without sending a provider request.
func TestSiteTelegramDeletedIntegrationTouchesNoBot(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	row, _ := connectedTelegram(t, env, c)
	err := c.SiteIntegrationsDelete(ctx, siteapi.SiteIntegrationsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: row.ID})
	require.NoError(t, err)
	before := env.Telegram.Requests()

	_, err = updateTelegram(t, c, row.ID, &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(true)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	_, err = c.SiteIntegrationsRegenerateKey(ctx, siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: row.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	after := env.Telegram.Requests()
	assert.Equal(t, before, after, "no Bot API call after the delete")
}

func TestSiteTelegramWebhookFollowsTheIntegration(t *testing.T) {
	t.Run("embedded", func(t *testing.T) { telegramWebhookFollowsTheIntegration(t) })
	t.Run("remote", func(t *testing.T) { telegramWebhookFollowsTheIntegration(t, testhelper.RemoteProviderExecution()) })
}

func telegramWebhookFollowsTheIntegration(t *testing.T, opts ...testhelper.Option) {
	t.Helper()
	env := testhelper.Setup(t, opts...)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	row, token := connectedTelegram(t, env, c)
	path := siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: row.ID}

	t.Run("regenerating the key re-registers the webhook", func(t *testing.T) {
		// test writes: regenerating the key must repoint the bot to the new URL
		regenerated, err := c.SiteIntegrationsRegenerateKey(ctx, path)
		require.NoError(t, err)

		assert.NotEqual(t, row.HookURL, regenerated.HookURL)
		hook, ok := env.Telegram.Last(telegramtest.SetWebhook)
		require.True(t, ok)
		assert.Equal(t, regenerated.HookURL, hook.String("url"))
		assert.False(t, hook.Bool("drop_pending_updates"))
	})

	t.Run("a webhook Telegram refuses keeps the old key", func(t *testing.T) {
		env.Telegram.FailOnce(telegramtest.SetWebhook, telegramtest.BadWebhook)

		// test writes: a provider refusal must keep the existing key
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
		require.Equal(t, append(before, enabled.HookURL), after, "one registration of the Integration's hook more")
		hook, ok := env.Telegram.Last(telegramtest.SetWebhook)
		require.True(t, ok)
		assert.False(t, hook.Bool("drop_pending_updates"))
	})

	t.Run("archiving deletes the webhook once the delete commits, and a failure does not block it", func(t *testing.T) {
		env.Telegram.FailOnce(telegramtest.DeleteWebhook, telegramtest.Unauthorized)
		before := requestTokens(env.Telegram.RequestsOf(telegramtest.DeleteWebhook))

		// test writes: archiving must release the bot after the save commits
		err := c.SiteIntegrationsDelete(t.Context(), siteapi.SiteIntegrationsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: row.ID})
		require.NoError(t, err)
		env.PerformEnqueuedJobs(t, integrations.ReleaseWebhookArgs{})

		after := requestTokens(env.Telegram.RequestsOf(telegramtest.DeleteWebhook))
		assert.Equal(t, append(before, token), after, "one delete of the bot's webhook more")
	})
}

// A bot connected again before the release of its deleted Integration's webhook runs keeps the
// webhook of the new Integration: the release leaves a bot that a kept Integration holds.
func TestSiteTelegramReconnectedBeforeTheReleaseKeepsItsWebhook(t *testing.T) {
	t.Run("embedded", func(t *testing.T) { telegramReconnectedBeforeTheReleaseKeepsItsWebhook(t) })
	t.Run("remote", func(t *testing.T) {
		telegramReconnectedBeforeTheReleaseKeepsItsWebhook(t, testhelper.RemoteProviderExecution())
	})
}

func telegramReconnectedBeforeTheReleaseKeepsItsWebhook(t *testing.T, opts ...testhelper.Option) {
	t.Helper()
	env := testhelper.Setup(t, opts...)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	row, _ := connectedTelegram(t, env, c)
	// test writes: the release queued by this delete must preserve the bot after reconnection
	err := c.SiteIntegrationsDelete(t.Context(), siteapi.SiteIntegrationsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: row.ID})
	require.NoError(t, err)
	cfg, ok := row.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	_, err = createTelegram(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), cfg.ConnectionID.Value, acmeBotUsername)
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
	id := testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeTelegramID)
	telegram := inboundOf("telegram", nil)

	t.Run("a Telegram integration takes no other adapter", func(t *testing.T) {
		_, err := updateTelegram(t, c, id, &siteapi.SiteUpdateIntegrationInput{Inbound: snsInbound("arn:aws:sns:eu-west-1:123456789012:acme")})

		problem := problemOf(t, err)
		assert.Contains(t, problem, "/inbound/adapter")
	})

	t.Run("it cannot lose its adapter", func(t *testing.T) {
		_, err := updateTelegram(t, c, id, &siteapi.SiteUpdateIntegrationInput{Inbound: siteapi.OptNilSiteInboundInput{Set: true, Null: true}})

		problem := problemOf(t, err)
		assert.Contains(t, problem, "/inbound")
	})

	t.Run("sending the adapter back as read changes nothing", func(t *testing.T) {
		row, err := updateTelegram(t, c, id, &siteapi.SiteUpdateIntegrationInput{Inbound: createWith(telegram)})

		require.NoError(t, err)
		assert.Equal(t, "telegram", row.Inbound.Value.Adapter)
	})

	t.Run("no other integration takes the telegram adapter", func(t *testing.T) {
		_, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
			Name: siteapi.NewOptName("SMTP"), Config: smtpInput(t, c, "smtp.acme.test", "pw"),
			Inbound: createWith(telegram),
		}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

		problem := problemOf(t, err)
		assert.Contains(t, problem, "/inbound/adapter")
	})
}

// A bot is one account of the whole Instance: the account schema's identity is its id, so another
// Workspace cannot authorize the same bot, nor the same bot under a rotated token.
func TestSiteTelegramRefusesAnotherWorkspacesAccountOfTheSameBot(t *testing.T) {
	for mode, options := range map[string][]testhelper.Option{
		"embedded": nil,
		"remote":   {testhelper.RemoteProviderExecution()},
	} {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, options...)
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			other := env.SiteActor(t, fixtures.OwnerJaneEmail)
			row, token := connectedTelegram(t, env, owner)

			workspace := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
			_, err := telegramAccount(t, other, workspace, token)
			testhelper.SiteRefusal(t, err, http.StatusConflict)
			_, err = telegramAccount(t, other, workspace, env.Telegram.Rotate(acmeBotID))
			testhelper.SiteRefusal(t, err, http.StatusConflict)

			assert.Equal(t, []string{row.HookURL}, webhookURLs(env.Telegram.RequestsOf(telegramtest.SetWebhook)))
		})
	}
}

// A bot's username is read from Telegram for the account's token (the field is `readOnly`): the
// sender shows the one Telegram reported, and a username the client sends is ignored.
func TestSiteTelegramSenderShowsTheUsernameTelegramReported(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	token := env.Telegram.AddBot(acmeBotID, acmeBotUsername)
	// test writes: the account with its first sender is the operation under test.
	created, err := c.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "Acme bot", ProviderID: "telegram", Authorization: siteapi.ConnectionSettings{"token": token},
		Sender: firstSenderOf("telegram", siteapi.IntegrationChannelTelegram, siteapi.SiteSenderValues{"username": "some_other_bot"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	rows, err := c.SiteIntegrationsList(t.Context(), siteapi.SiteIntegrationsListParams{WorkspaceID: workspace})
	require.NoError(t, err)
	row, ok := lo.Find(rows, func(r siteapi.SiteIntegrationResource) bool {
		cfg, isGeneric := r.Config.OneOf.GetSiteGenericConfig()
		return isGeneric && cfg.ConnectionID.Or("") == created.ID
	})
	require.True(t, ok)

	cfg, ok := row.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, acmeBotUsername, cfg.Address)
	assert.Equal(t, acmeBotUsername, cfg.Values["username"])
}
