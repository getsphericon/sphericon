package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Workspace of the current User carries the Permissions of their Role (ADR 0061), so the client reads
// them instead of computing them from the Role.
func TestSiteWorkspacesGetCarriesThePermissionsOfTheCallersRole(t *testing.T) {
	env := testhelper.Setup(t)
	all := siteapi.Permission("").AllValues()
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.AcmeID)}

	for name, tc := range map[string]struct {
		email string
		want  []siteapi.Permission
	}{
		"an Owner": {fixtures.OwnerJohnEmail, all},
		"an Admin": {fixtures.AdminAliceEmail, lo.Without(all, siteapi.PermissionWorkspaceDelete, siteapi.PermissionOwnersManage, siteapi.PermissionReleaseRead)},
		"a Member": {fixtures.MemberMaryEmail, []siteapi.Permission{}},
	} {
		t.Run(name, func(t *testing.T) {
			viewer := env.SiteActor(t, tc.email)

			acme, err := viewer.SiteWorkspacesGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, acme.Permissions)
		})
	}
}
