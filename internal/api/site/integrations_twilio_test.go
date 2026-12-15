package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func createTwilio(t *testing.T, c *siteapi.Client, cfg *siteapi.SiteCreateIntegrationConfigInput, authToken string) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	in := &siteapi.SiteCreateIntegrationInput{Name: siteapi.NewOptName("Acme SMS"), Config: *cfg}
	if authToken != "" {
		in.Inbound = testhelper.TwilioCreateInbound(authToken)
	}
	// test writes: connecting a Twilio account is the operation under test: every caller asserts the address to copy or the refusal it relays
	return c.SiteIntegrationsCreate(t.Context(), in, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
}

func twilioInboundOf(t *testing.T, row *siteapi.SiteIntegrationResource) siteapi.SiteTwilioInbound {
	t.Helper()
	require.False(t, row.Inbound.Null, "the Integration names an inbound adapter")
	in, ok := row.Inbound.Value.OneOf.GetSiteTwilioInbound()
	require.True(t, ok)
	return in
}

func twilioConfigOf(t *testing.T, row *siteapi.SiteIntegrationResource) siteapi.SiteTwilioApiKeyConfig {
	t.Helper()
	cfg, ok := row.Config.OneOf.GetSiteTwilioApiKeyConfig()
	require.Truef(t, ok, "config is twilioApiKey, got %v", row.Config.OneOf.Type)
	return cfg
}

func twilioAuthTokenConfigOf(t *testing.T, row *siteapi.SiteIntegrationResource) siteapi.SiteTwilioAuthTokenConfig {
	t.Helper()
	cfg, ok := row.Config.OneOf.GetSiteTwilioAuthTokenConfig()
	require.Truef(t, ok, "config is twilioAuthToken, got %v", row.Config.OneOf.Type)
	return cfg
}

// connectTwilio adds an account with an API key and TwilioNumber to the fake REST API and connects it as
// an SMS Integration of Acme, as its owner does in the app: the operation the first test asserts.
func connectTwilio(t *testing.T, env *testhelper.TestEnv) testhelper.TwilioAccount {
	t.Helper()
	account := env.Twilio.AddAccount()
	key := env.Twilio.AddAPIKey(account)
	number := env.Twilio.AddNumber(account, testhelper.TwilioNumber)
	// test writes: connecting the account is the operation under test.
	row, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name:    siteapi.NewOptName("Acme SMS"),
		Config:  testhelper.SiteTwilio(account.SID, key.SID, key.Secret, testhelper.TwilioNumber),
		Inbound: testhelper.TwilioCreateInbound(account.AuthToken),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	return testhelper.TwilioAccount{Integration: row, Account: account, Key: key, NumberSID: number}
}

// saveSqTwilio is saveCredentials for SqTwilio, and updateSqTwilio is updateTelegram for it.
func saveSqTwilio(t *testing.T, c *siteapi.Client, id siteapi.EntityId, cfg *siteapi.SiteIntegrationConfigInput) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: saving the Twilio credentials is the operation under test: every caller asserts the credential it switches to or the refusal of a blank secret
	return c.SiteIntegrationsSaveCredentials(t.Context(), &siteapi.SiteSaveIntegrationCredentialsInput{Config: *cfg},
		siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqTwilioID), ID: id})
}

func updateSqTwilio(t *testing.T, c *siteapi.Client, id siteapi.EntityId, in *siteapi.SiteUpdateIntegrationInput) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: the Twilio Integration update is the operation under test: the caller asserts that rotating the webhook secret leaves the send credential
	return c.SiteIntegrationsUpdate(t.Context(), in, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqTwilioID), ID: id})
}

