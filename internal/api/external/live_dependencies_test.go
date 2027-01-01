package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/ent/tag"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// usedByNames are the names of what uses the row, by kind.
func usedByNames(refused externalapi.ProblemDetails) map[externalapi.UsedByKind][]string {
	names := map[externalapi.UsedByKind][]string{}
	for _, u := range refused.UsedBy {
		names[u.Kind] = append(names[u.Kind], u.Name)
	}
	return names
}

// The external API refuses the same removals as /ui with a 409 that names the users (ADR 0049).
func TestExternalTagsDeleteIsRefusedWhileLiveWorkUsesTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	err := c.TagsDelete(t.Context(), externalapi.TagsDeleteParams{TagID: entityIDString(fixtures.TagVipID)})

	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	names := usedByNames(refused)
	assert.Equal(t, map[externalapi.UsedByKind][]string{
		externalapi.UsedByKindAutomation: {fixtures.AutomationTagOnEngagementName},
		externalapi.UsedByKindRule:       {fixtures.RuleVipOnlyName, fixtures.RuleMultiTriggerName},
	}, names)
	kept, err := env.Unscoped.Tag.Query().Where(tag.ID(fixtures.TagVipID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, kept)
}

func TestExternalIntegrationsDeleteIsRefusedWhileLiveWorkUsesIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsWrite)

	err := c.IntegrationsDelete(t.Context(), externalapi.IntegrationsDeleteParams{IntegrationID: entityIDString(fixtures.IntegrationAcmeDefaultID)})

	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	names := usedByNames(refused)
	assert.Equal(t, []string{"New SQL course launch", "Weekly digest"}, names[externalapi.UsedByKindBroadcast])
	assert.Contains(t, names[externalapi.UsedByKindAutomation], "Welcome series")
	kept, err := env.Unscoped.Integration.Query().Where(integration.ID(fixtures.IntegrationAcmeDefaultID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, kept)
}

func TestExternalSendingDomainsDeleteIsRefusedWhileLiveWorkUsesIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)

	err := c.SendingDomainsDelete(t.Context(), externalapi.SendingDomainsDeleteParams{SendingDomainID: entityIDString(fixtures.SendingDomainCodebasicsID)})

	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	names := usedByNames(refused)
	assert.Equal(t, []string{"New SQL course launch", "Weekly digest"}, names[externalapi.UsedByKindBroadcast])
	assert.Contains(t, names[externalapi.UsedByKindAutomation], "Welcome series")
	kept, err := env.Unscoped.SendingDomain.Query().Where(sendingdomain.ID(fixtures.SendingDomainCodebasicsID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, kept)
}

func TestExternalTagsDelete(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	err := c.TagsDelete(t.Context(), externalapi.TagsDeleteParams{TagID: entityIDString(fixtures.TagUnusedID)})

	require.NoError(t, err)
	kept, err := env.Unscoped.Tag.Query().Where(tag.ID(fixtures.TagUnusedID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, kept)
}

// An invalid Topic request keeps the external wire contract.
func TestExternalWireRefusalOfAnInvalidRequestIsProblemDetails(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeTopicsWrite)

	invalid := send(t, env, bearer, http.MethodPost, "/api/topics", `{}`, map[string]string{"Content-Type": "application/json"})

	assert.Equal(t, http.StatusBadRequest, invalid.Code)
	assert.Equal(t, "application/problem+json", invalid.Header().Get("Content-Type"))
	assert.NotEmpty(t, invalid.Header().Get("Sphericon-Version"))
	assert.Empty(t, invalid.Header().Get("Retry-After"))
	bad := bodyOf(t, invalid)
	assert.Equal(t, "invalid_request", bad["code"])
	assert.Equal(t, []any{map[string]any{"pointer": "/name", "code": "required", "detail": "field required"}}, bad["errors"])
}

// A Tag in use keeps the external wire contract.
func TestExternalWireRefusalOfATagInUseIsProblemDetails(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeContactsWrite)

	conflict := send(t, env, bearer, http.MethodDelete, applink.At(paths.API, "tags", string(entityIDString(fixtures.TagVipID))).String(), "", nil)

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
