package staff

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/staff/resources"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) StaffMembersList(ctx context.Context) (*staffapi.StaffMemberList, error) {
	members, err := h.module.List(ctx)
	if err != nil {
		return nil, err
	}
	return mapper.StaffMembersListPage(pagination.Whole(members)), nil
}

func (h *Handlers) StaffMembersGrant(ctx context.Context, params staffapi.StaffMembersGrantParams) error {
	return h.module.Grant(ctx, auth.StaffSession(ctx), staffmembers.GrantChange{
		MemberID: resources.EntityKey(params.MemberID), Permission: inputs.StaffInvitationPermission(params.Permission),
	})
}

func (h *Handlers) StaffMembersRevoke(ctx context.Context, params staffapi.StaffMembersRevokeParams) error {
	return h.module.Revoke(ctx, auth.StaffSession(ctx), staffmembers.GrantChange{
		MemberID: resources.EntityKey(params.MemberID), Permission: inputs.StaffInvitationPermission(params.Permission),
	})
}

func (h *Handlers) StaffMembersDisable(ctx context.Context, params staffapi.StaffMembersDisableParams) error {
	return h.module.Disable(ctx, auth.StaffSession(ctx), resources.EntityKey(params.MemberID))
}
