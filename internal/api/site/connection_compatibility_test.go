package site_test

import (
	"context"
	"net/http"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type migrationVonage struct {
	manifest      *v1.ProviderManifest
	refusedSender string
}

func (p migrationVonage) Provider() providerexec.Provider {
	provider := vonage.New(nil, "")
	provider.Manifest, provider.Settings = p.manifest, p
	return provider
}

func (p migrationVonage) MigrateSettings(_ context.Context, req *v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
	if req.GetCapability() == v1.Capability_CAPABILITY_SMS_SEND {
		if req.GetSettings()["from"] == p.refusedSender {
			return &v1.MigrateSettingsResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED}}, nil
		}
		return &v1.MigrateSettingsResponse{Settings: map[string]string{"senderAlias": req.GetSettings()["from"]}}, nil
	}
	return &v1.MigrateSettingsResponse{Settings: req.GetSettings()}, nil
}

// newerExecutor is an executor whose Providers have capabilities this build has no name for.
type newerExecutor struct {
	*providerexec.Registry

	newer []v1.Capability
}

func (e newerExecutor) ListProviders(ctx context.Context) ([]*v1.ProviderManifest, error) {
	manifests, err := e.Registry.ListProviders(ctx)
	for _, manifest := range manifests {
		manifest.Capabilities = append(manifest.Capabilities, e.newer...)
	}
	return manifests, err
}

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

	adapter := vonage.New(nil, "")
	activate := func(candidate providerexec.Provider, newer ...v1.Capability) providerexecutor.Status {
		t.Helper()
		remote := providerexec.NewRegistry()
		require.NoError(t, remote.Register(candidate))
		router, err := providerexecutor.New(providerexec.NewRegistry(), map[string]providerexec.Executor{"new": newerExecutor{remote, newer}}, providerexecutor.Policy{
			Now:    time.Now,
			Routes: map[string]string{"vonage": "new"}, CheckCompatibility: connections.CheckManifest,
		})
		require.NoError(t, err)
		_, err = router.ListProviders(ctx)
		require.NoError(t, err)
		// test writes: the job over the saved senders, to verify rollback safety.
		review(ctx, t, env, env.Cipher, router)
		return router.Availability("vonage")
	}

	assertFault := func(want siteapi.ConnectionSettingsFault) {
		t.Helper()
		read, err := owner.SiteConnectionsGet(ctx, accountParams)
		require.NoError(t, err)
		assertSettingsFault(t, want, read.Standing)
	}

	require.Empty(t, activate(adapter), "compatible v1 executor may activate")
	newManifest := proto.CloneOf(adapter.Manifest)
	newManifest.SettingsVersion = 2
	newManifest.UseSchemasJson[v1.Capability_CAPABILITY_SMS_SEND.String()] = `{
		"type":"object","additionalProperties":false,"required":["senderAlias"],"x-identity":["senderAlias"],
		"properties":{"senderAlias":{"type":"string","minLength":1}}
	}`
	newManifest.SettingsVersionsRead = []uint32{1, 2}
	newManifest.RequiredCapabilities = []v1.Capability{1234}
	candidate := migrationVonage{manifest: newManifest, refusedSender: "Second"}
	assert.Equal(t, providerexecutor.UpgradeRequired, activate(candidate.Provider()))
	assertAccount(1, "from")

	newManifest.RequiredCapabilities = nil
	require.Empty(t, activate(candidate.Provider(), 1234), "a sender that cannot be translated stops its Connection, not the Provider")
	assertAccount(1, "from")
	assertFault(siteapi.ConnectionSettingsFaultInvalid)

	candidate.refusedSender = ""
	require.Empty(t, activate(candidate.Provider(), 1234))
	assertAccount(2, "senderAlias")
	assertFault("")
	require.Empty(t, activate(adapter))
	assertAccount(2, "senderAlias")
	assertFault(siteapi.ConnectionSettingsFaultUnsupportedVersion)
}

