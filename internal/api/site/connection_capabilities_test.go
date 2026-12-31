package site_test

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type capabilityProvider struct {
	sms atomic.Int32
}

func (p *capabilityProvider) Provider() providerexec.Provider {
	unsupported := integrationexecutor.NewRegistry()
	return providerexec.Provider{Manifest: p.Manifest(), Connection: p, Email: unsupported, SMS: unsupported, Callbacks: unsupported}
}

func (*capabilityProvider) Manifest() *v1.ProviderManifest {
	manifest := testhelper.FixtureSendingManifest()
	manifest.SendersPerAccount = v1.SendersPerAccount_SENDERS_PER_ACCOUNT_MANY
	manifest.Capabilities = []v1.Capability{
		v1.Capability_CAPABILITY_EMAIL_SEND, v1.Capability_CAPABILITY_SMS_SEND,
	}
	return manifest
}

func (p *capabilityProvider) CheckConnection(_ context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	sms := v1.CheckState_CHECK_STATE_AVAILABLE
	if req.GetAccount().GetCredentials().GetValues()["apiKey"] == "limited-account" {
		sms = v1.CheckState(p.sms.Load())
	}
	return &v1.CheckConnectionResponse{
		Access: v1.CheckState_CHECK_STATE_AVAILABLE,
		Features: []*v1.FeatureCheck{
			{Capability: v1.Capability_CAPABILITY_EMAIL_SEND, Availability: v1.CheckState_CHECK_STATE_AVAILABLE},
			{Capability: v1.Capability_CAPABILITY_SMS_SEND, Availability: sms},
			{Capability: v1.Capability_CAPABILITY_TELEGRAM_BOT, Availability: v1.CheckState_CHECK_STATE_AVAILABLE},
		},
	}, nil
}

func TestSiteConnectionCapabilityActivation(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			provider := &capabilityProvider{}
			provider.sms.Store(int32(v1.CheckState_CHECK_STATE_UNAVAILABLE))
			registry := integrationexecutor.NewRegistry()
			require.NoError(t, registry.Register(provider.Provider()))
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(accountCapabilityExecutor(t, registry, mode == "grpc")))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			ctx := t.Context()
			workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

			// test writes: two accounts of one Provider start with a sender; add a second sender to
			// each only when the same read-only check authorizes that Capability.
			create := func(name, key, from string) siteapi.EntityID {
				row, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
					Name: siteapi.Name(name), ProviderID: testhelper.FixtureSendingProviderID,
					Authorization: siteapi.ConnectionSettings{"apiKey": key},
					Sender:        firstSender(siteapi.SiteSenderValues{"from": from}),
				}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
				require.NoError(t, err)
				return row.ID
			}
			check := func(id siteapi.EntityID) []siteapi.ConnectionFeatureCheck {
				report, err := owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: workspace, ConnectionID: id})
				require.NoError(t, err)
				return report.Features
			}
			addSMS := func(id siteapi.EntityID, number string) (*siteapi.SiteIntegrationResource, error) {
				return owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
					Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
						genericSender(id, siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": number}),
					)},
				}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
			}

			limited := create("Limited account", "limited-account", "limited@example.com")
			full := create("Full account", "full-account", "full@example.com")
			assert.ElementsMatch(t, []siteapi.ConnectionFeatureCheck{
				{Capability: siteapi.ProviderCapabilityEmailSend, Availability: siteapi.ConnectionCheckStateAvailable},
				{Capability: siteapi.ProviderCapabilitySMSSend, Availability: siteapi.ConnectionCheckStateUnavailable,
					Issue: siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssuePermissionDenied)},
			}, check(limited))
			_, err := addSMS(full, "+15555550102")
			require.NoError(t, err)
			_, err = addSMS(limited, "+15555550103")
			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, map[string]string(refused.Fields)["config.connectionId"], "This account lacks the required permission. Grant it in the provider account, then try again.")
			provider.sms.Store(int32(v1.CheckState_CHECK_STATE_UNKNOWN))
			assert.Contains(t, check(limited), siteapi.ConnectionFeatureCheck{
				Capability: siteapi.ProviderCapabilitySMSSend, Availability: siteapi.ConnectionCheckStateUnknown,
			})
			provider.sms.Store(int32(v1.CheckState_CHECK_STATE_AVAILABLE))
			assert.Contains(t, check(limited), siteapi.ConnectionFeatureCheck{
				Capability: siteapi.ProviderCapabilitySMSSend, Availability: siteapi.ConnectionCheckStateAvailable,
			})
			sender, err := addSMS(limited, "+15555550103")
			require.NoError(t, err)
			params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: sender.ID}
			changeEnabled := func(enabled bool) error {
				_, err := owner.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(enabled)}, params)
				return err
			}
			require.NoError(t, changeEnabled(false))
			provider.sms.Store(int32(v1.CheckState_CHECK_STATE_UNAVAILABLE))
			refused = testhelper.SiteRefusal(t, changeEnabled(true), http.StatusBadRequest)
			assert.Contains(t, map[string]string(refused.Fields), "enabled")
			provider.sms.Store(int32(v1.CheckState_CHECK_STATE_AVAILABLE))
			require.NoError(t, changeEnabled(true))
		})
	}
}

func accountCapabilityExecutor(t *testing.T, registry *integrationexecutor.Registry, remote bool) providerexec.Executor {
	t.Helper()
	if remote {
		return integrationstest.Remote(t, registry)
	}
	return registry
}
