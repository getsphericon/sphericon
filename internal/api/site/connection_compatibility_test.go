package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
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
	*integrationexecutor.Registry

	newer []v1.Capability
}

func (e newerExecutor) ListProviders(ctx context.Context) ([]*v1.ProviderManifest, error) {
	manifests, err := e.Registry.ListProviders(ctx)
	for _, manifest := range manifests {
		manifest.Capabilities = append(manifest.Capabilities, e.newer...)
	}
	return manifests, err
}

// translatedManifest is Vonage's manifest in the release that renames the setting of a sender, and reads both.
func translatedManifest() *v1.ProviderManifest {
	manifest := proto.CloneOf(vonage.New(nil, "").Manifest)
	manifest.SettingsVersion = 2
	manifest.UseSchemasJson[v1.Capability_CAPABILITY_SMS_SEND.String()] = `{
		"type":"object","additionalProperties":false,"required":["senderAlias"],"x-identity":["senderAlias"],
		"properties":{"senderAlias":{"type":"string","minLength":1}}
	}`
	manifest.SettingsVersionsRead = []uint32{1, 2}
	return manifest
}

// activate runs the candidate as the release that serves Vonage, its job over the stored settings done.
func activate(t *testing.T, env *testhelper.TestEnv, candidate providerexec.Provider, newer ...v1.Capability) providerexecutor.Status {
	t.Helper()
	remote := integrationexecutor.NewRegistry()
	require.NoError(t, remote.Register(candidate))
	router, err := providerexecutor.New(integrationexecutor.NewRegistry(), map[string]providerexec.Executor{"new": newerExecutor{remote, newer}},
		providerexecutor.Policy{Now: time.Now, Routes: map[string]string{"vonage": "new"}, CheckCompatibility: connections.CheckManifest})
	require.NoError(t, err)
	_, err = router.ListProviders(t.Context())
	require.NoError(t, err)
	// test writes: a sequence under test, the job a release runs over the saved settings as it starts.
	review(t.Context(), t, env, env.Cipher, router)
	return router.Availability("vonage")
}

// A release is judged by every stored use of the Provider: one that asks a capability this build does not know
// is not activated, and a sender that cannot be translated stops its Connection, not the Provider.
func TestProviderExecutorChecksEveryStoredUseBeforeActivating(t *testing.T) {
	const newer v1.Capability = 1234
	demanding := translatedManifest()
	demanding.RequiredCapabilities = []v1.Capability{newer}
	adapter := vonage.New(nil, "")
	refusing := migrationVonage{manifest: translatedManifest(), refusedSender: "Second"}.Provider()
	translating := migrationVonage{manifest: translatedManifest()}.Provider()
	for name, tc := range map[string]struct {
		release func(t *testing.T, env *testhelper.TestEnv) providerexecutor.Status
		status  providerexecutor.Status
		version int32
		fault   siteapi.ConnectionSettingsFault
		field   string
	}{
		"compatible": {
			func(t *testing.T, env *testhelper.TestEnv) providerexecutor.Status {
				t.Helper()
				return activate(t, env, adapter)
			},
			"", 1, "", "from",
		},
		"requires what this build does not know": {
			func(t *testing.T, env *testhelper.TestEnv) providerexecutor.Status {
				t.Helper()
				return activate(t, env, migrationVonage{manifest: demanding}.Provider())
			},
			providerexecutor.UpgradeRequired, 1, "", "from",
		},
		"cannot translate a sender": {
			func(t *testing.T, env *testhelper.TestEnv) providerexecutor.Status {
				t.Helper()
				return activate(t, env, refusing, newer)
			},
			"", 1, siteapi.ConnectionSettingsFaultInvalid, "from",
		},
		"translates it in the next release": {
			func(t *testing.T, env *testhelper.TestEnv) providerexecutor.Status {
				t.Helper()
				activate(t, env, refusing, newer)
				return activate(t, env, translating, newer)
			},
			"", 2, "", "senderAlias",
		},
		"rolled back to one that does not read the new version": {
			func(t *testing.T, env *testhelper.TestEnv) providerexecutor.Status {
				t.Helper()
				activate(t, env, translating, newer)
				return activate(t, env, adapter)
			},
			"", 2, siteapi.ConnectionSettingsFaultUnsupportedVersion, "senderAlias",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.Committed())
			status := tc.release(t, env)
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborTwoTextsID)}

			read, err := owner.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.status, status)
			assert.Equal(t, tc.version, read.SettingsVersion)
			assertSettingsFault(t, tc.fault, read.Standing)
			names := lo.SliceToMap(accountSenders(t, env, fixtures.HarborID, fixtures.ConnectionHarborTwoTextsID), func(s integrations.View) (int64, string) {
				return s.Row.ID, s.Config.Generic.Values[tc.field]
			})
			assert.Equal(t, map[int64]string{fixtures.IntegrationHarborFirstTextID: "FirstSender", fixtures.IntegrationHarborSecondTextID: "Second"}, names)
		})
	}
}