// Settings that do not open stop their Connection and leave the Provider available (ADR 0349).
func TestProviderExecutorStopsAConnectionItsSettingsDoNotOpenFor(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJaneEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID: "vonage", Name: "Sealed under a lost key",
		Authorization: siteapi.ConnectionSettings{"apiKey": "example-key", "apiSecret": "example-secret"},
		Sender:        smsFirstSender("vonage"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	keyset, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	other, err := secrets.NewCipher(keyset)
	require.NoError(t, err)
	// test writes: the job of an Instance whose encryption key is not the one the settings were sealed with.
	review(t.Context(), t, env, other, runningOnly(t, vonage.New(nil, "").Manifest))

	read, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: account.ID})
	require.NoError(t, err)
	assertSettingsFault(t, siteapi.ConnectionSettingsFaultUnreadable, read.Standing)
}

// settingsJudge is the connections module of env over cipher and executor, as an Instance started
// with them judges and rewrites its stored settings.
func settingsJudge(env *testhelper.TestEnv, cipher *secrets.Cipher, executor providerexecutor.Providers) *integrations.Module {
	catalog := testhelper.Module[*providercatalog.Module](env)
	accounts := connections.New(connections.Deps{Cipher: cipher, Catalog: catalog, Bus: env.Bus, Now: time.Now, Executor: executor})
	return integrations.New(env.Bus, cipher, accounts, catalog, time.Now, integrations.Config{})
}

// listing is an executor that declares a manifest and answers nothing else.
type listing struct {
	providerexec.Registry

	manifest *v1.ProviderManifest
}

func (l *listing) ListProviders(context.Context) ([]*v1.ProviderManifest, error) {
	return []*v1.ProviderManifest{l.manifest}, nil
}

// runningOnly are the Providers of an Instance that runs the one of manifest.
func runningOnly(t *testing.T, manifest *v1.ProviderManifest) providerexecutor.Providers {
	t.Helper()
	router, err := providerexecutor.New(&listing{manifest: manifest}, nil, providerexecutor.Policy{Now: time.Now, CheckCompatibility: connections.CheckManifest})
	require.NoError(t, err)
	return router
}

// review judges the stored settings of env over cipher and executor.
func review(ctx context.Context, t *testing.T, env *testhelper.TestEnv, cipher *secrets.Cipher, executor providerexecutor.Providers) {
	t.Helper()
	// test writes: the background job over the stored settings is the operation under test.
	require.NoError(t, settingsJudge(env, cipher, executor).ReviewSettings(ctx, env.Unscoped))
}

// assertSettingsFault holds the standing of a Connection to the fault of its stored settings, ""
// for none.
func assertSettingsFault(t *testing.T, want siteapi.ConnectionSettingsFault, standing siteapi.ConnectionStanding) {
	t.Helper()
	got, stopped := standing.SettingsFault.Get()
	assert.Equal(t, want != "", stopped)
	assert.Equal(t, want, got)
	assert.Equal(t, want != "", !standing.SettingsStoppedAt.Null)
	hold, held := standing.Hold.Get()
	assert.Equal(t, want != "", held)
	if want != "" {
		assert.Equal(t, siteapi.HoldReasonSettingsUnusable, hold)
	}
}

func TestProviderExecutorActivatesASavedAccountFreeSource(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	manifest := integrationstest.SupportDesk{}.Manifest()
	manifest.ProviderId = "fixture-reception-rewrap"
	// test writes: the job over a saved account-free Connection.
	review(t.Context(), t, env, env.Cipher, runningOnly(t, manifest))

	manifest.AccountSchemaJson = `{"type":"object","additionalProperties":false,"properties":{"key":{"type":"string","writeOnly":true}},"required":["key"]}`
	require.Empty(t, connections.CheckManifest(manifest))
	// test writes: the job after the manifest asks for account settings.
	review(t.Context(), t, env, env.Cipher, runningOnly(t, manifest))

	read, err := env.SiteActor(t, fixtures.OwnerJaneEmail).SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), ConnectionID: testhelper.EID[siteapi.EntityID](985010),
	})
	require.NoError(t, err)
	assertSettingsFault(t, siteapi.ConnectionSettingsFaultUnreadable, read.Standing)
}

