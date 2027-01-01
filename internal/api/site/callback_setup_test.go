package site_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// answeredHooks is a Provider that answers every change of a callback the same way.
type answeredHooks struct {
	providerexec.Executor

	reply *integrationv1.ConfigureHookResponse
}

func (a answeredHooks) ConfigureHook(context.Context, *integrationv1.ConfigureHookRequest) (*integrationv1.ConfigureHookResponse, error) {
	return a.reply, nil
}

// withHookAnswer runs the made-up SMS Provider with the answer. The recorder keeps what the Provider holds.
func withHookAnswer(t *testing.T, reply *integrationv1.ConfigureHookResponse) (testhelper.Option, *testhelper.FixtureHookRecorder) {
	t.Helper()
	executor, hooks := testhelper.FixtureSMSHookExecutor(t, false)
	return testhelper.WithProviderExecutor(answeredHooks{Executor: executor, reply: reply}), hooks
}

func hookIssue(kind integrationv1.IssueKind, code int32) *integrationv1.ConfigureHookResponse {
	return &integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: kind, ErrorCode: code}}
}

// newSMSSenderForm is a new sender on the free SMS account of Courier.
func newSMSSenderForm() *siteapi.SiteCreateIntegrationInput {
	return fakeIntegrationChannelForm(gofakeit.New(1), testhelper.FixtureSMSHookProviderID, siteapi.IntegrationChannelSMS,
		fixtures.ConnectionCourierSmsFreeID, siteapi.SiteSenderValues{"from": "COURIER3"})
}

// UNSUPPORTED is a sender with no callback. A write the Provider forbids leaves the callback to the user, one with
// an error code of its own too.
func TestSiteSMSCallbackSetupFollowsTheAnswerOfTheProvider(t *testing.T) {
	for name, tc := range map[string]struct {
		reply *integrationv1.ConfigureHookResponse
		want  siteapi.CallbackSetup
	}{
		"the sender takes no callback":   {hookIssue(integrationv1.IssueKind_ISSUE_KIND_UNSUPPORTED, 0), siteapi.CallbackSetupNone},
		"nothing was registered":         {&integrationv1.ConfigureHookResponse{}, siteapi.CallbackSetupManual},
		"the Provider refuses":           {hookIssue(integrationv1.IssueKind_ISSUE_KIND_REQUEST_REFUSED, 0), siteapi.CallbackSetupManual},
		"an issue this release misreads": {hookIssue(integrationv1.IssueKind(99), 20003), siteapi.CallbackSetupManual},
	} {
		t.Run(name, func(t *testing.T) {
			provider, _ := withHookAnswer(t, tc.reply)
			env := testhelper.Setup(t, provider)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
			form := newSMSSenderForm()

			created, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewOptCallbackSetup(tc.want), created.Config.OneOf.SiteGenericConfig.CallbackSetup)
			stored, err := env.Unscoped.Integration.Query().Where(integration.ConnectionID(fixtures.ConnectionCourierSmsFreeID)).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, hookURLOf(env, stored.IngestKey), created.HookURL)
		})
	}
}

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

// An adapter that does not declare the capability is never asked: the user pastes the hook URL.
func TestSiteSMSCallbackOfAProviderThatSetsNoneIsManual(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	err := registry.Register(plainSMSProvider{id: "plivo"}.Provider())
	require.NoError(t, err)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: acme()}
	form := fakeIntegrationChannelForm(gofakeit.New(1), "plivo", siteapi.IntegrationChannelSMS, fixtures.ConnectionAcmeCallbackPlainID, siteapi.SiteSenderValues{"senderAlias": "SENDER1"})

	created, err := john.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptCallbackSetup(siteapi.CallbackSetupManual), created.Config.OneOf.SiteGenericConfig.CallbackSetup)
	stored, err := env.Unscoped.Integration.Query().Where(integration.ConnectionID(fixtures.ConnectionAcmeCallbackPlainID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, hookURLOf(env, stored.IngestKey), created.HookURL)
}

