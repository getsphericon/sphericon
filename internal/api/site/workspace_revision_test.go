package site_test

import (
	"context"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A settings write of a Workspace may carry the revision a form read, and it is not compared (ADR 0205): Mill
// is at revision 5, and a change made on revision 1 is written over it.
func TestAWorkspaceSettingOnAnOldRevisionIsWritten(t *testing.T) {
	mill := eid(fixtures.TidewaterMillID)
	old := asRead(siteapi.Revision(1))
	for name, change := range map[string]func(ctx context.Context, abe *siteapi.Client) error{
		"the name and the time zone": func(ctx context.Context, abe *siteapi.Client) error {
			form := fakeWorkspaceUpdateForm(gofakeit.New(1))
			form.Revision = old
			form.Timezone = siteapi.NewOptTimeZoneName("Asia/Tokyo")
			_, err := abe.SiteWorkspacesUpdate(ctx, form, siteapi.SiteWorkspacesUpdateParams{WorkspaceID: mill})
			return err
		},
		"the revenue settings": func(ctx context.Context, abe *siteapi.Client) error {
			form := &siteapi.SiteUpdateRevenueSettingsInput{Revision: old, AttributionWindowDays: siteapi.NewOptAttributionWindowDays(9)}
			_, err := abe.SiteWorkspacesUpdateRevenueSettings(ctx, form, siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceID: mill})
			return err
		},
		"the joining by domain": func(ctx context.Context, abe *siteapi.Client) error {
			form := &siteapi.SiteSetDomainJoinInput{Revision: old, Enabled: true}
			_, err := abe.SiteDomainJoinSet(ctx, form, siteapi.SiteDomainJoinSetParams{WorkspaceID: mill})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)

			err := change(t.Context(), abe)

			require.NoError(t, err)
			stored := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterMillID)
			assert.Equal(t, int64(6), stored.Revision)
		})
	}
}

// A save that changes nothing writes nothing, so it leaves the revision as it was and records nothing. Kiln
// reports in Tokyo's time zone already.
func TestSiteWorkspacesUpdateThatChangesNothingKeepsTheRevision(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteWorkspacesUpdateParams{WorkspaceID: eid(fixtures.TidewaterKilnID)}
	form := fakeWorkspaceUpdateForm(gofakeit.New(1))
	form.Name = fixtures.TidewaterKilnName
	form.Timezone = siteapi.NewOptTimeZoneName("Asia/Tokyo")

	saved, err := abe.SiteWorkspacesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Revision(1), saved.Workspace.Revision)
	entries := env.AuditEntries(t, fixtures.TidewaterKilnID)
	assert.Empty(t, entries)
	stored := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterKilnID)
	assert.Equal(t, int64(1), stored.Revision)
}

// What the service keeps about a Workspace for itself lives beside it (ADR 0168): a new Owner takes the
// service feed position without touching the Workspace's row, so a settings form open meanwhile still saves.
func TestSiteMembershipsUpdateToOwnerMovesTheStandingAlone(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteMembershipsUpdateParams{WorkspaceID: eid(fixtures.TidewaterMillID), MembershipID: eid(fixtures.TidewaterGusMillMembershipID)}
	form := &siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleOwner}
	before := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterMillID)
	standing := env.DB.Workspace.QueryStanding(before).OnlyX(t.Context())

	_, err := abe.SiteMembershipsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	after := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterMillID)
	moved := env.DB.Workspace.QueryStanding(after).OnlyX(t.Context())
	assert.Greater(t, moved.FeedPosition, standing.FeedPosition)
	assert.Equal(t, before.UpdatedAt, after.UpdatedAt)
	assert.Equal(t, before.Revision, after.Revision)
}

// The abuse detector stamps its warning beside the Workspace too (ADR 0168).
func TestMarkAbuseWarnedMovesTheStandingAlone(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*workspaces.Module](env)
	before := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterMillID)

	// test writes: the abuse warning mark is the operation under test
	err := module.MarkAbuseWarned(t.Context(), env.DB, fixtures.TidewaterMillID)

	require.NoError(t, err)
	after := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterMillID)
	standing := env.DB.Workspace.QueryStanding(after).OnlyX(t.Context())
	assert.NotNil(t, standing.AbuseWarningNotifiedAt)
	assert.Equal(t, before.UpdatedAt, after.UpdatedAt)
	assert.Equal(t, before.Revision, after.Revision)
}
