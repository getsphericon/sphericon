package site_test

import (
	"context"
	"net/http"
	"strconv"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegramtest"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// courierBot makes the fake Bot API know the bot of Courier's Connection id, under the token the fixture
// stores, and returns the token.
func courierBot(env *testhelper.TestEnv, id int64, username string) string {
	token := strconv.FormatInt(id, 10) + ":AAfixturetokencourierbot00000000000"
	env.Telegram.AddBotToken(id, username, token)
	return token
}

// webhookURLs are the url each setWebhook call registered, in their order.
func webhookURLs(calls []telegramtest.Request) []string {
	return lo.Map(calls, func(r telegramtest.Request, _ int) string { return r.String("url") })
}

// requestTokens are the bot token of each call, in their order.
func requestTokens(calls []telegramtest.Request) []string {
	return lo.Map(calls, func(r telegramtest.Request, _ int) string { return r.Token })
}

// telegramExecutions are the two ways a Provider is run: in the server and behind the remote executor.
func telegramExecutions() map[string][]testhelper.Option {
	return map[string][]testhelper.Option{"embedded": nil, "remote": {testhelper.RemoteProviderExecution()}}
}

// Connecting a bot registers the Integration's hook as its webhook. The username is read from Telegram
// for the account's token (the field is `readOnly`): one the client sends is ignored.
func TestSiteTelegramConnectsABot(t *testing.T) {
	env := testhelper.Setup(t)
	token := courierBot(env, fixtures.ConnectionCourierBotFreeID, "courier_news_bot")
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationChannelForm(gofakeit.New(1), "telegram", siteapi.IntegrationChannelTelegram, fixtures.ConnectionCourierBotFreeID, siteapi.SiteSenderValues{"username": "some_other_bot"})

	created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.IntegrationChannelTelegram, created.Channel)
	config := created.Config.OneOf.SiteGenericConfig
	assert.Equal(t, "telegram", config.ProviderID)
	assert.Equal(t, "courier_news_bot", config.Address)
	assert.Equal(t, siteapi.SiteSenderValues{"username": "courier_news_bot"}, config.Values)
	assert.Equal(t, "telegram", created.Inbound.Value.Adapter)
	hook, registered := env.Telegram.Last(telegramtest.SetWebhook)
	require.True(t, registered)
	assert.Equal(t, token, hook.Token)
	assert.Equal(t, created.HookURL, hook.String("url"))
	assert.NotEmpty(t, hook.String("secret_token"))
	assert.Equal(t, []string{"message", "callback_query", "my_chat_member"}, hook.Strings("allowed_updates"))
	assert.True(t, hook.Bool("drop_pending_updates"), "the first connect clears another tool's backlog")
	adapter, settings := storedInbound(t, env, testhelper.Key(created.ID))
	assert.Equal(t, "telegram", adapter)
	assert.Contains(t, settings, hook.String("secret_token"), "the sender keeps the secret Telegram was given")
}

// Connecting a bot's account records Telegram's own limit on its Connection, with no 24-hour value.
func TestSiteTelegramConnectionHasTheLimitOfItsProvider(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.Telegram.AddBot(3900120, "courier_alerts_bot")
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	sender := firstSenderOf("telegram", siteapi.IntegrationChannelTelegram, siteapi.SiteSenderValues{})
	form := fakeIntegrationAccountForm(gofakeit.New(1), "telegram", testhelper.SiteAccess(nil, map[string]string{"token": token}), sender)

	account, err := cora.SiteConnectionsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ProviderLimitStatus{
		PerSecond: siteapi.ProviderLimitValue{Limit: siteapi.NewNilInt32(30), Source: siteapi.NewNilProviderLimitSource(siteapi.ProviderLimitSourceProvider)},
		PerDay:    siteapi.ProviderLimitValue{Limit: siteapi.NilInt32{Null: true}, Source: siteapi.NilProviderLimitSource{Null: true}},
		Warnings:  []siteapi.ProviderLimitWarning{},
	}, account.ProviderLimit)
	stored, err := env.Unscoped.Integration.Query().Where(integration.ConnectionID(testhelper.Key(account.ID))).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.CourierID), stored.WorkspaceID)
	assert.Equal(t, channels.Telegram, stored.Channel)
}

