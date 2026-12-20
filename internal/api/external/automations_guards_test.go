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
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

var missingAutomation = entityIDString(999999)

// Every id-addressed automation operation answers 404 for an id that does not
// exist, and the same for another workspace's automation, which stays untouched.
func TestExternalAutomationsAreWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)

	foreign := env.Unscoped.Automation.GetX(ctx, fixtures.AutomationGlobexID)

	for name, id := range map[string]externalapi.EntityId{
		"missing": missingAutomation,
		"foreign": entityIDString(foreign.ID),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := c.AutomationsGet(ctx, externalapi.AutomationsGetParams{AutomationId: id})
			testhelper.ExternalRefusal(t, err, http.StatusNotFound)

			_, err = c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Name: externalapi.NewOptName("hijack")}, externalapi.AutomationsUpdateParams{AutomationId: id, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(id)))})
			testhelper.ExternalRefusal(t, err, http.StatusNotFound)

			_, err = c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationId: id, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(id)))})
			testhelper.ExternalRefusal(t, err, http.StatusNotFound)

			_, err = c.AutomationsDeactivate(ctx, externalapi.AutomationsDeactivateParams{AutomationId: id})
			testhelper.ExternalRefusal(t, err, http.StatusNotFound)

			_, err = c.AutomationsArchive(ctx, externalapi.AutomationsArchiveParams{AutomationId: id})
			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
		})
	}

	stored, err := env.Unscoped.Automation.Get(ctx, foreign.ID)
	require.NoError(t, err, "the foreign automation survives")
	assert.Equal(t, fixtures.AutomationGlobexName, stored.Name)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState, "never published across tenants")
}