func TestSiteTwilioConnectsANumberWithAnAPIKey(t *testing.T) {
	env := testhelper.Setup(t)

	sms := connectTwilio(t, env)

	row := sms.Integration
	assert.Equal(t, siteapi.IntegrationChannelSMS, row.Channel)
	assert.Equal(t, siteapi.IntegrationProviderTwilio, row.Provider)
	_, isTwilio := row.Inbound.Value.OneOf.GetSiteTwilioInbound()
	assert.True(t, isTwilio, "it reads its callbacks with the twilio adapter")
	cfg := twilioConfigOf(t, row)
	assert.Equal(t, sms.Account.SID, cfg.AccountSid)
	assert.Equal(t, sms.Key.SID, cfg.ApiKeySid)
	assert.Equal(t, testhelper.TwilioNumber, cfg.From)
	assert.Equal(t, siteapi.SmsFromKindNumber, cfg.FromKind)
	assert.True(t, cfg.CallbacksSet)
	inbound := twilioInboundOf(t, row)
	assert.Equal(t, []siteapi.TwilioSecret{siteapi.TwilioSecretAuthToken}, inbound.SecretsSet, "the read says the webhook secret is set, and never its value")
	assert.True(t, row.ProviderLimit.PerSecond.Limit.Null, "no Provider limit is read from Twilio")
	hooks := env.Twilio.Webhooks(sms.NumberSID)
	assert.Equal(t, row.HookUrl, hooks.Inbound, "the number's inbound messages reach the hook")
}

func TestSiteTwilioPointsAMessagingServiceAtTheHook(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	account := env.Twilio.AddAccount()
	service := env.Twilio.AddMessagingService(account)

	row, err := createTwilio(t, c, new(testhelper.SiteTwilio(account.SID, "", account.AuthToken, service)), account.AuthToken)
	require.NoError(t, err)

	cfg := twilioAuthTokenConfigOf(t, row)
	assert.Equal(t, siteapi.SmsFromKindMessagingService, cfg.FromKind)
	assert.True(t, cfg.CallbacksSet)
	hooks := env.Twilio.Webhooks(service)
	assert.Equal(t, row.HookUrl, hooks.Inbound)
	assert.Equal(t, row.HookUrl, hooks.Status)
	assert.Equal(t, "false", hooks.UseInboundWebhookOnNumber, "the service's webhook is the one Twilio calls")
}

func TestSiteTwilioAnAlphanumericSenderLeavesTheAddressToCopy(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	account := env.Twilio.AddAccount()
	number := env.Twilio.AddNumber(account, testhelper.TwilioNumber)
	service := env.Twilio.AddMessagingService(account)

	row, err := createTwilio(t, c, new(testhelper.SiteTwilio(account.SID, "", account.AuthToken, "Acme Shop")), account.AuthToken)
	require.NoError(t, err)

	cfg := twilioAuthTokenConfigOf(t, row)
	assert.Equal(t, siteapi.SmsFromKindAlphanumeric, cfg.FromKind)
	assert.False(t, cfg.CallbacksSet)
	numberHooks := env.Twilio.Webhooks(number)
	serviceHooks := env.Twilio.Webhooks(service)
	assert.Equal(t, twiliotest.Webhooks{}, numberHooks, "nothing is changed in the account")
	assert.Equal(t, twiliotest.Webhooks{}, serviceHooks, "nothing is changed in the account")
}

func TestSiteTwilioLeavesTheAddressToCopyWhenTheKeyMayNotChangeTheNumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	account := env.Twilio.AddAccount()
	key := env.Twilio.AddAPIKey(account)
	env.Twilio.Forbid(env.Twilio.AddNumber(account, testhelper.TwilioNumber))

	row, err := createTwilio(t, c, new(testhelper.SiteTwilio(account.SID, key.SID, key.Secret, testhelper.TwilioNumber)), account.AuthToken)
	require.NoError(t, err)

	cfg := twilioConfigOf(t, row)
	assert.False(t, cfg.CallbacksSet)
}

