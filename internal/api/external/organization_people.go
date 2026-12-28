package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// The operations on an Organization's people an Organization token calls (ADR 0412).

func (h *Handlers) OrganizationPeopleList(ctx context.Context, params externalapi.OrganizationPeopleListParams) (*externalapi.OrganizationPersonPage, error) {
	in := inputs.OrganizationPeopleList(params)
	in.Page = pagination.ParamsOf(params.Page, params.PageSize)
	page, err := h.OfOrganization.People.List(ctx, auth.GetOrganizationTokenAuth(ctx).Caller, in)
	if err != nil {
		return nil, err
	}
	return mapper.OrganizationPersonPage(page), nil
}

func (h *Handlers) OrganizationPeopleInvite(ctx context.Context, req *externalapi.CreateOrganizationInvitationsInput, _ externalapi.OrganizationPeopleInviteParams) (*externalapi.CreatedOrganizationInvitations, error) {
	invited, err := h.OfOrganization.Invitations.InviteFromOrganization(ctx, auth.GetOrganizationTokenAuth(ctx).Caller, inputs.OrganizationInvitations(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.CreatedOrganizationInvitations(invited)), nil
}

func (h *Handlers) OrganizationPeopleChangeRole(ctx context.Context, req *externalapi.UpdateOrganizationMembershipInput, params externalapi.OrganizationPeopleChangeRoleParams) (*externalapi.OrganizationMembershipResource, error) {
	in := inputs.OrganizationRoleChange(req)
	in.WorkspaceID, in.MembershipID = resources.EntityKey(params.WorkspaceID), resources.EntityKey(params.MembershipID)
	changed, err := h.OfOrganization.TeamMembers.ChangeRoleInOrganization(ctx, auth.GetOrganizationTokenAuth(ctx).Caller, in)
	if err != nil {
		return nil, err
	}
	return new(mapper.OrganizationRoleChanged(changed)), nil
}

func (h *Handlers) OrganizationPeopleDeactivate(ctx context.Context, params externalapi.OrganizationPeopleDeactivateParams) error {
	return h.OfOrganization.TeamMembers.DeactivateEverywhere(ctx, auth.GetOrganizationTokenAuth(ctx).Caller, resources.EntityKey(params.UserID))
}
