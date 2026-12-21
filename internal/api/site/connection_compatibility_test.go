package site_test

import (
	"context"
	"path/filepath"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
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
		return &v1.MigrateSettingsResponse{Settings: map[string]string{"senderAlias": req.GetSettings()["from"]}}, nil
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
	workspace := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID:    "vonage",
		Name:          "Executor upgrade",
		Authorization: siteapi.ConnectionSettings{"apiKey": "example-key", "apiSecret": "example-secret"},
		Sender:        smsFirstSender("vonage"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	accountParams := siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: account.ID}
	senderIDs := make(map[string]siteapi.EntityID)
	for _, from := range []string{"First", "Second"} {
		sender, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
			Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
				smsSender("vonage", account.ID, siteapi.SiteSenderValues{"from": from}),
			)},
		}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
		require.NoError(t, err)
		senderIDs[from] = sender.ID
	}
	assertAccount := func(version int32, identityField string) {
		t.Helper()
		read, err := owner.SiteConnectionsGet(ctx, accountParams)
		require.NoError(t, err)
		assert.Equal(t, version, read.SettingsVersion)
		for from, id := range senderIDs {
			sender, err := owner.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: workspace, IntegrationID: id})
			require.NoError(t, err)
			cfg, isVonage := sender.Config.OneOf.GetSiteGenericConfig()
			require.True(t, isVonage)
			assert.Equal(t, from, cfg.Values[identityField])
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

	require.Empty(t, activate(adapter), "compatible v1 executor may activate")
	newManifest := adapter.Manifest()
	newManifest.SettingsVersion = 2
	newManifest.UseSchemasJson[v1.Capability_CAPABILITY_SMS_SEND.String()] = `{
		"type":"object","additionalProperties":false,"required":["senderAlias"],"x-identity":["senderAlias"],
		"properties":{"senderAlias":{"type":"string","minLength":1}}
	}`
	newManifest.SettingsMigrationFrom = []uint32{1}
	newManifest.RequiredCapabilities = []v1.Capability{1234}
	candidate := migrationVonage{Provider: versionedManifest{newManifest}, refusedSender: "Second"}
	assert.Equal(t, providerexecutor.UpgradeRequired, activate(candidate))
	assertAccount(1, "from")

	newManifest.RequiredCapabilities = nil
	newManifest.Capabilities = append(newManifest.Capabilities, v1.Capability(1234))
	assert.Equal(t, providerexecutor.AuthorizationRequired, activate(candidate))
	assertAccount(1, "from")

	candidate.refusedSender = ""
	require.Empty(t, activate(candidate))
	assertAccount(2, "senderAlias")
	assert.Equal(t, providerexecutor.SettingsIncompatible, activate(adapter))
	assertAccount(2, "senderAlias")
}

