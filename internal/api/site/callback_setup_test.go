package site_test

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// plainSMSProvider is an SMS Provider whose sender is an exclusive resource and whose adapter
// does not declare Callback setup.
type plainSMSProvider struct{ id string }

func (p plainSMSProvider) Provider() providerexec.Provider {
	// An empty Registry answers what no test asks of it as unsupported.
	return providerexec.Provider{Manifest: p.Manifest(), Options: p, SMS: integrationexecutor.NewRegistry(), Callbacks: integrationexecutor.NewRegistry()}
}

func (p plainSMSProvider) Manifest() *integrationv1.ProviderManifest {
	manifest := vonage.New(nil, "").Manifest
	manifest.ProviderId = p.id
	manifest.DisplayName = "Fixture SMS " + p.id
	manifest.UseSchemasJson[integrationv1.Capability_CAPABILITY_SMS_SEND.String()] = `{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type": "object", "additionalProperties": false, "required": ["senderAlias"], "x-identity": ["senderAlias"],
		"properties": {"senderAlias": {"type": "string", "x-options": {"source": "senders", "exclusive": true}}}
	}`
	return manifest
}

func (plainSMSProvider) ListOptions(_ context.Context, req *integrationv1.ListOptionsRequest) (*integrationv1.ListOptionsResponse, error) {
	if req.GetSelectedValue() == "" {
		return &integrationv1.ListOptionsResponse{}, nil
	}
	return &integrationv1.ListOptionsResponse{Options: []*integrationv1.ResourceOption{{Value: req.GetSelectedValue(), Label: req.GetSelectedValue()}}}, nil
}

// callbackSMSProvider declares Callback setup and records what it was asked and what it holds.
type callbackSMSProvider struct {
	plainSMSProvider

	mu sync.Mutex
	// urls is the callback address the Provider holds for each sender.
	urls map[string]string
	// answers is what the write answers for a sender; a sender with none is registered.
	answers map[string]*integrationv1.ConfigureHookResponse
}

func newCallbackSMSProvider(id string) *callbackSMSProvider {
	return &callbackSMSProvider{
		plainSMSProvider: plainSMSProvider{id},
		urls:             map[string]string{},
		answers:          map[string]*integrationv1.ConfigureHookResponse{},
	}
}

func (p *callbackSMSProvider) Provider() providerexec.Provider {
	provider := p.plainSMSProvider.Provider()
	provider.Manifest = p.Manifest()
	provider.Hooks = p
	return provider
}

func (p *callbackSMSProvider) Manifest() *integrationv1.ProviderManifest {
	manifest := p.plainSMSProvider.Manifest()
	manifest.Capabilities = append(manifest.Capabilities, integrationv1.Capability_CAPABILITY_HOOK_SETUP)
	return manifest
}

func (p *callbackSMSProvider) answer(from string, reply *integrationv1.ConfigureHookResponse) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.answers[from] = reply
}

// held is the callback address the Provider holds for the sender.
func (p *callbackSMSProvider) held(from string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.urls[from]
}

func (p *callbackSMSProvider) ConfigureHook(_ context.Context, req *integrationv1.ConfigureHookRequest) (*integrationv1.ConfigureHookResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	from := req.GetSettings()["senderAlias"]
	if reply, ok := p.answers[from]; ok {
		return reply, nil
	}
	p.urls[from] = req.GetUrl()
	return &integrationv1.ConfigureHookResponse{Registered: true}, nil
}

// InspectHook answers what the Provider holds for the sender: the interface asks every adapter
// that sets a callback to read one.
func (p *callbackSMSProvider) InspectHook(_ context.Context, req *integrationv1.InspectHookRequest) (*integrationv1.InspectHookResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return &integrationv1.InspectHookResponse{Url: p.urls[req.GetSettings()["senderAlias"]]}, nil
}

// The senders go on the fixture Connections of Acme: the capable fake Provider takes the place of
// the one of ConnectionAcmeVonage, and the one without the capability of ConnectionAcmeCallbackPlain.
const (
	capableProvider = "vonage"
	plainProvider   = "plivo"
)

var (
	capableAccount = testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID)
	plainAccount   = testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeCallbackPlainID)
)

type callbackSetupFixture struct {
	owner     *siteapi.Client
	workspace siteapi.EntityID
}

func (f callbackSetupFixture) sender(connection siteapi.EntityID, from string) (*siteapi.SiteIntegrationResource, error) {
	// test writes: a sender on the Connection, whose callbacks the app sets or leaves to the user.
	return f.owner.SiteIntegrationsCreate(context.Background(), &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender(providerOf(connection), connection, siteapi.SiteSenderValues{"senderAlias": from}),
		)},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: f.workspace})
}

// providerOf is the Provider of the fixture Connection.
func providerOf(connection siteapi.EntityID) string {
	if connection == plainAccount {
		return plainProvider
	}
	return capableProvider
}

func callbackSetupOf(t *testing.T, row *siteapi.SiteIntegrationResource) siteapi.CallbackSetup {
	t.Helper()
	cfg, ok := row.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	return cfg.CallbackSetup.Or("")
}

