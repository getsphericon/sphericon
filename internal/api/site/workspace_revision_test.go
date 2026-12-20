package site_test

import (
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A settings write of a Workspace may carry the revision a form read, and it is not compared (ADR
// 0205): a second change made on the revision the first one read is written over the first.
func TestSiteWorkspaceSettingsOnAnOldRevisionAreWritten(t *testing.T) {
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	for name, change := range map[string]func(c *siteapi.Client, revision jx.Raw, first bool) error{
		"rename": func(c *siteapi.Client, revision jx.Raw, first bool) error {
			_, err := c.SiteWorkspacesUpdate(t.Context(), &siteapi.SiteUpdateWorkspaceInput{
				Revision: revision, Name: siteapi.Name(map[bool]string{true: "First", false: "Second"}[first]),
			}, siteapi.SiteWorkspacesUpdateParams{WorkspaceId: ws})
			return err
		},
		"time zone": func(c *siteapi.Client, revision jx.Raw, first bool) error {
			_, err := c.SiteWorkspacesSetTimezone(t.Context(), &siteapi.SiteWorkspaceTimezoneInput{
				Revision: revision, Timezone: siteapi.TimeZoneName(map[bool]string{true: "Europe/Berlin", false: "Asia/Tokyo"}[first]),
			}, siteapi.SiteWorkspacesSetTimezoneParams{WorkspaceId: ws})
			return err
		},
		"revenue settings": func(c *siteapi.Client, revision jx.Raw, first bool) error {
			_, err := c.SiteWorkspacesUpdateRevenueSettings(t.Context(), &siteapi.SiteUpdateRevenueSettingsInput{
				Revision: revision, AttributionWindowDays: siteapi.NewOptAttributionWindowDays(siteapi.AttributionWindowDays(map[bool]int32{true: 7, false: 9}[first])),
			}, siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceId: ws})
			return err
		},
		"domain join": func(c *siteapi.Client, revision jx.Raw, first bool) error {
			_, err := c.SiteDomainJoinSet(t.Context(), &siteapi.SiteSetDomainJoinInput{
				Revision: revision, Enabled: first,
			}, siteapi.SiteDomainJoinSetParams{WorkspaceId: ws})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.SiteActor(t, fixtures.OwnerJohnEmail)
			read := asRead(env.WorkspaceRevision(t.Context(), t, fixtures.AcmeID))
			require.NoError(t, change(c, read, true))
			after := env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID)

			err := change(c, read, false)

			require.NoError(t, err)
			now := env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID)
			assert.Equal(t, after.Revision+1, now.Revision, "the second change is written over the first")
		})
	}
}

// A save that changes nothing writes nothing, so it leaves the revision as it was.
func TestSiteWorkspaceSaveThatChangesNothingKeepsTheRevision(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	before, err := c.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	saved, err := c.SiteWorkspacesUpdate(t.Context(), &siteapi.SiteUpdateWorkspaceInput{
		Name: siteapi.Name(before.Name), PostalAddress: testhelper.Resend[siteapi.OptNilPostalAddressInput](t, &before.PostalAddress),
	}, siteapi.SiteWorkspacesUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	require.NoError(t, err)
	assert.Equal(t, before.Revision, saved.Workspace.Revision)
}

// What the service keeps about a Workspace for itself lives beside it (ADR 0168): a new Owner takes
// the service feed position and the abuse detector stamps its warning without touching the
// Workspace's row, so a settings form open meanwhile still saves.
func TestSiteWorkspaceStandingLeavesTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	before := env.DB.Workspace.GetX(ctx, fixtures.AcmeID)
	standing := env.DB.Workspace.QueryStanding(before).OnlyX(ctx)

	// test writes: the promotion of a new Owner takes the service feed position, which the test shows leaves the Workspace row as it was
	_, err := owner.SiteMembershipsUpdate(ctx,
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleOwner},
		siteapi.SiteMembershipsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), MembershipId: idStr(fixtures.AcmeAdminMembershipID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	// test writes: the abuse warning mark is a standing write the test shows leaves the Workspace row untouched
	require.NoError(t, testhelper.Module[*workspaces.Module](env).MarkAbuseWarned(ctx, env.DB, fixtures.AcmeID))

	after := env.DB.Workspace.GetX(ctx, fixtures.AcmeID)
	moved := env.DB.Workspace.QueryStanding(after).OnlyX(ctx)
	require.Greater(t, moved.FeedPosition, standing.FeedPosition, "the new Owner took a feed position")
	require.NotNil(t, moved.AbuseWarningNotifiedAt)
	assert.Equal(t, before.UpdatedAt, after.UpdatedAt, "the Workspace's row is left as it was")
	assert.Equal(t, before.Revision, after.Revision)
	// test writes: a settings write after the standing writes still saves: the Workspace row was left as it was
	_, err = owner.SiteWorkspacesSetTimezone(ctx, &siteapi.SiteWorkspaceTimezoneInput{Timezone: "Europe/Berlin"},
		siteapi.SiteWorkspacesSetTimezoneParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
}
