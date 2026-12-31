package memberships_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

func TestAMemberGrantsTheScopesNoPermissionGuards(t *testing.T) {
	err := memberships.MayGrant(memberrole.Member, []string{"contacts:read", "broadcasts:send"})

	assert.NoError(t, err)
}

func TestAMemberCannotGrantAScopeItsRoleLacksThePermissionFor(t *testing.T) {
	err := memberships.MayGrant(memberrole.Member, []string{"contacts:read", "webhooks:write"})

	assert.ErrorIs(t, err, memberships.Require(memberrole.Member, memberships.PermWebhooksManage))
}

// Reading ad spend is any member's to grant, writing it only of who may write it.
func TestAMemberGrantsTheReadingOfAdSpendOnly(t *testing.T) {
	read := memberships.MayGrant(memberrole.Member, []string{"ad_spend:read"})
	write := memberships.MayGrant(memberrole.Member, []string{"ad_spend:read", "ad_spend:write"})
	byAdmin := memberships.MayGrant(memberrole.Admin, []string{"ad_spend:write"})

	require.NoError(t, read)
	require.ErrorIs(t, write, memberships.Require(memberrole.Member, memberships.PermAdSpendManage))
	assert.NoError(t, byAdmin)
}

func TestAnAdminGrantsTheScopesItsPermissionsGuard(t *testing.T) {
	err := memberships.MayGrant(memberrole.Admin, []string{"webhooks:write", "integrations:write", "contacts:export"})

	assert.NoError(t, err)
}

func TestTheFirstScopeBeyondTheRoleNamesTheRefusal(t *testing.T) {
	err := memberships.MayGrant(memberrole.Member, []string{"integrations:write", "webhooks:write"})

	assert.ErrorIs(t, err, memberships.Require(memberrole.Member, memberships.PermIntegrationsManage))
}

func TestGrantRequiresNamesOnlyTheGuardedScopes(t *testing.T) {
	needed := memberships.GrantRequires([]string{"contacts:read", "webhooks:read", "sending_domains:write"})

	assert.Equal(t, map[string]memberships.Permission{
		"webhooks:read":         memberships.PermWebhooksManage,
		"sending_domains:write": memberships.PermSendingDomainsManage,
	}, needed)
}
