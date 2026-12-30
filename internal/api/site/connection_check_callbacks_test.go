package site_test

import (
	"context"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// adapterCallbacksProvider takes its delivery callbacks through the Inbound adapter its manifest
// lists, so its account holds nothing that verifies them.
type adapterCallbacksProvider struct{}

func (p adapterCallbacksProvider) Provider() providerexec.Provider {
	// An empty Registry answers what no test asks of it as unsupported.
	return providerexec.Provider{Manifest: p.Manifest(), Connection: p, Email: integrationexecutor.NewRegistry(), Callbacks: integrationexecutor.NewRegistry()}
}

func (adapterCallbacksProvider) Manifest() *v1.ProviderManifest {
	manifest := testhelper.FixtureSendingManifest()
	manifest.Capabilities = []v1.Capability{v1.Capability_CAPABILITY_EMAIL_SEND, v1.Capability_CAPABILITY_DELIVERY_CALLBACK}
	return manifest
}

func (adapterCallbacksProvider) CheckConnection(context.Context, *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	return &v1.CheckConnectionResponse{
		Access: v1.CheckState_CHECK_STATE_AVAILABLE,
		Features: []*v1.FeatureCheck{
			{Capability: v1.Capability_CAPABILITY_EMAIL_SEND, Availability: v1.CheckState_CHECK_STATE_AVAILABLE},
		},
	}, nil
}

func TestSiteConnectionCheckLeavesAdapterCallbacksToTheSender(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(adapterCallbacksProvider{}.Provider()))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	// test writes: the check is of an account saved with its sender.
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Adapter account", ProviderID: testhelper.FixtureSendingProviderID,
		Authorization: siteapi.ConnectionSettings{"apiKey": "adapter-key"},
		Sender:        firstSender(siteapi.SiteSenderValues{"from": "adapter@example.com"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	want := siteapi.ConnectionCheck{
		Access: siteapi.ConnectionCheckStateAvailable,
		Features: []siteapi.ConnectionFeatureCheck{
			{Capability: siteapi.ProviderCapabilityEmailSend, Availability: siteapi.ConnectionCheckStateAvailable},
		},
	}
	params := siteapi.SiteConnectionsCheckParams{WorkspaceID: workspace, ConnectionID: account.ID}

	before, err := owner.SiteConnectionsCheck(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, want.Access, before.Access)
	assert.Equal(t, want.Features, before.Features)

	sender := senderOfAccount(ctx, t, owner, workspace, account.ID)
	// test writes: the check must answer alike once the sender reads callbacks through an adapter.
	_, err = owner.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{
		Inbound: siteapi.NewOptNilSiteInboundInput(inboundOf("fixture-hook", map[string]string{"secret": "adapter-secret"})),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: sender.ID})
	require.NoError(t, err)

	after, err := owner.SiteConnectionsCheck(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, want.Access, after.Access)
	assert.Equal(t, want.Features, after.Features)
}