// Settings that do not open stop their Connection and leave the Provider available (ADR 0349).
func TestProviderExecutorStopsAConnectionItsSettingsDoNotOpenFor(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	keyset, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	other, err := secrets.NewCipher(keyset)
	require.NoError(t, err)
	// test writes: a sequence under test, the job of an Instance whose key did not seal the settings.
	review(t.Context(), t, env, other, testhelper.RunningOnly(t, vonage.New(nil, "").Manifest))
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborTwoTextsID)}

	read, err := owner.SiteConnectionsGet(t.Context(), params)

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

// A Connection with no account keeps working until the manifest asks for an account's settings.
func TestProviderExecutorActivatesASavedAccountFreeSource(t *testing.T) {
	free, keyed := integrationstest.SupportDesk{}.Manifest(), integrationstest.SupportDesk{}.Manifest()
	free.ProviderId, keyed.ProviderId = "fixture-reception-rewrap", "fixture-reception-rewrap"
	keyed.AccountSchemaJson = `{"type":"object","additionalProperties":false,"properties":{"key":{"type":"string","writeOnly":true}},"required":["key"]}`
	for name, tc := range map[string]struct {
		manifest *v1.ProviderManifest
		fault    siteapi.ConnectionSettingsFault
	}{
		"as it is": {free, ""}, "once it asks for settings": {keyed, siteapi.ConnectionSettingsFaultUnreadable},
	} {
		t.Run(name, func(t *testing.T) {
			require.Empty(t, connections.CheckManifest(tc.manifest))
			env := testhelper.Setup(t, testhelper.Committed())
			// test writes: a sequence under test, the job over a saved account-free Connection.
			review(t.Context(), t, env, env.Cipher, testhelper.RunningOnly(t, tc.manifest))
			jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
			params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(985010)}

			read, err := jane.SiteConnectionsGet(t.Context(), params)

			require.NoError(t, err)
			assertSettingsFault(t, tc.fault, read.Standing)
		})
	}
}

// A Built-in provider has no account, so a manifest that sends email with no account schema holds
// nothing back: the Test inbox activates.
func TestProviderExecutorActivatesABuiltInProviderWithNoAccountSchema(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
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

const (
	switchingProviderID = "fixture-switching-email"
	mailboxSchema       = `{"type":"object","required":["mailbox"],"x-identity":["mailbox"],"x-sender-name":"byline","properties":{"mailbox":{"type":"string"},"byline":{"type":"string"}}}`
)

// switched is an email account whose Provider an operator moved between two executors.
type switched struct {
	env            *testhelper.TestEnv
	active         *switchingRouter
	local          *integrationexecutor.Registry
	original, next *integrationstest.Email
	cache          string
	// before is the account's sender as it was saved.
	before []string
}

func newSwitched(t *testing.T) *switched {
	t.Helper()
	s := &switched{
		original: integrationstest.NewEmail(switchingProviderID, mailboxSchema, false), next: integrationstest.NewEmail(switchingProviderID, mailboxSchema, false),
		local: integrationexecutor.NewRegistry(), cache: filepath.Join(t.TempDir(), "catalog.json"),
	}
	require.NoError(t, s.local.Register(s.original.Provider()))
	initial, err := providerexecutor.New(s.local, nil, providerexecutor.Policy{Now: time.Now, CachePath: s.cache})
	require.NoError(t, err)
	_, err = initial.ListProviders(t.Context())
	require.NoError(t, err)
	s.active = &switchingRouter{initial}
	s.env = testhelper.Setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(s.active), testhelper.WorkspaceMailThroughExecutor())
	s.before = storedSenders(t, s.env, fixtures.SwitchedID, fixtures.ConnectionSwitchedID)
	return s
}

