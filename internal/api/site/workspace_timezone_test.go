package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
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
			assert.Equal(t, map[string]any{workspace.FieldTimezone: events.Change(nil, "Europe/Berlin")}, recorded[0].Diff)
			stored := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterMillID)
			assert.Equal(t, new("Europe/Berlin"), stored.Timezone)
		})
	}
}

func TestSiteWorkspacesUpdateRefusesAnUnknownTimezone(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.TidewaterMillID)}
	form := fakeWorkspaceUpdateForm(gofakeit.New(1))
	form.Timezone = siteapi.NewOptTimeZoneName("Mars/Olympus")

	_, err := abe.SiteWorkspacesUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Fields["timezone"], "unknown time zone")
	stored := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterMillID)
	assert.Nil(t, stored.Timezone)
	assert.Equal(t, fixtures.TidewaterMillName, stored.Name)
	entries := env.AuditEntries(t, fixtures.TidewaterMillID)
	assert.Empty(t, entries)
}
