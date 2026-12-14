package staffmembers_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"
)

func TestRequireOperationFollowsTheTableTheContractDeclares(t *testing.T) {
	table := map[string][]staffpermission.Permission{
		"read":     {staffpermission.JobsRead},
		"both":     {staffpermission.JobsRead, staffpermission.JobsRetry},
		"anyStaff": nil,
	}
	member := &ent.StaffMember{Permissions: []staffpermission.Permission{staffpermission.JobsRead}}

	require.NoError(t, staffmembers.RequireOperation(member, table, "read"))
	require.Error(t, staffmembers.RequireOperation(member, table, "both"), "every declared permission is needed")
	require.NoError(t, staffmembers.RequireOperation(&ent.StaffMember{}, table, "anyStaff"), "an empty declaration admits any signed-in member")
	require.Error(t, staffmembers.RequireOperation(member, table, "undeclared"), "an operation the table does not list is refused")
	require.Error(t, staffmembers.RequireOperation(nil, table, "anyStaff"))
}
