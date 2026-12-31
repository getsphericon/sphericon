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

// The check of an account answers alike whether its sender reads callbacks through an adapter or not.
func TestSiteConnectionsCheckLeavesAdapterCallbacksToTheSender(t *testing.T) {
	for name, account := range map[string]int64{"no adapter": fixtures.ConnectionHarborMailID, "an adapter": fixtures.ConnectionHarborAdapterID} {
		t.Run(name, func(t *testing.T) {
			registry := integrationexecutor.NewRegistry()
			require.NoError(t, registry.Register(adapterCallbacksProvider{}.Provider()))
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(account)}

			report, err := owner.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			assert.Equal(t, []siteapi.ConnectionFeatureCheck{
				{Capability: siteapi.ProviderCapabilityEmailSend, Availability: siteapi.ConnectionCheckStateAvailable},
			}, report.Features)
		})
	}
}
