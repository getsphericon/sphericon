package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/fixtures"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Inbound adapter of an Integration (ADR 0254, ADR 0319) through /api: one generic `inbound`
// object, the adapter's name and its values, read back, switched and refused as on the Site API.

func inboundWith(adapter string, values, secrets map[string]string) externalapi.OptNilInboundInput {
	return externalapi.NewOptNilInboundInput(externalapi.InboundInput{Adapter: adapter, Values: externalapi.InboundValues(values), Secrets: testhelper.ExternalSecrets(secrets)})
}

// inboundSender is the create body of a sender named name that reads its callbacks through inbound.
func inboundSender(name string, config externalapi.GenericConfigInput, inbound externalapi.OptNilInboundInput) *externalapi.CreateIntegrationInput {
	return &externalapi.CreateIntegrationInput{
		Name:    externalapi.Name(name),
		Config:  externalapi.CreateIntegrationConfigInput{OneOf: externalapi.NewGenericConfigInputCreateIntegrationConfigInputSum(config)},
		Inbound: inbound,
	}
}

const sesTopic = "arn:aws:sns:eu-west-1:123456789012:ses-events"

func TestExternalIntegrationsSESTakesTheSnsAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	form := inboundSender("SES inbound", sesSender(entityIDString(fixtures.ConnectionAcmeSesID)), inboundWith("sns", map[string]string{"topic": sesTopic}, nil))

	created, err := manager.IntegrationsCreate(t.Context(), form, externalapi.IntegrationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, "sns", created.Response.Inbound.Value.Adapter)
	assert.Equal(t, sesTopic, created.Response.Inbound.Value.Values["topic"])
	stored := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(created.Response.ID))
	assert.Equal(t, "sns", string(lo.FromPtr(stored.InboundAdapter)))
	assert.Equal(t, testhelper.ETag(stored.Revision), created.ETag, "the ETag an edit sends back")
}

func TestExternalIntegrationsInboundAdapterIsClearedByNull(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	form := &externalapi.UpdateIntegrationInput{Inbound: externalapi.OptNilInboundInput{Set: true, Null: true}}
	params := updateParams(t.Context(), t, env, entityIDString(fixtures.IntegrationAcmeSesID))

	cleared, err := manager.IntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, cleared.Response.Inbound.Null)
	stored := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSesID)
	assert.Empty(t, stored.InboundAdapter)
}

func TestExternalIntegrationsRefusesAnInboundAdapterAtItsField(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	ses, postmark := entityIDString(fixtures.ConnectionAcmeSesID), entityIDString(fixtures.ConnectionAcmePostmarkID)
	for name, tc := range map[string]struct {
		config  externalapi.GenericConfigInput
		inbound externalapi.OptNilInboundInput
		field   string
	}{
		"an SNS topic":                 {sesSender(ses), inboundWith("sns", map[string]string{"topic": ""}, nil), "/inbound/values/topic"},
		"an event publishing user":     {sesSender(ses), inboundWith("eventPublishing", map[string]string{"user": ""}, map[string]string{"password": "pw"}), "/inbound/values/user"},
		"an event publishing password": {sesSender(ses), inboundWith("eventPublishing", map[string]string{"user": "hook"}, map[string]string{"password": ""}), "/inbound/secrets/password"},
		"a password given among the plain values": {
			sesSender(ses), inboundWith("eventPublishing", map[string]string{"user": "hook", "password": "pw"}, nil), "/inbound/values/password",
		},
		"a Postmark password": {
			genericSender("postmark", postmark, "sender@acme.test"),
			inboundWith("postmark", map[string]string{"user": "pm-user"}, map[string]string{"password": ""}), "/inbound/secrets/password",
		},
	} {
		t.Run(name, func(t *testing.T) {
			form := inboundSender("Refused inbound", tc.config, tc.inbound)

			_, err := manager.IntegrationsCreate(t.Context(), form, externalapi.IntegrationsCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), tc.field)
			stored := env.Unscoped.Integration.Query().Where(integration.WorkspaceID(fixtures.AcmeID), integration.Name("Refused inbound")).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

func TestExternalIntegrationsSESTakesTheEventPublishingAdapter(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	form := inboundSender("SES event publishing", sesSender(entityIDString(fixtures.ConnectionAcmeSesID)),
		inboundWith("eventPublishing", map[string]string{"user": "hook"}, map[string]string{"password": "pw"}))

	created, err := manager.IntegrationsCreate(t.Context(), form, externalapi.IntegrationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, "hook", created.Response.Inbound.Value.Values["user"])
	assert.Equal(t, []string{"password"}, created.Response.Inbound.Value.SecretsSet)
	stored := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(created.Response.ID))
	assert.Equal(t, "eventPublishing", string(lo.FromPtr(stored.InboundAdapter)))
}

func TestExternalIntegrationsSMTPTakesThePostmarkAndMailgunAdapters(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	for name, tc := range map[string]struct {
		provider   string
		connection int64
		inbound    externalapi.OptNilInboundInput
		secrets    []string
	}{
		"postmark": {"postmark", fixtures.ConnectionAcmePostmarkID, inboundWith("postmark", map[string]string{"user": "pm-user"}, map[string]string{"password": "pm-password"}), []string{"password"}},
		"mailgun":  {"mailgun", fixtures.ConnectionAcmeMailgunID, inboundWith("mailgun", nil, map[string]string{"signingKey": "mailgun-signing-value"}), []string{"signingKey"}},
	} {
		t.Run(name, func(t *testing.T) {
			form := inboundSender("Relay", genericSender(tc.provider, entityIDString(tc.connection), "sender@acme.test"), tc.inbound)

			created, err := manager.IntegrationsCreate(t.Context(), form, externalapi.IntegrationsCreateParams{})

			require.NoError(t, err)
			assert.Equal(t, tc.provider, created.Response.Inbound.Value.Adapter)
			assert.Equal(t, tc.secrets, created.Response.Inbound.Value.SecretsSet)
			stored := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(created.Response.ID))
			assert.Equal(t, tc.provider, string(lo.FromPtr(stored.InboundAdapter)))
		})
	}
}