func TestProviderExecutorActivatesASavedAccountFreeSource(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	// test writes: exercise activation with the migration writer used for stored Connections.
	check := connections.NewCompatibility(env.Unscoped, env.Cipher, integrations.SenderSettingsWriter())
	manifest := integrationstest.SupportDesk{}.Manifest()
	manifest.ProviderId = "fixture-reception-rewrap"
	registry := providerexec.NewRegistry()
	assert.Empty(t, check(t.Context(), registry, nil, manifest))

	manifest.AccountSchemaJson = `{"type":"object","additionalProperties":false,"properties":{"key":{"type":"string","writeOnly":true}},"required":["key"]}`
	assert.Equal(t, providerexecutor.AuthorizationRequired, check(t.Context(), registry, nil, manifest))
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

// switchingRouter lets the app exercise a freshly started executor router over
// the same Workspace and stored settings at each operator configuration change.
type switchingRouter struct{ *providerexecutor.Router }

func TestProviderExecutorSwitchChecksStoredEmailSettings(t *testing.T) {
	const providerID = "fixture-switching-email"
	const address = "news@mail.acme.com"
	const senderSchema = `{"type":"object","required":["mailbox"],"x-identity":["mailbox"],"x-sender-name":"byline","properties":{"mailbox":{"type":"string"},"byline":{"type":"string"}}}`
	original := integrationstest.NewEmail(providerID, senderSchema, false)
	ctx := t.Context()
	cache := filepath.Join(t.TempDir(), "catalog.json")
	local := providerexec.NewRegistry()
	require.NoError(t, local.Register(original))
	initial, err := providerexecutor.New(local, nil, providerexecutor.Policy{CachePath: cache})
	require.NoError(t, err)
	_, err = initial.ListProviders(ctx)
	require.NoError(t, err)
	active := &switchingRouter{initial}
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(active), testhelper.WorkspaceMailThroughExecutor())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := acme()

	// test writes: save the Connection once and send through it across executor switches.
	senderInput := firstSenderOf(providerID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"mailbox": address, "byline": "Acme Gazette"})
	senderInput.Value.IsDefault = siteapi.NewOptBool(true)
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID: providerID, Name: "Switching email account", Authorization: siteapi.ConnectionSettings{"key": "fixture"},
		Sender: senderInput,
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	sender := senderOfAccount(ctx, t, owner, workspace, account.ID)

	consentParams := siteapi.SiteContactConsentsGetParams{
		WorkspaceID: workspace, ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactUnsubscribedEverythingID),
	}
	consent, err := owner.SiteContactConsentsGet(ctx, consentParams)
	require.NoError(t, err)
	require.NotEmpty(t, consent.Channels)

	// test writes: verify that a failed settings migration keeps the previous executor active.
	check := connections.NewCompatibility(env.Unscoped, env.Cipher, integrations.SenderSettingsWriter())
	switchTo := func(route string, provider providerexec.Provider) {
		t.Helper()
		remote := providerexec.NewRegistry()
		require.NoError(t, remote.Register(provider))
		active.Router, err = providerexecutor.New(local, map[string]providerexec.Executor{"remote": integrationstest.Remote(t, remote)},
			providerexecutor.Policy{Routes: map[string]string{providerID: route}, CachePath: cache, CheckCompatibility: check})
		require.NoError(t, err)
		_, err = active.ListProviders(ctx)
		require.NoError(t, err)
	}

	api := env.ExternalScoped(t, apitokens.ScopeEmailsSend, apitokens.ScopeMessagesRead)
	send := func(destination externalapi.EmailAddress) *externalapi.MessageResource {
		t.Helper()
		// test writes: observe delivery and suppression on each selected executor.
		out, err := api.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
			TemplateID: testhelper.EID[externalapi.EntityID](fixtures.TemplateWithVariablesID), Destination: destination,
			Variables: externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`)}),
		}, externalapi.EmailsSendParams{})
		require.NoError(t, err)
		return out
	}
	const reader = "reader@example.com"
	before := send(reader)
	require.Equal(t, externalapi.MessageDeliveryStateSent, before.DeliveryState)
	assertJourneyMessage(t, original.Sends(), reader, "Hello Ada")

	changed := integrationstest.NewEmail(providerID,
		`{"type":"object","required":["address"],"x-identity":["address"],"properties":{"address":{"type":"string"}}}`, false)
	switchTo("remote", changed)
	require.Empty(t, active.Availability(providerID), "the refused switch leaves the working route active")
	require.Equal(t, externalapi.MessageDeliveryStateSent, send(reader).DeliveryState)
	assertJourneyMessage(t, original.Sends(), reader, "Hello Ada")
	assert.Empty(t, changed.Sends())

	remote := integrationstest.NewEmail(providerID, senderSchema, false)
	for _, step := range []struct {
		route                string
		selected, unselected <-chan *v1.SendEmailRequest
	}{
		{"remote", remote.Sends(), original.Sends()},
		{"remote", remote.Sends(), original.Sends()},
		{providerexecutor.Embedded, original.Sends(), remote.Sends()},
	} {
		switchTo(step.route, remote)
		report, err := owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: workspace, ConnectionID: account.ID})
		require.NoError(t, err)
		assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)

		require.Equal(t, externalapi.MessageDeliveryStateSkipped, send(fixtures.ContactBouncedEmail).DeliveryState)
		require.Equal(t, externalapi.MessageDeliveryStateSent, send(reader).DeliveryState)
		assertJourneyMessage(t, step.selected, reader, "Hello Ada")
		assert.Empty(t, step.selected)
		assert.Empty(t, step.unselected)

		history, err := api.MessagesGet(ctx, externalapi.MessagesGetParams{MessageID: before.ID})
		require.NoError(t, err)
		assert.Equal(t, before.ID, history.ID)
		assert.Equal(t, before.DeliveryState, history.DeliveryState)
		retainedConsent, err := owner.SiteContactConsentsGet(ctx, consentParams)
		require.NoError(t, err)
		assert.Equal(t, consent, retainedConsent)
		savedSender := senderOfAccount(ctx, t, owner, workspace, account.ID)
		assert.Equal(t, sender, savedSender)
	}
}