// to moves the Provider to the route, where remote runs behind the remote executor.
func (s *switched) to(t *testing.T, route string, remote providerexec.Provider) {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(remote))
	router, err := providerexecutor.New(s.local, map[string]providerexec.Executor{"remote": integrationstest.Remote(t, registry)},
		providerexecutor.Policy{Now: time.Now, Routes: map[string]string{switchingProviderID: route}, CachePath: s.cache, CheckCompatibility: connections.CheckManifest})
	require.NoError(t, err)
	_, err = router.ListProviders(t.Context())
	require.NoError(t, err)
	s.active.Router = router
	// test writes: a sequence under test, the job over the saved settings at each executor switch.
	review(t.Context(), t, s.env, s.env.Cipher, s.active)
}

// toUnreadable moves the Provider to an adapter that cannot use the saved sender.
func (s *switched) toUnreadable(t *testing.T) *integrationstest.Email {
	t.Helper()
	changed := integrationstest.NewEmail(switchingProviderID,
		`{"type":"object","required":["address"],"x-identity":["address"],"properties":{"address":{"type":"string"}}}`, false)
	s.to(t, "remote", changed.Provider())
	return changed
}

// executorSwitches are what an operator does, and the executor each leaves in service.
var executorSwitches = map[string]func(t *testing.T, s *switched) (selected, unselected *integrationstest.Email){
	"never switched": func(_ *testing.T, s *switched) (_, _ *integrationstest.Email) { return s.original, s.next },
	"to the remote one": func(t *testing.T, s *switched) (_, _ *integrationstest.Email) {
		t.Helper()
		s.to(t, "remote", s.next.Provider())
		return s.next, s.original
	},
	// The first switch back to a manifest that reads the sender ends the standing.
	"to the remote one after one that cannot use the sender": func(t *testing.T, s *switched) (_, _ *integrationstest.Email) {
		t.Helper()
		s.toUnreadable(t)
		s.to(t, "remote", s.next.Provider())
		return s.next, s.original
	},
	"to the remote one and back": func(t *testing.T, s *switched) (_, _ *integrationstest.Email) {
		t.Helper()
		s.to(t, "remote", s.next.Provider())
		s.to(t, providerexecutor.Embedded, s.next.Provider())
		return s.original, s.next
	},
}

func TestProviderExecutorSwitchSendsThroughTheSelectedExecutorAlone(t *testing.T) {
	for name, move := range executorSwitches {
		t.Run(name, func(t *testing.T) {
			s := newSwitched(t)
			selected, unselected := move(t, s)
			api, form := receiptOf(t, s.env, fixtures.SwitchedID)

			// test writes: the send is the operation under test.
			sent, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

			require.NoError(t, err)
			assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
			assertJourneyMessage(t, selected.Sends(), "reader@example.com", "Hello Ada")
			assert.Empty(t, selected.Sends())
			assert.Empty(t, unselected.Sends())
			after := storedSenders(t, s.env, fixtures.SwitchedID, fixtures.ConnectionSwitchedID)
			assert.Equal(t, s.before, after)
		})
	}
}

