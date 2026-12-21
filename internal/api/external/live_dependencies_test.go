package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The external API refuses the same removals as /site with a 409 that names the users (ADR 0049).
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
