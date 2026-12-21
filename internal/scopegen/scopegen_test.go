package scopegen_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/scopegen"
)

const serviceSpec = `{"paths":{
 "/usage":{"get":{"operationId":"ServiceUsage_list","x-required-scopes":["usage:read"]}},
 "/holds":{"put":{"operationId":"ServiceHolds_set","x-required-scopes":["holds:write","usage:read"]}},
 "/identity":{"get":{"operationId":"ServiceIdentity_get","x-required-scopes":[]}}}}`

func TestGenerateEmitsOneRowPerOperationWithItsScopes(t *testing.T) {
	src, err := scopegen.ServiceScopes.Generate([]byte(serviceSpec))
	require.NoError(t, err)

	out := string(src)
	require.Contains(t, out, "Code generated")
	require.Regexp(t, `ServiceUsageListOperation:\s+\{serviceapi.ServiceScopeUsageRead\},`, out)
	require.Regexp(t, `ServiceHoldsSetOperation:\s+\{serviceapi.ServiceScopeHoldsWrite, serviceapi.ServiceScopeUsageRead\},`, out)
	require.Regexp(t, `ServiceIdentityGetOperation:\s+nil,`, out)
}

func TestGenerateRefusesAnOperationThatDeclaresNoScopes(t *testing.T) {
	_, err := scopegen.ServiceScopes.Generate([]byte(`{"paths":{"/x":{"get":{"operationId":"Service_list"}}}}`))

	require.ErrorContains(t, err, "Service_list")
}

const siteSpec = `{"paths":{
 "/workspaces/{workspaceId}/audit-entries":{"get":{"operationId":"SiteAudit_list","x-required-permissions":["audit:read"]}},
 "/workspaces/{workspaceId}/tags":{"get":{"operationId":"SiteTags_list","x-required-permissions":[]}},
 "/workspaces/{workspaceId}/second-factor-requirement":{"delete":{"operationId":"SiteWorkspaces_liftSecondFactorRequirement","x-required-permissions":["second_factor:manage"],"x-allowed-while-withheld":true}},
 "/workspace-deletions/{workspaceId}":{"delete":{"operationId":"SiteWorkspaceDeletions_restore","x-of-deleted-workspace":true}},
 "/session":{"post":{"operationId":"SiteAuth_sessionCreate"}}}}`

func TestGenerateEmitsTheAccessOfEverySiteOperation(t *testing.T) {
	src, err := scopegen.SitePermissions.Generate([]byte(siteSpec))
	require.NoError(t, err)

	out := string(src)
	require.Regexp(t, `SiteAuditListOperation:\s+\{workspace: true, permissions: \[\]memberships.Permission\{memberships.PermAuditRead\}\},`, out)
	require.Regexp(t, `SiteTagsListOperation:\s+\{workspace: true\},`, out)
	require.Regexp(t, `SiteWorkspacesLiftSecondFactorRequirementOperation:\s+\{workspace: true, permissions: \[\]memberships.Permission\{memberships.PermSecondFactorManage\}, whileWithheld: true\},`, out)
	require.Regexp(t, `SiteAuthSessionCreateOperation:\s+\{\},`, out)
	// A deleted Workspace has no Membership: its restore is no operation of a Workspace (ADR 0330).
	require.Regexp(t, `SiteWorkspaceDeletionsRestoreOperation:\s+\{\},`, out)
}

func TestGenerateRefusesAnOperationOfADeletedWorkspaceThatDeclaresPermissions(t *testing.T) {
	_, err := scopegen.SitePermissions.Generate([]byte(`{"paths":{"/workspace-deletions/{workspaceId}":{"delete":{"operationId":"SiteWorkspaceDeletions_restore","x-of-deleted-workspace":true,"x-required-permissions":[]}}}}`))

	require.ErrorContains(t, err, "SiteWorkspaceDeletions_restore")
	require.ErrorContains(t, err, "deleted Workspace")
}

func TestGenerateRefusesAWorkspaceOperationThatDeclaresNoPermissions(t *testing.T) {
	_, err := scopegen.SitePermissions.Generate([]byte(`{"paths":{"/workspaces/{workspaceId}/tags":{"get":{"operationId":"SiteTags_list"}}}}`))

	require.ErrorContains(t, err, "SiteTags_list")
	require.ErrorContains(t, err, "declares no x-required-permissions")
}

func TestGenerateRefusesPermissionsOnAnOperationWithoutAWorkspace(t *testing.T) {
	_, err := scopegen.SitePermissions.Generate([]byte(`{"paths":{"/me":{"get":{"operationId":"SiteUser_getMe","x-required-permissions":[]}}}}`))

	require.ErrorContains(t, err, "SiteUser_getMe")
	require.ErrorContains(t, err, "has no workspaceId")
}

// The Two-factor requirement applies only in a Workspace, so the withheld mark of an operation of no
// Workspace lets nothing through and is left out of its row (`tsp compile` refuses it first).
func TestGenerateLeavesTheWithheldMarkOutOfAnOperationWithoutAWorkspace(t *testing.T) {
	src, err := scopegen.SitePermissions.Generate([]byte(`{"paths":{"/me":{"get":{"operationId":"SiteUser_getMe","x-allowed-while-withheld":true}}}}`))
	require.NoError(t, err)

	require.Regexp(t, `SiteUserGetMeOperation:\s+\{\},`, string(src))
}

// A mark is true or absent: false says nothing an absent mark does not, so it is refused, as is a
// value that is no boolean.
func TestGenerateRefusesAMalformedMark(t *testing.T) {
	cases := map[string]struct{ spec, mark string }{
		"withheld, not a boolean": {
			`{"paths":{"/workspaces/{workspaceId}/tags":{"get":{"operationId":"SiteUser_getMe","x-required-permissions":[],"x-allowed-while-withheld":"yes"}}}}`,
			"x-allowed-while-withheld",
		},
		"withheld, false": {
			`{"paths":{"/workspaces/{workspaceId}/tags":{"get":{"operationId":"SiteUser_getMe","x-required-permissions":[],"x-allowed-while-withheld":false}}}}`,
			"x-allowed-while-withheld",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := scopegen.SitePermissions.Generate([]byte(c.spec))

			require.ErrorContains(t, err, "SiteUser_getMe")
			require.ErrorContains(t, err, c.mark)
		})
	}
}

func TestOgenNameAppliesInitialismsToCamelCaseParts(t *testing.T) {
	for id, want := range map[string]string{
		"ServiceHolds_set":           "ServiceHoldsSet",
		"Automations_dryRunHttpStep": "AutomationsDryRunHTTPStep",
		"SiteContacts_getById":       "SiteContactsGetByID",
		"Site_oauthCallback":         "SiteOAuthCallback",
		"Site_exportURLs":            "SiteExportURLs",
	} {
		require.Equal(t, want, scopegen.OgenName(id), id)
	}
}
