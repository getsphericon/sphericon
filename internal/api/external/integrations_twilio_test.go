package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const twilioNumber = "+12025550190"

func TestExternalTwilioIntegrationLifecycle(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	account := env.Twilio.AddAccount()
	key := env.Twilio.AddAPIKey(account)
	number := env.Twilio.AddNumber(account, twilioNumber)
	ctx := t.Context()
	// test writes: the Connection authorizes an account and saves its first sender, which is registered through the API.
	first := firstSenderOf("twilio", externalapi.IntegrationChannelSMS, externalapi.SenderValues{"from": twilioNumber, "senderKind": "number"})
	sender := first.Value
	sender.Name, sender.MaxPerSecond = "SMS", externalapi.NewOptNilMaxPerSecond(10)
	connection, err := c.ConnectionsCreate(ctx, &externalapi.CreateConnectionInput{
		Name: "Twilio account", ProviderId: "twilio",
		Authorization: externalapi.ConnectionSettings{
			"accountSid": account.SID, "authToken": account.AuthToken,
			"apiKeySid": key.SID, "apiKeySecret": key.Secret,
		},
		Sender: externalapi.NewOptFirstSenderInput(sender),
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)

	// A sender uses the Connection and exposes its webhook without account credentials.
	senders := sendersOf(ctx, t, c, connection.Response.ID)
	require.Equal(t, []string{"SMS"}, senderNames(senders))
	row := senders[0]
	assert.Equal(t, externalapi.IntegrationChannelSMS, row.Channel)
	assert.Equal(t, "twilio", row.Provider)
	assert.Equal(t, row.HookUrl, env.Twilio.Webhooks(number).Inbound)
	assert.Equal(t, externalapi.NewNilInt32(10), row.ProviderLimit.PerSecond.Limit)

	read, err := c.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{IntegrationId: row.ID})
	require.NoError(t, err)
	cfg, ok := read.Response.Config.OneOf.GetGenericConfig()
	require.True(t, ok)
	assert.Equal(t, connection.Response.ID, cfg.ConnectionId.Or(""))
	assert.Equal(t, externalapi.CallbackSetupRegistered, cfg.CallbackSetup.Or(""))
	serialized := testhelper.JSONOf(t, &read.Response)
	assert.NotContains(t, serialized, key.Secret)
	assert.NotContains(t, serialized, account.AuthToken)

	// test writes: the Integration prevents deleting the Connection until the sender is archived.
	deleteConnection := externalapi.ConnectionsDeleteParams{ConnectionId: connection.Response.ID}
	testhelper.ExternalRefusal(t, c.ConnectionsDelete(ctx, deleteConnection), http.StatusConflict)
	// test writes: deleting the sender releases that dependency.
	require.NoError(t, c.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{IntegrationId: row.ID}))
	// test writes: the Connection is now unused and can be removed.
	require.NoError(t, c.ConnectionsDelete(ctx, deleteConnection))
}
