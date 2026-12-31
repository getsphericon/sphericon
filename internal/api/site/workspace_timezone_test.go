package site_test

import (
	"encoding/json"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Mill reports in UTC until somebody who manages it sets a zone.
func TestSiteWorkspacesUpdateSetsTheTimezoneAndRecordsIt(t *testing.T) {
	for name, tc := range map[string]struct{ email, actor string }{
		"as an Owner": {fixtures.TidewaterManagerAbeEmail, fixtures.TidewaterManagerAbeName},
		"as an Admin": {fixtures.TidewaterAdminGusEmail, fixtures.TidewaterAdminGusName},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			manager := env.SiteActor(t, tc.email)
			params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.TidewaterMillID)}
			form := fakeWorkspaceUpdateForm(gofakeit.New(1))
			form.Name = fixtures.TidewaterMillName
			form.Timezone = siteapi.NewOptTimeZoneName("Europe/Berlin")

			updated, err := manager.SiteWorkspacesUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.TimeZoneName("Europe/Berlin"), updated.Workspace.Timezone)
			recorded := env.AuditEntries(t, fixtures.TidewaterMillID, auditaction.WorkspaceUpdate)
			targets := auditTargetIDs(recorded)
			require.Equal(t, []string{testhelper.ID(fixtures.TidewaterMillID)}, targets)
			assert.Equal(t, tc.actor, recorded[0].Actor.Name)
			diff, err := json.Marshal(recorded[0].Diff)
			require.NoError(t, err)
			assert.JSONEq(t, `{"timezone":{"from":null,"to":"Europe/Berlin"}}`, string(diff))
		})
	}
}