func TestSiteSMSCallbackSetupRefusalsNameTheProviderAndTheField(t *testing.T) {
	for name, tc := range map[string]struct {
		issue integrationv1.IssueKind
		field string
		text  string
	}{
		"the account": {integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, "config.connectionId", "Fixture SMS Hook does not accept"},
		"the sender":  {integrationv1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, "config.values.from", "Fixture SMS Hook account has no COURIER3"},
	} {
		t.Run(name, func(t *testing.T) {
			provider, _ := withHookAnswer(t, hookIssue(tc.issue, 0))
			env := testhelper.Setup(t, provider)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.CourierID)}
			form := newSMSSenderForm()

			_, err := cora.SiteIntegrationsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields[tc.field], tc.text)
			saved, err := env.Unscoped.Integration.Query().Where(integration.ConnectionID(fixtures.ConnectionCourierSmsFreeID)).Exist(t.Context())
			require.NoError(t, err)
			assert.False(t, saved)
		})
	}
}

// A new hook key leaves alone the callback the user sets, and a sender that has none. The registered one is moved
// (TestSiteSMSSenderMovesItsCallbackToANewKey).
func TestSiteSMSSenderTheAppDoesNotRegisterKeepsItsCallbackOnANewKey(t *testing.T) {
	for name, tc := range map[string]struct {
		email                  string
		workspace, integration int64
		key                    string
		setup                  siteapi.CallbackSetup
	}{
		"manual": {fixtures.CourierOwnerEmail, fixtures.CourierID, fixtures.IntegrationCourierSmsManualID, fixtures.IntegrationCourierSmsManualIngestKey, siteapi.CallbackSetupManual},
		"none":   {fixtures.ForktonOwnerFernEmail, fixtures.KickoffID, fixtures.IntegrationKickoffSmsID, fixtures.IntegrationKickoffSmsIngestKey, siteapi.CallbackSetupNone},
	} {
		t.Run(name, func(t *testing.T) {
			executor, hooks := testhelper.FixtureSMSHookExecutor(t, true)
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: eid(tc.workspace), IntegrationID: eid(tc.integration)}

			rotation, err := owner.SiteIntegrationsCreateKeyRotation(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewOptCallbackSetup(tc.setup), rotation.Integration.Config.OneOf.SiteGenericConfig.CallbackSetup)
			stored, err := env.Unscoped.Integration.Get(t.Context(), tc.integration)
			require.NoError(t, err)
			assert.NotEqual(t, tc.key, stored.IngestKey)
			assert.Equal(t, hookURLOf(env, stored.IngestKey), rotation.Integration.HookURL)
			received := hooks.Received()
			assert.Empty(t, received)
		})
	}
}

// A move of the callback the Provider refuses keeps the key.
func TestSiteSMSSenderKeepsItsKeyWhenTheProviderRefusesTheMove(t *testing.T) {
	for name, tc := range map[string]struct {
		reply *integrationv1.ConfigureHookResponse
		field string
		text  string
	}{
		"the account": {hookIssue(integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, 0), "config.connectionId", "Fixture SMS Hook"},
		"the move":    {hookIssue(integrationv1.IssueKind_ISSUE_KIND_REQUEST_REFUSED, 20003), "config", "error 20003"},
	} {
		t.Run(name, func(t *testing.T) {
			provider, _ := withHookAnswer(t, tc.reply)
			env := testhelper.Setup(t, provider)
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsCreateKeyRotationParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSmsHookedID)}

			_, err := cora.SiteIntegrationsCreateKeyRotation(t.Context(), params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields[tc.field], tc.text)
			kept, err := env.Unscoped.Integration.Get(t.Context(), fixtures.IntegrationCourierSmsHookedID)
			require.NoError(t, err)
			assert.Equal(t, fixtures.IntegrationCourierSmsHookedIngestKey, kept.IngestKey)
		})
	}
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
			provider, hooks := withHookAnswer(t, hookIssue(tc.issue, 0))
			env := testhelper.Setup(t, provider)
			hooks.HoldURL("courier-smshooked", "COURIER1", hookURLOf(env, fixtures.IntegrationCourierSmsHookedIngestKey))
			cora := env.SiteActor(t, fixtures.CourierOwnerEmail)
			params := siteapi.SiteIntegrationsConfigureHookParams{WorkspaceID: eid(fixtures.CourierID), IntegrationID: eid(fixtures.IntegrationCourierSmsHookedID)}
			form := &siteapi.HookActionInput{Action: siteapi.HookActionInputActionRelease}
			logs := captureLogs(t)

			_, err := cora.SiteIntegrationsConfigureHook(t.Context(), form, params)

			require.NoError(t, err)
			logged := logs.String()
			warned := strings.Contains(logged, "level=WARN")
			assert.Equal(t, tc.logged, warned, logged)
		})
	}
}
