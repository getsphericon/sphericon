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

// The Inbound adapter of an Integration (ADR 0254, ADR 0319) through /api: one generic `inbound`
// object, the adapter's name and its values, read back, switched and refused as on the Site API.

func inboundWith(adapter string, values map[string]string) externalapi.OptNilInboundInput {
	return externalapi.NewOptNilInboundInput(externalapi.InboundInput{Adapter: adapter, Values: externalapi.InboundValues(values)})
}

func TestExternalIntegrationsSESTakesTheSnsAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	const topic = "arn:aws:sns:eu-west-1:123456789012:ses-events"
	sender := sesSender(sesAccount(t, c, ""))
	create := func(inbound externalapi.OptNilInboundInput) (*externalapi.IntegrationResourceHeaders, error) {
		return c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
			Name:    externalapi.Name("SES inbound"),
			Config:  externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(sender)},
			Inbound: inbound,
		}, externalapi.IntegrationsCreateParams{})
	}

	_, noTopic := create(inboundWith("sns", map[string]string{"topic": ""}))
	refused := testhelper.ExternalRefusal(t, noTopic, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/inbound/values/topic")

	created, err := create(inboundWith("sns", map[string]string{"topic": topic}))
	require.NoError(t, err)
	assert.Equal(t, "sns", created.Response.Inbound.Value.Adapter)
	assert.Equal(t, topic, created.Response.Inbound.Value.Values["topic"])

	cleared, err := c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Inbound: externalapi.OptNilInboundInput{Set: true, Null: true}},
		externalapi.IntegrationsUpdateParams{IntegrationId: created.Response.ID, IfMatch: created.ETag})
	require.NoError(t, err)
	assert.True(t, cleared.Response.Inbound.Null)
}

func TestExternalIntegrationsSESTakesTheEventPublishingAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	sender := sesSender(sesAccount(t, c, ""))
	create := func(user, secret string) (*externalapi.IntegrationResourceHeaders, error) {
		return c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
			Name:    externalapi.Name("SES event publishing"),
			Config:  externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(sender)},
			Inbound: inboundWith("eventPublishing", map[string]string{"user": user, "password": secret}),
		}, externalapi.IntegrationsCreateParams{})
	}

	_, noUser := create("", "pw")
	_, noPassword := create("hook", "")
	created, err := create("hook", "pw")

	noUserFields := testhelper.FieldDetails(testhelper.ExternalRefusal(t, noUser, http.StatusBadRequest).Errors)
	noPasswordFields := testhelper.FieldDetails(testhelper.ExternalRefusal(t, noPassword, http.StatusBadRequest).Errors)
	assert.Contains(t, noUserFields, "/inbound/values/user")
	assert.Contains(t, noPasswordFields, "/inbound/values/password")
	require.NoError(t, err)
	assert.Equal(t, "hook", created.Response.Inbound.Value.Values["user"])
	assert.Equal(t, []string{"password"}, created.Response.Inbound.Value.SecretsSet)
}

func TestExternalIntegrationsSMTPTakesThePostmarkAndMailgunAdapters(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	create := func(provider string, inbound externalapi.OptNilInboundInput) (*externalapi.IntegrationResourceHeaders, error) {
		return c.IntegrationsCreate(t.Context(), &externalapi.CreateIntegrationInput{
			Name: externalapi.Name("Relay"), Config: externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(
				genericSender(provider, smtpAccount(t, c, provider), "sender@acme.test"),
			)}, Inbound: inbound,
		}, externalapi.IntegrationsCreateParams{})
	}
	postmarkIn := func(secret string) externalapi.OptNilInboundInput {
		return inboundWith("postmark", map[string]string{"user": "pm-user", "password": secret})
	}

	_, noPassword := create("postmark", postmarkIn(""))
	postmark, err := create("postmark", postmarkIn("pm-password"))
	require.NoError(t, err)
	mailgun, err := create("mailgun", inboundWith("mailgun", map[string]string{"signingKey": "mailgun-signing-value"}))
	require.NoError(t, err)

	noPasswordFields := testhelper.FieldDetails(testhelper.ExternalRefusal(t, noPassword, http.StatusBadRequest).Errors)
	assert.Contains(t, noPasswordFields, "/inbound/values/password")
	assert.Equal(t, "pm-user", postmark.Response.Inbound.Value.Values["user"])
	assert.Equal(t, []string{"password"}, postmark.Response.Inbound.Value.SecretsSet)
	assert.Equal(t, []string{"signingKey"}, mailgun.Response.Inbound.Value.SecretsSet)
}
