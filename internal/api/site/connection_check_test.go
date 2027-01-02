package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// vonageBalance answers Vonage's check of the account fixture-key.
func vonageBalance(t *testing.T) connectionCheckTransport {
	t.Helper()
	return func(r *http.Request) (*http.Response, error) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/account/get-balance", r.URL.Path)
		key, secret, ok := r.BasicAuth()
		assert.True(t, ok)
		assert.Equal(t, "fixture-key", key)
		assert.Equal(t, "fixture-secret", secret)
		w := httptest.NewRecorder()
		_, err := w.WriteString(`{"value":12.34,"autoReload":false}`)
		return w.Result(), err
	}
}

// The callback secret is what sets up an x-callback account's delivery callbacks.
func TestSiteConnectionsCheckReportsAFeatureRequiringSetupUntilItsSecretIsSaved(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		for name, tc := range map[string]struct {
			account, sender int64
			callbacks       siteapi.ConnectionFeatureCheck
		}{
			"no secret": {fixtures.ConnectionHarborVonageID, fixtures.IntegrationHarborTextsID, siteapi.ConnectionFeatureCheck{
				Capability: siteapi.ProviderCapabilityDeliveryCallbacks, Availability: siteapi.ConnectionCheckStateUnavailable,
				Issue:     siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueSetupRequired),
				HookState: siteapi.NewOptConnectionHookState(siteapi.ConnectionHookStateSetupRequired),
			}},
			"a secret": {fixtures.ConnectionHarborSignedID, fixtures.IntegrationHarborSignedTextsID, siteapi.ConnectionFeatureCheck{
				Capability: siteapi.ProviderCapabilityDeliveryCallbacks, Availability: siteapi.ConnectionCheckStateUnknown,
				HookState: siteapi.NewOptConnectionHookState(siteapi.ConnectionHookStateConfigured),
			}},
		} {
			t.Run(mode+" "+name, func(t *testing.T) {
				registry := integrationexecutor.NewRegistry()
				client := &http.Client{Transport: vonageBalance(t)}
				require.NoError(t, registry.Register(vonage.New(client, "")))
				env := testhelper.Setup(t, testhelper.WithProviderExecutor(connectionCheckExecutor(t, registry, mode)))
				owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
				params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(tc.account)}

				report, err := owner.SiteConnectionsCheck(t.Context(), params)

				require.NoError(t, err)
				assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
				assert.Contains(t, report.Features, tc.callbacks)
				assert.Contains(t, report.Permissions, siteapi.ConnectionPermissionCheck{
					Permission: "accountBalanceRead", Availability: siteapi.ConnectionCheckStateAvailable,
				})
				encoded, err := json.Marshal(report)
				require.NoError(t, err)
				assert.NotContains(t, string(encoded), "fixture-key")
				assert.NotContains(t, string(encoded), "fixture-secret")
				sender := env.Unscoped.Integration.GetX(t.Context(), tc.sender)
				assert.True(t, sender.Enabled, "a check leaves the sender active")
			})
		}
	}
}