func TestSiteTwilioRefusesWhatTwilioRefuses(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	account := env.Twilio.AddAccount()
	key := env.Twilio.AddAPIKey(account)
	env.Twilio.AddNumber(account, testhelper.TwilioNumber)
	revoked := env.Twilio.AddAPIKey(account)
	env.Twilio.RevokeAPIKey(revoked)

	cases := []struct {
		name  string
		cfg   siteapi.SiteCreateIntegrationConfigInput
		token string
		field string
	}{
		{"a wrong secret", testhelper.SiteTwilio(account.SID, key.SID, "wrongsecret", testhelper.TwilioNumber), account.AuthToken, "/config/secret"},
		{"a revoked key", testhelper.SiteTwilio(account.SID, revoked.SID, revoked.Secret, testhelper.TwilioNumber), account.AuthToken, "/config/secret"},
		{"a number the account does not have", testhelper.SiteTwilio(account.SID, key.SID, key.Secret, "+14155552671"), account.AuthToken, "/config/from"},
		{"a Messaging Service the account does not have", testhelper.SiteTwilio(account.SID, key.SID, key.Secret, "MG00000000000000000000000000000000"), account.AuthToken, "/config/from"},
		{"an Account SID of the wrong shape", testhelper.SiteTwilio("AC123", key.SID, key.Secret, testhelper.TwilioNumber), account.AuthToken, "/config/accountSid"},
		{"a sender that is none", testhelper.SiteTwilio(account.SID, key.SID, key.Secret, "not a sender!"), account.AuthToken, "/config/from"},
		{"no Auth Token for the callbacks", testhelper.SiteTwilio(account.SID, key.SID, key.Secret, testhelper.TwilioNumber), "", "/inbound/authToken"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := createTwilio(t, c, &tc.cfg, tc.token)
			errs := problemOf(t, err)
			assert.Contains(t, errs, tc.field)
		})
	}

	list, err := c.SiteIntegrationsList(t.Context(), siteapi.SiteIntegrationsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	accounts := lo.Filter(list, func(row siteapi.SiteIntegrationResource, _ int) bool {
		return row.Provider == siteapi.IntegrationProviderTwilio
	})
	accountIDs := integrationIDs(accounts)
	assert.Equal(t, []int64{fixtures.IntegrationAcmeSmsID}, accountIDs, "a refused connect saved nothing: only the fixture account is there")
}

func TestSiteTwilioRotatingTheWebhookSecretLeavesTheSendCredential(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	sms := env.SqTwilio(t)

	row, err := updateSqTwilio(t, c, sms.Integration.ID, &siteapi.SiteUpdateIntegrationInput{
		Inbound: testhelper.TwilioInbound("rotatedauthtoken"),
	})
	require.NoError(t, err)

	rotating := twilioInboundOf(t, row)
	assert.Equal(t, []siteapi.TwilioSecret{siteapi.TwilioSecretAuthToken}, rotating.SecretsRetiring, "the old Auth Token stays accepted until retired")
	before := twilioConfigOf(t, sms.Integration)
	after := twilioConfigOf(t, row)
	assert.Equal(t, before, after, "the send credential is untouched")
	hooks := env.Twilio.Webhooks(sms.NumberSID)
	assert.Equal(t, row.HookUrl, hooks.Inbound, "the number still reaches the same hook")

	t.Run("the stored secret still reaches Twilio", func(t *testing.T) {
		service := env.Twilio.AddMessagingService(sms.Account)

		row, err := saveSqTwilio(t, c, sms.Integration.ID, new(testhelper.SiteSaveTwilio(sms.Account.SID, sms.Key.SID, "", service)))
		require.NoError(t, err)

		cfg := twilioConfigOf(t, row)
		assert.Equal(t, service, cfg.From)
		hooks := env.Twilio.Webhooks(service)
		assert.Equal(t, row.HookUrl, hooks.Inbound)
	})

	t.Run("a blank secret is not kept for another key", func(t *testing.T) {
		other := env.Twilio.AddAPIKey(sms.Account)

		_, err := saveSqTwilio(t, c, sms.Integration.ID, new(testhelper.SiteSaveTwilio(sms.Account.SID, other.SID, "", testhelper.TwilioNumber)))

		problem := problemOf(t, err)
		assert.Contains(t, problem, "/config/secret")
	})

	t.Run("a revoked key is refused on update", func(t *testing.T) {
		env.Twilio.RevokeAPIKey(sms.Key)

		_, err := saveSqTwilio(t, c, sms.Integration.ID, new(testhelper.SiteSaveTwilio(sms.Account.SID, sms.Key.SID, sms.Key.Secret, testhelper.TwilioNumber)))

		problem := problemOf(t, err)
		assert.Contains(t, problem, "/config/secret")
	})
}

