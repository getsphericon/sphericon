package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

type capabilityProvider struct {
	sms v1.CheckState
}

func (p capabilityProvider) Provider() providerexec.Provider {
	unsupported := integrationexecutor.NewRegistry()
	return providerexec.Provider{Manifest: p.Manifest(), Connection: p, Email: unsupported, SMS: unsupported, Callbacks: unsupported}
}

func (capabilityProvider) Manifest() *v1.ProviderManifest {
	manifest := testhelper.FixtureSendingManifest()
	manifest.SendersPerAccount = v1.SendersPerAccount_SENDERS_PER_ACCOUNT_MANY
	manifest.Capabilities = []v1.Capability{
		v1.Capability_CAPABILITY_EMAIL_SEND, v1.Capability_CAPABILITY_SMS_SEND,
	}
	return manifest
}

func (p capabilityProvider) CheckConnection(_ context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	sms := v1.CheckState_CHECK_STATE_AVAILABLE
	if req.GetAccount().GetCredentials().GetValues()["apiKey"] == "limited-account" {
		sms = p.sms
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

// capabilityEnv is an Instance whose only Provider, run in mode, says sms of the texts of the account
// limited-account and yes of everything else.
func capabilityEnv(t *testing.T, mode string, sms v1.CheckState) *testhelper.TestEnv {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(capabilityProvider{sms: sms}.Provider()))
	return testhelper.Setup(t, testhelper.WithProviderExecutor(accountCapabilityExecutor(t, registry, mode == "grpc")))
}

func TestSiteConnectionsCheckReportsEachCapability(t *testing.T) {
	sms := func(availability siteapi.ConnectionCheckState, issue siteapi.OptConnectionCheckIssue) siteapi.ConnectionFeatureCheck {
		return siteapi.ConnectionFeatureCheck{Capability: siteapi.ProviderCapabilitySMSSend, Availability: availability, Issue: issue}
	}
	for _, mode := range []string{"embedded", "grpc"} {
		for name, tc := range map[string]struct {
			sms  v1.CheckState
			want siteapi.ConnectionFeatureCheck
		}{
			"the account may text": {v1.CheckState_CHECK_STATE_AVAILABLE, sms(siteapi.ConnectionCheckStateAvailable, siteapi.OptConnectionCheckIssue{})},
			"nobody can tell":      {v1.CheckState_CHECK_STATE_UNKNOWN, sms(siteapi.ConnectionCheckStateUnknown, siteapi.OptConnectionCheckIssue{})},
			"the account may not": {
				v1.CheckState_CHECK_STATE_UNAVAILABLE,
				sms(siteapi.ConnectionCheckStateUnavailable, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssuePermissionDenied)),
			},
		} {
			t.Run(mode+" "+name, func(t *testing.T) {
				env := capabilityEnv(t, mode, tc.sms)
				owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
				params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborLimitedID)}

				report, err := owner.SiteConnectionsCheck(t.Context(), params)

				require.NoError(t, err)
				assert.ElementsMatch(t, []siteapi.ConnectionFeatureCheck{
					{Capability: siteapi.ProviderCapabilityEmailSend, Availability: siteapi.ConnectionCheckStateAvailable}, tc.want,
				}, report.Features)
			})
		}
	}
}

// A sender on a Channel is added to an account whose check allows that Capability; what one account lacks
// is nothing to another of its Provider.
func TestSiteIntegrationsCreateTakesASenderTheAccountMayUse(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		for name, tc := range map[string]struct {
			account int64
			sms     v1.CheckState
		}{
			"an account that gained the permission": {fixtures.ConnectionHarborLimitedID, v1.CheckState_CHECK_STATE_AVAILABLE},
			"an account beside a limited one":       {fixtures.ConnectionHarborMailID, v1.CheckState_CHECK_STATE_UNAVAILABLE},
		} {
			t.Run(mode+" "+name, func(t *testing.T) {
				env := capabilityEnv(t, mode, tc.sms)
				owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
				params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.HarborID)}
				form := fakeNewSenderForm(gofakeit.New(1), genericSender(eid(tc.account), siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": "+15555550104"}))

				sender, err := owner.SiteIntegrationsCreate(t.Context(), form, params)

				require.NoError(t, err)
				assert.True(t, sender.Enabled)
				assert.Equal(t, siteapi.IntegrationChannelSMS, sender.Channel)
				stored := storedSenderOf(t, env, testhelper.Key(sender.ID))
				assert.Equal(t, storedSender{tc.account, channels.SMS, true, map[string]string{"from": "+15555550104"}}, stored)
			})
		}
	}
}

func TestSiteIntegrationsCreateRefusesASenderTheAccountMayNotUse(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			env := capabilityEnv(t, mode, v1.CheckState_CHECK_STATE_UNAVAILABLE)
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.HarborID)}
			form := fakeNewSenderForm(gofakeit.New(1), genericSender(eid(fixtures.ConnectionHarborLimitedID), siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": "+15555550104"}))

			_, err := owner.SiteIntegrationsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, "This account lacks the required permission. Grant it in the provider account, then try again.", refusal.Fields["config.connectionId"])
		})
	}
}

func TestSiteIntegrationsUpdateEnablesASenderTheAccountMayUse(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			env := capabilityEnv(t, mode, v1.CheckState_CHECK_STATE_AVAILABLE)
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.HarborID), IntegrationID: eid(fixtures.IntegrationHarborLimitedTextsID)}
			form := &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(true)}

			enabled, err := owner.SiteIntegrationsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.True(t, enabled.Enabled)
			stored := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationHarborLimitedTextsID)
			assert.True(t, stored.Enabled)
		})
	}
}

func TestSiteIntegrationsUpdateDoesNotEnableASenderTheAccountMayNotUse(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			env := capabilityEnv(t, mode, v1.CheckState_CHECK_STATE_UNAVAILABLE)
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.HarborID), IntegrationID: eid(fixtures.IntegrationHarborLimitedTextsID)}
			form := &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(true)}

			_, err := owner.SiteIntegrationsUpdate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, "enabled")
			kept := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationHarborLimitedTextsID)
			assert.False(t, kept.Enabled)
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
