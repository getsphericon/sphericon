package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const twilioNumber = "+15017250604"

func externalTwilio(account twiliotest.Account, key twiliotest.APIKey, secret string) externalapi.CreateIntegrationConfigInput {
	return externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateTwilioApiKeyConfigInputCreateIntegrationConfigInputSum(externalapi.CreateTwilioApiKeyConfigInput{
		Kind: externalapi.CreateTwilioApiKeyConfigInputKindTwilioApiKey, AccountSid: account.SID,
		ApiKeySid: key.SID, Secret: externalapi.NewSecret(secret), From: twilioNumber,
	})}
}

func externalTwilioAuthToken(account twiliotest.Account) externalapi.CreateIntegrationConfigInput {
	return externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateTwilioAuthTokenConfigInputCreateIntegrationConfigInputSum(externalapi.CreateTwilioAuthTokenConfigInput{
		Kind: externalapi.CreateTwilioAuthTokenConfigInputKindTwilioAuthToken, AccountSid: account.SID,
		Secret: externalapi.NewSecret(account.AuthToken), From: twilioNumber,
	})}
}

func authToken(token string) externalapi.OptJsonObject {
	return externalapi.NewOptJsonObject(externalapi.JsonObject{"auth_token": []byte(`"` + token + `"`)})
}

// An API client connects, reads, rotates and archives a Twilio account as the app does (ADR 0016).
func TestExternalTwilioIntegrationLifecycle(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	account := env.Twilio.AddAccount()
	key := env.Twilio.AddAPIKey(account)
	number := env.Twilio.AddNumber(account, twilioNumber)

	t.Run("a bad key is refused", func(t *testing.T) {
		_, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
			Name: "SMS", Config: externalTwilio(account, key, "wrongsecret"), Params: authToken(account.AuthToken),
		}, externalapi.IntegrationsCreateParams{})
		refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/config/secret")
	})

	row, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
		Name: "SMS", Config: externalTwilio(account, key, key.Secret), Params: authToken(account.AuthToken),
		MaxPerSecond: externalapi.NewOptNilMaxPerSecond(10),
	}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.IntegrationChannelSMS, row.Response.Channel)
	assert.Equal(t, externalapi.IntegrationProviderTwilio, row.Response.Provider)
	assert.Equal(t, row.Response.HookUrl, env.Twilio.Webhooks(number).Inbound)
	assert.Equal(t, externalapi.NewNilInt32(10), row.Response.ProviderLimit.PerSecond.Limit, "the Provider limit is the user's")

	read, err := c.IntegrationsGet(t.Context(), externalapi.IntegrationsGetParams{ID: row.Response.ID})
	require.NoError(t, err)
	cfg, ok := read.Response.Config.OneOf.GetTwilioApiKeyConfig()
	require.True(t, ok)
	assert.Equal(t, account.SID, cfg.AccountSid)
	assert.Equal(t, key.SID, cfg.ApiKeySid)
	assert.Equal(t, externalapi.SmsFromKindNumber, cfg.FromKind)
	assert.JSONEq(t, `"********"`, string(read.Response.Params["auth_token"]))
	written := testhelper.JSONOf(t, &read.Response)
	assert.NotContains(t, written, key.Secret)
	assert.NotContains(t, written, account.AuthToken)

	rotated, err := c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{Params: authToken("rotatedauthtoken")},
		externalapi.IntegrationsUpdateParams{ID: row.Response.ID, IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, testhelper.Key(row.Response.ID)))})
	require.NoError(t, err)
	assert.Equal(t, []string{"auth_token"}, rotated.Response.SecretsRetiring)
	assert.Equal(t, read.Response.Config, rotated.Response.Config, "the send credential stays")

	_, err = c.IntegrationsDelete(t.Context(), externalapi.IntegrationsDeleteParams{ID: row.Response.ID})
	require.NoError(t, err)
}

// A Twilio account that sends with its Auth Token is its own kind, read back as it was written.
func TestExternalTwilioAuthTokenKindIsReadBackAndSwitchesOnAnUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	account := env.Twilio.AddAccount()
	key := env.Twilio.AddAPIKey(account)
	env.Twilio.AddNumber(account, twilioNumber)

	row, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{Name: "SMS", Config: externalTwilioAuthToken(account)}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	cfg, ok := row.Response.Config.OneOf.GetTwilioAuthTokenConfig()
	require.True(t, ok, "read back as twilioAuthToken, got %v", row.Response.Config.OneOf.Type)
	assert.Equal(t, account.SID, cfg.AccountSid)

	switched, err := c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{
		Config: externalapi.NewOptIntegrationConfigInput(externalapi.IntegrationConfigInput{OneOf: externalapi.NewTwilioApiKeyConfigInputIntegrationConfigInputSum(externalapi.TwilioApiKeyConfigInput{
			Kind: externalapi.TwilioApiKeyConfigInputKindTwilioApiKey, AccountSid: account.SID, ApiKeySid: key.SID, Secret: externalapi.KeptSecret(key.Secret), From: twilioNumber,
		})}),
		Params: authToken(account.AuthToken),
	}, externalapi.IntegrationsUpdateParams{ID: row.Response.ID, IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, testhelper.Key(row.Response.ID)))})
	require.NoError(t, err)
	_, ok = switched.Response.Config.OneOf.GetTwilioApiKeyConfig()
	assert.True(t, ok, "an update switches the credential by the kind")
}

// An API key without its SID is refused on its field, not taken as the Auth Token.
func TestExternalTwilioAPIKeyWithoutItsSIDIsRefusedOnItsField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	account := env.Twilio.AddAccount()
	key := env.Twilio.AddAPIKey(account)

	_, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
		Name: "SMS", Config: externalTwilio(account, twiliotest.APIKey{Secret: key.Secret}, key.Secret), Params: authToken(account.AuthToken),
	}, externalapi.IntegrationsCreateParams{})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/config/apiKeySid")
}

// An API key's secret is not an Auth Token: an update that switches the kind gives the secret again.
func TestExternalTwilioAnUpdateThatSwitchesTheKindRefusesABlankSecret(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	account := env.Twilio.AddAccount()
	env.Twilio.AddNumber(account, twilioNumber)
	row, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{Name: "SMS", Config: externalTwilioAuthToken(account)}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	key := env.Twilio.AddAPIKey(account)

	_, err = c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{
		Config: externalapi.NewOptIntegrationConfigInput(externalapi.IntegrationConfigInput{OneOf: externalapi.NewTwilioApiKeyConfigInputIntegrationConfigInputSum(externalapi.TwilioApiKeyConfigInput{
			Kind: externalapi.TwilioApiKeyConfigInputKindTwilioApiKey, AccountSid: account.SID, ApiKeySid: key.SID, From: twilioNumber,
		})}),
	}, externalapi.IntegrationsUpdateParams{ID: row.Response.ID, IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, testhelper.Key(row.Response.ID)))})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/config/secret")
}
