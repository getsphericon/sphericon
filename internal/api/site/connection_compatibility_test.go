package site_test

import (
	"context"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type migrationVonage struct {
	providerexec.Provider

	refusedSender string
}

func (p migrationVonage) MigrateSettings(_ context.Context, req *v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
	if req.GetCapability() == v1.Capability_CAPABILITY_SMS_SEND {
		if req.GetSettings()["from"] == p.refusedSender {
			return &v1.MigrateSettingsResponse{Issue: v1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED}, nil
		}
		return &v1.MigrateSettingsResponse{Settings: map[string]string{"from": "Updated"}}, nil
	}
	return &v1.MigrateSettingsResponse{Settings: req.GetSettings()}, nil
}

type versionedManifest struct {
	manifest *v1.ProviderManifest
}

func (p versionedManifest) Manifest() *v1.ProviderManifest { return p.manifest }

func TestProviderExecutorChecksEveryStoredUseBeforeActivating(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJaneEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderId:    "vonage",
		Name:          "Executor upgrade",
		Authorization: siteapi.ConnectionSettings{"apiKey": "example-key", "apiSecret": "example-secret"},
		Sender:        smsFirstSender("vonage"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)
	accountParams := siteapi.SiteConnectionsGetParams{WorkspaceId: workspace, ConnectionId: account.ID}
	senderIDs := make(map[string]siteapi.EntityId)
	for _, from := range []string{"First", "Second"} {
		sender, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
				smsSender("vonage", account.ID, siteapi.SiteSenderValues{"from": from}),
			)},
		}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
		require.NoError(t, err)
		senderIDs[from] = sender.ID
	}
	assertAccount := func(version int32, sources map[string]string) {
		t.Helper()
		read, err := owner.SiteConnectionsGet(ctx, accountParams)
		require.NoError(t, err)
		assert.Equal(t, version, read.SettingsVersion)
		for original, from := range sources {
			sender, err := owner.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: workspace, IntegrationId: senderIDs[original]})
			require.NoError(t, err)
			cfg, isVonage := sender.Config.OneOf.GetSiteGenericConfig()
			require.True(t, isVonage)
			assert.Equal(t, from, cfg.Values["from"])
		}
	}

	// test writes: run the startup migration against the saved senders to verify rollback safety.
	check := connections.NewCompatibility(env.Unscoped, env.Cipher, integrations.SenderSettingsWriter())
	adapter := vonage.New(nil, "")
	activate := func(candidate providerexec.Provider) providerexecutor.Status {
		t.Helper()
		remote := providerexec.NewRegistry()
		require.NoError(t, remote.Register(candidate))
		router, err := providerexecutor.New(providerexec.NewRegistry(), map[string]providerexec.Executor{"new": remote}, providerexecutor.Policy{
			Routes: map[string]string{"vonage": "new"}, CheckCompatibility: check,
		})
		require.NoError(t, err)
		_, err = router.ListProviders(ctx)
		require.NoError(t, err)
		return router.Availability("vonage")
	}

	originalSources := map[string]string{"First": "First", "Second": "Second"}
	migratedSources := map[string]string{"First": "Updated", "Second": "Updated"}
	require.Empty(t, activate(adapter), "compatible v1 executor may activate")
	newManifest := adapter.Manifest()
	newManifest.SettingsVersion = 2
	newManifest.SettingsMigrationFrom = []uint32{1}
	newManifest.RequiredCapabilities = []v1.Capability{1234}
	candidate := migrationVonage{Provider: versionedManifest{newManifest}, refusedSender: "Second"}
	assert.Equal(t, providerexecutor.UpgradeRequired, activate(candidate))
	assertAccount(1, originalSources)

	newManifest.RequiredCapabilities = nil
	newManifest.Capabilities = append(newManifest.Capabilities, v1.Capability(1234))
	assert.Equal(t, providerexecutor.AuthorizationRequired, activate(candidate))
	assertAccount(1, originalSources)

	candidate.refusedSender = ""
	require.Empty(t, activate(candidate))
	assertAccount(2, migratedSources)
	assert.Equal(t, providerexecutor.SettingsIncompatible, activate(adapter))
	assertAccount(2, migratedSources)
}

// A Built-in provider has no account, so a manifest that sends email with no account schema holds
// nothing back: the Test inbox activates.
func TestProviderExecutorActivatesABuiltInProviderWithNoAccountSchema(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	// test writes: the startup check runs against the stored Connections, of which a Built-in provider has none.
	check := connections.NewCompatibility(env.Unscoped, env.Cipher, integrations.SenderSettingsWriter())
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(inbox.Adapter()))
	router, err := providerexecutor.New(registry, nil, providerexecutor.Policy{CheckCompatibility: check})
	require.NoError(t, err)

	_, err = router.ListProviders(t.Context())
	require.NoError(t, err)

	assert.Empty(t, router.Availability(string(inbox.ID)))
}
