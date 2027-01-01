package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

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
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
	foreign := entityIDString(fixtures.AutomationGlobexID)
	for name, operation := range map[string]func(context.Context, externalapi.EntityID) error{
		"get": func(ctx context.Context, id externalapi.EntityID) error {
			_, err := c.AutomationsGet(ctx, externalapi.AutomationsGetParams{AutomationID: id})
			return err
		},
		"update": func(ctx context.Context, id externalapi.EntityID) error {
			_, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Name: externalapi.NewOptName("hijack")}, externalapi.AutomationsUpdateParams{AutomationID: id, IfMatch: testhelper.ETag(1)})
			return err
		},
		"publish": func(ctx context.Context, id externalapi.EntityID) error {
			_, err := c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationID: id, IfMatch: testhelper.ETag(1)})
			return err
		},
		"deactivate": func(ctx context.Context, id externalapi.EntityID) error {
			_, err := c.AutomationsDeactivate(ctx, externalapi.AutomationsDeactivateParams{AutomationID: id})
			return err
		},
		"archive": func(ctx context.Context, id externalapi.EntityID) error {
			_, err := c.AutomationsArchive(ctx, externalapi.AutomationsArchiveParams{AutomationID: id})
			return err
		},
	} {
		for owner, id := range map[string]externalapi.EntityID{"missing": missingAutomation, "another Workspace's": foreign} {
			t.Run(name+" "+owner, func(t *testing.T) {
				err := operation(t.Context(), id)

				testhelper.ExternalRefusal(t, err, http.StatusNotFound)
				stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationGlobexID)
				assert.Equal(t, fixtures.AutomationGlobexName, stored.Name)
				assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState, "never published across tenants")
				assert.Nil(t, stored.ArchivedAt)
			})
		}
	}
}
