package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteConnectionCheckReportsAFeatureRequiringSetup(t *testing.T) {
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

	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	other := env.SiteActor(t, fixtures.OwnerJaneEmail)
	ctx := t.Context()
	acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	globex := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	// test writes: check the saved authorization and confirm its active SMS sender stays enabled.
	created, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderId:    "vonage",
		Name:          "Health check account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
		Sender:        testhelper.FirstSenderOf(smsSender("vonage", "", siteapi.SiteSenderValues{"from": "Acme"})),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: acme})
	require.NoError(t, err)

	sender, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender("vonage", created.ID, siteapi.SiteSenderValues{"from": "Example"}),
		)},
		Enabled: siteapi.NewOptBool(true),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: acme})
	require.NoError(t, err)
	require.True(t, sender.Enabled)

	_, err = other.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceId: globex, ID: created.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	report, err := owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceId: acme, ID: created.ID})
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
	reread, err := owner.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: acme, ID: sender.ID})
	require.NoError(t, err)
	assert.True(t, reread.Enabled)
	// One check when the account was saved, and the one just asked for.
	assert.EqualValues(t, 2, checks.Load())
	encoded, err := json.Marshal(report)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), "fixture-key")
	assert.NotContains(t, string(encoded), "fixture-secret")
}

type connectionCheckTransport func(*http.Request) (*http.Response, error)

func (f connectionCheckTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestSiteConnectionRejectsAnotherAccountWhenReplacingCredentials(t *testing.T) {
	env := testhelper.Setup(t)
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	// test writes: try to change the account on the Connection being tested.
	account, err := actor.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderId:    "vonage",
		Name:          "SMS account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "original-account", "apiSecret": "original-secret"},
		Sender:        testhelper.FirstSenderOf(smsSender("vonage", "", siteapi.SiteSenderValues{"from": "Acme"})),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)

	_, err = actor.SiteConnectionsUpdate(t.Context(), &siteapi.UpdateConnectionInput{
		Name:          "Other account",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKey": "other-account", "apiSecret": "other-secret"}),
	}, siteapi.SiteConnectionsUpdateParams{WorkspaceId: workspace, ID: account.ID})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	row, err := actor.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceId: workspace, ID: account.ID})
	require.NoError(t, err)
	assert.Equal(t, account.ID, row.ID)
	assert.Equal(t, account.Name, row.Name)
	assert.Equal(t, account.ProviderId, row.ProviderId)
	assert.Equal(t, account.SettingsVersion, row.SettingsVersion)
}

func checkRotationRegistry(t *testing.T) *providerexec.Registry {
	t.Helper()
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(vonage.New(&http.Client{Transport: connectionCheckTransport(func(r *http.Request) (*http.Response, error) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/account/get-balance", r.URL.Path)
		key, secret, ok := r.BasicAuth()
		assert.True(t, ok)
		assert.Equal(t, "fixture-account-acme", key)
		w := httptest.NewRecorder()
		switch secret {
		case "fixture-secret-acme":
			w.WriteHeader(http.StatusUnauthorized)
			_, err := w.WriteString("person@example.com private-message")
			assert.NoError(t, err)
		case "rotated-fixture-secret":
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
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	id := testhelper.EID[siteapi.EntityId](fixtures.ConnectionAcmeVonageID)
	ctx := t.Context()

	report, err := owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	require.Equal(t, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueInvalidCredentials), report.Issue)

	// test writes: pause is a configuration change the audit log records.
	_, err = owner.SiteConnectionsSetPause(ctx, &siteapi.SetConnectionPauseInput{Paused: true},
		siteapi.SiteConnectionsSetPauseParams{WorkspaceId: workspace, ID: id})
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
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(checkRotationRegistry(t)))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	id := testhelper.EID[siteapi.EntityId](fixtures.ConnectionAcmeVonageID)
	update := siteapi.SiteConnectionsUpdateParams{WorkspaceId: workspace, ID: id}
	check := siteapi.SiteConnectionsCheckParams{WorkspaceId: workspace, ID: id}
	account, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	before, err := owner.SiteConnectionsCheck(ctx, check)
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueInvalidCredentials), before.Issue)

	// test writes: the credential update must preserve the Connection and the sender that depends on it.
	sender, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender("vonage", id, siteapi.SiteSenderValues{"from": "Example"}),
		)},
		Enabled: siteapi.NewOptBool(true),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)

	second, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(
			smsSender("vonage", id, siteapi.SiteSenderValues{"from": "Updates"}),
		)},
		Enabled: siteapi.NewOptBool(false),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
	require.NoError(t, err)

	other := env.SiteActor(t, fixtures.OwnerJaneEmail)
	foreign := testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	_, err = other.SiteConnectionsDependencies(ctx, siteapi.SiteConnectionsDependenciesParams{WorkspaceId: foreign, ID: id})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	const replacement = "rotated-fixture-secret"
	rotated, err := owner.SiteConnectionsUpdate(ctx, &siteapi.UpdateConnectionInput{
		Name:          account.Name,
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiSecret": replacement}),
	}, update)
	require.NoError(t, err)
	assert.Equal(t, account.ID, rotated.ID)
	assert.Equal(t, account.Name, rotated.Name)
	assert.Equal(t, account.ProviderId, rotated.ProviderId)
	assert.Equal(t, account.SettingsVersion, rotated.SettingsVersion)
	encoded, err := json.Marshal(rotated)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), replacement)

	const rejected = "rejected-fixture-secret"
	_, err = owner.SiteConnectionsUpdate(ctx, &siteapi.UpdateConnectionInput{
		Name:          "Rejected update",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiSecret": rejected}),
	}, update)
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.NotContains(t, problem.Detail.Value, rejected)

	after, err := owner.SiteConnectionsCheck(ctx, check)
	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, after.Access)
	reread, err := owner.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: workspace, ID: sender.ID})
	require.NoError(t, err)
	assert.Equal(t, sender, reread)
	rereadSecond, err := owner.SiteIntegrationsGet(ctx, siteapi.SiteIntegrationsGetParams{WorkspaceId: workspace, ID: second.ID})
	require.NoError(t, err)
	assert.Equal(t, second, rereadSecond)
	uses, err := owner.SiteConnectionsDependencies(ctx, siteapi.SiteConnectionsDependenciesParams{WorkspaceId: workspace, ID: id})
	require.NoError(t, err)
	assert.Contains(t, uses.Senders, siteapi.ConnectionSender{ID: sender.ID, Name: siteapi.Name(sender.Name)})
	assert.Contains(t, uses.Senders, siteapi.ConnectionSender{ID: second.ID, Name: siteapi.Name(second.Name)})

	entries := entriesNamed(t, env, fixtures.OwnerJohnEmail, workspace, events.ActionConnectionAuthorizationUpdate)
	require.Equal(t, []string{string(id)}, auditTargetIDs(entries))
	diff, err := json.Marshal(entries[0].Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"authorization":"changed"}`, string(diff))
}
