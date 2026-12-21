package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteConnectionCheckReportsAFeatureRequiringSetup(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) { checkCredentialAccount(t, mode) })
	}
}

func checkCredentialAccount(t *testing.T, mode string) {
	t.Helper()
	var checks atomic.Int32
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(vonage.New(&http.Client{Transport: connectionCheckTransport(func(r *http.Request) (*http.Response, error) {
		checks.Add(1)
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/account/get-balance", r.URL.Path)
		key, secret, ok := r.BasicAuth()
		assert.True(t, ok)
		assert.Equal(t, "fixture-key", key)
		assert.Equal(t, "fixture-secret", secret)
		w := httptest.NewRecorder()
		_, err := w.WriteString(`{"value":12.34,"autoReload":false}`)
		assert.NoError(t, err)
		return w.Result(), nil
	})}, "")))

	env := testhelper.Setup(t, testhelper.WithProviderExecutor(connectionCheckExecutor(t, registry, mode)))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	other := env.SiteActor(t, fixtures.OwnerJaneEmail)
	ctx := t.Context()
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	globex := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	// test writes: check the saved authorization and confirm its active SMS sender stays enabled.
	created, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID:    "vonage",
		Name:          "Health check account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        smsFirstSender("vonage"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme})
	require.NoError(t, err)

	// test writes: activate another sender and verify that the probe leaves it active.
	sender, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender("vonage", created.ID, siteapi.SiteSenderValues{"from": "Example"}),
		)},
		Enabled: siteapi.NewOptBool(true),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: acme})
	require.NoError(t, err)
	require.True(t, sender.Enabled)

	before := checks.Load()
	// test writes: another Workspace cannot probe this account.
	_, err = other.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: globex, ConnectionID: created.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	// test writes: inspect the authorized account and its callback state.
	report, err := owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: acme, ConnectionID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	assert.Contains(t, report.Features, siteapi.ConnectionFeatureCheck{
		Capability: siteapi.ProviderCapabilityDeliveryCallbacks, Availability: siteapi.ConnectionCheckStateUnavailable,
		Issue:     siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueSetupRequired),
		HookState: siteapi.NewOptConnectionHookState(siteapi.ConnectionHookStateSetupRequired),
	})
	assert.Contains(t, report.Permissions, siteapi.ConnectionPermissionCheck{
		Permission: "accountBalanceRead", Availability: siteapi.ConnectionCheckStateAvailable,
	})
	reread, err := owner.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: acme, IntegrationID: sender.ID})
	require.NoError(t, err)
	assert.True(t, reread.Enabled)
	assert.Equal(t, before+1, checks.Load(), "only the authorized check reaches the provider")
	encoded, err := json.Marshal(report)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), "fixture-key")
	assert.NotContains(t, string(encoded), "fixture-secret")
}

func connectionCheckExecutor(t *testing.T, registry *providerexec.Registry, mode string) providerexec.Executor {
	t.Helper()
	if mode == "grpc" {
		return integrationstest.Remote(t, registry)
	}
	return registry
}

type connectionCheckTransport func(*http.Request) (*http.Response, error)

func (f connectionCheckTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestSiteConnectionRejectsAnotherAccountWhenReplacingCredentials(t *testing.T) {
	env := testhelper.Setup(t)
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	// test writes: try to change the account on the Connection being tested.
	account, err := actor.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID:    "vonage",
		Name:          "SMS account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "original-account", "apiSecret": "original-secret"},
		Sender:        smsFirstSender("vonage"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)

	_, err = actor.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{
		Name:          "Other account",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKey": "other-account", "apiSecret": "other-secret"}),
	}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: workspace, ConnectionID: account.ID})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	row, err := actor.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: account.ID})
	require.NoError(t, err)
	assert.Equal(t, account.ID, row.ID)
	assert.Equal(t, account.Name, row.Name)
	assert.Equal(t, account.ProviderID, row.ProviderID)
	assert.Equal(t, account.SettingsVersion, row.SettingsVersion)
}

func checkRotationRegistry(t *testing.T) *providerexec.Registry {
	t.Helper()
	var revoked atomic.Bool
	revoked.Store(true)
	return rotationRegistry(t, &revoked)
}

func rotationRegistry(t *testing.T, revoked *atomic.Bool) *providerexec.Registry {
	t.Helper()
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(vonage.New(&http.Client{Transport: connectionCheckTransport(func(r *http.Request) (*http.Response, error) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/account/get-balance", r.URL.Path)
		key, secret, ok := r.BasicAuth()
		assert.True(t, ok)
		assert.Equal(t, "fixture-account-acme", key)
		w := httptest.NewRecorder()
		switch {
		case secret == "fixture-secret-acme" && revoked.Load():
			w.WriteHeader(http.StatusUnauthorized)
			_, err := w.WriteString("person@example.com private-message")
			assert.NoError(t, err)
		case secret == "rotated-fixture-secret" || secret == "fixture-secret-acme":
			_, err := w.WriteString(`{"value":25}`)
			assert.NoError(t, err)
		default:
			w.WriteHeader(http.StatusUnauthorized)
			_, err := w.WriteString(secret)
			assert.NoError(t, err)
		}
		return w.Result(), nil
	})}, "")))
	return registry
}

