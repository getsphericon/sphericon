package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The external API refuses the same removals as /ui with a 409 that names the users (ADR 0049).
func TestExternalDeletesRefusedWhileLiveWorkUsesTheRow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeIntegrationsWrite, apitokens.ScopeSendingDomainsWrite)

	err := c.TagsDelete(ctx, externalapi.TagsDeleteParams{TagID: testhelper.EID[externalapi.EntityID](fixtures.TagVipID)})
	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	names := map[externalapi.UsedByKind][]string{}
	for _, u := range refused.UsedBy {
		names[u.Kind] = append(names[u.Kind], u.Name)
	}
	assert.Equal(t, map[externalapi.UsedByKind][]string{
		externalapi.UsedByKindAutomation: {fixtures.AutomationTagOnEngagementName},
		externalapi.UsedByKindRule:       {fixtures.RuleVipOnlyName, fixtures.RuleMultiTriggerName},
	}, names)

	err = c.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{IntegrationID: testhelper.EID[externalapi.EntityID](fixtures.IntegrationAcmeDefaultID)})
	integrationRefused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.NotEmpty(t, integrationRefused.UsedBy)

	err = c.SendingDomainsDelete(ctx, externalapi.SendingDomainsDeleteParams{SendingDomainID: testhelper.EID[externalapi.EntityID](fixtures.SendingDomainCodebasicsID)})
	domainRefused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.NotEmpty(t, domainRefused.UsedBy)

	err = c.TagsDelete(ctx, externalapi.TagsDeleteParams{TagID: testhelper.EID[externalapi.EntityID](fixtures.TagUnusedID)})
	require.NoError(t, err)
}

// An invalid Topic request and a Tag in use each keep the external wire contract.
func TestExternalWireRefusalsPreserveProblemDetails(t *testing.T) {
	env := testhelper.Setup(t)

	topicWriter := env.ScopedBearer(t, apitokens.ScopeTopicsWrite)
	invalid := send(t, env, topicWriter, http.MethodPost, "/api/topics", `{}`, map[string]string{"Content-Type": "application/json"})
	assert.Equal(t, http.StatusBadRequest, invalid.Code)
	assert.Equal(t, "application/problem+json", invalid.Header().Get("Content-Type"))
	assert.NotEmpty(t, invalid.Header().Get("Sphericon-Version"))
	assert.Empty(t, invalid.Header().Get("Retry-After"))
	bad := bodyOf(t, invalid)
	assert.Equal(t, "invalid_request", bad["code"])
	assert.Equal(t, []any{map[string]any{"pointer": "/name", "code": "required", "detail": "field required"}}, bad["errors"])

	tagWriter := env.ScopedBearer(t, apitokens.ScopeContactsWrite, apitokens.ScopeIntegrationsWrite, apitokens.ScopeSendingDomainsWrite)
	conflict := send(t, env, tagWriter, http.MethodDelete, applink.At(paths.API, "tags", string(entityIDString(fixtures.TagVipID))).String(), "", nil)
	assert.Equal(t, http.StatusConflict, conflict.Code)
	assert.Equal(t, "application/problem+json", conflict.Header().Get("Content-Type"))
	assert.NotEmpty(t, conflict.Header().Get("Sphericon-Version"))
	assert.Empty(t, conflict.Header().Get("Retry-After"))
	busy := bodyOf(t, conflict)
	assert.Equal(t, "in_use", busy["code"])
	references, ok := busy["usedBy"].([]any)
	require.True(t, ok)
	assert.Contains(t, references, map[string]any{
		"kind": "automation",
		"id":   string(entityIDString(fixtures.AutomationTagOnEngagementID)),
		"name": fixtures.AutomationTagOnEngagementName,
	})
}
