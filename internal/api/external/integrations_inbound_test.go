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

// The Inbound adapter of an Integration (ADR 0254) through /api: the typed `inbound` object with
// one variant per adapter, read back, switched and refused as on the Site API.

func createWith(sum externalapi.CreateInboundInputSum) externalapi.OptNilCreateInboundInput {
	return externalapi.NewOptNilCreateInboundInput(externalapi.CreateInboundInput{OneOf: sum})
}

func snsInbound(topic string) externalapi.OptNilCreateInboundInput {
	return createWith(externalapi.NewCreateSesInboundInputCreateInboundInputSum(externalapi.CreateSesInboundInput{
		Adapter: externalapi.CreateSesInboundInputAdapterSes,
		Form: externalapi.CreateSesFormInput{OneOf: externalapi.NewSesSnsFormInputCreateSesFormInputSum(externalapi.SesSnsFormInput{
			Form: externalapi.SesSnsFormInputFormSns, Topic: externalapi.SnsTopicArn(topic),
		})},
	}))
}

func TestExternalIntegrationsSESTakesTheSesAdapterInItsSnsForm(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	const topic = "arn:aws:sns:eu-west-1:123456789012:ses-events"
	create := func(inbound externalapi.OptNilCreateInboundInput) (*externalapi.IntegrationResourceHeaders, error) {
		return c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
			Name:    externalapi.Name("SES inbound"),
			Config:  externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateSesConfigInputCreateIntegrationConfigInputSum(sesConfig())},
			Inbound: inbound,
		}, externalapi.IntegrationsCreateParams{})
	}

	_, noTopic := create(snsInbound(""))
	refused := testhelper.ExternalRefusal(t, noTopic, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/inbound/form/topic")

	created, err := create(snsInbound(topic))
	require.NoError(t, err)
	ses, ok := created.Response.Inbound.Value.OneOf.GetSesInboundResource()
	require.True(t, ok, "the inbound object is the ses variant")
	sns, ok := ses.Form.OneOf.GetSesSnsFormResource()
	require.True(t, ok, "the form is sns")
	assert.Equal(t, topic, sns.Topic)

	cleared, err := c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Inbound: externalapi.OptNilInboundInput{Set: true, Null: true}},
		externalapi.IntegrationsUpdateParams{ID: created.Response.ID, IfMatch: created.ETag})
	require.NoError(t, err)
	assert.True(t, cleared.Response.Inbound.Null)
}

func TestExternalIntegrationsSESTakesTheSesAdapterInItsEventPublishingForm(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	create := func(user, secret string) (*externalapi.IntegrationResourceHeaders, error) {
		in := externalapi.CreateSesInboundInput{
			Adapter: externalapi.CreateSesInboundInputAdapterSes,
			Form: externalapi.CreateSesFormInput{OneOf: externalapi.NewCreateSesEventPublishingFormInputCreateSesFormInputSum(externalapi.CreateSesEventPublishingFormInput{
				Form: externalapi.CreateSesEventPublishingFormInputFormEventPublishing, User: externalapi.BasicAuthUser(user), Secret: externalapi.NewSecret(secret),
			})},
		}
		return c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
			Name:    externalapi.Name("SES event publishing"),
			Config:  externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewCreateSesConfigInputCreateIntegrationConfigInputSum(sesConfig())},
			Inbound: createWith(externalapi.NewCreateSesInboundInputCreateInboundInputSum(in)),
		}, externalapi.IntegrationsCreateParams{})
	}

	_, noUser := create("", "pw")
	_, noPassword := create("hook", "")
	created, err := create("hook", "pw")

	noUserFields := testhelper.FieldDetails(testhelper.ExternalRefusal(t, noUser, http.StatusBadRequest).Errors)
	noPasswordFields := testhelper.FieldDetails(testhelper.ExternalRefusal(t, noPassword, http.StatusBadRequest).Errors)
	assert.Contains(t, noUserFields, "/inbound/form/user")
	assert.Contains(t, noPasswordFields, "/inbound/form/secret")
	require.NoError(t, err)
	ses, ok := created.Response.Inbound.Value.OneOf.GetSesInboundResource()
	require.True(t, ok)
	ep, ok := ses.Form.OneOf.GetSesEventPublishingFormResource()
	require.True(t, ok, "the form is eventPublishing")
	assert.Equal(t, "hook", ep.User)
	assert.Equal(t, []externalapi.SesEventPublishingSecret{externalapi.SesEventPublishingSecretSecret}, ep.SecretsSet)
}