func TestSiteConnectionAuditShowsSafeSetupFailureAndPause(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(checkRotationRegistry(t)))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id := testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID)
	ctx := t.Context()

	report, err := owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: workspace, ConnectionID: id})
	require.NoError(t, err)
	require.Equal(t, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueInvalidCredentials), report.Issue)

	// test writes: pause is a configuration change the audit log records.
	_, err = owner.SiteConnectionsPause(ctx, siteapi.SiteConnectionsPauseParams{WorkspaceID: workspace, ConnectionID: id})
	require.NoError(t, err)

	failures := entriesNamed(t, env, fixtures.OwnerJohnEmail, workspace, "connection.setup_failed")
	require.Equal(t, []string{string(id)}, auditTargetIDs(failures))
	failureDiff, err := json.Marshal(failures[0].Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"operation":{"to":"check"},"issue":{"to":"invalidCredentials"}}`, string(failureDiff))
	changes := entriesNamed(t, env, fixtures.OwnerJohnEmail, workspace, "connection.configure")
	require.Equal(t, []string{string(id)}, auditTargetIDs(changes))
	changeDiff, err := json.Marshal(changes[0].Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"paused":{"from":false,"to":true}}`, string(changeDiff))

	encoded, err := json.Marshal(append(failures, changes...))
	require.NoError(t, err)
	for _, sensitive := range []string{"fixture-account-acme", "fixture-secret-acme", "person@example.com", "private-message"} {
		assert.NotContains(t, string(encoded), sensitive)
	}
}

func TestSiteConnectionRecoversRevokedAuthorization(t *testing.T) {
	var revoked atomic.Bool
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(rotationRegistry(t, &revoked)))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id := testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID)
	update := siteapi.SiteConnectionsUpdateParams{WorkspaceID: workspace, ConnectionID: id}
	check := siteapi.SiteConnectionsCheckParams{WorkspaceID: workspace, ConnectionID: id}
	account, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceID: workspace, ConnectionID: id})
	require.NoError(t, err)
	// test writes: the credential update must preserve the Connection and the sender that depends on it.
	sender, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender("vonage", id, siteapi.SiteSenderValues{"from": "Example"}),
		)},
		Enabled: siteapi.NewOptBool(true),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)

	second, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender("vonage", id, siteapi.SiteSenderValues{"from": "Updates"}),
		)},
		Enabled: siteapi.NewOptBool(false),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)

	revoked.Store(true)
	before, err := owner.SiteConnectionsCheck(ctx, check)
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueInvalidCredentials), before.Issue)

	other := env.SiteActor(t, fixtures.OwnerJaneEmail)
	foreign := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	_, err = other.SiteConnectionsDependencies(ctx, siteapi.SiteConnectionsDependenciesParams{WorkspaceID: foreign, ConnectionID: id})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	const replacement = "rotated-fixture-secret"
	rotated, err := owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name:          account.Name,
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiSecret": replacement}),
	}, update)
	require.NoError(t, err)
	assert.Equal(t, account.ID, rotated.ID)
	assert.Equal(t, account.Name, rotated.Name)
	assert.Equal(t, account.ProviderID, rotated.ProviderID)
	assert.Equal(t, account.SettingsVersion, rotated.SettingsVersion)
	encoded, err := json.Marshal(rotated)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), replacement)

	const rejected = "rejected-fixture-secret"
	_, err = owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name:          "Rejected update",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiSecret": rejected}),
	}, update)
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.NotContains(t, testhelper.SiteMessage(problem), rejected)

	after, err := owner.SiteConnectionsCheck(ctx, check)
	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, after.Access)
	reread, err := owner.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: workspace, IntegrationID: sender.ID})
	require.NoError(t, err)
	assert.Equal(t, sender, reread)
	rereadSecond, err := owner.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceID: workspace, IntegrationID: second.ID})
	require.NoError(t, err)
	assert.Equal(t, second, rereadSecond)
	uses, err := owner.SiteConnectionsDependencies(ctx, siteapi.SiteConnectionsDependenciesParams{WorkspaceID: workspace, ConnectionID: id})
	require.NoError(t, err)
	assert.Contains(t, uses.Senders, siteapi.ConnectionSender{ID: sender.ID, Name: siteapi.Name(sender.Name)})
	assert.Contains(t, uses.Senders, siteapi.ConnectionSender{ID: second.ID, Name: siteapi.Name(second.Name)})

	entries := entriesNamed(t, env, fixtures.OwnerJohnEmail, workspace, events.ActionConnectionAuthorizationUpdate)
	require.Equal(t, []string{string(id)}, auditTargetIDs(entries))
	diff, err := json.Marshal(entries[0].Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"authorization":"changed"}`, string(diff))
}