// The check says whether the bot's webhook is still the Integration's hook, and does not set it.
func TestSiteTelegramChecksTheRegisteredWebhookWithoutReplacingIt(t *testing.T) {
	for name, tc := range map[string]struct {
		hookPath string
		state    siteapi.ConnectionHookState
	}{
		"the Integration's hook": {paths.HookEndpoint.Link(fixtures.IntegrationCourierBotIngestKey).String(), siteapi.ConnectionHookStateVerified},
		"another hook":           {"/another-hook", siteapi.ConnectionHookStateSetupRequired},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			courierBot(env, fixtures.ConnectionCourierBotID, "courier_bot")
			env.Telegram.SetWebhookURL(fixtures.ConnectionCourierBotID, env.AppURL+tc.hookPath)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.CourierID), ConnectionID: eid(fixtures.ConnectionCourierBotID)}

			report, err := cora.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			assert.Contains(t, report.Features, siteapi.ConnectionFeatureCheck{
				Capability: siteapi.ProviderCapabilityTelegramBot, Availability: siteapi.ConnectionCheckStateAvailable,
				HookState: siteapi.NewOptConnectionHookState(tc.state),
			})
			registered := env.Telegram.RequestsOf(telegramtest.SetWebhook)
			assert.Empty(t, registered)
		})
	}
}

// Telegram sends the secret registered with the webhook back with every update, and the hook takes
// only an update that carries it.
func TestSiteTelegramHookTakesTheSecretOfItsWebhook(t *testing.T) {
	for name, tc := range map[string]struct {
		secret string
		status int
	}{
		"the webhook's secret": {"fixture-courier-webhook-secret", http.StatusOK},
		"another secret":       {"fixture-courier-webhook-secretx", http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bot := testhelper.TelegramBot{HookPath: paths.HookEndpoint.Link(fixtures.IntegrationCourierBotIngestKey).String(), Secret: tc.secret}
			update := testhelper.TelegramMessage(10000, 42, "hello")

			answer := env.PostTelegramUpdate(t, bot, update)

			assert.Equal(t, tc.status, answer.Code, answer.Body.String())
		})
	}
}

// Regenerating the key moves the bot's webhook with the Connection's token, keeping its secret and what
// is pending.
func TestSiteTelegramWebhookFollowsANewKey(t *testing.T) {
	for mode, options := range telegramExecutions() {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, options...)
			token := courierBot(env, fixtures.ConnectionCourierBotID, "courier_bot")
			env.Telegram.SetWebhookURL(fixtures.ConnectionCourierBotID, hookURLOf(env, fixtures.IntegrationCourierBotIngestKey))
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierBotID)}

			rotation, err := cora.SiteIntegrationsCreateKeyRotation(t.Context(), params)

			require.NoError(t, err)
			assert.NotEqual(t, hookURLOf(env, fixtures.IntegrationCourierBotIngestKey), rotation.Integration.HookURL)
			hook, registered := env.Telegram.Last(telegramtest.SetWebhook)
			require.True(t, registered)
			assert.Equal(t, token, hook.Token)
			assert.Equal(t, rotation.Integration.HookURL, hook.String("url"))
			assert.Equal(t, "fixture-courier-webhook-secret", hook.String("secret_token"))
			assert.False(t, hook.Bool("drop_pending_updates"))
			stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierBotID)
			require.NoError(t, err)
			assert.Equal(t, rotation.Integration.HookURL, hookURLOf(env, stored.IngestKey))
		})
	}
}

func TestSiteTelegramKeepsItsKeyWhenTelegramRefusesTheWebhook(t *testing.T) {
	for mode, options := range telegramExecutions() {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, options...)
			courierBot(env, fixtures.ConnectionCourierBotID, "courier_bot")
			env.Telegram.SetWebhookURL(fixtures.ConnectionCourierBotID, hookURLOf(env, fixtures.IntegrationCourierBotIngestKey))
			env.Telegram.FailOnce(telegramtest.SetWebhook, telegramtest.BadWebhook)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierBotID)}

			_, err := cora.SiteIntegrationsCreateKeyRotation(t.Context(), params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, "config")
			stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierBotID)
			require.NoError(t, err)
			assert.Equal(t, fixtures.IntegrationCourierBotIngestKey, stored.IngestKey)
		})
	}
}

func TestSiteTelegramDeletesTheWebhookOfADisabledBot(t *testing.T) {
	for mode, options := range telegramExecutions() {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, options...)
			token := courierBot(env, fixtures.ConnectionCourierBotID, "courier_bot")
			env.Telegram.SetWebhookURL(fixtures.ConnectionCourierBotID, hookURLOf(env, fixtures.IntegrationCourierBotIngestKey))
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierBotID)}
			form := &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(false)}

			_, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			released := requestTokens(env.Telegram.RequestsOf(telegramtest.DeleteWebhook))
			assert.Equal(t, []string{token}, released)
			stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierBotID)
			require.NoError(t, err)
			assert.False(t, stored.Enabled)
		})
	}
}