func TestProviderExecutorSwitchKeepsASuppressedContactSuppressed(t *testing.T) {
	for name, move := range executorSwitches {
		t.Run(name, func(t *testing.T) {
			s := newSwitched(t)
			selected, unselected := move(t, s)
			api, form := receiptOf(t, s.env, fixtures.SwitchedID)
			form.Destination = fixtures.ContactSwitchedBouncedEmail

			// test writes: the send is the operation under test.
			skipped, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

			require.NoError(t, err)
			assert.Equal(t, externalapi.MessageDeliveryStateSkipped, skipped.DeliveryState)
			assert.Equal(t, externalapi.NewNilSkippedReason(externalapi.SkippedReasonSuppressed), skipped.SkippedReason)
			assert.Empty(t, selected.Sends())
			assert.Empty(t, unselected.Sends())
		})
	}
}

func TestProviderExecutorSwitchChecksTheAccountOnTheSelectedExecutor(t *testing.T) {
	for name, move := range executorSwitches {
		t.Run(name, func(t *testing.T) {
			s := newSwitched(t)
			move(t, s)
			owner := s.env.SiteActor(t, fixtures.SwitchedOwnerEmail)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.SwitchedID), ConnectionID: eid(fixtures.ConnectionSwitchedID)}

			report, err := owner.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
		})
	}
}

// A sender the adapter cannot use stops its Connection, not the Provider.
func TestProviderExecutorSwitchStopsAConnectionTheAdapterCannotUse(t *testing.T) {
	s := newSwitched(t)
	changed := s.toUnreadable(t)
	owner := s.env.SiteActor(t, fixtures.SwitchedOwnerEmail)
	params := siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.SwitchedID), ConnectionID: eid(fixtures.ConnectionSwitchedID)}

	read, err := owner.SiteConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assertSettingsFault(t, siteapi.ConnectionSettingsFaultInvalid, read.Standing)
	assert.Empty(t, s.active.Availability(switchingProviderID))
	assert.Empty(t, changed.Sends())
}

// keyedEmail is the test email adapter with an account schema a test tightens, as a new version of
// an adapter does, and a record of everything it sent.
type keyedEmail struct {
	*integrationstest.Email

	keyPattern string
	mu         *sync.Mutex
	to         *[]string
}

func (p keyedEmail) Provider() providerexec.Provider {
	provider := p.Email.Provider()
	provider.Manifest = p.Manifest()
	provider.Email = p
	return provider
}

func (p keyedEmail) Manifest() *v1.ProviderManifest {
	manifest := p.Email.Manifest()
	manifest.AccountSchemaJson = string(lo.Must(json.Marshal(map[string]any{
		"type": "object", "required": []string{"key"},
		"properties": map[string]any{"key": map[string]any{"type": "string", "writeOnly": true, "pattern": p.keyPattern}},
	})))
	return manifest
}

func (p keyedEmail) SendEmail(_ context.Context, req *v1.SendEmailRequest) (*v1.SendEmailResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	*p.to = append(*p.to, req.GetEnvelopeTo()[0])
	return &v1.SendEmailResponse{Result: &v1.SendResult{Outcome: v1.SendOutcome_SEND_OUTCOME_ACCEPTED}, MessageId: req.GetEnvelopeTo()[0]}, nil
}

func (p keyedEmail) sent() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(*p.to)
}

const stoppingProviderID = "fixture-stopping-email"

// refusing is the app under the new release of an adapter, which takes no key but one that starts with "good-".
type refusing struct {
	env     *testhelper.TestEnv
	adapter keyedEmail
}

func newRefusing(t *testing.T, execution string) *refusing {
	t.Helper()
	r := &refusing{adapter: keyedEmail{
		Email: integrationstest.NewEmail(stoppingProviderID, mailboxSchema, false), keyPattern: "^good-", mu: &sync.Mutex{}, to: &[]string{},
	}}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(r.adapter.Provider()))
	router := releasedRouter(t, registry, execution, stoppingProviderID, filepath.Join(t.TempDir(), "catalog.json"))
	r.env = testhelper.Setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(router), testhelper.WorkspaceMailThroughExecutor())
	return r
}

