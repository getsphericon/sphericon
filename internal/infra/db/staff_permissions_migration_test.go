package db_test

import (
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/staffmember"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/staffpermission"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestStaffPermissionsMigrationKeepsExistingStaffAccess(t *testing.T) {
	sqlDB := testhelper.SchemaBefore(t, "staff_permissions", "testdata/staff_permissions")
	_, err := db.Migrate(t.Context(), sqlDB)
	require.NoError(t, err)

	client := ent.NewClient(ent.Driver(entsql.OpenDB("postgres", sqlDB)))
	member, err := client.StaffMember.Query().Where(staffmember.Email("existing-staff@example.test")).Only(t.Context())
	require.NoError(t, err)
	for _, permission := range []staffpermission.Permission{
		staffpermission.InstanceSettingsRead, staffpermission.InstanceSettingsWrite,
		staffpermission.SignupItemsRead, staffpermission.SignupItemsWrite, staffpermission.InstanceAuditLogRead,
		staffpermission.StaffInvitationsCreate, staffpermission.StaffGrantsGrant,
	} {
		require.Contains(t, member.Permissions, permission)
	}
}
