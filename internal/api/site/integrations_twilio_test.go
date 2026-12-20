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

// siteTwilioAccount saves the account with its first sender, a number or a Messaging service
// (kind) sending from from, as the Site API takes it, and returns the account's ID.
func siteTwilioAccount(t *testing.T, c *siteapi.Client, workspace siteapi.EntityId, account twiliotest.Account, key twiliotest.APIKey, kind, from string) (siteapi.EntityId, error) {
	t.Helper()
	settings := siteapi.ConnectionSettings{"accountSid": account.SID, "authToken": account.AuthToken}
	if key.SID != "" {
		settings["apiKeySid"], settings["apiKeySecret"] = key.SID, key.Secret
	}
	// test writes: authorize the account against which this test verifies sender setup.
	row, err := c.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "Acme SMS", ProviderId: "twilio", Authorization: settings,
		Sender: firstSenderOf("twilio", siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": from, "senderKind": kind}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	if err != nil {
		return "", err
	}
	return row.ID, nil
}

func createTwilio(t *testing.T, c *siteapi.Client, workspace, connection siteapi.EntityId, kind, from string) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: assert callback registration or provider refusal when the sender is linked to the Connection.
	return c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender("twilio", connection, siteapi.SiteSenderValues{"from": from, "senderKind": kind}),
		)},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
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
			id, err := siteTwilioAccount(t, c, workspace, account, key, kind, from)
			require.NoError(t, err)
			row := senderOfAccount(t.Context(), t, c, workspace, id)
			cfg, ok := row.Config.OneOf.GetSiteGenericConfig()
			require.True(t, ok)
			assert.Equal(t, "twilio", row.Provider)
			assert.Equal(t, id, cfg.ConnectionId.Or(""))
			assert.Equal(t, from, cfg.Values["from"])
			assert.Equal(t, siteapi.CallbackSetupRegistered, cfg.CallbackSetup.Or(""))
			assert.Equal(t, row.HookUrl, env.Twilio.Webhooks(sid).Inbound)

			_, err = createTwilio(t, c, workspace, id, kind, from)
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

	id, err := siteTwilioAccount(t, c, workspace, account, key, "number", connectedTwilioNumber)
	require.NoError(t, err)
	row := senderOfAccount(t.Context(), t, c, workspace, id)
	cfg, ok := row.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, siteapi.CallbackSetupManual, cfg.CallbackSetup.Or(""))
	assert.NotEmpty(t, row.HookUrl)
}

func TestSiteTwilioRefusesASenderTheConnectionDoesNotOwn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	account := env.Twilio.AddAccount()
	_, err := siteTwilioAccount(t, c, workspace, account, twiliotest.APIKey{}, "number", "+14155552671")
	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"/sender/config/values/from"}, webhookRefusalFields(refusal.Errors))
}

func TestSiteTwilioANewKeyRepointsTheNumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	sms := env.SqTwilio(t)

	row, err := c.SiteIntegrationsRegenerateKey(t.Context(), siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.SqTwilioID), IntegrationId: sms.Integration.ID})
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
	_, err := c.SiteIntegrationsRegenerateKey(t.Context(), siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: workspace, IntegrationId: sms.Integration.ID})

	refused := problemOf(t, err)
	assert.Contains(t, refused, "/config/connectionId")
	after := getIntegration(t, c, workspace, sms.Integration.ID)
	assert.Equal(t, sms.Integration.HookUrl, after.HookUrl)
	hooks := env.Twilio.Webhooks(sms.NumberSID)
	assert.Equal(t, sms.Integration.HookUrl, hooks.Inbound, "the number still reaches the old hook")
}