func TestSiteTwilioANewKeyRepointsTheNumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	sms := env.SqTwilio(t)

	row, err := c.SiteIntegrationsRegenerateKey(t.Context(), siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqTwilioID), ID: sms.Integration.ID})
	require.NoError(t, err)

	assert.NotEqual(t, sms.Integration.HookUrl, row.HookUrl)
	hooks := env.Twilio.Webhooks(sms.NumberSID)
	assert.Equal(t, row.HookUrl, hooks.Inbound)
}

func TestSiteTwilioAnAPIKeyWithoutItsSIDIsRefusedOnItsField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	account := env.Twilio.AddAccount()
	key := env.Twilio.AddAPIKey(account)
	env.Twilio.AddNumber(account, testhelper.TwilioNumber)

	_, err := createTwilio(t, c, new(testhelper.SiteTwilioAPIKey(account.SID, "", key.Secret, testhelper.TwilioNumber)), account.AuthToken)

	problem := problemOf(t, err)
	assert.Contains(t, problem, "/config/apiKeySid")
}

func TestSiteTwilioASaveSwitchesTheCredentialByTheKindAndKeepsTheStoredSecret(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	sms := env.SqTwilio(t)

	toToken, err := saveSqTwilio(t, c, sms.Integration.ID, new(testhelper.SiteSaveTwilio(sms.Account.SID, "", sms.Account.AuthToken, testhelper.TwilioNumber)))
	require.NoError(t, err)
	tokenCfg := twilioAuthTokenConfigOf(t, toToken)
	assert.Equal(t, sms.Account.SID, tokenCfg.AccountSid, "read back as the Auth Token kind")

	// The Auth Token is stored: saved again as read, with a blank secret, it keeps it.
	again, err := saveSqTwilio(t, c, sms.Integration.ID, new(testhelper.SiteSaveTwilio(sms.Account.SID, "", "", testhelper.TwilioNumber)))
	require.NoError(t, err)
	againCfg := twilioAuthTokenConfigOf(t, again)
	assert.Equal(t, sms.Account.SID, againCfg.AccountSid)

	toKey, err := saveSqTwilio(t, c, sms.Integration.ID, new(testhelper.SiteSaveTwilio(sms.Account.SID, sms.Key.SID, sms.Key.Secret, testhelper.TwilioNumber)))
	require.NoError(t, err)
	keyCfg := twilioConfigOf(t, toKey)
	assert.Equal(t, sms.Key.SID, keyCfg.ApiKeySid, "read back as the API key kind")
}

// An API key's secret is not an Auth Token: a save that switches the kind gives the secret again.
func TestSiteTwilioASaveThatSwitchesTheKindRefusesABlankSecret(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	sms := env.SqTwilio(t)

	_, err := saveSqTwilio(t, c, sms.Integration.ID, new(testhelper.SiteSaveTwilio(sms.Account.SID, "", "", testhelper.TwilioNumber)))

	problem := problemOf(t, err)
	assert.ElementsMatch(t, []string{"/config/secret"}, lo.Keys(problem))
}

func TestSiteTwilioAdapterBelongsToTwilioIntegrationsAlone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, other := createSES(t, c, testhelper.TwilioCreateInbound("token"))
	sms := env.AcmeTwilio(t)
	_, ses := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{Inbound: snsInboundUpdate(acmeTopic)},
		siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: sms.Integration.ID})
	_, cleared := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{Inbound: siteapi.OptNilSiteInboundInput{Set: true, Null: true}},
		siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: sms.Integration.ID})

	otherProblem, sesProblem := problemOf(t, other), problemOf(t, ses)
	assert.Contains(t, otherProblem, "/inbound/adapter", "an SES Integration refuses the twilio adapter")
	assert.Contains(t, sesProblem, "/inbound/adapter", "a Twilio Integration refuses another adapter")
	assert.Error(t, cleared, "a Twilio Integration keeps its adapter")
}
