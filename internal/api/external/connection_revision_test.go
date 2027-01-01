package external_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// An edit of a Connection is conditional on its Revision (ADR 0119, 0222), and the row audit records
// it: what changed with its old and new values, the authorization only as changed.
func TestExternalConnectionEditsNameTheRevisionAndAreAudited(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scopes := []apitokens.Scope{apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite}
	bearer := env.ScopedBearer(t, scopes...)
	c := env.ExternalScoped(t, scopes...)

	id := smtpAccount(t, c, "smtp")
	path := apilinks.ConnectionsGet(string(id)).String()
	read := send(t, env, bearer, http.MethodGet, path, "", nil)
	require.Equal(t, http.StatusOK, read.Code, read.Body.String())
	stale := read.Header().Get("ETag")
	require.NotEmpty(t, stale)
	name, ok := bodyOf(t, read)["name"].(string)
	require.True(t, ok)

	const edit = `{"name":"Renamed account","maxPerSecond":5}`
	headers := map[string]string{"Content-Type": mergePatch}
	edited := send(t, env, bearer, http.MethodPatch, path, edit, lo.Assign(headers, map[string]string{"If-Match": stale}))
	require.Equal(t, http.StatusOK, edited.Code, edited.Body.String())
	current := edited.Header().Get("ETag")
	assert.NotEqual(t, stale, current, "an edit moves the Revision")
	assertPreconditions(t, env, bearer, http.MethodPatch, path, edit, headers, stale)

	const replacement = "replaced-fixture-password"
	_, err := c.ConnectionsUpdate(ctx, &externalapi.UpdateConnectionInput{
		Name:          "Renamed account",
		Authorization: externalapi.NewOptConnectionSettings(externalapi.ConnectionSettings{"password": replacement}),
	}, externalapi.ConnectionsUpdateParams{ConnectionID: id, IfMatch: current})
	require.NoError(t, err)

	entries := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry),
		func(e *events.AuditEntry, _ int) bool {
			return e.TargetType == "connection" && e.TargetID == string(id)
		})
	require.Equal(t, []auditaction.Action{"connection.create", "connection.update", "connection.update"},
		lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action }))
	renamed, err := json.Marshal(entries[1].Diff)
	require.NoError(t, err)
	wantRenamed := testhelper.Document(t, map[string]any{
		"name":           map[string]any{"from": name, "to": "Renamed account"},
		"max_per_second": map[string]any{"from": nil, "to": 5},
	})
	assert.JSONEq(t, wantRenamed, string(renamed))
	replaced, err := json.Marshal(entries[2].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"authorization_encrypted":"changed"}`, string(replaced))
	all, err := json.Marshal(entries)
	require.NoError(t, err)
	for _, secret := range []string{smtpSecret, replacement} {
		assert.NotContains(t, string(all), secret)
	}
}
