package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const connectedTwilioNumber = "+12025550191"

func siteTwilioAccount(t *testing.T, c *siteapi.Client, workspace siteapi.EntityId, account twiliotest.Account, key twiliotest.APIKey) siteapi.EntityId {
	t.Helper()
	settings := siteapi.ConnectionSettings{"accountSid": account.SID, "authToken": account.AuthToken}
	if key.SID != "" {
		settings["apiKeySid"], settings["apiKeySecret"] = key.SID, key.Secret
	}
	// test writes: authorize the account against which this test verifies sender setup.
	row, err := c.SiteConnectionsCreate(t.Context(), &siteapi.CreateConnectionInput{
		Name: "Acme SMS", ProviderId: siteapi.NewOptString("twilio"), Authorization: settings,
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	return row.ID
}

func createTwilio(t *testing.T, c *siteapi.Client, workspace, connection siteapi.EntityId, kind string, from siteapi.SmsSender) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: assert callback registration or provider refusal when the sender is linked to the Connection.
	return c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewConnectedSmsConfigInputSiteCreateIntegrationConfigInputSum(
			siteapi.ConnectedSmsConfigInput{
				ConnectionId: connection, From: from,
				Dependencies: siteapi.NewOptIntegrationOptionDependencies(siteapi.IntegrationOptionDependencies{"senderKind": kind}),
			},
		)},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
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

func updateSqTwilio(t *testing.T, c *siteapi.Client, id siteapi.EntityId, in *siteapi.SiteUpdateIntegrationInput) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: the Twilio Integration update is the operation under test: the caller asserts that rotating the webhook secret leaves the send credential
	return c.SiteIntegrationsUpdate(t.Context(), in, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqTwilioID), ID: id})
}

func TestSiteTwilioRegistersCallbacksThroughTheConnection(t *testing.T) {
	for kind, sender := range map[string]func(*twiliotest.Server, twiliotest.Account) (string, string){
		"number": func(fixture *twiliotest.Server, account twiliotest.Account) (string, string) {
			return connectedTwilioNumber, fixture.AddNumber(account, connectedTwilioNumber)
		},
		"service": func(fixture *twiliotest.Server, account twiliotest.Account) (string, string) {
			sid := fixture.AddMessagingService(account)
			return sid, sid
		},
	} {
		t.Run(kind, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.SiteActor(t, fixtures.OwnerJohnEmail)
			workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
			account := env.Twilio.AddAccount()
			key := env.Twilio.AddAPIKey(account)
			from, sid := sender(env.Twilio, account)
			id := siteTwilioAccount(t, c, workspace, account, key)
			row, err := createTwilio(t, c, workspace, id, kind, siteapi.SmsSender(from))
			require.NoError(t, err)
			cfg, ok := row.Config.OneOf.GetConnectedSmsConfig()
			require.True(t, ok)
			assert.Equal(t, "twilio", row.Provider)
			assert.Equal(t, id, cfg.ConnectionId)
			assert.Equal(t, siteapi.SmsSender(from), cfg.From)
			assert.True(t, cfg.CallbacksSet)
			assert.Equal(t, row.HookUrl, env.Twilio.Webhooks(sid).Inbound)

			_, err = createTwilio(t, c, workspace, id, kind, siteapi.SmsSender(from))
			testhelper.SiteRefusal(t, err, http.StatusConflict)
			assert.Equal(t, row.HookUrl, env.Twilio.Webhooks(sid).Inbound)
		})
	}
}

func TestSiteTwilioLeavesTheAddressToCopyWhenTheKeyMayNotChangeTheNumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	account := env.Twilio.AddAccount()
	key := env.Twilio.AddAPIKey(account)
	env.Twilio.Forbid(env.Twilio.AddNumber(account, connectedTwilioNumber))

	id := siteTwilioAccount(t, c, workspace, account, key)
	row, err := createTwilio(t, c, workspace, id, "number", connectedTwilioNumber)
	require.NoError(t, err)
	cfg, ok := row.Config.OneOf.GetConnectedSmsConfig()
	require.True(t, ok)
	assert.False(t, cfg.CallbacksSet)
	assert.NotEmpty(t, row.HookUrl)
}

func TestSiteTwilioRefusesASenderTheConnectionDoesNotOwn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	account := env.Twilio.AddAccount()
	id := siteTwilioAccount(t, c, workspace, account, twiliotest.APIKey{})
	_, err := createTwilio(t, c, workspace, id, "number", "+14155552671")
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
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

// Twilio refuses the stored credentials, so the number cannot be pointed at a new hook: the old key stays.
func TestSiteTwilioKeepsTheKeyWhenItsCredentialsAreRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.SqTwilioID)
	sms := env.SqTwilio(t)
	env.Twilio.RevokeAPIKey(sms.Key)

	// test writes: the refused regeneration is the operation under test
	_, err := c.SiteIntegrationsRegenerateKey(t.Context(), siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: workspace, ID: sms.Integration.ID})

	refused := problemOf(t, err)
	assert.Contains(t, refused, "/config/secret")
	after := getIntegration(t, c, workspace, sms.Integration.ID)
	assert.Equal(t, sms.Integration.HookUrl, after.HookUrl)
	hooks := env.Twilio.Webhooks(sms.NumberSID)
	assert.Equal(t, sms.Integration.HookUrl, hooks.Inbound, "the number still reaches the old hook")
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