func TestExternalIntegrationsSMTPTakesTheGenericAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	secret := testhelper.SigningSecret("generic-0123456789")
	generic := func(secret string, reports ...externalapi.GenericReport) externalapi.OptNilCreateInboundInput {
		if reports == nil {
			reports = []externalapi.GenericReport{}
		}
		return createWith(externalapi.NewCreateGenericInboundInputCreateInboundInputSum(externalapi.CreateGenericInboundInput{
			Adapter: externalapi.CreateGenericInboundInputAdapterGeneric, Secret: externalapi.NewSecret(secret), Reports: reports,
		}))
	}
	create := func(inbound externalapi.OptNilCreateInboundInput) (*externalapi.IntegrationResourceHeaders, error) {
		return c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
			Name: externalapi.Name("Generic inbound"), Config: smtpInput("relay.example.com"), Inbound: inbound,
		}, externalapi.IntegrationsCreateParams{})
	}

	_, noSecret := create(generic("", externalapi.GenericReportComplaint))
	noSecretFields := testhelper.FieldDetails(testhelper.ExternalRefusal(t, noSecret, http.StatusBadRequest).Errors)
	assert.Contains(t, noSecretFields, "/inbound/secret")
	_, repeated := create(generic(secret, externalapi.GenericReportDelivery, externalapi.GenericReportDelivery))
	repeatedFields := testhelper.FieldDetails(testhelper.ExternalRefusal(t, repeated, http.StatusBadRequest).Errors)
	assert.Contains(t, repeatedFields, "/inbound/reports")

	created, err := create(generic(secret, externalapi.GenericReportDelivery))
	require.NoError(t, err)
	got, ok := created.Response.Inbound.Value.OneOf.GetGenericInboundResource()
	require.True(t, ok, "the inbound object is the generic variant")
	assert.Equal(t, []externalapi.GenericReport{externalapi.GenericReportDelivery}, got.Reports)
	assert.Equal(t, []externalapi.GenericSecret{externalapi.GenericSecretSecret}, got.SecretsSet)
}

func TestExternalIntegrationsSMTPTakesThePostmarkAndMailgunAdapters(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	create := func(inbound externalapi.CreateInboundInputSum) (*externalapi.IntegrationResourceHeaders, error) {
		return c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{
			Name: externalapi.Name("Relay"), Config: smtpInput("smtp.relay.test"), Inbound: createWith(inbound),
		}, externalapi.IntegrationsCreateParams{})
	}
	postmarkIn := func(secret string) externalapi.CreateInboundInputSum {
		return externalapi.NewCreatePostmarkInboundInputCreateInboundInputSum(externalapi.CreatePostmarkInboundInput{
			Adapter: externalapi.CreatePostmarkInboundInputAdapterPostmark, User: "pm-user", Secret: externalapi.NewSecret(secret),
		})
	}

	_, noPassword := create(postmarkIn(""))
	postmark, err := create(postmarkIn("pm-password"))
	require.NoError(t, err)
	mailgun, err := create(externalapi.NewCreateMailgunInboundInputCreateInboundInputSum(externalapi.CreateMailgunInboundInput{
		Adapter: externalapi.CreateMailgunInboundInputAdapterMailgun, SigningKey: externalapi.NewSecret("key-0123456789"),
	}))
	require.NoError(t, err)

	noPasswordFields := testhelper.FieldDetails(testhelper.ExternalRefusal(t, noPassword, http.StatusBadRequest).Errors)
	assert.Contains(t, noPasswordFields, "/inbound/secret")
	pm, ok := postmark.Response.Inbound.Value.OneOf.GetPostmarkInboundResource()
	require.True(t, ok)
	assert.Equal(t, "pm-user", pm.User)
	assert.Equal(t, []externalapi.PostmarkSecret{externalapi.PostmarkSecretSecret}, pm.SecretsSet)
	mg, ok := mailgun.Response.Inbound.Value.OneOf.GetMailgunInboundResource()
	require.True(t, ok)
	assert.Equal(t, []externalapi.MailgunSecret{externalapi.MailgunSecretSigningKey}, mg.SecretsSet)
}
