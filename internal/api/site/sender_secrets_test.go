package site_test

import (
	"context"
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

// A sender's secret (`writeOnly` in the use schema) is never read back, and an edit that leaves it
// blank keeps the saved one.
func TestSiteSenderSecretIsKeptAndNeverRead(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(sealedSenderProvider{}.Provider()))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID: sealedSenderProviderID, Name: "Sealed account",
		Authorization: siteapi.ConnectionSettings{"key": "account-key"},
		Sender: firstSenderOf(sealedSenderProviderID, siteapi.IntegrationChannelEmail,
			siteapi.SiteSenderValues{"from": "news@mail.acme.com", "signingSecret": "saved-secret"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	row := senderOfAccount(ctx, t, owner, acme(), account.ID)
	created, ok := row.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, siteapi.SiteSenderValues{"from": "news@mail.acme.com"}, created.Values)

	edit := genericEmailSender(sealedSenderProviderID, account.ID, "news@mail.acme.com", "label", "Weekly", "signingSecret", "")
	saved, err := owner.SiteIntegrationsSaveCredentials(ctx, &siteapi.SiteSaveIntegrationCredentialsInput{
		Config: siteapi.SiteIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteIntegrationConfigInputSum(edit)},
	}, siteapi.SiteIntegrationsSaveCredentialsParams{WorkspaceID: acme(), IntegrationID: row.ID})
	require.NoError(t, err)

	edited, ok := saved.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, siteapi.SiteSenderValues{"from": "news@mail.acme.com", "label": "Weekly"}, edited.Values)
	stored := env.Unscoped.Integration.GetX(ctx, testhelper.Key(row.ID))
	config, err := secrets.OpenJSON[messaging.GenericSenderConfig](env.Cipher, stored.ConfigEncrypted)
	require.NoError(t, err)
	assert.Equal(t, "saved-secret", config.Values["signingSecret"])
}