// sweep runs the background job that judges the stored Connections under the new release.
func (r *refusing) sweep(t *testing.T) {
	t.Helper()
	r.env.EnqueueJob(t, jobs.SweepConnectionSettingsArgs{})
	r.env.PerformEnqueuedJobs(t, jobs.SweepConnectionSettingsArgs{})
}

// unusableAccounts are the accounts the Workspace is told it cannot use.
func unusableAccounts(items []siteapi.SiteAttentionItem) []siteapi.EntityID {
	return lo.FilterMap(items, func(item siteapi.SiteAttentionItem, _ int) (siteapi.EntityID, bool) {
		subject, _ := item.Subject.Value.OneOf.GetSiteAttentionConnectionSubject()
		return subject.ID, item.Kind == siteapi.AttentionKindConnectionSettingsUnusable
	})
}

// executions are the two ways an adapter runs.
var executions = []string{providerexecutor.Embedded, "remote"}

// One account the adapter cannot read stops alone: the Provider stays available, the other accounts
// of it send, and a new authorization releases what was held (ADR 0349).
func TestAConnectionWithUnusableSettingsIsStopped(t *testing.T) {
	for _, execution := range executions {
		t.Run(execution, func(t *testing.T) {
			r := newRefusing(t, execution)
			r.sweep(t)
			owner := r.env.SiteActor(t, fixtures.TradingOwnerEmail)
			params := siteapi.SiteConnectionsListParams{WorkspaceID: eid(fixtures.TradingID)}

			accounts, err := owner.SiteConnectionsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, map[siteapi.EntityID]judged{
				eid(fixtures.ConnectionTradingOldID): {1, siteapi.ConnectionSettingsFaultInvalid}, eid(fixtures.ConnectionTradingGoodID): {1, ""},
			}, judgedAccounts(accounts))
		})
	}
}

func TestExternalConnectionsGetShowsUnusableSettings(t *testing.T) {
	r := newRefusing(t, providerexecutor.Embedded)
	api := r.env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.HaltedIntegrationsTokenPrefix, fixtures.HaltedIntegrationsTokenSecret))
	params := externalapi.ConnectionsGetParams{ConnectionID: testhelper.EID[externalapi.EntityID](fixtures.ConnectionHaltedID)}

	account, err := api.ConnectionsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilConnectionSettingsFault(externalapi.ConnectionSettingsFaultInvalid), account.Response.Standing.SettingsFault)
}

func TestAConnectionWithUnusableSettingsLeavesItsProviderAvailable(t *testing.T) {
	for _, execution := range executions {
		t.Run(execution, func(t *testing.T) {
			r := newRefusing(t, execution)
			owner := r.env.SiteActor(t, fixtures.HaltedOwnerEmail)
			params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.HaltedID)}

			catalog, err := owner.SiteConnectionsCatalog(t.Context(), params)

			require.NoError(t, err)
			setups := lo.SliceToMap(catalog, func(e siteapi.SiteProviderCatalogEntry) (string, siteapi.ProviderSetup) { return e.ProviderID, e.Setup })
			assert.Equal(t, siteapi.ProviderSetupAccountSchema, setups[stoppingProviderID])
		})
	}
}

func TestAttentionNamesAConnectionWithUnusableSettingsOnce(t *testing.T) {
	r := newRefusing(t, providerexecutor.Embedded)
	owner := r.env.SiteActor(t, fixtures.HaltedOwnerEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.HaltedID)}

	attention, err := owner.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.ConnectionHaltedID)}, unusableAccounts(attention.Items), "one item however many senders the Connection has")
}

// The list reads what is stored, and a new authorization clears it (TestSiteConnectionsUpdateReleasesTheBroadcastHeld).
func TestAttentionLeavesOutTheConnectionsWithUsableSettings(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.GazetteOwnerEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.GazetteID)}

	attention, err := owner.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.ConnectionGazetteStoppedID)}, unusableAccounts(attention.Items))
}