func TestSiteTelegramRegistersTheWebhookOfABotEnabledAgainWithoutDroppingUpdates(t *testing.T) {
	for mode, options := range telegramExecutions() {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, options...)
			courierBot(env, fixtures.IntegrationCourierBotDisabledID, "courier_idle_bot")
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierBotDisabledID)}
			form := &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(true)}

			enabled, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			calls := env.Telegram.RequestsOf(telegramtest.SetWebhook)
			registered := webhookURLs(calls)
			require.Equal(t, []string{enabled.HookURL}, registered)
			assert.False(t, calls[0].Bool("drop_pending_updates"))
			stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierBotDisabledID)
			require.NoError(t, err)
			assert.True(t, stored.Enabled)
		})
	}
}

// The webhook of a deleted bot is let go once the delete commits, and a failure of that does not block
// the delete.
func TestSiteTelegramLetsTheWebhookOfADeletedBotGo(t *testing.T) {
	for mode, options := range telegramExecutions() {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, options...)
			token := courierBot(env, fixtures.ConnectionCourierBotID, "courier_bot")
			env.Telegram.SetWebhookURL(fixtures.ConnectionCourierBotID, hookURLOf(env, fixtures.IntegrationCourierBotIngestKey))
			env.Telegram.FailOnce(telegramtest.DeleteWebhook, telegramtest.Unauthorized)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsDeleteParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierBotID)}

			err := cora.SiteIntegrationsDelete(t.Context(), params)

			require.NoError(t, err)
			env.PerformEnqueuedJobs(t, integrations.ReleaseWebhookArgs{})
			released := requestTokens(env.Telegram.RequestsOf(telegramtest.DeleteWebhook))
			assert.Equal(t, []string{token}, released)
			stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierBotID)
			require.NoError(t, err)
			assert.NotNil(t, stored.DiscardedAt)
		})
	}
}

// A bot connected again before the release of its deleted Integration's webhook runs keeps the
// webhook of the new Integration: the release leaves a bot that a kept Integration holds.
func TestSiteTelegramReconnectedBeforeTheReleaseKeepsItsWebhook(t *testing.T) {
	for mode, options := range telegramExecutions() {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, options...)
			courierBot(env, fixtures.ConnectionCourierBotDeletedID, "courier_old_bot")
			env.Telegram.SetWebhookURL(fixtures.ConnectionCourierBotDeletedID, hookURLOf(env, fixtures.IntegrationCourierBotDeletedIngestKey))
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
			form := fakeIntegrationChannelForm(gofakeit.New(1), "telegram", siteapi.IntegrationChannelTelegram, fixtures.ConnectionCourierBotDeletedID, siteapi.SiteSenderValues{"username": "courier_old_bot"})

			created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			registered := webhookURLs(env.Telegram.RequestsOf(telegramtest.SetWebhook))
			assert.Equal(t, []string{created.HookURL}, registered)
			// test writes: the release of the deleted Integration's webhook comes after the bot is connected again: the order is the rule under test
			err = testhelper.Module[*integrations.Module](env).ReleaseWebhook(t.Context(), scoped.New(env.DB, fixtures.CourierID), fixtures.IntegrationCourierBotDeletedID)
			require.NoError(t, err)
			released := env.Telegram.RequestsOf(telegramtest.DeleteWebhook)
			assert.Empty(t, released, "the new Integration keeps the bot's webhook")
			stored, err := env.Unscoped.Integration.Get(t.Context(), testhelper.Key(created.ID))
			require.NoError(t, err)
			assert.Equal(t, new(int64(fixtures.ConnectionCourierBotDeletedID)), stored.ConnectionID)
		})
	}
}

// A deleted Telegram Integration is read-only: a change of it is refused without asking the bot.
func TestSiteTelegramDeletedIntegrationTouchesNoBot(t *testing.T) {
	workspace, id := eid(fixtures.CourierID), eid(fixtures.IntegrationCourierBotDeletedID)
	for name, change := range map[string]func(context.Context, *siteapi.Client) error{
		"enable": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(true)}, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: id})
			return err
		},
		"rotate the key": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SiteIntegrationsCreateKeyRotation(ctx, siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: workspace, IntegrationID: id})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			courierBot(env, fixtures.ConnectionCourierBotDeletedID, "courier_old_bot")
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)

			err := change(t.Context(), cora)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			calls := env.Telegram.Requests()
			assert.Empty(t, calls)
		})
	}
}

