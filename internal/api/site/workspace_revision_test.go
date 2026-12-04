package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Every settings write of a Workspace names the revision it was made on (ADR 0119): a second change
// made on the revision the first one read is a 409 revision_changed, and the Workspace keeps the first.
func TestSiteWorkspaceSettingsOnAStaleRevisionAreRefused(t *testing.T) {
	ws := siteapi.EntityId(fixtures.AcmeID)
	for name, change := range map[string]func(c *siteapi.Client, revision siteapi.Revision, first bool) error{
		"rename": func(c *siteapi.Client, revision siteapi.Revision, first bool) error {
			_, err := c.SiteWorkspacesUpdate(t.Context(), &siteapi.SiteUpdateWorkspaceInput{
				Revision: siteapi.NewOptRevision(revision), Name: siteapi.Name(map[bool]string{true: "First", false: "Second"}[first]),
			}, siteapi.SiteWorkspacesUpdateParams{WorkspaceId: ws})
			return err
		},
		"time zone": func(c *siteapi.Client, revision siteapi.Revision, first bool) error {
			_, err := c.SiteWorkspacesSetTimezone(t.Context(), &siteapi.SiteWorkspaceTimezoneInput{
				Revision: siteapi.NewOptRevision(revision), Timezone: siteapi.TimeZoneName(map[bool]string{true: "Europe/Berlin", false: "Asia/Tokyo"}[first]),
			}, siteapi.SiteWorkspacesSetTimezoneParams{WorkspaceId: ws})
			return err
		},
		"revenue settings": func(c *siteapi.Client, revision siteapi.Revision, first bool) error {
			_, err := c.SiteWorkspacesUpdateRevenueSettings(t.Context(), &siteapi.SiteUpdateRevenueSettingsInput{
				Revision: siteapi.NewOptRevision(revision), AttributionWindowDays: siteapi.NewOptAttributionWindowDays(siteapi.AttributionWindowDays(map[bool]int32{true: 7, false: 9}[first])),
			}, siteapi.SiteWorkspacesUpdateRevenueSettingsParams{WorkspaceId: ws})
			return err
		},
		"domain join": func(c *siteapi.Client, revision siteapi.Revision, first bool) error {
			_, err := c.SiteDomainJoinSet(t.Context(), &siteapi.SiteSetDomainJoinInput{
				Revision: siteapi.NewOptRevision(revision), Enabled: first,
			}, siteapi.SiteDomainJoinSetParams{WorkspaceId: ws})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.SiteActor(t, fixtures.OwnerJohnEmail)
			read := siteapi.Revision(env.WorkspaceRevision(t.Context(), t, fixtures.AcmeID))
			require.NoError(t, change(c, read, true))
			after := env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID)

			refused := testhelper.SiteRefusal(t, change(c, read, false), http.StatusConflict)

			assert.Equal(t, siteapi.ProblemCodeRevisionChanged, refused.Code.Value)
			now := env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID)
			assert.Equal(t, after.Revision, now.Revision, "the first change stays")
			assert.True(t, after.UpdatedAt.Equal(now.UpdatedAt), "nothing is written")
		})
	}
}

// A save that changes nothing writes nothing, so it leaves the revision as it was.
func TestSiteWorkspaceSaveThatChangesNothingKeepsTheRevision(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	before, err := c.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)

	saved, err := c.SiteWorkspacesUpdate(t.Context(), &siteapi.SiteUpdateWorkspaceInput{
		Revision: siteapi.NewOptRevision(before.Revision), Name: siteapi.Name(before.Name), PostalAddress: testhelper.Resend[siteapi.OptNilPostalAddressInput](t, &before.PostalAddress),
	}, siteapi.SiteWorkspacesUpdateParams{WorkspaceId: fixtures.AcmeID})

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

	_, err := owner.SiteMembershipsUpdate(ctx,
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleOwner},
		siteapi.SiteMembershipsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.AcmeAdminMembershipID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	require.NoError(t, testhelper.Module[*workspaces.Module](env).MarkAbuseWarned(ctx, env.DB, fixtures.AcmeID))

	after := env.DB.Workspace.GetX(ctx, fixtures.AcmeID)
	moved := env.DB.Workspace.QueryStanding(after).OnlyX(ctx)
	require.Greater(t, moved.FeedPosition, standing.FeedPosition, "the new Owner took a feed position")
	require.NotNil(t, moved.AbuseWarningNotifiedAt)
	assert.Equal(t, before.UpdatedAt, after.UpdatedAt, "the Workspace's row is left as it was")
	assert.Equal(t, before.Revision, after.Revision)
	_, err = owner.SiteWorkspacesSetTimezone(ctx, &siteapi.SiteWorkspaceTimezoneInput{
		Revision: siteapi.NewOptRevision(siteapi.Revision(before.Revision)), Timezone: "Europe/Berlin",
	}, siteapi.SiteWorkspacesSetTimezoneParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
}