func TestASendThroughAConnectionWithUnusableSettingsIsRefused(t *testing.T) {
	for _, execution := range executions {
		t.Run(execution, func(t *testing.T) {
			r := newRefusing(t, execution)
			api, form := receiptOf(t, r.env, fixtures.HaltedID)

			// test writes: the send is the operation under test.
			_, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, problem.Detail.Or(""), "authorize the connection again")
			delivered := r.adapter.sent()
			assert.Empty(t, delivered)
		})
	}
}

func TestOtherAccountsOfAProviderSendBesideAStoppedOne(t *testing.T) {
	for _, execution := range executions {
		for name, workspace := range map[string]int64{"of the same Workspace": fixtures.TradingID, "of another Workspace": fixtures.BystanderID} {
			t.Run(execution+", "+name, func(t *testing.T) {
				r := newRefusing(t, execution)
				r.sweep(t)
				api, form := receiptOf(t, r.env, workspace)

				// test writes: the send is the operation under test.
				sent, err := api.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

				require.NoError(t, err)
				assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
				delivered := r.adapter.sent()
				assert.Equal(t, []string{"reader@example.com"}, delivered)
			})
		}
	}
}

func TestABroadcastThroughAConnectionWithUnusableSettingsIsHeld(t *testing.T) {
	for _, execution := range executions {
		t.Run(execution, func(t *testing.T) {
			r := newRefusing(t, execution)
			// test writes: a sequence under test, a Broadcast sent through the stopped Connection waits.
			waits := r.env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](r.env), fixtures.BroadcastHaltedDraftID)
			require.ErrorIs(t, waits, testhelper.ErrBroadcastWaits)
			owner := r.env.SiteActor(t, fixtures.HaltedOwnerEmail)
			params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.HaltedID), BroadcastID: eid(fixtures.BroadcastHaltedDraftID)}

			held, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewNilHoldReason(siteapi.HoldReasonSettingsUnusable), held.HoldReason)
			delivered := r.adapter.sent()
			assert.Empty(t, delivered, "held, not sent")
		})
	}
}

func TestSiteConnectionsUpdateReleasesTheBroadcastHeld(t *testing.T) {
	for _, execution := range executions {
		t.Run(execution, func(t *testing.T) {
			r := newRefusing(t, execution)
			// test writes: a sequence under test, a Broadcast sent through the stopped Connection waits.
			waits := r.env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](r.env), fixtures.BroadcastHaltedDraftID)
			require.ErrorIs(t, waits, testhelper.ErrBroadcastWaits)
			owner := r.env.SiteActor(t, fixtures.HaltedOwnerEmail)
			params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.HaltedID), ConnectionID: eid(fixtures.ConnectionHaltedID)}
			form := fakeConnectionForm(gofakeit.New(1))
			form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"key": "good-again"}))

			updated, err := owner.SiteConnectionsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assertSettingsFault(t, "", updated.Standing)
			released := r.env.DeliverQueuedBroadcastsThrough(t, testhelper.Module[*outboundmessages.Module](r.env))
			require.NoError(t, released)
			broadcast, delivered := r.env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastHaltedDraftID), r.adapter.sent()
			assert.Equal(t, sendstate.Sent, broadcast.SendState)
			assert.Equal(t, []string{fixtures.ContactHaltedReaderEmail}, delivered)
		})
	}
}

// releasedRouter is the router of one release over registry, run embedded or behind the executor
// execution names, keeping the catalog at cache.
func releasedRouter(t *testing.T, registry *integrationexecutor.Registry, execution, providerID, cache string) *providerexecutor.Router {
	t.Helper()
	policy := providerexecutor.Policy{Now: time.Now, CachePath: cache, CheckCompatibility: connections.CheckManifest}
	var router *providerexecutor.Router
	var err error
	if execution == providerexecutor.Embedded {
		router, err = providerexecutor.New(registry, nil, policy)
	} else {
		policy.Routes = map[string]string{providerID: execution}
		router, err = providerexecutor.New(integrationexecutor.NewRegistry(),
			map[string]providerexec.Executor{execution: integrationstest.Remote(t, registry)}, policy)
	}
	require.NoError(t, err)
	_, err = router.ListProviders(t.Context())
	require.NoError(t, err)
	return router
}