// A token Telegram does not accept is refused when the account is saved, so no Connection is left to
// connect a sender to.
func TestSiteTelegramRefusesATokenTelegramDoesNotAccept(t *testing.T) {
	for name, tc := range map[string]struct{ token, field string }{
		"unknown to Telegram": {"3900199:AAfixturetokennobodyissued000000000", "authorization"},
		"not shaped like one": {"not-a-token", "authorization.secrets.token"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			courierBot(env, fixtures.ConnectionCourierBotID, "courier_bot")
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
			sender := firstSenderOf("telegram", siteapi.IntegrationChannelTelegram, siteapi.SiteSenderValues{})
			form := fakeIntegrationAccountForm(gofakeit.New(1), "telegram", testhelper.SiteAccess(nil, map[string]string{"token": tc.token}), sender)

			_, err := cora.SiteConnectionsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, tc.field)
			saved, err := scoped.New(env.DB, fixtures.CourierID).Connection().Query().Where(connection.Name(string(form.Name))).Exist(t.Context())
			require.NoError(t, err)
			assert.False(t, saved)
		})
	}
}

func TestSiteTelegramRefusesABotWhoseWebhookTelegramRefuses(t *testing.T) {
	env := testhelper.Setup(t)
	courierBot(env, fixtures.ConnectionCourierBotFreeID, "courier_news_bot")
	env.Telegram.FailOnce(telegramtest.SetWebhook, telegramtest.BadWebhook)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
	form := fakeIntegrationChannelForm(gofakeit.New(1), "telegram", siteapi.IntegrationChannelTelegram, fixtures.ConnectionCourierBotFreeID, siteapi.SiteSenderValues{})

	_, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields["config"], "Telegram")
	senders := integrationsOn(t, env, fixtures.ConnectionCourierBotFreeID)
	assert.Empty(t, senders)
}

// A Telegram Integration takes no other adapter than its own and cannot lose it.
func TestSiteTelegramAdapterIsFixed(t *testing.T) {
	for name, tc := range map[string]struct {
		inbound siteapi.OptNilSiteInboundInput
		field   string
	}{
		"another adapter": {snsInbound(acmeTopic), "inbound.adapter"},
		"none":            {siteapi.OptNilSiteInboundInput{Set: true, Null: true}, "inbound"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierBotID)}
			form := &siteapi.SiteUpdateIntegrationInput{Inbound: tc.inbound}

			_, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, tc.field)
			stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierBotID)
			require.NoError(t, err)
			assert.Equal(t, "telegram", string(*stored.InboundAdapter))
		})
	}
}

func TestSiteTelegramTakesItsAdapterBackAsRead(t *testing.T) {
	env := testhelper.Setup(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierBotID)}
	form := &siteapi.SiteUpdateIntegrationInput{Inbound: createWith(inboundOf("telegram", nil, nil))}

	updated, err := cora.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.InboundResource{Adapter: "telegram", Values: siteapi.InboundValues{}, SecretsSet: []string{"secret"}, SecretsRetiring: []string{}}, updated.Inbound.Value)
	adapter, settings := storedInbound(t, env, fixtures.IntegrationCourierBotID)
	assert.Equal(t, "telegram", adapter)
	assert.Contains(t, settings, "fixture-courier-webhook-secret")
}

// A bot is one account of the whole Instance: the account schema's identity is its id, so another
// Workspace cannot authorize the same bot, nor the same bot under a rotated token.
func TestSiteTelegramRefusesAnotherWorkspacesAccountOfTheSameBot(t *testing.T) {
	for mode, options := range telegramExecutions() {
		for name, tokenOf := range map[string]func(*testhelper.TestEnv) string{
			"with its token": func(env *testhelper.TestEnv) string {
				return courierBot(env, fixtures.ConnectionCourierBotID, "courier_bot")
			},
			"with a rotated token": func(env *testhelper.TestEnv) string {
				return env.Telegram.AddBot(fixtures.ConnectionCourierBotID, "courier_bot")
			},
		} {
			t.Run(mode+"/"+name, func(t *testing.T) {
				env := testhelper.Setup(t, options...)
				pam := env.SiteActor(t, fixtures.PapermillOwnerEmail)
				params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.PapermillID)}
				sender := firstSenderOf("telegram", siteapi.IntegrationChannelTelegram, siteapi.SiteSenderValues{})
				form := fakeIntegrationAccountForm(gofakeit.New(1), "telegram", testhelper.SiteAccess(nil, map[string]string{"token": tokenOf(env)}), sender)

				_, err := pam.SiteConnectionsCreate(t.Context(), form, params)

				testhelper.SiteRefusal(t, err, http.StatusConflict)
				registered := env.Telegram.RequestsOf(telegramtest.SetWebhook)
				assert.Empty(t, registered)
				saved, err := scoped.New(env.DB, fixtures.PapermillID).Connection().Query().Where(connection.Name(string(form.Name))).Exist(t.Context())
				require.NoError(t, err)
				assert.False(t, saved)
			})
		}
	}
}
