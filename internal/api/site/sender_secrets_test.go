package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const sealedSenderProviderID = "sealed-sender-mail"

// sealedSenderProvider is a Provider whose sender takes a secret of its own.
type sealedSenderProvider struct{}

func (p sealedSenderProvider) Provider() providerexec.Provider {
	// An empty Registry answers what no test asks of it as unsupported.
	return providerexec.Provider{Manifest: p.Manifest(), Connection: p, Email: integrationexecutor.NewRegistry()}
}

func (sealedSenderProvider) Manifest() *integrationv1.ProviderManifest {
	return &integrationv1.ProviderManifest{
		ProviderId: sealedSenderProviderID, DisplayName: "Sealed Sender Mail", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
		Maturity:     integrationv1.Maturity_MATURITY_STABLE,
		Capabilities: []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND},
		AccountSchemaJson: `{"type":"object","additionalProperties":false,"required":["key"],
			"properties":{"key":{"type":"string","writeOnly":true}}}`,
		UseSchemasJson: map[string]string{integrationv1.Capability_CAPABILITY_EMAIL_SEND.String(): `{
			"type":"object","additionalProperties":false,"required":["from","signingSecret"],"x-identity":["from"],
			"properties":{"from":{"type":"string"},"label":{"type":"string"},"signingSecret":{"type":"string","writeOnly":true}}
		}`},
	}
}

func (sealedSenderProvider) CheckConnection(context.Context, *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	return &integrationv1.CheckConnectionResponse{
		Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE,
		Features: []*integrationv1.FeatureCheck{{
			Capability: integrationv1.Capability_CAPABILITY_EMAIL_SEND, Availability: integrationv1.CheckState_CHECK_STATE_AVAILABLE,
		}},
	}, nil
}

// sealedSenderEnv is a test environment that runs the Provider of Courier's sealed sender.
func sealedSenderEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(sealedSenderProvider{}.Provider()))
	return testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
}

// A sender's secret (`writeOnly` in the use schema) is never read back.
func TestSiteSenderSecretIsNeverRead(t *testing.T) {
	env := sealedSenderEnv(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsGetParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSealedID)}

	sender, err := cora.SiteIntegrationsGet(t.Context(), params)

	require.NoError(t, err)
	config, isGeneric := sender.Config.OneOf.GetSiteGenericConfig()
	require.True(t, isGeneric)
	assert.Equal(t, siteapi.SiteSenderValues{"from": "news@mail.courier.test"}, config.Values)
}

// An edit that leaves a sender's secret blank keeps the saved one.
func TestSiteSenderSecretLeftBlankIsKept(t *testing.T) {
	env := sealedSenderEnv(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSealedID)}
	config := genericEmailSender(sealedSenderProviderID, eid(fixtures.ConnectionCourierSealedID), "news@mail.courier.test", "label", "Weekly")
	config.Secrets = testhelper.SiteSecrets(map[string]string{"signingSecret": ""})
	form := &siteapi.SiteSaveIntegrationCredentialsInput{
		Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(config)},
	}

	sender, err := cora.SiteIntegrationsSaveCredentials(t.Context(), form, params)

	require.NoError(t, err)
	saved, isGeneric := sender.Config.OneOf.GetSiteGenericConfig()
	require.True(t, isGeneric)
	assert.Equal(t, siteapi.SiteSenderValues{"from": "news@mail.courier.test", "label": "Weekly"}, saved.Values)
	stored := sealedSenderConfig(t, env)
	assert.Equal(t, map[string]string{"from": "news@mail.courier.test", "label": "Weekly", "signingSecret": "saved-secret"}, stored)
}

// A new secret of a sender replaces the saved one and is not in the answer.
func TestSiteSenderSecretIsReplacedAndNotAnswered(t *testing.T) {
	env := sealedSenderEnv(t)
	cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
	params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSealedID)}
	config := genericEmailSender(sealedSenderProviderID, eid(fixtures.ConnectionCourierSealedID), "news@mail.courier.test")
	config.Secrets = testhelper.SiteSecrets(map[string]string{"signingSecret": "rotated-secret"})
	form := &siteapi.SiteSaveIntegrationCredentialsInput{
		Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(config)},
	}

	sender, err := cora.SiteIntegrationsSaveCredentials(t.Context(), form, params)

	require.NoError(t, err)
	answer, err := json.Marshal(sender)
	require.NoError(t, err)
	assert.NotContains(t, string(answer), "rotated-secret")
	stored := sealedSenderConfig(t, env)
	assert.Equal(t, map[string]string{"from": "news@mail.courier.test", "signingSecret": "rotated-secret"}, stored)
}

// The contract tells a secret from a plain setting, so a field in the wrong map is refused where it is.
func TestSiteSenderFieldInTheWrongMapIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		values  siteapi.SiteSenderValues
		secrets map[string]string
		field   string
	}{
		"a secret among the values":               {siteapi.SiteSenderValues{"from": "news@mail.courier.test", "signingSecret": "misplaced"}, nil, "config.values.signingSecret"},
		"a value among the secrets":               {siteapi.SiteSenderValues{"from": "news@mail.courier.test"}, map[string]string{"label": "misplaced"}, "config.secrets.label"},
		"a blank value among the secrets":         {siteapi.SiteSenderValues{"from": "news@mail.courier.test"}, map[string]string{"label": ""}, "config.secrets.label"},
		"a blank name the Provider does not have": {siteapi.SiteSenderValues{"from": "news@mail.courier.test"}, map[string]string{"signingSecrett": " "}, "config.secrets.signingSecrett"},
	} {
		t.Run(name, func(t *testing.T) {
			env := sealedSenderEnv(t)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSealedID)}
			config := genericEmailSender(sealedSenderProviderID, eid(fixtures.ConnectionCourierSealedID), "news@mail.courier.test")
			config.Values, config.Secrets = tc.values, testhelper.SiteSecrets(tc.secrets)
			form := &siteapi.SiteSaveIntegrationCredentialsInput{
				Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(config)},
			}

			_, err := cora.SiteIntegrationsSaveCredentials(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.field}, webhookRefusalFields(refusal.Fields))
			assert.NotContains(t, testhelper.SiteMessage(refusal), "misplaced")
			stored := sealedSenderConfig(t, env)
			assert.Equal(t, map[string]string{"from": "news@mail.courier.test", "signingSecret": "saved-secret"}, stored)
		})
	}
}

// sealedSenderConfig is the stored settings of Courier's sealed sender.
func sealedSenderConfig(t *testing.T, env *testhelper.TestEnv) map[string]string {
	t.Helper()
	stored, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierSealedID)
	require.NoError(t, err)
	opened, err := secrets.OpenJSON[messaging.GenericSenderConfig](env.Cipher, stored.ConfigEncrypted)
	require.NoError(t, err)
	return opened.Values
}
