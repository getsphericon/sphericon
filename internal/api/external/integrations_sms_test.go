package external_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"

	"github.com/brianvoe/gofakeit/v7"

	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const connectedNumber = "+12025550190"

// A Connection authorizes an account and saves its first sender, whose webhook is registered with
// the Provider.
func TestExternalSMSAccountIsConnectedWithItsSenderAndWebhook(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	first := firstSenderOf(testhelper.SMSProviderID, externalapi.IntegrationChannelSMS, externalapi.SenderValues{"from": connectedNumber, "senderKind": "number"})
	form := &externalapi.CreateConnectionInput{
		Name: externalapi.Name(gofakeit.New(1).Company()), ProviderID: testhelper.SMSProviderID, Authorization: testhelper.ExternalAccess(testhelper.SMSAccount()), Sender: first,
	}

	connection, err := manager.ConnectionsCreate(t.Context(), form, externalapi.ConnectionsCreateParams{})

	require.NoError(t, err)
	sender := env.Unscoped.Integration.Query().Where(integration.ConnectionID(testhelper.Key(connection.Response.ID))).OnlyX(t.Context())
	assert.Equal(t, channels.SMS, sender.Channel)
	hooks := env.SMS.HookURLs()
	assert.Equal(t, []string{paths.HookEndpoint.Link(sender.IngestKey).On(origin.Origin(env.AppURL))}, hooks)
}

// A sender uses the Connection and exposes its webhook without account credentials.
func TestExternalSMSIntegrationIsReadWithoutTheAccountCredentials(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)
	params := externalapi.IntegrationsGetParams{IntegrationID: entityIDString(fixtures.IntegrationAcmeSmsID)}

	read, err := reader.IntegrationsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.IntegrationChannelSMS, read.Response.Channel)
	assert.Equal(t, testhelper.SMSProviderID, read.Response.Provider)
	config, ok := read.Response.Config.OneOf.GetGenericConfig()
	require.True(t, ok)
	stored := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSmsID)
	require.NotNil(t, stored.ConnectionID)
	assert.Equal(t, externalapi.NewOptEntityID(entityIDString(*stored.ConnectionID)), config.ConnectionID)
	assert.Equal(t, externalapi.NewOptCallbackSetup(externalapi.CallbackSetupRegistered), config.CallbackSetup)
	account := env.Unscoped.Connection.GetX(t.Context(), *stored.ConnectionID)
	secrets, err := env.Cipher.Decrypt(account.AuthorizationEncrypted)
	require.NoError(t, err)
	var values map[string]string
	require.NoError(t, json.Unmarshal(secrets, &values))
	serialized := testhelper.JSONOf(t, &read.Response)
	for _, value := range values {
		assert.NotContains(t, serialized, value)
	}
}

// The Integration prevents deleting the Connection while the sender is there.
func TestExternalConnectionWithASenderIsNotDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	stored := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSmsID)
	params := externalapi.ConnectionsDeleteParams{ConnectionID: entityIDString(*stored.ConnectionID)}

	err := manager.ConnectionsDelete(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	account := env.Unscoped.Connection.GetX(t.Context(), *stored.ConnectionID)
	assert.Nil(t, account.DiscardedAt)
}

// A deleted sender releases that dependency: Harbor's retired one was the only sender of its account.
func TestExternalConnectionWhoseSenderIsDeletedIsDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.HarborID, apitokens.ScopeIntegrationsWrite))
	params := externalapi.ConnectionsDeleteParams{ConnectionID: entityIDString(fixtures.ConnectionHarborRetiredID)}

	err := manager.ConnectionsDelete(t.Context(), params)

	require.NoError(t, err)
	account := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionHarborRetiredID)
	assert.NotNil(t, account.DiscardedAt)
}
