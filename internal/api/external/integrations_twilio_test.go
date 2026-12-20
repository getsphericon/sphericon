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
	// test writes: the Connection authorizes an account whose sender is registered through the API.
	connection, err := c.ConnectionsCreate(ctx, &externalapi.CreateConnectionInput{
		Name: "Twilio account", ProviderId: "twilio",
		Authorization: externalapi.ConnectionSettings{
			"accountSid": account.SID, "authToken": account.AuthToken,
			"apiKeySid": key.SID, "apiKeySecret": key.Secret,
		},
	}, externalapi.ConnectionsCreateParams{})
	require.NoError(t, err)

	// test writes: a sender uses the Connection and exposes its webhook without account credentials.
	row, err := c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
		Name: "SMS", Config: externalapi.CreateIntegrationConfigInput{
			OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(externalapi.GenericConfigInput{
				ProviderId: "twilio", ConnectionId: externalapi.NewOptEntityId(connection.Response.ID),
				Channel: externalapi.IntegrationChannelSMS, Values: externalapi.SenderValues{"from": twilioNumber, "senderKind": "number"},
			}),
		},
		MaxPerSecond: externalapi.NewOptNilMaxPerSecond(10),
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.IntegrationChannelSMS, row.Response.Channel)
	assert.Equal(t, "twilio", row.Response.Provider)
	assert.Equal(t, row.Response.HookUrl, env.Twilio.Webhooks(number).Inbound)
	assert.Equal(t, externalapi.NewNilInt32(10), row.Response.ProviderLimit.PerSecond.Limit)

	read, err := c.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{IntegrationId: row.Response.ID})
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
	require.NoError(t, c.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{IntegrationId: row.Response.ID}))
	// test writes: the Connection is now unused and can be removed.
	require.NoError(t, c.ConnectionsDelete(ctx, deleteConnection))
}
