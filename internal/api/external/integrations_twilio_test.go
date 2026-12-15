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

// twilioCreateInbound is the twilio adapter as a create writes it, twilioInbound as an update does.
func twilioCreateInbound(token string) externalapi.OptNilCreateInboundInput {
	return createWith(externalapi.NewCreateTwilioInboundInputCreateInboundInputSum(externalapi.CreateTwilioInboundInput{
		Adapter: externalapi.CreateTwilioInboundInputAdapterTwilio, AuthToken: externalapi.KeptSecret(token),
	}))
}

func twilioInbound(token string) externalapi.OptNilInboundInput {
	return externalapi.NewOptNilInboundInput(externalapi.InboundInput{OneOf: externalapi.NewTwilioInboundInputInboundInputSum(externalapi.TwilioInboundInput{
		Adapter: externalapi.TwilioInboundInputAdapterTwilio, AuthToken: externalapi.KeptSecret(token),
	})})
}

func twilioInboundOf(t *testing.T, r *externalapi.IntegrationResource) externalapi.TwilioInboundResource {
	t.Helper()
	require.False(t, r.Inbound.Null, "the Integration names an inbound adapter")
	in, ok := r.Inbound.Value.OneOf.GetTwilioInboundResource()
	require.True(t, ok)
	return in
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
			Name: "SMS", Config: externalTwilio(account, key, "wrongsecret"), Inbound: twilioCreateInbound(account.AuthToken),
		}, externalapi.IntegrationsCreateParams{})
		refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/config/secret")
	})

	row, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
		Name: "SMS", Config: externalTwilio(account, key, key.Secret), Inbound: twilioCreateInbound(account.AuthToken),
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
	readInbound := twilioInboundOf(t, &read.Response)
	assert.Equal(t, []externalapi.TwilioSecret{externalapi.TwilioSecretAuthToken}, readInbound.SecretsSet)
	written := testhelper.JSONOf(t, &read.Response)
	assert.NotContains(t, written, key.Secret)
	assert.NotContains(t, written, account.AuthToken)

	rotated, err := c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{Inbound: twilioInbound("rotatedauthtoken")},
		externalapi.IntegrationsUpdateParams{ID: row.Response.ID, IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, testhelper.Key(row.Response.ID)))})
	require.NoError(t, err)
	rotatedInbound := twilioInboundOf(t, &rotated.Response)
	assert.Equal(t, []externalapi.TwilioSecret{externalapi.TwilioSecretAuthToken}, rotatedInbound.SecretsRetiring)
	assert.Equal(t, read.Response.Config, rotated.Response.Config, "the send credential stays")

	err = c.IntegrationsDelete(t.Context(), externalapi.IntegrationsDeleteParams{ID: row.Response.ID})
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
		Inbound: twilioInbound(account.AuthToken),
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
		Name: "SMS", Config: externalTwilio(account, twiliotest.APIKey{Secret: key.Secret}, key.Secret), Inbound: twilioCreateInbound(account.AuthToken),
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

// The twilio adapter is a Twilio Integration's alone, and a Twilio Integration takes no other.
func TestExternalTwilioAdapterBelongsToTwilioIntegrationsAlone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	account := env.Twilio.AddAccount()
	env.Twilio.AddNumber(account, twilioNumber)
	sms, err := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{Name: "SMS", Config: externalTwilioAuthToken(account)}, externalapi.IntegrationsCreateParams{})
	require.NoError(t, err)
	sesTopic := externalapi.NewOptNilInboundInput(externalapi.InboundInput{OneOf: externalapi.NewSesInboundInputInboundInputSum(externalapi.SesInboundInput{
		Adapter: externalapi.SesInboundInputAdapterSes,
		Form: externalapi.SesFormInput{OneOf: externalapi.NewSesSnsFormInputSesFormInputSum(externalapi.SesSnsFormInput{
			Form: externalapi.SesSnsFormInputFormSns, Topic: "arn:aws:sns:eu-west-1:123456789012:acme-ses-events",
		})},
	})})

	_, other := c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{Inbound: sesTopic},
		externalapi.IntegrationsUpdateParams{ID: sms.Response.ID, IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, testhelper.Key(sms.Response.ID)))})
	_, taken := c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
		Name: "relay", Config: smtpInput("smtp.example.com"), Inbound: twilioCreateInbound("token"),
	}, externalapi.IntegrationsCreateParams{})

	otherRefused := testhelper.ExternalRefusal(t, other, http.StatusBadRequest)
	takenRefused := testhelper.ExternalRefusal(t, taken, http.StatusBadRequest)
	created := twilioInboundOf(t, &sms.Response)
	assert.Contains(t, testhelper.FieldDetails(otherRefused.Errors), "/inbound/adapter")
	assert.Contains(t, testhelper.FieldDetails(takenRefused.Errors), "/inbound/adapter")
	assert.Equal(t, []externalapi.TwilioSecret{externalapi.TwilioSecretAuthToken}, created.SecretsSet, "the Twilio Integration was created reading with its token")
}
