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
	return externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateTwilioConfigInputCreateIntegrationConfigInputSum(externalapi.CreateTwilioConfigInput{
		Kind: externalapi.CreateTwilioConfigInputKindTwilio, AccountSid: account.SID,
		ApiKeySid: externalapi.NewOptNilString(key.SID), Secret: externalapi.NewSecret(secret), From: twilioNumber,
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
	cfg, ok := read.Response.Config.OneOf.GetTwilioConfig()
	require.True(t, ok)
	assert.Equal(t, account.SID, cfg.AccountSid)
	assert.Equal(t, key.SID, cfg.ApiKeySid.Value)
	assert.Equal(t, externalapi.SmsFromKindNumber, cfg.FromKind)
	assert.JSONEq(t, `"********"`, string(read.Response.Params["auth_token"]))
	written := testhelper.JSONOf(t, &read.Response)
	assert.NotContains(t, written, key.Secret)
	assert.NotContains(t, written, account.AuthToken)

	rotated, err := c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{Params: authToken("rotatedauthtoken")},
		externalapi.IntegrationsUpdateParams{ID: row.Response.ID, IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, int64(row.Response.ID)))})
	require.NoError(t, err)
	assert.Equal(t, []string{"auth_token"}, rotated.Response.SecretsRetiring)
	assert.Equal(t, read.Response.Config, rotated.Response.Config, "the send credential stays")

	_, err = c.IntegrationsDelete(t.Context(), externalapi.IntegrationsDeleteParams{ID: row.Response.ID})
	require.NoError(t, err)
}