// A Built-in provider has no account, so a manifest that sends email with no account schema holds
// nothing back: the Test inbox activates.
func TestProviderExecutorActivatesABuiltInProviderWithNoAccountSchema(t *testing.T) {
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(inbox.Adapter()))
	router, err := providerexecutor.New(registry, nil, providerexecutor.Policy{Now: time.Now, CheckCompatibility: connections.CheckManifest})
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
	require.NoError(t, local.Register(original.Provider()))
	initial, err := providerexecutor.New(local, nil, providerexecutor.Policy{Now: time.Now, CachePath: cache})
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

	switchTo := func(route string, provider providerexec.Provider) {
		t.Helper()
		remote := providerexec.NewRegistry()
		require.NoError(t, remote.Register(provider))
		active.Router, err = providerexecutor.New(local, map[string]providerexec.Executor{"remote": integrationstest.Remote(t, remote)},
			providerexecutor.Policy{Now: time.Now, Routes: map[string]string{providerID: route}, CachePath: cache, CheckCompatibility: connections.CheckManifest})
		require.NoError(t, err)
		_, err = active.ListProviders(ctx)
		require.NoError(t, err)
		// test writes: judge the saved settings at each executor switch.
		review(ctx, t, env, env.Cipher, active)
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
	switchTo("remote", changed.Provider())
	require.Empty(t, active.Availability(providerID), "a sender the adapter cannot use stops its Connection, not the Provider")
	assert.Empty(t, changed.Sends())

	remote := integrationstest.NewEmail(providerID, senderSchema, false)
	for _, step := range []struct {
		route                string
		selected, unselected <-chan *v1.SendEmailRequest
	}{
		// The first switch back to a manifest that reads the sender ends the standing.
		{"remote", remote.Sends(), original.Sends()},
		{"remote", remote.Sends(), original.Sends()},
		{providerexecutor.Embedded, original.Sends(), remote.Sends()},
	} {
		switchTo(step.route, remote.Provider())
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

// keyedEmail is the test email adapter with an account schema a test tightens, as a new version of
// an adapter does, and a record of everything it sent.
type keyedEmail struct {
	*integrationstest.Email

	key string
	mu  *sync.Mutex
	to  *[]string
}

func (p keyedEmail) Provider() providerexec.Provider {
	provider := p.Email.Provider()
	provider.Manifest = p.Manifest()
	provider.Email = p
	return provider
}

func (p keyedEmail) Manifest() *v1.ProviderManifest {
	manifest := p.Email.Manifest()
	manifest.AccountSchemaJson = `{"type":"object","required":["key"],"properties":{"key":{"type":"string","writeOnly":true` + p.key + `}}}`
	return manifest
}

func (p keyedEmail) SendEmail(_ context.Context, req *v1.SendEmailRequest) (*v1.SendEmailResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	*p.to = append(*p.to, req.GetEnvelopeTo()[0])
	return &v1.SendEmailResponse{Outcome: v1.SendOutcome_SEND_OUTCOME_ACCEPTED, MessageId: req.GetEnvelopeTo()[0]}, nil
}

func (p keyedEmail) sent() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(*p.to)
}

// One account the adapter cannot read stops alone: the Provider stays available, the other accounts
// of it send, and a new authorization releases what was held (ADR 0349).
func TestAConnectionWithUnusableSettingsStopsAlone(t *testing.T) {
	for _, execution := range []string{providerexecutor.Embedded, "remote"} {
		t.Run(execution, func(t *testing.T) { connectionStopsAlone(t, execution) })
	}
}

func connectionStopsAlone(t *testing.T, execution string) {
	t.Helper()
	const providerID = "fixture-stopping-email"
	const senderSchema = `{"type":"object","required":["mailbox"],"x-identity":["mailbox"],"x-sender-name":"byline","properties":{"mailbox":{"type":"string"},"byline":{"type":"string"}}}`
	ctx := t.Context()
	adapter := keyedEmail{Email: integrationstest.NewEmail(providerID, senderSchema, false), mu: &sync.Mutex{}, to: &[]string{}}
	cache := filepath.Join(t.TempDir(), "catalog.json")
	start := func(adapter keyedEmail) *providerexecutor.Router {
		t.Helper()
		registry := providerexec.NewRegistry()
		require.NoError(t, registry.Register(adapter.Provider()))
		return releasedRouter(t, registry, execution, providerID, cache)
	}
	active := &switchingRouter{start(adapter)}
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(active), testhelper.WorkspaceMailThroughExecutor())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	neighbour := env.SiteActor(t, fixtures.UnstatedOwnerEmail)
	other := testhelper.EID[siteapi.EntityID](fixtures.UnstatedID)

	connect := func(c *siteapi.Client, workspace siteapi.EntityID, key, mailbox string) (account, sender siteapi.EntityID) {
		t.Helper()
		input := firstSenderOf(providerID, siteapi.IntegrationChannelEmail, siteapi.SiteSenderValues{"mailbox": mailbox, "byline": "News"})
		// test writes: the accounts of the two Workspaces that the new release of the adapter judges.
		created, err := c.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
			ProviderID: providerID, Name: siteapi.Name(mailbox), Authorization: siteapi.ConnectionSettings{"key": key}, Sender: input,
		}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
		require.NoError(t, err)
		return created.ID, senderOfAccount(ctx, t, c, workspace, created.ID).ID
	}
	makeDefault := func(c *siteapi.Client, workspace, sender siteapi.EntityID) {
		t.Helper()
		// test writes: choose the account the next send goes through.
		_, err := c.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{IsDefault: siteapi.NewOptBool(true)},
			siteapi.SiteIntegrationsUpdateParams{WorkspaceID: workspace, IntegrationID: sender})
		require.NoError(t, err)
	}
	stale, staleSender := connect(owner, acme(), "old-key", "news@mail.acme.com")
	// test writes: a second sender of the account to be stopped, which raises no item of its own.
	_, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			siteapi.SiteGenericConfigInput{
				Kind: siteapi.SiteGenericConfigInputKindGeneric, ProviderID: providerID, Channel: siteapi.IntegrationChannelEmail,
				ConnectionID: siteapi.NewOptEntityID(stale), Values: siteapi.SiteSenderValues{"mailbox": "offers@mail.acme.com", "byline": "Offers"},
			})},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	_, secondSender := connect(owner, acme(), "good-acme", "relay@mail.acme.com")
	_, neighbourSender := connect(neighbour, other, "good-neighbour", "hello@codebasics.dev")
	makeDefault(owner, acme(), staleSender)
	makeDefault(neighbour, other, neighbourSender)

	// The new release of the adapter refuses the old key.
	adapter.key = `,"pattern":"^good-"`
	active.Router = start(adapter)
	// test writes: the background job is what judges the stored Connections under the new release.
	env.EnqueueJob(t, jobs.SweepConnectionSettingsArgs{})
	env.PerformEnqueuedJobs(t, jobs.SweepConnectionSettingsArgs{})

	catalog, err := owner.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()})
	require.NoError(t, err)
	entry, found := lo.Find(catalog, func(e siteapi.SiteProviderCatalogEntry) bool { return e.ProviderID == providerID })
	require.True(t, found)
	assert.Equal(t, siteapi.ProviderSetupAccountSchema, entry.Setup, "one stopped Connection leaves the Provider available")

	account, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: acme(), ConnectionID: stale})
	require.NoError(t, err)
	assertSettingsFault(t, siteapi.ConnectionSettingsFaultInvalid, account.Standing)
	external, err := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead).ConnectionsGet(ctx,
		externalapi.ConnectionsGetParams{ConnectionID: externalapi.EntityID(stale)})
	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilConnectionSettingsFault(externalapi.ConnectionSettingsFaultInvalid), external.Response.Standing.SettingsFault)

	items := func() []siteapi.SiteAttentionItem {
		return lo.Filter(attentionOf(t, owner, acme()), func(i siteapi.SiteAttentionItem, _ int) bool {
			return i.Kind == siteapi.AttentionKindConnectionSettingsUnusable
		})
	}
	subjects := lo.Map(items(), func(i siteapi.SiteAttentionItem, _ int) siteapi.EntityID {
		subject, _ := i.Subject.Value.OneOf.GetSiteAttentionConnectionSubject()
		return subject.ID
	})
	assert.Equal(t, []siteapi.EntityID{stale}, subjects, "one item however many senders the Connection has")

	send := func(api *externalapi.Client, template int64) (*externalapi.MessageResource, error) {
		// test writes: observe what goes out of each account.
		return api.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
			TemplateID: testhelper.EID[externalapi.EntityID](template), Destination: "reader@example.com",
			Variables: externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`)}),
		}, externalapi.EmailsSendParams{})
	}
	api := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	_, err = send(api, fixtures.TemplateWithVariablesID)
	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, problem.Detail.Or(""), "authorize the connection again")
	neighbourSent, err := send(env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.UnstatedID, apitokens.ScopeEmailsSend)), fixtures.TemplateUnstatedReceiptID)
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, neighbourSent.DeliveryState)
	makeDefault(owner, acme(), secondSender)
	second, err := send(api, fixtures.TemplateWithVariablesID)
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, second.DeliveryState)
	makeDefault(owner, acme(), staleSender)

	before := adapter.sent()
	mod := testhelper.Module[*outboundmessages.Module](env)
	// test writes: the send of a Broadcast through the stopped Connection is what is held.
	err = env.SendBroadcastThrough(t, mod, fixtures.BroadcastScheduledID)
	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	broadcast := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: acme(), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastScheduledID)}
	held, err := owner.SiteEmailBroadcastsGet(ctx, broadcast)
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilHoldReason(siteapi.HoldReasonSettingsUnusable), held.HoldReason)
	afterHold := adapter.sent()
	assert.Equal(t, before, afterHold, "held, not sent")

	// test writes: the new authorization is what releases the held sends.
	_, err = owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name: "news@mail.acme.com", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"key": "good-again"}),
	}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: stale})
	require.NoError(t, err)

	assert.Empty(t, items())
	released := env.DeliverQueuedBroadcastsThrough(t, mod)
	require.NoError(t, released)
	sent, err := owner.SiteEmailBroadcastsGet(ctx, broadcast)
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateSent, sent.SendState)
	afterRelease := adapter.sent()
	assert.NotEqual(t, before, afterRelease)
}

// releasedRouter is the router of one release over registry, run embedded or behind the executor
// execution names, keeping the catalog at cache.
func releasedRouter(t *testing.T, registry *providerexec.Registry, execution, providerID, cache string) *providerexecutor.Router {
	t.Helper()
	policy := providerexecutor.Policy{Now: time.Now, CachePath: cache, CheckCompatibility: connections.CheckManifest}
	var router *providerexecutor.Router
	var err error
	if execution == providerexecutor.Embedded {
		router, err = providerexecutor.New(registry, nil, policy)
	} else {
		policy.Routes = map[string]string{providerID: execution}
		router, err = providerexecutor.New(providerexec.NewRegistry(),
			map[string]providerexec.Executor{execution: integrationstest.Remote(t, registry)}, policy)
	}
	require.NoError(t, err)
	_, err = router.ListProviders(t.Context())
	require.NoError(t, err)
	return router
}
