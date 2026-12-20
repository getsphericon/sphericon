package site_test

import (
	"context"
	"net/http"
	"sync"
	"testing"

	providerexec "github.com/getsphericon/integrations"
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

func (p plainSMSProvider) Manifest() *integrationv1.ProviderManifest {
	manifest := vonage.New(nil, "").Manifest()
	manifest.ProviderId = p.id
	manifest.DisplayName = "Fixture SMS " + p.id
	manifest.UseSchemasJson[integrationv1.Capability_CAPABILITY_SMS_SEND.String()] = `{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type": "object", "additionalProperties": false, "required": ["from"],
		"properties": {"from": {"type": "string", "x-options": {"source": "senders", "exclusive": true}}}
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
	answers map[string]*integrationv1.ConfigureSMSCallbackResponse
}

func newCallbackSMSProvider(id string) *callbackSMSProvider {
	return &callbackSMSProvider{
		plainSMSProvider: plainSMSProvider{id},
		urls:             map[string]string{},
		answers:          map[string]*integrationv1.ConfigureSMSCallbackResponse{},
	}
}

func (p *callbackSMSProvider) Manifest() *integrationv1.ProviderManifest {
	manifest := p.plainSMSProvider.Manifest()
	manifest.Capabilities = append(manifest.Capabilities, integrationv1.Capability_CAPABILITY_SMS_CALLBACK_SETUP)
	return manifest
}

func (p *callbackSMSProvider) answer(from string, reply *integrationv1.ConfigureSMSCallbackResponse) {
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

func (p *callbackSMSProvider) ConfigureSMSCallback(_ context.Context, req *integrationv1.ConfigureSMSCallbackRequest) (*integrationv1.ConfigureSMSCallbackResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	from := req.GetSettings()["from"]
	if reply, ok := p.answers[from]; ok {
		return reply, nil
	}
	p.urls[from] = req.GetUrl()
	return &integrationv1.ConfigureSMSCallbackResponse{Registered: true}, nil
}

// ReadSMSCallback answers what the Provider holds for the sender: the interface asks every adapter
// that sets a callback to read one.
func (p *callbackSMSProvider) ReadSMSCallback(_ context.Context, req *integrationv1.ReadSMSCallbackRequest) (*integrationv1.ReadSMSCallbackResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return &integrationv1.ReadSMSCallbackResponse{Url: p.urls[req.GetSettings()["from"]]}, nil
}

// The senders go on the fixture Connections of Acme: the capable fake Provider takes the place of
// the one of ConnectionAcmeVonage, and the one without the capability of ConnectionAcmeCallbackPlain.
const (
	capableProvider = "vonage"
	plainProvider   = "plivo"
)

var (
	capableAccount = testhelper.EID[siteapi.EntityId](fixtures.ConnectionAcmeVonageID)
	plainAccount   = testhelper.EID[siteapi.EntityId](fixtures.ConnectionAcmeCallbackPlainID)
)

type callbackSetupFixture struct {
	owner     *siteapi.Client
	workspace siteapi.EntityId
}

func (f callbackSetupFixture) sender(connection siteapi.EntityId, from string) (*siteapi.SiteIntegrationResource, error) {
	// test writes: a sender on the Connection, whose callbacks the app sets or leaves to the user.
	return f.owner.SiteIntegrationsCreate(context.Background(), &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender(providerOf(connection), connection, siteapi.SiteSenderValues{"from": from}),
		)},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: f.workspace})
}

// providerOf is the Provider of the fixture Connection.
func providerOf(connection siteapi.EntityId) string {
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

func TestSiteSMSCallbackSetupFollowsTheManifestForAnyProvider(t *testing.T) {
	capable, plain := newCallbackSMSProvider(capableProvider), plainSMSProvider{id: plainProvider}
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(capable))
	require.NoError(t, registry.Register(plain))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	f := callbackSetupFixture{owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}

	// A sender on a Provider that declares the capability is registered on save.
	registered, err := f.sender(capableAccount, "SENDER1")
	require.NoError(t, err)
	state := callbackSetupOf(t, registered)
	assert.Equal(t, siteapi.CallbackSetupRegistered, state)
	assert.Equal(t, registered.HookUrl, capable.held("SENDER1"))

	// The same adapter without the capability is never asked: the user pastes the hook URL.
	manual, err := f.sender(plainAccount, "SENDER1")
	require.NoError(t, err)
	state = callbackSetupOf(t, manual)
	assert.Equal(t, siteapi.CallbackSetupManual, state)
	assert.NotEmpty(t, manual.HookUrl)

	// UNSUPPORTED is a sender with no callback; a write the Provider forbids is manual.
	capable.answer("ALPHA", &integrationv1.ConfigureSMSCallbackResponse{Issue: integrationv1.CheckIssue_CHECK_ISSUE_UNSUPPORTED})
	capable.answer("FORBIDDEN", &integrationv1.ConfigureSMSCallbackResponse{})
	none, err := f.sender(capableAccount, "ALPHA")
	require.NoError(t, err)
	state = callbackSetupOf(t, none)
	assert.Equal(t, siteapi.CallbackSetupNone, state)
	forbidden, err := f.sender(capableAccount, "FORBIDDEN")
	require.NoError(t, err)
	state = callbackSetupOf(t, forbidden)
	assert.Equal(t, siteapi.CallbackSetupManual, state)

	// A new hook key moves a registered sender first; a manual or a callback-less sender is left alone.
	before := capable.held("ALPHA")
	moved, err := f.owner.SiteIntegrationsRegenerateKey(t.Context(), siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: f.workspace, IntegrationId: registered.ID})
	require.NoError(t, err)
	require.NotEqual(t, registered.HookUrl, moved.HookUrl)
	assert.Equal(t, moved.HookUrl, capable.held("SENDER1"))
	state = callbackSetupOf(t, moved)
	assert.Equal(t, siteapi.CallbackSetupRegistered, state)
	_, err = f.owner.SiteIntegrationsRegenerateKey(t.Context(), siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: f.workspace, IntegrationId: none.ID})
	require.NoError(t, err)
	assert.Equal(t, before, capable.held("ALPHA"))

	// A move the Provider refuses keeps the old key.
	capable.answer("SENDER1", &integrationv1.ConfigureSMSCallbackResponse{Issue: integrationv1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS})
	_, err = f.owner.SiteIntegrationsRegenerateKey(t.Context(), siteapi.SiteIntegrationsRegenerateKeyParams{WorkspaceId: f.workspace, IntegrationId: registered.ID})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/config/connectionId")
	assert.Contains(t, testhelper.FieldDetails(problem.Errors)["/config/connectionId"][0], "Fixture SMS vonage")
	kept, err := f.owner.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceId: f.workspace, IntegrationId: registered.ID})
	require.NoError(t, err)
	assert.Equal(t, moved.HookUrl, kept.HookUrl)
}

func TestSiteSMSCallbackSetupRefusalsNameTheProviderAndTheField(t *testing.T) {
	capable := newCallbackSMSProvider(capableProvider)
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(capable))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	f := callbackSetupFixture{owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}
	account := capableAccount

	for _, want := range []struct {
		from  string
		issue integrationv1.CheckIssue
		field string
		text  string
	}{
		{"BADKEY", integrationv1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS, "/config/connectionId", "Fixture SMS vonage does not accept"},
		{"NOSENDER", integrationv1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED, "/config/values/from", "Fixture SMS vonage account has no NOSENDER"},
		{"BUSY", integrationv1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE, "/config", "Fixture SMS vonage could not be reached"},
		{"OTHER", integrationv1.CheckIssue(99), "/config", "Fixture SMS vonage refused"},
	} {
		from := want.from
		capable.answer(from, &integrationv1.ConfigureSMSCallbackResponse{Issue: want.issue})
		_, err := f.sender(account, from)
		problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		details := testhelper.FieldDetails(problem.Errors)
		require.Contains(t, details, want.field, from)
		assert.Contains(t, details[want.field][0], want.text, from)
	}
}

// test writes: a refused Callback setup names the Provider's error code when it gave one.
func TestSiteSMSCallbackSetupRefusalCarriesTheProviderErrorCode(t *testing.T) {
	capable := newCallbackSMSProvider(capableProvider)
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(capable))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	f := callbackSetupFixture{owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}

	capable.answer("CODED", &integrationv1.ConfigureSMSCallbackResponse{Issue: integrationv1.CheckIssue(99), ErrorCode: 20003})
	_, err := f.sender(capableAccount, "CODED")
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	details := testhelper.FieldDetails(problem.Errors)
	require.Contains(t, details, "/config")
	assert.Equal(t, "Fixture SMS vonage refused the callback setup (error 20003)", details["/config"][0])

	capable.answer("PLAIN", &integrationv1.ConfigureSMSCallbackResponse{Issue: integrationv1.CheckIssue(99)})
	_, err = f.sender(capableAccount, "PLAIN")
	problem = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	details = testhelper.FieldDetails(problem.Errors)
	require.Contains(t, details, "/config")
	assert.Equal(t, "Fixture SMS vonage refused the callback setup", details["/config"][0])
}