// Another Workspace's account is not probed.
func TestSiteConnectionsCheckRefusesAnotherWorkspacesAccount(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(vonage.New(&http.Client{Transport: connectionCheckTransport(func(*http.Request) (*http.Response, error) {
		assert.Fail(t, "the provider was asked")
		return nil, http.ErrServerClosed
	})}, "")))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}

	_, err := jane.SiteConnectionsCheck(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func connectionCheckExecutor(t *testing.T, registry *integrationexecutor.Registry, mode string) providerexec.Executor {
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

// checkRotationRegistry is Vonage having revoked the secret of the fixtures' accounts: it takes
// rotated-fixture-secret alone.
func checkRotationRegistry(t *testing.T) *integrationexecutor.Registry {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(vonage.New(&http.Client{Transport: connectionCheckTransport(func(r *http.Request) (*http.Response, error) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/account/get-balance", r.URL.Path)
		key, secret, ok := r.BasicAuth()
		assert.True(t, ok)
		w := httptest.NewRecorder()
		switch {
		case key == "fixture-account-acme" && secret == "fixture-secret-acme":
			w.WriteHeader(http.StatusUnauthorized)
			_, err := w.WriteString("person@example.com private-message")
			assert.NoError(t, err)
		case strings.HasPrefix(key, "fixture-account-") && secret == "rotated-fixture-secret":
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

// A failed check is in the Audit log, with nothing of the Provider's own words or of the credentials.
func TestSiteConnectionsCheckRecordsAFailure(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(checkRotationRegistry(t)))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}

	report, err := john.SiteConnectionsCheck(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptConnectionCheckIssue(siteapi.ConnectionCheckIssueInvalidCredentials), report.Issue)
	failures := env.AuditEntries(t, fixtures.AcmeID, "connection.setup_failed")
	require.Equal(t, []string{string(params.ConnectionID)}, auditTargetIDs(failures))
	assert.Equal(t, map[string]any{connections.DiffOperation: events.Became("check"), connections.DiffIssue: events.Became("invalidCredentials")}, failures[0].Diff)
	encoded, err := json.Marshal(failures)
	require.NoError(t, err)
	for _, sensitive := range []string{"fixture-account-acme", "fixture-secret-acme", "person@example.com", "private-message"} {
		assert.NotContains(t, string(encoded), sensitive)
	}
}

func TestSiteConnectionsPauseIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsPauseParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}

	paused, err := john.SiteConnectionsPause(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, paused.Paused)
	changes := env.AuditEntries(t, fixtures.AcmeID, "connection.update")
	require.Equal(t, []string{string(params.ConnectionID)}, auditTargetIDs(changes))
	assert.Equal(t, map[string]any{connection.FieldPaused: events.Change(false, true)}, changes[0].Diff)
	encoded, err := json.Marshal(changes)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), "fixture-account-acme")
	assert.NotContains(t, string(encoded), "fixture-secret-acme")
}

// A new authorization replaces a revoked one in place: the account and the senders on it stay as they were.
func TestSiteConnectionsUpdateReplacesARevokedAuthorization(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(checkRotationRegistry(t)))
	before := accountSenders(t, env, fixtures.HarborID, fixtures.ConnectionHarborRevokedID)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborRevokedID)}
	form := fakeConnectionForm(gofakeit.New(1))
	form.Name = fixtures.ConnectionHarborRevokedName
	form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"apiSecret": "rotated-fixture-secret"}))

	rotated, err := owner.SiteConnectionsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, params.ConnectionID, rotated.ID)
	assert.Equal(t, form.Name, rotated.Name)
	assert.Equal(t, "vonage", rotated.ProviderID)
	assert.Equal(t, int32(1), rotated.SettingsVersion)
	encoded, err := json.Marshal(rotated)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), "rotated-fixture-secret")
	after := accountSenders(t, env, fixtures.HarborID, fixtures.ConnectionHarborRevokedID)
	require.Equal(t, []string{"Example"}, senderAddresses(after))
	assert.True(t, after[0].Row.Enabled)
	assert.Equal(t, before[0].Config, after[0].Config)
	entries := env.AuditEntries(t, fixtures.HarborID, "connection.update")
	require.Equal(t, []string{string(params.ConnectionID)}, auditTargetIDs(entries))
	assert.Equal(t, map[string]any{connection.FieldAuthorizationEncrypted: "changed"}, entries[0].Diff)
	stored := storedAccountOf(t, env, fixtures.ConnectionHarborRevokedID)
	assert.Equal(t, "rotated-fixture-secret", stored.Authorization["apiSecret"])
}

func TestSiteConnectionsCheckReadsTheNewAuthorization(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(checkRotationRegistry(t)))
	// test writes: a sequence under test, the check after the revoked secret was replaced.
	_, err := testhelper.Module[*integrations.Module](env).UpdateConnection(t.Context(), scoped.New(env.DB, fixtures.HarborID), fixtures.ConnectionHarborRevokedID,
		connections.UpdateInput{Name: fixtures.ConnectionHarborRevokedName, Authorization: providercatalog.Fields{Secrets: map[string]string{"apiSecret": "rotated-fixture-secret"}}})
	require.NoError(t, err)
	owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
	params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(fixtures.ConnectionHarborRevokedID)}

	report, err := owner.SiteConnectionsCheck(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	assert.Empty(t, report.Issue)
}

// The Provider answers a rejected secret with the secret itself, which the refusal does not repeat.
func TestSiteConnectionsUpdateRefusalDoesNotTellTheSecret(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(checkRotationRegistry(t)))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}
	form := fakeConnectionForm(gofakeit.New(1))
	form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"apiSecret": "rejected-fixture-secret"}))

	_, err := john.SiteConnectionsUpdate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	encoded, err := json.Marshal(refusal)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), "rejected-fixture-secret")
}