// A refusal is the account's own matter, so the log of the application holds only a missing answer.
func TestOnlyACallbackChangeTheProviderDidNotAnswerIsLogged(t *testing.T) {
	for name, tc := range map[string]struct {
		issue  integrationv1.IssueKind
		logged bool
	}{
		"the provider refuses the account": {integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, false},
		"the provider does not answer":     {integrationv1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE, true},
	} {
		t.Run(name, func(t *testing.T) {
			capable := newCallbackSMSProvider(capableProvider)
			registry := integrationexecutor.NewRegistry()
			require.NoError(t, registry.Register(capable.Provider()))
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
			f := callbackSetupFixture{owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
			sender, err := f.sender(capableAccount, "SENDER1")
			require.NoError(t, err)
			capable.answer("SENDER1", &integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: tc.issue}})
			logs := captureLogs(t)

			_, err = f.owner.SiteIntegrationsConfigureHook(t.Context(), &siteapi.HookActionInput{Action: siteapi.HookActionInputActionRelease},
				siteapi.SiteIntegrationsConfigureHookParams{WorkspaceID: f.workspace, IntegrationID: sender.ID})

			require.NoError(t, err)
			assert.NotEmpty(t, capable.held("SENDER1"), "the Provider changed nothing")
			assert.Equal(t, tc.logged, strings.Contains(logs.String(), "level=WARN"), logs.String())
		})
	}
}

func TestSiteSMSCallbackSetupFollowsTheManifestForAnyProvider(t *testing.T) {
	capable, plain := newCallbackSMSProvider(capableProvider), plainSMSProvider{id: plainProvider}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(capable.Provider()))
	require.NoError(t, registry.Register(plain.Provider()))
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry), testhelper.WithClock(clock.Now))
	f := callbackSetupFixture{owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

	// A sender on a Provider that declares the capability is registered on save.
	registered, err := f.sender(capableAccount, "SENDER1")
	require.NoError(t, err)
	state := callbackSetupOf(t, registered)
	assert.Equal(t, siteapi.CallbackSetupRegistered, state)
	assert.Equal(t, registered.HookURL, capable.held("SENDER1"))

	// The same adapter without the capability is never asked: the user pastes the hook URL.
	manual, err := f.sender(plainAccount, "SENDER1")
	require.NoError(t, err)
	state = callbackSetupOf(t, manual)
	assert.Equal(t, siteapi.CallbackSetupManual, state)
	assert.NotEmpty(t, manual.HookURL)

	// UNSUPPORTED is a sender with no callback; a write the Provider forbids is manual.
	capable.answer("ALPHA", &integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_UNSUPPORTED}})
	capable.answer("FORBIDDEN", &integrationv1.ConfigureHookResponse{})
	none, err := f.sender(capableAccount, "ALPHA")
	require.NoError(t, err)
	state = callbackSetupOf(t, none)
	assert.Equal(t, siteapi.CallbackSetupNone, state)
	capable.answer("REFUSED", &integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_REQUEST_REFUSED}})
	capable.answer("CODED", &integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind(99), ErrorCode: 20003}})
	for _, from := range []string{"REFUSED", "CODED"} {
		refused, err := f.sender(capableAccount, from)
		require.NoError(t, err)
		setup := callbackSetupOf(t, refused)
		assert.Equal(t, siteapi.CallbackSetupManual, setup, from)
	}
	forbidden, err := f.sender(capableAccount, "FORBIDDEN")
	require.NoError(t, err)
	state = callbackSetupOf(t, forbidden)
	assert.Equal(t, siteapi.CallbackSetupManual, state)

	// A new hook key moves a registered sender first; a manual or a callback-less sender is left alone.
	before := capable.held("ALPHA")
	moved, err := rotateIntegrationKey(t.Context(), t, f.owner, siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: f.workspace, IntegrationID: registered.ID})
	require.NoError(t, err)
	require.NotEqual(t, registered.HookURL, moved.HookURL)
	assert.Equal(t, moved.HookURL, capable.held("SENDER1"))
	state = callbackSetupOf(t, moved)
	assert.Equal(t, siteapi.CallbackSetupRegistered, state)
	_, err = rotateIntegrationKey(t.Context(), t, f.owner, siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: f.workspace, IntegrationID: none.ID})
	require.NoError(t, err)
	assert.Equal(t, before, capable.held("ALPHA"))

	// A move the Provider refuses keeps the old key; the overlap of the rotation above is over.
	clock.Advance(25 * time.Hour)
	capable.answer("SENDER1", &integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS}})
	_, err = rotateIntegrationKey(t.Context(), t, f.owner, siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: f.workspace, IntegrationID: registered.ID})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "config.connectionId")
	assert.Contains(t, map[string]string(problem.Fields)["config.connectionId"], "Fixture SMS vonage")
	capable.answer("SENDER1", &integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_REQUEST_REFUSED, ErrorCode: 20003}})
	_, err = rotateIntegrationKey(t.Context(), t, f.owner, siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: f.workspace, IntegrationID: registered.ID})
	problem = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields)["config"], "error 20003")
	kept, err := f.owner.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceID: f.workspace, IntegrationID: registered.ID})
	require.NoError(t, err)
	assert.Equal(t, moved.HookURL, kept.HookURL)
}

func TestSiteSMSCallbackSetupRefusalsNameTheProviderAndTheField(t *testing.T) {
	capable := newCallbackSMSProvider(capableProvider)
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(capable.Provider()))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	f := callbackSetupFixture{owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	account := capableAccount

	for _, want := range []struct {
		from  string
		issue integrationv1.IssueKind
		field string
		text  string
	}{
		{"BADKEY", integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, "config.connectionId", "Fixture SMS vonage does not accept"},
		{"NOSENDER", integrationv1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, "config.values.senderAlias", "Fixture SMS vonage account has no NOSENDER"},
	} {
		from := want.from
		capable.answer(from, &integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: want.issue}})
		_, err := f.sender(account, from)
		problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		details := map[string]string(problem.Fields)
		require.Contains(t, details, want.field, from)
		assert.Contains(t, details[want.field], want.text, from)
	}
}
