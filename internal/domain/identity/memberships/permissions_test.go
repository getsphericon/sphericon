package memberships_test

import (
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// cell is one cell of the Permission table of ADR 0061: whether role holds permission.
type cell struct {
	permission memberships.Permission
	role       memberrole.Role
	allowed    bool
}

// matrix is every cell of the Permission table: each Permission for each Role.
var matrix = []cell{
	{memberships.PermMembersManage, memberrole.Owner, true},
	{memberships.PermMembersManage, memberrole.Admin, true},
	{memberships.PermMembersManage, memberrole.Member, false},
	{memberships.PermAuditRead, memberrole.Owner, true},
	{memberships.PermAuditRead, memberrole.Admin, true},
	{memberships.PermAuditRead, memberrole.Member, false},
	{memberships.PermAuditConfigure, memberrole.Owner, true},
	{memberships.PermAuditConfigure, memberrole.Admin, true},
	{memberships.PermAuditConfigure, memberrole.Member, false},
	{memberships.PermTokensManage, memberrole.Owner, true},
	{memberships.PermTokensManage, memberrole.Admin, true},
	{memberships.PermTokensManage, memberrole.Member, false},
	{memberships.PermIntegrationsManage, memberrole.Owner, true},
	{memberships.PermIntegrationsManage, memberrole.Admin, true},
	{memberships.PermIntegrationsManage, memberrole.Member, false},
	{memberships.PermWebhooksManage, memberrole.Owner, true},
	{memberships.PermWebhooksManage, memberrole.Admin, true},
	{memberships.PermWebhooksManage, memberrole.Member, false},
	{memberships.PermSendingDomainsManage, memberrole.Owner, true},
	{memberships.PermSendingDomainsManage, memberrole.Admin, true},
	{memberships.PermSendingDomainsManage, memberrole.Member, false},
	{memberships.PermContactsErase, memberrole.Owner, true},
	{memberships.PermContactsErase, memberrole.Admin, true},
	{memberships.PermContactsErase, memberrole.Member, false},
	{memberships.PermContactsExport, memberrole.Owner, true},
	{memberships.PermContactsExport, memberrole.Admin, true},
	{memberships.PermContactsExport, memberrole.Member, false},
	{memberships.PermContactsImport, memberrole.Owner, true},
	{memberships.PermContactsImport, memberrole.Admin, true},
	{memberships.PermContactsImport, memberrole.Member, false},
	{memberships.PermCustomFieldsManage, memberrole.Owner, true},
	{memberships.PermCustomFieldsManage, memberrole.Admin, true},
	{memberships.PermCustomFieldsManage, memberrole.Member, false},
	{memberships.PermSuppressionsManage, memberrole.Owner, true},
	{memberships.PermSuppressionsManage, memberrole.Admin, true},
	{memberships.PermSuppressionsManage, memberrole.Member, false},
	{memberships.PermSecondFactorManage, memberrole.Owner, true},
	{memberships.PermSecondFactorManage, memberrole.Admin, true},
	{memberships.PermSecondFactorManage, memberrole.Member, false},
	{memberships.PermWorkspaceUpdate, memberrole.Owner, true},
	{memberships.PermWorkspaceUpdate, memberrole.Admin, true},
	{memberships.PermWorkspaceUpdate, memberrole.Member, false},
	{memberships.PermWorkspaceTimezone, memberrole.Owner, true},
	{memberships.PermWorkspaceTimezone, memberrole.Admin, true},
	{memberships.PermWorkspaceTimezone, memberrole.Member, false},
	{memberships.PermRevenueConfigure, memberrole.Owner, true},
	{memberships.PermRevenueConfigure, memberrole.Admin, true},
	{memberships.PermRevenueConfigure, memberrole.Member, false},
	{memberships.PermBrandKitManage, memberrole.Owner, true},
	{memberships.PermBrandKitManage, memberrole.Admin, true},
	{memberships.PermBrandKitManage, memberrole.Member, false},
	{memberships.PermJoinDomainsManage, memberrole.Owner, true},
	{memberships.PermJoinDomainsManage, memberrole.Admin, true},
	{memberships.PermJoinDomainsManage, memberrole.Member, false},
	{memberships.PermEventSourcesManage, memberrole.Owner, true},
	{memberships.PermEventSourcesManage, memberrole.Admin, true},
	{memberships.PermEventSourcesManage, memberrole.Member, false},
	{memberships.PermTrackingDomainsManage, memberrole.Owner, true},
	{memberships.PermTrackingDomainsManage, memberrole.Admin, true},
	{memberships.PermTrackingDomainsManage, memberrole.Member, false},
	{memberships.PermOnsiteFormsPublish, memberrole.Owner, true},
	{memberships.PermOnsiteFormsPublish, memberrole.Admin, true},
	{memberships.PermOnsiteFormsPublish, memberrole.Member, false},
	{memberships.PermHoldsResolve, memberrole.Owner, true},
	{memberships.PermHoldsResolve, memberrole.Admin, true},
	{memberships.PermHoldsResolve, memberrole.Member, false},
	{memberships.PermAccountLinkOpen, memberrole.Owner, true},
	{memberships.PermAccountLinkOpen, memberrole.Admin, false},
	{memberships.PermAccountLinkOpen, memberrole.Member, false},
	{memberships.PermWorkspaceDelete, memberrole.Owner, true},
	{memberships.PermWorkspaceDelete, memberrole.Admin, false},
	{memberships.PermWorkspaceDelete, memberrole.Member, false},
	{memberships.PermOwnersManage, memberrole.Owner, true},
	{memberships.PermOwnersManage, memberrole.Admin, false},
	{memberships.PermOwnersManage, memberrole.Member, false},
	{memberships.PermReleaseRead, memberrole.Owner, true},
	{memberships.PermReleaseRead, memberrole.Admin, false},
	{memberships.PermReleaseRead, memberrole.Member, false},
}

func TestAllowsFollowsEveryCellOfThePermissionMatrix(t *testing.T) {
	for _, c := range matrix {
		assert.Equal(t, c.allowed, memberships.Allows(c.role, c.permission), "%s for %s", c.permission, c.role)
	}
}

func TestRequireRefusesEveryCellAllowsDenies(t *testing.T) {
	for _, c := range matrix {
		err := memberships.Require(c.role, c.permission)
		refusal, refused := errors.AsType[*validation.RefusalError](err)
		assert.Equal(t, c.allowed, err == nil, "%s for %s", c.permission, c.role)
		assert.Equal(t, !c.allowed, refused && refusal.Code() == validation.CodePermissionRequired, "%s for %s", c.permission, c.role)
	}
}

// Refusal is the refusal a Role without the Permission gets, for an operation that found no
// Membership holding it at all.
func TestRefusalIsWhatEveryRoleWithoutThePermissionIsRefused(t *testing.T) {
	denied := lo.Filter(matrix, func(c cell, _ int) bool { return !c.allowed })
	for _, c := range denied {
		assert.Equal(t, memberships.Require(c.role, c.permission), memberships.Refusal(c.permission), "%s for %s", c.permission, c.role)
	}
}

func TestTheMatrixCoversEveryPermissionOfTheContract(t *testing.T) {
	inMatrix := lo.Uniq(lo.Map(matrix, func(c cell, _ int) string { return string(c.permission) }))
	contract := lo.Map(siteapi.Permission("").AllValues(), func(p siteapi.Permission, _ int) string { return string(p) })
	require.ElementsMatch(t, contract, inMatrix)
}

func TestPermissionsListsWhatARoleHoldsInTableOrder(t *testing.T) {
	all := lo.Map(siteapi.Permission("").AllValues(), func(p siteapi.Permission, _ int) memberships.Permission { return memberships.Permission(p) })
	assert.Equal(t, all, memberships.Permissions(memberrole.Owner))
	assert.Equal(t, lo.Without(all, memberships.PermAccountLinkOpen, memberships.PermWorkspaceDelete, memberships.PermOwnersManage, memberships.PermReleaseRead), memberships.Permissions(memberrole.Admin))
	assert.Empty(t, memberships.Permissions(memberrole.Member))
}
