package scopegen_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/scopegen"
)

const staffSpec = `{"paths":{
 "/jobs":{"get":{"operationId":"StaffJobs_list","x-required-permissions":["jobs.read"]}},
 "/me":{"get":{"operationId":"StaffMe_get","x-required-permissions":[]}},
 "/auth/login":{"post":{"operationId":"StaffAuth_login","security":[{}]}}}}`

func TestGenerateStaffPermissionsEmitsTheOperationsOfASignedInStaffMember(t *testing.T) {
	src, err := scopegen.StaffPermissionsMap.Generate([]byte(staffSpec))
	require.NoError(t, err)

	out := string(src)
	require.Regexp(t, `staffapi.StaffJobsListOperation:\s+\{staffpermission.JobsRead\},`, out)
	require.Regexp(t, `staffapi.StaffMeGetOperation:\s+nil,`, out)
	require.NotContains(t, out, "StaffAuthLoginOperation", "an operation that takes no sign-in has no entry")
}

func TestGenerateStaffPermissionsRefusesAnOperationThatDeclaresNone(t *testing.T) {
	_, err := scopegen.StaffeePermissionsMap.Generate([]byte(`{"paths":{"/workspaces":{"get":{"operationId":"StaffWorkspaces_list"}}}}`))

	require.ErrorContains(t, err, "StaffWorkspaces_list")
	require.ErrorContains(t, err, "declares no x-required-permissions")
}

func TestGenerateStaffPermissionsRefusesPermissionsOnAnOperationWithoutSignIn(t *testing.T) {
	_, err := scopegen.StaffPermissionsMap.Generate([]byte(`{"paths":{"/auth/login":{"post":{"operationId":"StaffAuth_login","security":[{}],"x-required-permissions":[]}}}}`))

	require.ErrorContains(t, err, "StaffAuth_login")
	require.ErrorContains(t, err, "takes no sign-in")
}
