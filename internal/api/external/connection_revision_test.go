package external_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// An edit of a Connection is conditional on its Revision (ADR 0119, 0222), and the row audit records
// what changed with its old and new values.
func TestExternalConnectionRenameMovesTheRevisionAndIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	form := &externalapi.UpdateConnectionInput{Name: externalapi.Name(gofakeit.New(1).Company()), MaxPerSecond: externalapi.NewOptNilMaxPerSecond(5)}
	params := externalapi.ConnectionsUpdateParams{ConnectionID: entityIDString(fixtures.ConnectionAcmeSmtpID), IfMatch: testhelper.ETag(1)}

	edited, err := manager.ConnectionsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, testhelper.ETag(2), edited.ETag)
	entry := connectionUpdateEntry(t, env, params.ConnectionID)
	diff, err := json.Marshal(entry.Diff)
	require.NoError(t, err)
	want := testhelper.Document(t, map[string]any{
		"name":           map[string]any{"from": "Acme relay", "to": string(form.Name)},
		"max_per_second": map[string]any{"from": nil, "to": 5},
	})
	assert.JSONEq(t, want, string(diff))
}

// The authorization is recorded only as changed.
func TestExternalConnectionAuthorizationIsAuditedOnlyAsChanged(t *testing.T) {
	env := testhelper.Setup(t)
	manager := env.ExternalScoped(t, integrationAuditScopes...)
	const replacement = "replaced-fixture-password"
	form := &externalapi.UpdateConnectionInput{
		Name:          "Acme relay",
		Authorization: externalapi.NewOptConnectionAuthorizationInput(testhelper.ExternalAccess(nil, map[string]string{"password": replacement})),
	}
	params := externalapi.ConnectionsUpdateParams{ConnectionID: entityIDString(fixtures.ConnectionAcmeSmtpID), IfMatch: testhelper.ETag(1)}
	before := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeSmtpID)

	_, err := manager.ConnectionsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	entry := connectionUpdateEntry(t, env, params.ConnectionID)
	diff, err := json.Marshal(entry.Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"authorization_encrypted":"changed"}`, string(diff))
	raw, err := json.Marshal(entry)
	require.NoError(t, err)
	after := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeSmtpID)
	assert.NotEqual(t, before.AuthorizationEncrypted, after.AuthorizationEncrypted)
	for _, secret := range []string{replacement, before.AuthorizationEncrypted, after.AuthorizationEncrypted} {
		assert.NotContains(t, string(raw), secret)
	}
}

// Without If-Match a 428, with a stale one a 412, neither writing anything. Fixtures:
// ConnectionRelayManualStore is at revision 3.
func TestExternalConnectionEditNamesTheRevision(t *testing.T) {
	for name, tc := range map[string]struct {
		headers map[string]string
		status  int
		code    string
	}{
		"no If-Match": {map[string]string{"Content-Type": mergePatch}, http.StatusPreconditionRequired, "precondition_required"},
		"a stale one": {map[string]string{"Content-Type": mergePatch, "If-Match": testhelper.ETag(2)}, http.StatusPreconditionFailed, "revision_changed"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearerFor(t, fixtures.RelayID, apitokens.ScopeIntegrationsWrite)
			path := apilinks.ConnectionsGet(string(entityIDString(fixtures.ConnectionRelayManualStoreID))).String()
			patch := testhelper.Document(t, map[string]any{"name": gofakeit.New(1).Company()})

			response := send(t, env, bearer, http.MethodPatch, path, patch, tc.headers)

			assert.Equal(t, tc.status, response.Code, response.Body.String())
			code := bodyOf(t, response)["code"]
			assert.Equal(t, tc.code, code)
			stored := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionRelayManualStoreID)
			assert.Equal(t, "Manual store", stored.Name)
		})
	}
}

// connectionUpdateEntry is the one queued Audit entry, the update of the Connection id.
func connectionUpdateEntry(t *testing.T, env *testhelper.TestEnv, id externalapi.EntityID) *events.AuditEntry {
	t.Helper()
	queued := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(queued, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{"connection.update"}, actions)
	require.Equal(t, string(id), queued[0].TargetID)
	return queued[0]
}
